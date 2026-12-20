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
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"cuelang.org/go/cue"
	"github.com/kubevela/pkg/cue/cuex"
	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/pkg/definition/structured"
	"github.com/oam-dev/kubevela/pkg/workflow/providers"
)

// Mistakes in the shipped workload components, typed against vela/k8s: a
// typo or a wrong type at each depth of three mixin layers, under each kind
// of condition, and in the status read from what the workload became. Each
// case is the error it is refused with.
func TestKubeTypedMistakes(t *testing.T) {
	cases := []struct {
		name, file, old, new, def, refused string
	}{
		{"a misspelt field on the definition itself",
			"webservice.cue", "workload: resource: k8s.#Deployment\n", "workload: resource: k8s.#Deployment\n\tworkload: resource: spec: replica: 3\n",
			"webservice", "replica: field not allowed"},
		{"a misspelt field in a mixin, under a presence condition",
			"pod.cue", "imagePullPolicy: params.imagePullPolicy.value", "imagePullPolice: params.imagePullPolicy.value",
			"webservice", "imagePullPolice: field not allowed"},
		{"a misspelt field in a CronJob's pod, two levels into the job",
			"cron-task.cue", "restartPolicy: params.restart.value", "restartPolicyy: params.restart.value",
			"cron-task", "restartPolicyy: field not allowed"},
		{"a value of the wrong type",
			"cron-task.cue", "restartPolicy: params.restart.value", "restartPolicy: 3",
			"cron-task", "conflicting values"},
		{"a misspelt field in a loop over a list parameter",
			"pod.cue", "volumeMounts: [for v in params.volumes.value {mountPath: v.mountPath, name: v.name}]",
			"volumeMounts: [for v in params.volumes.value {mountpath: v.mountPath, name: v.name}]",
			"webservice", "mountpath: field not allowed"},
		{"a misspelt field under one parameter present and another absent",
			"service.cue", "ports: [{containerPort: params.port.value}]", "ports: [{containerPrt: params.port.value}]",
			"daemon", "containerPrt: field not allowed"},
		{"a misspelt field under a condition on a value, an optional field and a switch, in a loop",
			"service.cue", "\t\t\tnodePort: p.nodePort", "\t\t\tnodePrt: p.nodePort",
			"webservice", "nodePrt: field not allowed"},
		{"a misspelt status field read under a presence guard, in a piece two definitions share",
			"types.cue", "if out.status.readyReplicas != _|_ {out.status.readyReplicas}", "if out.status.readyReplica != _|_ {out.status.readyReplicas}",
			"statefulset", "context.output.status.readyReplica"},
		{"a status field of another kind: a DaemonSet has no readyReplicas",
			"daemon.cue", "out.status.numberReady != _|_ {out.status.numberReady}", "out.status.readyReplicas != _|_ {out.status.readyReplicas}",
			"daemon", "context.output.status.readyReplicas"},
	}
	compile := func(s string) (cue.Value, error) {
		return providers.DefaultCompiler.Get().CompileStringWithOptions(context.Background(), s, cuex.DisableResolveProviderFunctions{})
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			files, err := filepath.Glob("testdata/shipped/workloads/*.cue")
			require.NoError(t, err)
			mutated := false
			for _, f := range files {
				bs, err := os.ReadFile(f)
				require.NoError(t, err)
				src := string(bs)
				if filepath.Base(f) == c.file {
					require.Contains(t, src, c.old, "the case no longer matches %s", c.file)
					src = strings.Replace(src, c.old, c.new, 1)
					mutated = true
				}
				require.NoError(t, os.WriteFile(filepath.Join(dir, filepath.Base(f)), []byte(src), 0o600))
			}
			require.True(t, mutated)
			defs, err := structured.LoadDir(dir)
			require.NoError(t, err)
			_, _, err = structured.Read(defs[c.def], compile)
			require.Error(t, err)
			require.Contains(t, err.Error(), c.refused)
			t.Logf("refused: %s", err)
		})
	}
}

// A definition's parameters keep the order they are written in, whatever
// the compiler read before: one compiler reads every member of a crate.
func TestParamsKeepTheirWrittenOrder(t *testing.T) {
	compile := func(s string) (cue.Value, error) {
		return providers.DefaultCompiler.Get().CompileStringWithOptions(context.Background(), s, cuex.DisableResolveProviderFunctions{})
	}
	def := func(name string, params ...string) string {
		var b strings.Builder
		b.WriteString("import \"vela/definition\"\n\n\"" + name + "\": definition.#Component & {\n\tparams: {\n")
		for _, p := range params {
			b.WriteString("\t\t" + p + ": type: string\n")
		}
		b.WriteString("\t}\n\tworkload: {\n\t\ttype: \"autodetects.core.oam.dev\"\n\t\tresource: {apiVersion: \"v1\", kind: \"ConfigMap\", data: {")
		for _, p := range params {
			b.WriteString(p + ": params." + p + ".value, ")
		}
		b.WriteString("}}\n\t}\n}\n")
		return b.String()
	}
	_, _, err := structured.Read(def("first", "zone", "region", "class"), compile)
	require.NoError(t, err)
	d, _, err := structured.Read(def("second", "bucketName", "class", "zone", "region"), compile)
	require.NoError(t, err)
	var names []string
	for _, p := range d.Params {
		names = append(names, p.Name)
	}
	require.Equal(t, []string{"bucketName", "class", "zone", "region"}, names)
}

// A definition file holds imports, lets, #definitions and the definition:
// anything else at its top is refused, not dropped.
func TestReadRefusesStrayTopLevelCUE(t *testing.T) {
	compile := func(s string) (cue.Value, error) {
		return providers.DefaultCompiler.Get().CompileStringWithOptions(context.Background(), s, cuex.DisableResolveProviderFunctions{})
	}
	body := "\"b\": definition.#Component & {\n\tparams: {}\n\tworkload: {type: \"autodetects.core.oam.dev\", resource: {apiVersion: \"v1\", kind: \"ConfigMap\"}}\n}\n"
	for name, top := range map[string]string{
		"an expression":   "x\n",
		"a comprehension": "if true {#T: string}\n",
	} {
		t.Run(name, func(t *testing.T) {
			_, _, err := structured.Read("import \"vela/definition\"\n\n"+top+body, compile)
			require.ErrorContains(t, err, "only imports, lets, #definitions and the definition")
		})
	}
}

// A legacy status field may be written as CUE rather than as a string of it,
// as vela def get writes one: both convert to the same definition.
func TestLegacyStatusWrittenAsCUE(t *testing.T) {
	asString := `"ws": {
	type: "component"
	attributes: {
		workload: type: "autodetects.core.oam.dev"
		status: {
			customStatus: #"""
				message: "Ready:\(context.output.status.readyReplicas)"
				"""#
			healthPolicy: #"""
				isHealth: context.output.status.readyReplicas == context.output.spec.replicas
				"""#
		}
	}
}
template: {
	output: {apiVersion: "apps/v1", kind: "Deployment", spec: replicas: parameter.replicas}
	parameter: replicas: *1 | int
}
`
	asCUE := strings.Replace(strings.Replace(asString,
		"customStatus: #\"\"\"\n\t\t\t\tmessage: \"Ready:\\(context.output.status.readyReplicas)\"\n\t\t\t\t\"\"\"#",
		"customStatus: {\n\t\t\t\tmessage: \"Ready:\\(context.output.status.readyReplicas)\"\n\t\t\t}", 1),
		"healthPolicy: #\"\"\"\n\t\t\t\tisHealth: context.output.status.readyReplicas == context.output.spec.replicas\n\t\t\t\t\"\"\"#",
		"healthPolicy: {\n\t\t\t\tisHealth: context.output.status.readyReplicas == context.output.spec.replicas\n\t\t\t}", 1)
	require.NotEqual(t, asString, asCUE)
	want, err := structured.FromLegacy(asString)
	require.NoError(t, err)
	got, err := structured.FromLegacy(asCUE)
	require.NoError(t, err)
	require.Equal(t, want, got)
}
