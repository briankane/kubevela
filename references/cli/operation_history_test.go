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

package cli

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
)

// ranHub is a placesHub on which Operations have run, each an hour older than the one before it.
func ranHub(t *testing.T) *placesHub {
	h := newPlacesHub(t)
	at := time.Now().Add(-time.Hour)
	ran := func(name string, change func(*v2alpha1.Operation)) {
		op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: name, CreationTimestamp: metav1.NewTime(at)},
			Spec: v2alpha1.OperationSpec{Template: "diagnose", Invoker: &v2alpha1.OperationInvoker{User: "ann"}, Parameters: rawJSON(`{"password":"` + hidden + `"}`)}}
		op.Status = v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseSucceeded, StartTime: metav1.NewTime(at), CompletionTime: ptr.To(metav1.NewTime(at.Add(90 * time.Second)))}
		change(op)
		at = at.Add(-time.Hour)
		require.NoError(t, h.rolloutHub.Client.Create(context.Background(), op))
	}
	ran("on-a", func(op *v2alpha1.Operation) { op.Spec.Clusters = []string{"gpus-a"} })
	ran("held", func(op *v2alpha1.Operation) {
		op.Spec.Clusters, op.Status.Phase, op.Status.CompletionTime = []string{"gpus-b"}, v2alpha1.OperationPhaseSuspended, nil
		op.Status.Approval = &v2alpha1.OperationApprovalStatus{Needed: 1, WaitingFor: []v2alpha1.OperationStepRef{{Step: "go"}}}
	})
	ran("on-pool", func(op *v2alpha1.Operation) {
		op.Spec.Clusters, op.Labels = []string{"gpus-a", "gone"}, map[string]string{"cluster.oam.dev/pool": "gpus"}
		op.Spec.Invoker.User, op.Status.Phase, op.Status.Message = "system:serviceaccount:vela-system:vela-role-operator", v2alpha1.OperationPhaseFailed, "gone is not there"
	})
	ran("on-old-pool", func(op *v2alpha1.Operation) {
		op.Spec.Clusters, op.Labels = []string{"gone"}, map[string]string{"cluster.oam.dev/pool": "old"}
	})
	ran("for-vpc", func(op *v2alpha1.Operation) {
		op.Spec.Clusters, op.Labels = []string{"local"}, map[string]string{"cluster.oam.dev/infrastructure": "vpc-ops", "cluster.oam.dev/trigger": "nightly"}
		op.Spec.Invoker.User = "system:serviceaccount:vela-system:runner"
	})
	ran("of-app", func(op *v2alpha1.Operation) {
		op.Spec.Clusters, op.Spec.Target = []string{"gpus-a"}, &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetApplication, Name: "shop"}
	})
	ran("of-db", func(op *v2alpha1.Operation) {
		op.Spec.Target = &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: "shop", Name: "db"}
		op.Labels = map[string]string{"cluster.oam.dev/trigger": "mine"}
		op.OwnerReferences = []metav1.OwnerReference{{Kind: "Operation", Name: "of-app", UID: "1", Controller: ptr.To(true)}}
	})
	ran("elsewhere", func(op *v2alpha1.Operation) { op.Namespace = "other" })
	require.NoError(t, h.rolloutHub.Client.Create(context.Background(), &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "quiet"}}))
	return h
}

func TestOperationHistory(t *testing.T) {
	h := ranHub(t)
	for args, want := range map[string]string{
		"-n vela-system":                       "on-a held on-pool on-old-pool for-vpc of-app of-db",
		"-A":                                   "on-a held on-pool on-old-pool for-vpc of-app of-db elsewhere",
		"--cluster-target gpus-a":              "on-a on-pool",
		"--cluster-target gone":                "on-pool on-old-pool",
		"--pool gpus":                          "on-a held on-pool",
		"--pool old":                           "on-old-pool",
		"--shared vpc-ops":                     "for-vpc",
		"-n vela-system --app shop":            "of-app of-db",
		"-n vela-system --app shop -C db":      "of-db",
		"-n vela-system --app quiet":           "",
		"--pool gpus --status Failed":          "on-pool",
		"--pool gpus --status unfinished":      "held",
		"--pool gpus --started-by ann":         "on-a held",
		"--shared vpc-ops --started-by nobody": "",
	} {
		t.Run(args, func(t *testing.T) {
			out, errOut, err := h.op(t, append([]string{"history", "-o", "json"}, strings.Fields(args)...)...)
			require.NoError(t, err, errOut)
			var runs []operationRun
			require.NoError(t, json.Unmarshal([]byte(out), &runs))
			require.NotNil(t, runs)
			var names []string
			for _, r := range runs {
				names = append(names, r.Name)
			}
			require.Equal(t, want, strings.Join(names, " "))
			require.NotContains(t, out, hidden)
		})
	}
}

func TestOperationHistorySaysHowEachWent(t *testing.T) {
	h := ranHub(t)
	out, _, err := h.op(t, "history", "-n", "vela-system")
	require.NoError(t, err)
	rows := map[string][]string{}
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		cells := strings.Split(line, "   ")
		cells = cellsOf(cells)
		rows[cells[0]] = cells[1:]
	}
	require.Equal(t, []string{"OPERATION", "ON", "STATUS", "STARTED BY", "AGE", "TOOK", "MESSAGE"}, rows["NAME"])
	require.Equal(t, []string{"diagnose", "gpus-a", "Succeeded", "ann", "60m", "90s", "-"}, rows["on-a"])
	require.Equal(t, "Waiting for Approval", rows["held"][2])
	require.Equal(t, []string{"diagnose", "pool gpus", "Failed", "vela-system/operator", "3h", "90s", "gone is not there"}, rows["on-pool"])
	require.Equal(t, []string{"shared vpc-ops", "Succeeded", "nightly"}, rows["for-vpc"][1:4])
	require.Equal(t, "shop", rows["of-app"][1])
	require.Equal(t, []string{"shop/db", "Succeeded", "of-app"}, rows["of-db"][1:4])
}

func TestALongMessageIsCutInTheTableAlone(t *testing.T) {
	require.Equal(t, strings.Repeat("é", 77)+"...", shortened(strings.Repeat("é", 81)))
	require.Equal(t, strings.Repeat("é", 80), shortened(strings.Repeat("é", 80)))
}

func cellsOf(split []string) (out []string) {
	for _, c := range split {
		if c = strings.TrimSpace(c); c != "" {
			out = append(out, c)
		}
	}
	return out
}

func TestOperationHistoryWithNothingToList(t *testing.T) {
	h := ranHub(t)
	for args, says := range map[string]string{
		"-n vela-system --app quiet":     "No Operation has run against Application quiet in vela-system.",
		"--pool gpus --status cancelled": "None of the 3 Operations on pool gpus in vela-system match.",
	} {
		out, errOut, err := h.op(t, append([]string{"history"}, strings.Fields(args)...)...)
		require.NoError(t, err)
		require.Empty(t, out)
		require.Contains(t, errOut, says)
	}
	for args, says := range map[string]string{"-n vela-system --app typo": "there is no Application typo", "--pool typo": "typo", "--cluster-target typo": "typo", "--shared typo": "typo"} {
		_, _, err := h.op(t, append([]string{"history"}, strings.Fields(args)...)...)
		exits(t, ui.CodeFailed, err, says)
	}
	for _, args := range []string{"--status done", "--status=", "--pool gpus --app shop", "--component db", "-A -n other", "-A --pool gpus", "-o wide", "it"} {
		_, _, err := h.op(t, append([]string{"history"}, strings.Fields(args)...)...)
		exits(t, ui.CodeUsage, err, "")
	}
}
