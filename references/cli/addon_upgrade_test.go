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
	"bytes"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/condition"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
)

func addonUpgradeTemplate(name, addon, to string) *v2alpha1.OperationTemplate {
	t := addonRemovalTemplate(name, addon)
	t.Spec.Attach.Hook = &v2alpha1.OperationHook{Upgrade: &v2alpha1.OperationUpgrade{Addon: addon, To: to}}
	return t
}

// addonAt is addon kafka's Application at version, in phase, whose upgrade waits where held says for what.
func addonAt(version string, phase common.ApplicationPhase, held string) *v1beta1.Application {
	app := addonHeld("kafka", "")
	app.Labels[oam.LabelAddonVersion], app.Status.Phase = version, phase
	if held != "" {
		app.Status.SetConditions(condition.Condition{Type: operation.ConditionUpgradeHeld, Status: corev1.ConditionTrue, Message: held})
	}
	return app
}

// installedAt is the revision in which addon kafka finished rolling out version.
func installedAt(version string) *v1beta1.ApplicationRevision {
	return &v1beta1.ApplicationRevision{
		ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "addon-kafka-v1", Labels: map[string]string{oam.LabelAppName: "addon-kafka", oam.LabelAddonVersion: version}},
		Status:     v1beta1.ApplicationRevisionStatus{Succeeded: true, Workflow: &common.WorkflowStatus{Finished: true, Phase: workflowv1alpha1.WorkflowStateSucceeded}},
	}
}

func TestEnableSaysWhatAnUpgradeWaitsFor(t *testing.T) {
	every, until := addonTrackInterval, addonRunningTimeout
	addonTrackInterval, addonRunningTimeout = 10*time.Millisecond, 2*time.Second
	defer func() { addonTrackInterval, addonRunningTimeout = every, until }()
	const waits = "waits for Operation vela-system/upgrade-kafka"

	t.Run("held", func(t *testing.T) {
		err := waitApplicationRunning(removalClient(addonAt("2.0.0", common.ApplicationRunningWorkflow, waits)), "kafka")
		out := &bytes.Buffer{}
		require.NoError(t, unlessHeld(out, err))
		require.Equal(t, "Addon kafka is not upgraded yet: "+waits+"\nTo see how it goes: vela addon status kafka\n", out.String())
	})
	t.Run("another failure is still one", func(t *testing.T) {
		out := &bytes.Buffer{}
		require.EqualError(t, unlessHeld(out, errors.New("no")), "no")
		require.NoError(t, unlessHeld(out, nil))
		require.Empty(t, out.String())
	})
	t.Run("not seen by the controller yet", func(t *testing.T) {
		app := addonAt("2.0.0", common.ApplicationRunning, "")
		cli := removalClient(app, installedAt("1.0.0"), addonUpgradeTemplate("export", "kafka", ">=2.0.0"))
		said := make(chan error, 1)
		go func() { said <- waitApplicationRunning(cli, "kafka") }()
		select {
		case err := <-said:
			t.Fatalf("said %v before the controller had looked", err)
		case <-time.After(200 * time.Millisecond):
		}
		require.NoError(t, cli.Get(t.Context(), client.ObjectKeyFromObject(app), app))
		app.Status = addonAt("2.0.0", common.ApplicationRunningWorkflow, waits).Status
		require.NoError(t, cli.Update(t.Context(), app))
		var held *upgradeHeldError
		require.ErrorAs(t, <-said, &held)
	})
	for name, objs := range map[string][]client.Object{
		"rolled out":           {installedAt("2.0.0"), addonUpgradeTemplate("export", "kafka", ">=2.0.0")},
		"nothing for it":       {installedAt("1.0.0"), addonUpgradeTemplate("export", "kafka", ">=3.0.0")},
		"installed afresh":     {addonUpgradeTemplate("export", "kafka", ">=2.0.0")},
		"nothing for an addon": {installedAt("1.0.0")},
	} {
		t.Run(name, func(t *testing.T) {
			require.NoError(t, waitApplicationRunning(removalClient(append(objs, addonAt("2.0.0", common.ApplicationRunning, ""))...), "kafka"))
		})
	}
}

func TestAddonStatusSaysWhatTheUpgradeWaitsFor(t *testing.T) {
	for held, says := range map[string]bool{"waits for Operation vela-system/upgrade-kafka": true, "": false} {
		info, _, err := generateAddonInfo(removalClient(addonAt("2.0.0", common.ApplicationRunningWorkflow, held)), "kafka")
		require.NoError(t, err)
		if says {
			require.Contains(t, info, "Upgrade Held\n"+held)
			continue
		}
		require.NotContains(t, info, "Upgrade Held")
	}
}
