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
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// corpusDirs are where this repository keeps legacy definitions: shipped,
// in tests and fixtures, in the docs' references and in the example crate.
var corpusDirs = []string{
	"../../../vela-templates/definitions",
	"../../../test",
	"../../../e2e",
	"../../../references",
	"../../../pkg",
	"../../../docs/examples/crate",
}

// brokenHere are this repository's definitions that fail as written, by
// the end of their path, with the outcome they have and why. Each must still
// fail so: one that is fixed is taken off.
var brokenHere = map[string]struct{ outcome, why string }{
	"pkg/definition/gen_sdk/testdata/apply-terraform-provider.cue": {origInvalid, "a fixture on an API since dropped"},
	"crates/invalid/missing-def-name/v1/definitions/noname.yaml":   {decompileError, "a crate fixture with no definition name"},
}

// brokenElsewhere are definitions of other repositories, read with
// VELA_CORPUS_DIRS, that fail as written in some of their versions. A
// checkout with one fixed publishes it, and it is checked as any other.
var brokenElsewhere = map[string]struct{ outcome, why string }{
	"definitions/workflowstep/collect-service-endpoints.cue":                     {origInvalid, "defkit writes each SetIf as its own if, and one reads a sibling's field"},
	"definitions/workflowstep/depends-on-app.cue":                                {origInvalid, "defkit writes each SetIf as its own if, and one reads a sibling's field"},
	"definitions/workflowstep/export2secret.cue":                                 {origInvalid, "defkit writes each SetIf as its own if, and one reads a sibling's field"},
	"definitions/workflowstep/notification.cue":                                  {origInvalid, "defkit writes each SetIf as its own if, and one reads a sibling's field"},
	"definitions/workflowstep/webhook.cue":                                       {origInvalid, "defkit writes each SetIf as its own if, and one reads a sibling's field"},
	"o11y-definitions/definitions/grafana-dashboard-trait.cue":                   {origInvalid, "list + under a field named list, before kubevela/catalog#804"},
	"o11y-definitions/definitions/import-grafana-dashboard.cue":                  {origInvalid, "list + under a field named list, before kubevela/catalog#804"},
	"war-definition/java-war.cue":                                                {origInvalid, "list + the upgrade cannot rewrite"},
	"internal/component/module.cue":                                              {origInvalid, "the module feature, since renamed crate"},
	"chaosblade-operator/definitions/fail-pod-by-labels.cue":                     {origInvalid, "definitionRef as a string"},
	"chaosblade-operator/definitions/increase-container-cpu-load-by-id.cue":      {origInvalid, "definitionRef as a string"},
	"chaosblade-operator/definitions/kill-container-process-by-id.cue":           {origInvalid, "definitionRef as a string"},
	"chaosblade-operator/definitions/remove-container-by-id.cue":                 {origInvalid, "definitionRef as a string"},
	"chaosblade-operator/definitions/tamper-container-dns-by-id.cue":             {origInvalid, "definitionRef as a string"},
	"elasticsearch-operator/definitions/traits/elasticsearch-agent.cue":          {origInvalid, "workload on a trait"},
	"elasticsearch-operator/definitions/traits/elasticsearch-beat.cue":           {origInvalid, "workload on a trait"},
	"opentelemetry-operator/definitions/traits/opentelemetry-collector.cue":      {origInvalid, "workload on a trait"},
	"opentelemetry-operator/definitions/traits/opentelemetry-instumentation.cue": {origInvalid, "workload on a trait"},
}

// Every legacy definition in this repository, and in the checkouts
// VELA_CORPUS_DIRS lists (colon separated), converts, decompiles with every
// part an SDK term, and publishes from each SDK a definition that renders
// as the original does and decompiles to code publishing it again.
func TestCorpusPublishesAsBefore(t *testing.T) {
	requireCorpusTests(t)
	dirs := corpusDirs
	if extra := os.Getenv("VELA_CORPUS_DIRS"); extra != "" {
		dirs = append(dirs, filepath.SplitList(extra)...)
	}
	srcs := legacyDefinitions(t, dirs...)
	require.Greater(t, len(srcs), 150, "legacy definitions found")
	requireOutcomes(t, corpusOutcomes(t, srcs), func(name string) (string, bool) {
		for suffix, b := range brokenHere {
			if strings.HasSuffix(filepath.ToSlash(name), suffix) {
				return b.outcome, true
			}
		}
		for suffix, b := range brokenElsewhere {
			if strings.HasSuffix(filepath.ToSlash(name), suffix) {
				return b.outcome, false
			}
		}
		return "", false
	})
}

// requireOutcomes fails for each definition of outcomes that did not
// publish as before, other than one broken gives the outcome it may fail
// with before the SDKs. Where broken says it must, one that does not fail so
// fails too.
func requireOutcomes(t *testing.T, outcomes map[string]map[string]string, broken func(name string) (outcome string, must bool)) {
	names := make([]string, 0, len(outcomes))
	for n := range outcomes {
		names = append(names, n)
	}
	sort.Strings(names)
	published := 0
	for _, name := range names {
		o := outcomes[name]
		want, must := broken(name)
		pre := strings.SplitN(o[""], ":", 2)[0]
		switch {
		case want != "" && pre == want:
			continue
		case must:
			t.Errorf("%s: %s, where it is listed as %s", name, o[""], want)
			continue
		case pre != decompiled:
			t.Errorf("%s: %s", name, o[""])
			continue
		}
		for lang, st := range o {
			if lang == "" {
				continue
			}
			published++
			if !publishedOK[strings.SplitN(st, ":", 2)[0]] {
				t.Errorf("%s, %s: %s", name, lang, st)
			}
		}
	}
	t.Logf("%d definitions, %d publishes compared", len(names), published)
}
