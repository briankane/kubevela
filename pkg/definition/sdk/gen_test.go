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

package sdk_test

import (
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	cuexruntime "github.com/kubevela/pkg/cue/cuex/runtime"
	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/pkg/addon"
	"github.com/oam-dev/kubevela/pkg/apptrigger"
	"github.com/oam-dev/kubevela/pkg/crate"
	velacuex "github.com/oam-dev/kubevela/pkg/cue/cuex"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
	"github.com/oam-dev/kubevela/pkg/workflow/providers"
)

// templates are the CUE of a compiler's packages, by import path: each
// compiler has its own, and vela/kube differs between them.
func templates(pkgs []cuexruntime.Package) map[string]string {
	out := map[string]string{}
	for _, p := range pkgs {
		out[p.GetPath()] = strings.Join(p.GetTemplates(), "\n")
	}
	return out
}

// The SDKs are what the schema generates; UPDATE=1 regenerates them.
// ktDir is where the Kotlin SDK's packages live.
const ktDir = "kotlin/src/io/kubevela/definitions/"

func TestGeneratedSDKs(t *testing.T) {
	// Steps render with the workflow compiler's packages, sources with the
	// source compiler's, compositions with the composition engine's, triggers
	// and actions with theirs, and the other roles with the workload compiler's.
	workflow := templates(providers.WorkflowPackages())
	files := map[string]string{}
	for name, pkgs := range map[string][]cuexruntime.Package{"workload": velacuex.WorkloadPackages(), "source": velacuex.SourcePackages(), "composition": velacuex.CompositionPackages(),
		"trigger": apptrigger.TriggerPackages(), "action": apptrigger.ActionPackages()} {
		tpl := templates(pkgs)
		ts, err := structured.GenerateTSProviders(tpl)
		require.NoError(t, err)
		goSrc, err := structured.GenerateGoProviders(name, tpl)
		require.NoError(t, err)
		py, err := structured.GeneratePyProviders(tpl)
		require.NoError(t, err)
		kt, err := structured.GenerateKtProviders(structured.KotlinPackage+"."+name, tpl)
		require.NoError(t, err)
		files["ts/"+name+".ts"], files[name+"/providers_gen.go"], files["python/vela_definitions/"+name+".py"] = ts, goSrc, py
		files[ktDir+name+"/Providers.kt"] = kt
		rs, err := structured.GenerateRsProviders("crate", tpl)
		require.NoError(t, err)
		files["rust/src/"+name+".rs"] = rs
	}
	goSrc, err := structured.GenerateGo("sdk")
	require.NoError(t, err)
	tsSrc, err := structured.GenerateTS()
	require.NoError(t, err)
	kubeSrc, err := structured.GenerateTSKube(structured.KubeRoots...)
	require.NoError(t, err)
	providerSrc, err := structured.GenerateTSProviders(workflow)
	require.NoError(t, err)
	goKube, err := structured.GenerateGoKube("sdk", structured.KubeRoots...)
	require.NoError(t, err)
	goProviders, err := structured.GenerateGoProviders("sdk", workflow)
	require.NoError(t, err)
	pySchema, err := structured.GeneratePython()
	require.NoError(t, err)
	pyKube, err := structured.GeneratePyKube(structured.KubeRoots...)
	require.NoError(t, err)
	pyProviders, err := structured.GeneratePyProviders(workflow)
	require.NoError(t, err)
	ktProviders, err := structured.GenerateKtProviders(structured.KotlinPackage+".providers", workflow)
	require.NoError(t, err)
	files[ktDir+"providers/Providers.kt"] = ktProviders
	rsProviders, err := structured.GenerateRsProviders("crate", workflow)
	require.NoError(t, err)
	files["rust/src/providers.rs"] = rsProviders
	ktSchema, err := structured.GenerateKtSchema(structured.KotlinPackage + ".schema")
	require.NoError(t, err)
	ktKube, err := structured.GenerateKtKube(structured.KotlinPackage+".k8s", structured.KubeRoots...)
	require.NoError(t, err)
	rsSchema, err := structured.GenerateRsSchema()
	require.NoError(t, err)
	rsKube, err := structured.GenerateRsKube(structured.KubeRoots...)
	require.NoError(t, err)
	files[ktDir+"schema/Schema.kt"], files[ktDir+"k8s/K8s.kt"] = ktSchema, ktKube
	files["rust/src/schema.rs"], files["rust/src/k8s.rs"] = rsSchema, rsKube
	// Each role's definition type, by language.
	for file, gen := range map[string]func() (string, error){
		"roles_gen.go": func() (string, error) { return structured.GenerateGoRoles("sdk") },
		"ts/roles.ts":  structured.GenerateTSRoles, "python/vela_definitions/roles.py": structured.GeneratePyRoles,
		ktDir + "Roles.kt":  func() (string, error) { return structured.GenerateKtRoles(structured.KotlinPackage) },
		"rust/src/roles.rs": structured.GenerateRsRoles,
	} {
		src, err := gen()
		require.NoError(t, err)
		files[file] = src
	}
	// Each Kubernetes kind's constructor, by language.
	files["kinds_gen.go"], files["ts/kinds.ts"] = structured.GenerateGoKinds("sdk"), structured.GenerateTSKinds()
	files["python/vela_definitions/kinds.py"] = structured.GeneratePyKinds()
	files[ktDir+"Kinds.kt"], files["rust/src/kinds.rs"] = structured.GenerateKtKinds(structured.KotlinPackage), structured.GenerateRsKinds()
	// CUE's standard library, by language.
	files["stdlib_gen.go"], files["ts/stdlib.ts"] = structured.GenerateGoStdlib("sdk"), structured.GenerateTSStdlib()
	files["python/vela_definitions/stdlib.py"] = structured.GeneratePyStdlib()
	files[ktDir+"Stdlib.kt"], files["rust/src/stdlib.rs"] = structured.GenerateKtStdlib(structured.KotlinPackage), structured.GenerateRsStdlib()
	// A helper per attribute of attributes.cue, by language.
	files["attributes_gen.go"], files["ts/attributes.ts"] = structured.GenerateGoAttributes("sdk"), structured.GenerateTSAttributes()
	files["python/vela_definitions/attributes.py"] = structured.GeneratePyAttributes()
	files[ktDir+"Attributes.kt"], files["rust/src/attributes.rs"] = structured.GenerateKtAttributes(structured.KotlinPackage), structured.GenerateRsAttributes()
	// The crate and addon builders, by language.
	files["builders_gen.go"], files["ts/crate.ts"] = structured.GenerateGoBuilders("sdk"), structured.GenerateTSBuilders()
	files["python/vela_definitions/crate.py"] = structured.GeneratePyBuilders()
	files[ktDir+"Crate.kt"], files["rust/src/crates.rs"] = structured.GenerateKtBuilders(structured.KotlinPackage), structured.GenerateRsBuilders()
	for file, want := range map[string]string{
		"python/vela_definitions/schema.py": pySchema, "python/vela_definitions/k8s.py": pyKube,
		"python/vela_definitions/providers.py": pyProviders,
		"types_gen.go":                         goSrc, "kube_gen.go": goKube, "providers_gen.go": goProviders,
		"ts/types.ts": tsSrc, "ts/k8s.ts": kubeSrc, "ts/providers.ts": providerSrc,
	} {
		files[file] = want
	}
	for file, want := range files {
		if os.Getenv("UPDATE") != "" {
			require.NoError(t, os.MkdirAll(filepath.Dir(file), 0o750))
			require.NoError(t, os.WriteFile(file, []byte(want), 0o600))
			continue
		}
		got, err := os.ReadFile(file)
		require.NoError(t, err, "run with UPDATE=1")
		require.Equal(t, want, string(got), "%s is stale: run with UPDATE=1", file)
	}
}

// jsonKeys are the keys of a Go document type, as its json tags name them.
func jsonKeys(t reflect.Type) []string {
	var keys []string
	for i := 0; i < t.NumField(); i++ {
		name, _, _ := strings.Cut(t.Field(i).Tag.Get("json"), ",")
		if name != "" && name != "-" {
			keys = append(keys, name)
		}
	}
	sort.Strings(keys)
	return keys
}

// Every key of the crate and addon documents has a builder member in every
// SDK: a key added to a document type fails here until the builders have it.
func TestBuildersCoverDocuments(t *testing.T) {
	got := structured.BuilderKeys()
	for name, doc := range map[string]any{
		"Crate": crate.Document{}, "Line": crate.LineDocument{}, "package": crate.PackageDocument{},
		"Addon": addon.Document{}, "application": addon.Application{},
	} {
		keys := append([]string(nil), got[name]...)
		sort.Strings(keys)
		require.Equal(t, jsonKeys(reflect.TypeOf(doc)), keys, "%s: the builders' keys are the document's", name)
	}
}
