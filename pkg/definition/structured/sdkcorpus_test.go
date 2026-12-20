/*
Copyright 2026 The KubeVela Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package structured_test

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"cuelang.org/go/cue"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/yaml"

	"github.com/oam-dev/kubevela/pkg/cue/upgrade"
	"github.com/oam-dev/kubevela/pkg/definition"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
)

// corpusTestsEnv opts into the corpus and generated definition tests, which
// take every SDK's toolchain and some twenty minutes; CI runs them in their
// own job (make test-definition-corpus) on changes that can move them.
const corpusTestsEnv = "VELA_DEFINITION_CORPUS_TESTS"

// allSDKsEnv makes a language whose toolchain is not here a failure, where
// otherwise it is skipped.
const allSDKsEnv = "VELA_REQUIRE_ALL_SDKS"

func requireCorpusTests(t *testing.T) {
	t.Helper()
	if os.Getenv(corpusTestsEnv) == "" {
		t.Skipf("set %s=1 to run, or use make test-definition-corpus", corpusTestsEnv)
	}
}

// defType finds a legacy definition's type in its header.
var defType = regexp.MustCompile(`(?m)^\s*type:\s*"(component|trait|policy|workflow-step)"`)

// The outcomes of a legacy definition before any SDK runs it.
const (
	// It fails as written, before any conversion.
	origInvalid = "orig-invalid"
	// The converter refuses it.
	refused = "refused"
	// It converts to a definition that does not compile, though the
	// original does.
	convertedInvalid = "converted-invalid"
	// It does not decompile to SDK code.
	decompileError = "decompile-error"
	// It decompiles with some of its CUE through the raw escape.
	decompiledRaw = "decompiled-raw"
	// It decompiles, every part an SDK term: the SDKs run it.
	decompiled = "decompiled"
)

// The outcomes of a definition each SDK published that pass.
var publishedOK = map[string]bool{
	// It renders as the original does, for every sample parameter.
	"same": true,
	// Its renders match, and the original fails with every sample parameter.
	"same-but-all-error": true,
	// It has no render to compare (a step or policy), and compiles.
	"ok-static": true,
}

// A corpusCase is one legacy definition taken through the SDKs: converted,
// decompiled, the code run in each language, and what it published rendered
// beside the original.
type corpusCase struct {
	key, name, typ, src, orig string
	inputs                    []string
	code                      *structured.SDKCode
	docs                      map[string][]byte // what each language published
}

// corpusOutcomes takes each legacy definition of srcs, by name, through
// every SDK whose toolchain is here, and its publish back through the same
// SDK, and gives each one's outcome: before the SDKs under "", and in each
// language that ran.
func corpusOutcomes(t *testing.T, srcs map[string]string) map[string]map[string]string {
	bindings := packageBindings(t)
	names := make([]string, 0, len(srcs))
	for n := range srcs {
		names = append(names, n)
	}
	sort.Strings(names)
	out := map[string]map[string]string{}
	var cases []*corpusCase
	for i, name := range names {
		src := srcs[name]
		m := defType.FindStringSubmatch(src)
		require.NotNil(t, m, "%s: no definition type", name)
		c := &corpusCase{key: fmt.Sprintf("c%04d", i), name: name, typ: m[1], src: src}
		st, detail := prepareCorpusCase(c, bindings)
		out[name] = map[string]string{"": st}
		if detail != "" {
			out[name][""] += ": " + detail
		}
		if st == decompiled {
			cases = append(cases, c)
		}
	}
	batches := corpusBatches(cases)
	for _, lang := range sdkLanguages {
		got := map[string]string{}
		for _, b := range batches {
			runCorpusBatch(t, lang, b, got)
		}
		if !anyPublished(cases, lang) {
			require.Empty(t, os.Getenv(allSDKsEnv), "%s published nothing: its toolchain is not here", lang)
			t.Logf("%s published nothing: its toolchain is not here", lang)
			continue
		}
		republish(t, lang, batches, got, bindings)
		for _, c := range cases {
			out[c.name][lang] = got[c.key]
		}
	}
	return out
}

// prepareCorpusCase converts and decompiles c, and gives its outcome before
// the SDKs, with why where it is not decompiled.
func prepareCorpusCase(c *corpusCase, bindings structured.Bindings) (st, detail string) {
	defer func() {
		if r := recover(); r != nil {
			st, detail = "panic", fmt.Sprint(r)
		}
	}()
	orig, err := templateOf(c.src)
	if err != nil {
		return origInvalid, firstLine(err.Error())
	}
	c.orig = orig
	conv, err := structured.FromLegacy(c.src)
	if err != nil {
		return refused, firstLine(err.Error())
	}
	if _, err := templateOf(conv); err != nil {
		if verr := validateOriginal(orig, c.typ); verr != nil {
			return origInvalid, firstLine(verr.Error())
		}
		return convertedInvalid, firstLine(err.Error())
	}
	code, err := structured.DecompileLegacy(c.src, bindings)
	if err != nil {
		return decompileError, firstLine(err.Error())
	}
	c.code = code
	if len(code.Raw) > 0 {
		return decompiledRaw, fmt.Sprint(code.Raw)
	}
	if c.typ == "component" || c.typ == "trait" {
		if pv, err := corpusCompile(orig + "\n" + ctxOf(c.typ)); err == nil {
			if p := pv.LookupPath(cue.ParsePath("parameter")); p.Exists() {
				c.inputs = structured.SampleInputs(p)
			}
		}
		if len(c.inputs) == 0 {
			c.inputs = []string{""}
		}
	}
	return decompiled, ""
}

// validateOriginal upgrades and evaluates a legacy template whole, as the
// controller would before rendering it.
func validateOriginal(tmpl, typ string) error {
	kind := map[string]upgrade.DefinitionKind{
		"component": upgrade.ComponentKind, "trait": upgrade.TraitKind,
		"policy": upgrade.PolicyKind, "workflow-step": upgrade.WorkflowStepKind,
	}[typ]
	tmpl, _ = upgrade.EnsureCueVersionCompatibility(tmpl, "corpus", kind, upgrade.TemplateAreaMain)
	v, err := corpusCompile(tmpl + "\n" + ctxOf(typ))
	if err != nil {
		return err
	}
	return v.Validate(cue.All())
}

func ctxOf(typ string) string {
	switch typ {
	case "trait":
		return traitCtx
	case "policy":
		return policyCtx
	}
	return compCtx
}

// corpusBatches groups cases so no batch holds two whose generated code
// shares a name.
func corpusBatches(cases []*corpusCase) [][]*corpusCase {
	var batches [][]*corpusCase
	var used []map[string]bool
	for _, c := range cases {
		placed := false
		for i := range batches {
			if !used[i][c.code.GoFunc] && len(batches[i]) < 120 {
				batches[i] = append(batches[i], c)
				used[i][c.code.GoFunc] = true
				placed = true
				break
			}
		}
		if !placed {
			batches = append(batches, []*corpusCase{c})
			used = append(used, map[string]bool{c.code.GoFunc: true})
		}
	}
	return batches
}

// runCorpusBatch builds and runs b's code in lang, and records each case's
// outcome in got by key. A batch that fails to build is halved until the
// definition failing it is alone.
func runCorpusBatch(t *testing.T, lang string, b []*corpusCase, got map[string]string) {
	docs := map[string][]byte{}
	built := t.Run(fmt.Sprintf("%s-%s-%d", lang, b[0].name, len(b)), func(t *testing.T) {
		codes := map[string]*structured.SDKCode{}
		for _, c := range b {
			codes[c.key] = c.code
		}
		publishCodes(t, lang, codes, docs)
	})
	if !built {
		if len(b) == 1 {
			got[b[0].key] = "build-failed"
			return
		}
		runCorpusBatch(t, lang, b[:len(b)/2], got)
		runCorpusBatch(t, lang, b[len(b)/2:], got)
		return
	}
	for _, c := range b {
		doc, ok := docs[c.key]
		if !ok {
			got[c.key] = "no-doc"
			continue
		}
		if c.docs == nil {
			c.docs = map[string][]byte{}
		}
		c.docs[lang] = doc
		got[c.key] = compareCorpusDoc(c, doc)
	}
}

// publishCodes builds codes in lang beside the SDK's own ports, runs them,
// and records what each published in docs, by key.
func publishCodes(t *testing.T, lang string, codes map[string]*structured.SDKCode, docs map[string][]byte) {
	root, err := os.MkdirTemp("../sdk", "zz-corpus-sdk-ported-")
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.RemoveAll(root) })
	for path, src := range portTree(t, root, codes) {
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o750))
		require.NoError(t, os.WriteFile(path, []byte(src), 0o600))
	}
	for _, f := range []string{"Cargo.toml", "Cargo.lock"} {
		bs, err := os.ReadFile(filepath.Join(portedDir, "rs", f))
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(filepath.Join(root, "rs", f), bs, 0o600))
	}
	map[string]func(*testing.T, string, map[string][]byte){
		"go": goDocs, "typescript": tsDocs, "python": pyDocs, "kotlin": ktDocs, "rust": rsDocs,
	}[lang](t, root, docs)
}

// compareCorpusDoc is the outcome of what c's code published: whether it
// renders as the original does.
func compareCorpusDoc(c *corpusCase, doc []byte) (st string) {
	defer func() {
		if r := recover(); r != nil {
			st = fmt.Sprint("panic: ", r)
		}
	}()
	src, err := structured.FromJSON(doc)
	if err != nil {
		return "fromjson-error: " + firstLine(err.Error())
	}
	got, err := templateOf(src)
	if err != nil {
		return "invalid: " + firstLine(err.Error())
	}
	if c.typ != "component" && c.typ != "trait" {
		return "ok-static"
	}
	allErr := true
	for _, in := range c.inputs {
		want, have := corpusRender(c.orig, in, ctxOf(c.typ)), corpusRender(got, in, ctxOf(c.typ))
		if class, d := diffSlots(want, have); class != "" {
			return fmt.Sprintf("differs-%s: parameter %.200s: %s", strings.ToLower(class), in, d)
		}
		if want["program"] != "ERR" {
			allErr = false
		}
	}
	if allErr {
		return "same-but-all-error"
	}
	return "same"
}

// republish decompiles what each passing case published in lang, runs that
// code, and marks the case not-fixpoint unless both publishes are stored as
// the same definition, and code-changed unless the code decompiled from the
// publish is the code it came from, comments aside: a document carries no
// comments.
func republish(t *testing.T, lang string, batches [][]*corpusCase, got map[string]string, bindings structured.Bindings) {
	for _, b := range batches {
		var again []*corpusCase
		for _, c := range b {
			if !publishedOK[got[c.key]] {
				continue
			}
			code, err := structured.Decompile(c.docs[lang], bindings)
			if err != nil {
				got[c.key] = "redecompile-error: " + firstLine(err.Error())
				continue
			}
			cc := *c
			cc.code, cc.docs = code, nil
			again = append(again, &cc)
		}
		if len(again) == 0 {
			continue
		}
		second := map[string]string{}
		runCorpusBatch(t, lang, again, second)
		for i, c := range again {
			first := b[0]
			for _, o := range b {
				if o.key == c.key {
					first = o
				}
			}
			doc := again[i].docs[lang]
			if doc == nil {
				got[c.key] = "republish-" + second[c.key]
				continue
			}
			if a, z := storedOf(first.docs[lang]), storedOf(doc); a != z {
				got[c.key] = "not-fixpoint: " + firstDiff(a, z)
				continue
			}
			if a, z := uncommented(langCode(first.code, lang), lang), uncommented(langCode(c.code, lang), lang); a != z {
				got[c.key] = "code-changed: " + firstDiff(a, z)
			}
		}
	}
}

// langCode is code's source in lang.
func langCode(code *structured.SDKCode, lang string) string {
	return map[string]string{"go": code.Go, "typescript": code.TS, "python": code.Python, "kotlin": code.Kotlin, "rust": code.Rust}[lang]
}

// uncommented is src without its comment lines, which the SDK code
// generator writes as whole lines.
func uncommented(src, lang string) string {
	mark := "//"
	if lang == "python" {
		mark = "#"
	}
	var b strings.Builder
	for _, l := range strings.Split(src, "\n") {
		if !strings.HasPrefix(strings.TrimSpace(l), mark) {
			b.WriteString(l + "\n")
		}
	}
	return b.String()
}

func anyPublished(cases []*corpusCase, lang string) bool {
	for _, c := range cases {
		if c.docs[lang] != nil {
			return true
		}
	}
	return false
}

// storedOf is the definition source doc is stored as.
func storedOf(doc []byte) string {
	src, err := structured.FromJSON(doc)
	if err != nil {
		return "error: " + err.Error()
	}
	return src
}

// firstDiff is where a and b first differ, with a little context.
func firstDiff(a, b string) string {
	i := 0
	for i < len(a) && i < len(b) && a[i] == b[i] {
		i++
	}
	from := max(0, i-80)
	return fmt.Sprintf("was ...%.200s | now ...%.200s", a[from:], b[from:])
}

func firstLine(s string) string {
	s, _, _ = strings.Cut(s, "\n")
	if len(s) > 300 {
		s = s[:300]
	}
	return s
}

// legacyDefinitions are the legacy definitions under dirs, by path, each
// distinct file once.
func legacyDefinitions(t *testing.T, dirs ...string) map[string]string {
	out := map[string]string{}
	seen := map[string]bool{}
	for _, dir := range dirs {
		require.NoError(t, filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if info.IsDir() {
				if strings.HasPrefix(info.Name(), "zz-") || info.Name() == "node_modules" {
					return filepath.SkipDir
				}
				return nil
			}
			if crateYAMLDefinition(path) {
				src, err := yamlDefinition(path)
				if err != nil {
					return err
				}
				if !seen[src] {
					seen[src] = true
					out[path] = src
				}
				return nil
			}
			if !strings.HasSuffix(path, ".cue") || strings.HasSuffix(path, "_test.cue") {
				return nil
			}
			bs, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if defType.Match(bs) && strings.Contains(string(bs), "template:") && !seen[string(bs)] {
				seen[string(bs)] = true
				out[path] = string(bs)
			}
			return nil
		}))
	}
	return out
}

// crateYAMLDefinition says whether path is a definition a crate tree holds
// as YAML: a file in a line's definitions/.
func crateYAMLDefinition(path string) bool {
	if !strings.HasSuffix(path, ".yaml") && !strings.HasSuffix(path, ".yml") || filepath.Base(filepath.Dir(path)) != "definitions" {
		return false
	}
	_, err := os.Stat(filepath.Join(filepath.Dir(filepath.Dir(path)), "_version.cue"))
	return err == nil
}

// yamlDefinition is a definition object as legacy CUE, as vela def writes it.
func yamlDefinition(path string) (string, error) {
	bs, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	obj := map[string]interface{}{}
	if err := yaml.Unmarshal(bs, &obj); err != nil {
		return "", fmt.Errorf("%s: %w", path, err)
	}
	def := &definition.Definition{Unstructured: unstructured.Unstructured{Object: obj}}
	return def.ToCUEString()
}
