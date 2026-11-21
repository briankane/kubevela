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
