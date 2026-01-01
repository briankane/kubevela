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

package application

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/condition"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/composition"
	utilcommon "github.com/oam-dev/kubevela/pkg/utils/common"
)

func TestCompositionDriftCondition(t *testing.T) {
	app := &v1beta1.Application{}
	recordDrift(app, nil)
	require.Empty(t, app.Status.Conditions)

	runs := &compositionRuns{results: map[string]*composition.Result{
		"repo\x00east": {DriftHolds: []composition.DriftHold{{Path: "repo", Cluster: "east", Fields: []string{"description", "private"}}}},
	}}
	recordDrift(app, runs)
	cond := app.Status.GetCondition(ConditionCompositionDrift)
	require.Equal(t, corev1.ConditionTrue, cond.Status)
	require.Equal(t, "CorrectionsExceeded", string(cond.Reason))
	require.Contains(t, cond.Message, "repo at east keeps drifting (description, private)")

	runs.results["repo\x00east"] = &composition.Result{Settled: true}
	recordDrift(app, runs)
	cond = app.Status.GetCondition(ConditionCompositionDrift)
	require.Equal(t, corev1.ConditionFalse, cond.Status)
	require.Equal(t, "Correcting", string(cond.Reason))
}

// A drift hold outlives a revision whose inputs are the same, so a new
// revision's workflow keeps its condition.
func TestCompositionDriftIsKeptOnRestart(t *testing.T) {
	require.True(t, keptOnRestart(condition.Condition{Type: ConditionCompositionDrift, Status: corev1.ConditionTrue}))
}

func driftPolicy(name, props string) v1beta1.AppPolicy {
	return v1beta1.AppPolicy{Name: name, Type: v1alpha1.DriftPolicyType, Properties: &runtime.RawExtension{Raw: []byte(props)}}
}

// Settings give the defaults; a policy naming no components applies to all,
// and later policies override earlier ones field by field.
func TestDriftPolicyForAComponent(t *testing.T) {
	settings := composition.DriftPolicy{MaxCorrections: 5, Window: time.Hour}
	app := &v1beta1.Application{Spec: v1beta1.ApplicationSpec{Policies: []v1beta1.AppPolicy{
		driftPolicy("all", `{"maxCorrections": 10, "window": "2h"}`),
		driftPolicy("hands-off", `{"components": ["repo"], "mode": "report"}`),
		{Name: "gc", Type: v1alpha1.GarbageCollectPolicyType, Properties: &runtime.RawExtension{Raw: []byte(`{}`)}},
	}}}
	got, err := driftPolicyFor(app, "repo", settings)
	require.NoError(t, err)
	require.Equal(t, composition.DriftPolicy{Mode: "report", MaxCorrections: 10, Window: 2 * time.Hour}, got)
	got, err = driftPolicyFor(app, "hook", settings)
	require.NoError(t, err)
	require.Equal(t, composition.DriftPolicy{MaxCorrections: 10, Window: 2 * time.Hour}, got)
	got, err = driftPolicyFor(&v1beta1.Application{}, "hook", settings)
	require.NoError(t, err)
	require.Equal(t, settings, got)
}

func TestDriftPolicyIsChecked(t *testing.T) {
	for props, want := range map[string]string{
		`{"mode": "fix"}`:        `drift policy bad: mode must be correct, report or observe, not "fix"`,
		`{"deletion": "keep"}`:   `drift policy bad: deletion must be delete or orphan, not "keep"`,
		`{"window": "soon"}`:     `drift policy bad: window "soon" is not a duration such as 1h`,
		`{"maxCorrections": -1}`: `drift policy bad: maxCorrections must not be negative`,
	} {
		app := &v1beta1.Application{Spec: v1beta1.ApplicationSpec{Policies: []v1beta1.AppPolicy{driftPolicy("bad", props)}}}
		_, err := driftPolicyFor(app, "repo", composition.DriftPolicy{})
		require.EqualError(t, err, want)
	}
}

func TestDriftSettingsComeFromTheSettingsConfig(t *testing.T) {
	ctx := context.Background()
	read := func(props string) (composition.DriftPolicy, error) {
		var objs []runtime.Object
		if props != "" {
			objs = append(objs, &configv1alpha1.Config{
				ObjectMeta: metav1.ObjectMeta{Name: CompositionSettingsName, Namespace: "vela-system"},
				Spec:       configv1alpha1.ConfigSpec{Properties: &runtime.RawExtension{Raw: []byte(props)}},
			})
		}
		cli := fake.NewClientBuilder().WithScheme(utilcommon.Scheme).WithRuntimeObjects(objs...).Build()
		return compositionDriftSettings(ctx, cli)
	}
	got, err := read("")
	require.NoError(t, err)
	require.Equal(t, composition.DriftPolicy{}, got, "the engine's defaults")
	got, err = read(`{"allowedNamespaces": ["platform"], "drift": {"maxCorrections": 3, "window": "30m"}}`)
	require.NoError(t, err)
	require.Equal(t, composition.DriftPolicy{MaxCorrections: 3, Window: 30 * time.Minute}, got)
	_, err = read(`{"drift": {"window": "a while"}}`)
	require.ErrorContains(t, err, `the Config vela-system/composition-settings: drift.window "a while" is not a duration such as 1h`)
}

// Observe and orphan are per component like the rest; ignored paths from
// every policy that applies add up.
func TestDriftPolicyObserveOrphanAndIgnore(t *testing.T) {
	app := &v1beta1.Application{Spec: v1beta1.ApplicationSpec{Policies: []v1beta1.AppPolicy{
		driftPolicy("all", `{"ignore": ["labels"]}`),
		driftPolicy("adopted", `{"components": ["legacy-db"], "mode": "observe", "ignore": ["tags"]}`),
		driftPolicy("keep", `{"components": ["repo"], "deletion": "orphan"}`),
	}}}
	got, err := driftPolicyFor(app, "legacy-db", composition.DriftPolicy{})
	require.NoError(t, err)
	require.Equal(t, composition.DriftPolicy{Mode: "observe", Ignore: []string{"labels", "tags"}}, got)
	got, err = driftPolicyFor(app, "repo", composition.DriftPolicy{})
	require.NoError(t, err)
	require.Equal(t, composition.DriftPolicy{Orphan: true, Ignore: []string{"labels"}}, got)
}

func TestOrphanedByPolicyCondition(t *testing.T) {
	app := &v1beta1.Application{}
	recordOrphaned(app, &composition.DeleteResult{Orphaned: []composition.Orphaned{{Path: "repo", ByPolicy: true,
		Records: []v1beta1.CompositionRecord{{Kind: "github-repository", ID: &runtime.RawExtension{Raw: []byte(`{"name":"shop"}`)}}}}}})
	cond := app.Status.GetCondition(ConditionCompositionOrphaned)
	require.Equal(t, "OrphanedByPolicy", string(cond.Reason))
	require.Equal(t, `repo left github-repository {"name":"shop"}: the drift policy keeps what it made`, cond.Message)
}
