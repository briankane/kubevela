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

package cuetest

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	"github.com/oam-dev/kubevela/pkg/definition"
)

// notRepeatable are the shipped steps that do something more each time they run.
var notRepeatable = map[string]string{
	"build-push-image":      "builds and pushes the image again, from whatever the source is by then",
	"notification":          "sends the message again",
	"request":               "makes the HTTP request again, whatever its method",
	"restart-workflow":      "restarts the workflow again",
	"start-cluster-rollout": "starts another ClusterRollout, to whatever revision is the newest by then",
	"vela-cli":              "runs a command nobody has vouched for again",
	"webhook":               "calls the webhook again",
}

// actsAfresh matches what a step that is safe to repeat cannot hold: a call that leaves the cluster, or an object named
// for the one execution.
var actsAfresh = regexp.MustCompile(`"vela/(http|email)"|stepSessionID|#RestartWorkflow`)

func TestEveryShippedStepSaysWhetherItIsSafeToRunAgain(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(shippedDefinitions, "workflowstep", "*.cue"))
	require.NoError(t, err)
	seen := 0
	for _, f := range files {
		if strings.HasSuffix(f, "_test.cue") {
			continue
		}
		seen++
		name := strings.TrimSuffix(filepath.Base(f), ".cue")
		t.Run(name, func(t *testing.T) {
			raw, err := os.ReadFile(filepath.Clean(f))
			require.NoError(t, err)
			def := definition.Definition{Unstructured: unstructured.Unstructured{}}
			require.NoError(t, def.FromCUEString(string(raw), nil))
			says, declared, err := unstructured.NestedBool(def.Object, "spec", "idempotent")
			require.NoError(t, err)
			require.True(t, declared, "declare attributes: idempotent, true only if doing the step twice leaves what doing it once does")
			require.Equal(t, notRepeatable[name] == "", says)
			if says {
				require.Empty(t, actsAfresh.FindString(string(raw)), "a step that is safe to run again does not do this")
			}
		})
	}
	require.Greater(t, seen, 30)
}
