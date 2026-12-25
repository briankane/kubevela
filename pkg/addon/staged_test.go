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

package addon

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/condition"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/utils/apply"
)

// upgradeHub has addon x installed at 1.0.0, with gone-idle, which nothing
// uses, and gone-used, which shop does, both left out of 2.0.0.
func upgradeHub(funcs interceptor.Funcs, objs ...client.Object) client.Client {
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "addon-x", UID: "u",
		Labels: map[string]string{oam.LabelAddonName: "x", oam.LabelAddonVersion: "1.0.0"}}}
	rev := &v1beta1.ApplicationRevision{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "addon-x-v1",
		Labels: map[string]string{oam.LabelAppName: "addon-x", oam.LabelAddonVersion: "1.0.0"}}}
	rev.Status.Succeeded, rev.Status.Workflow = true, &common.WorkflowStatus{EndTime: metav1.NewTime(time.Unix(100, 0))}
	return icClient(funcs, append(objs, app, rev, dropTrait("gone-used", ownedBy("addon-x"), nil, nil), dropTrait("gone-idle", ownedBy("addon-x"), nil, nil),
		appUsingTrait("shop", "gone-used"))...)
}

func upgradeHook(from, to string) *v2alpha1.OperationTemplate {
	tmpl := &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "up"}}
	tmpl.Spec.Attach = v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeAddon,
		Hook: &v2alpha1.OperationHook{Upgrade: &v2alpha1.OperationUpgrade{Addon: "x", From: from, To: to}}}
	return tmpl
}

// argsOf are the parameters x is recorded to have been enabled with, nil for none.
func argsOf(t *testing.T, cli client.Client) map[string]interface{} {
	t.Helper()
	sec := &corev1.Secret{}
	if !there(t, cli, sec, "addon-secret-x") {
		return nil
	}
	args, err := FetchArgsFromSecret(sec)
	require.NoError(t, err)
	return args
}

func recordOf(raw string) *corev1.Secret {
	return &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "addon-secret-x"}, Data: map[string][]byte{AddonParameterDataKey: []byte(raw)}}
}

func versionTwo() *InstallPackage {
	return &InstallPackage{Meta: Meta{Name: "x", Version: "2.0.0"}, YAMLViews: []ElementFile{{Name: "new.yaml",
		Data: "apiVersion: v1\nkind: ConfigMap\nmetadata: {name: new-view, namespace: vela-system}\n"}}}
}

func enableTwo(t *testing.T, cli client.Client, args map[string]interface{}) error {
	t.Helper()
	h := NewAddonInstaller(context.Background(), cli, nil, apply.NewAPIApplicator(cli), nil, &Registry{Name: "r"}, args, nil, nil)
	h.addon = versionTwo()
	return h.dispatchAddonResource(context.Background(), versionTwo())
}

func addonX(t *testing.T, cli client.Client) *v1beta1.Application {
	t.Helper()
	app := &v1beta1.Application{}
	require.NoError(t, cli.Get(context.Background(), client.ObjectKey{Namespace: "vela-system", Name: "addon-x"}, app))
	return app
}

func stagedSecrets(t *testing.T, cli client.Client) []string {
	t.Helper()
	list := &corev1.SecretList{}
	require.NoError(t, cli.List(context.Background(), list, client.InNamespace("vela-system")))
	var out []string
	for _, s := range list.Items {
		if strings.Contains(s.Name, "-staged-") {
			out = append(out, s.Name)
		}
	}
	return out
}

func there(t *testing.T, cli client.Client, obj client.Object, name string) bool {
	t.Helper()
	err := cli.Get(context.Background(), client.ObjectKey{Namespace: "vela-system", Name: name}, obj)
	require.NoError(t, client.IgnoreNotFound(err))
	return err == nil
}

func TestAHeldUpgradeKeepsItsDefinitionsUntilItIsLetGo(t *testing.T) {
	ctx := context.Background()
	cli := upgradeHub(interceptor.Funcs{}, upgradeHook("<2.0.0", ">=2.0.0"))
	require.NoError(t, enableTwo(t, cli, map[string]interface{}{"size": "big"}))
	app := addonX(t, cli)
	require.Equal(t, "2.0.0", app.Labels[oam.LabelAddonVersion])
	require.False(t, there(t, cli, &corev1.ConfigMap{}, "new-view"))
	require.True(t, there(t, cli, &v1beta1.TraitDefinition{}, "gone-idle"))
	used, err := getTrait(t, cli, "gone-used")
	require.NoError(t, err)
	require.Empty(t, used.Labels[oam.LabelDefinitionDeprecated])
	require.Len(t, stagedSecrets(t, cli), 1)
	secret := &corev1.Secret{}
	require.True(t, there(t, cli, secret, stagedSecrets(t, cli)[0]))
	require.True(t, metav1.IsControlledBy(secret, app), "it goes with the addon")
	require.False(t, there(t, cli, &corev1.Secret{}, "addon-secret-x"), "what is installed was installed with none")

	applied, err := ApplyStaged(ctx, ctx, cli, cli, app)
	require.NoError(t, err)
	require.True(t, applied)
	view := &corev1.ConfigMap{}
	require.True(t, there(t, cli, view, "new-view"))
	require.True(t, metav1.IsControlledBy(view, app))
	require.False(t, there(t, cli, &v1beta1.TraitDefinition{}, "gone-idle"))
	used, err = getTrait(t, cli, "gone-used")
	require.NoError(t, err)
	require.Equal(t, "addon:x@2.0.0", used.Annotations[oam.AnnotationDefinitionDeprecatedBy])
	require.Equal(t, map[string]interface{}{"size": "big"}, argsOf(t, cli))
	args := &corev1.Secret{}
	require.True(t, there(t, cli, args, "addon-secret-x"))
	require.True(t, metav1.IsControlledBy(args, app))
	require.Empty(t, stagedSecrets(t, cli))
	require.NotContains(t, addonX(t, cli).Annotations, oam.AnnotationAddonStaged)

	applied, err = ApplyStaged(ctx, ctx, cli, cli, addonX(t, cli))
	require.NoError(t, err)
	require.False(t, applied)
}

func TestAnUpgradeNothingHoldsIsAppliedAtOnce(t *testing.T) {
	for name, cli := range map[string]client.Client{
		"with no template":           upgradeHub(interceptor.Funcs{}),
		"with one for another range": upgradeHub(interceptor.Funcs{}, upgradeHook("<3.0.0", ">=3.0.0")),
	} {
		t.Run(name, func(t *testing.T) {
			require.NoError(t, enableTwo(t, cli, nil))
			require.True(t, there(t, cli, &corev1.ConfigMap{}, "new-view"))
			require.False(t, there(t, cli, &v1beta1.TraitDefinition{}, "gone-idle"))
			require.Empty(t, stagedSecrets(t, cli))
			require.NotContains(t, addonX(t, cli).Annotations, oam.AnnotationAddonStaged)
		})
	}
}

func TestAnInstallIsNotHeld(t *testing.T) {
	cli := icClient(interceptor.Funcs{}, upgradeHook("", ""))
	require.NoError(t, enableTwo(t, cli, nil))
	require.True(t, there(t, cli, &corev1.ConfigMap{}, "new-view"))
}

func TestWhoeverMayNotSeeTemplatesLeavesItToTheController(t *testing.T) {
	listing := func(err error) interceptor.Funcs {
		return interceptor.Funcs{List: func(ctx context.Context, c client.WithWatch, list client.ObjectList, opts ...client.ListOption) error {
			if _, ok := list.(*v2alpha1.OperationTemplateList); ok {
				return err
			}
			return c.List(ctx, list, opts...)
		}}
	}
	templates := schema.GroupResource{Group: "core.oam.dev", Resource: "operationtemplates"}
	cli := upgradeHub(listing(apierrors.NewForbidden(templates, "", fmt.Errorf("no"))))
	require.NoError(t, enableTwo(t, cli, nil))
	require.Len(t, stagedSecrets(t, cli), 1)
	cli = upgradeHub(listing(apierrors.NewNotFound(templates, "")))
	require.NoError(t, enableTwo(t, cli, nil))
	require.Empty(t, stagedSecrets(t, cli), "a hub without Operations")
	cli = upgradeHub(listing(fmt.Errorf("the hub is away")))
	require.ErrorContains(t, enableTwo(t, cli, nil), "the hub is away")
	require.Equal(t, "1.0.0", addonX(t, cli).Labels[oam.LabelAddonVersion])
}

func TestAnUpgradeTwoHooksAreForKeepsItsDefinitions(t *testing.T) {
	other := upgradeHook("", "")
	other.Name = "other"
	cli := upgradeHub(interceptor.Funcs{}, upgradeHook("", ""), other)
	require.NoError(t, enableTwo(t, cli, nil))
	require.Len(t, stagedSecrets(t, cli), 1, "the controller holds it until one is gone")
}

func TestWhatIsKeptIsWhatTheAddonWasEnabledWith(t *testing.T) {
	ctx := context.Background()
	cli := upgradeHub(interceptor.Funcs{}, upgradeHook("", ""))
	require.NoError(t, enableTwo(t, cli, nil))
	secret := &corev1.Secret{}
	require.True(t, there(t, cli, secret, stagedSecrets(t, cli)[0]))
	good := secret.Data[stagedKey]
	secret.Data[stagedKey] = append([]byte{}, good[:len(good)-1]...)
	require.NoError(t, cli.Update(ctx, secret))
	_, err := ApplyStaged(ctx, ctx, cli, cli, addonX(t, cli))
	require.ErrorContains(t, err, "it is not what the addon was enabled with")
	require.False(t, there(t, cli, &corev1.ConfigMap{}, "new-view"))

	require.NoError(t, cli.Delete(ctx, secret))
	_, err = ApplyStaged(ctx, ctx, cli, cli, addonX(t, cli))
	require.ErrorContains(t, err, "enable the addon again")
}

func TestWhatWasKeptForAnotherUpgradeGoes(t *testing.T) {
	ctx := context.Background()
	cli := upgradeHub(interceptor.Funcs{}, upgradeHook("", ""))
	require.NoError(t, enableTwo(t, cli, nil))
	require.NoError(t, enableTwo(t, cli, nil))
	require.Len(t, stagedSecrets(t, cli), 1, "the same is kept once")
	first := stagedSecrets(t, cli)[0]

	require.NoError(t, cli.Create(ctx, appUsingTrait("tea", "gone-idle")))
	h := NewAddonInstaller(ctx, cli, nil, apply.NewAPIApplicator(cli), nil, &Registry{Name: "r"}, nil, nil, nil)
	three := versionTwo()
	three.Version, h.addon = "3.0.0", three
	require.NoError(t, h.dispatchAddonResource(ctx, three))
	require.Len(t, stagedSecrets(t, cli), 1)
	require.NotEqual(t, first, stagedSecrets(t, cli)[0])

	_, err := ApplyStaged(ctx, ctx, cli, cli, addonX(t, cli))
	require.NoError(t, err)
	idle, err := getTrait(t, cli, "gone-idle")
	require.NoError(t, err, "an Application took it up while the upgrade was held")
	require.Equal(t, "addon:x@3.0.0", idle.Annotations[oam.AnnotationDefinitionDeprecatedBy])
}

func TestTooMuchToKeepIsRefused(t *testing.T) {
	big := make([]*unstructured.Unstructured, 0, 1)
	var data strings.Builder
	seed := uint64(7)
	for data.Len() < 3*maxStaged {
		seed = seed*6364136223846793005 + 1442695040888963407
		fmt.Fprintf(&data, "%x", seed)
	}
	big = append(big, &unstructured.Unstructured{Object: map[string]interface{}{"kind": "ConfigMap", "data": data.String()}})
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "addon-x"}}
	err := stage(context.Background(), upgradeHub(interceptor.Funcs{}), app, app, &staged{By: "addon:x@2.0.0", Outputs: big})
	require.ErrorContains(t, err, "the definitions of addon:x@2.0.0 are too large to keep")
	assert.Empty(t, app.Annotations)
}

func TestThePlanReadsWhatIsKeptOfADefinition(t *testing.T) {
	d := renderedDef("ComponentDefinition", "aws-v1-bucket")
	d.Object["spec"] = map[string]interface{}{"crate": "aws", "apiVersion": "v1", "schematic": map[string]interface{}{"cue": "x"}}
	d.SetLabels(map[string]string{"a": "b"})
	kept := renderedAs([]*unstructured.Unstructured{d})[0]
	require.Equal(t, definitionTypeName(d), definitionTypeName(kept))
	require.Equal(t, types.NamespacedName{Namespace: "vela-system", Name: "aws-v1-bucket"}, types.NamespacedName{Namespace: kept.GetNamespace(), Name: kept.GetName()})
	require.Equal(t, d.GroupVersionKind(), kept.GroupVersionKind())
	require.NotContains(t, kept.Object["spec"], "schematic")
}

func TestAHeldUpgradeKeepsTheParametersThereAre(t *testing.T) {
	ctx := context.Background()
	small := map[string]interface{}{"size": "small"}
	for name, tc := range map[string]struct{ args, then map[string]interface{} }{
		"for others": {args: map[string]interface{}{"size": "big"}, then: map[string]interface{}{"size": "big"}},
		"for none":   {args: nil, then: map[string]interface{}{}},
	} {
		t.Run(name, func(t *testing.T) {
			cli := upgradeHub(interceptor.Funcs{}, upgradeHook("", ""), recordOf(`{"size":"small"}`))
			require.NoError(t, enableTwo(t, cli, tc.args))
			require.Equal(t, small, argsOf(t, cli))
			_, err := ApplyStaged(ctx, ctx, cli, cli, addonX(t, cli))
			require.NoError(t, err)
			if tc.args == nil {
				require.Nil(t, argsOf(t, cli))
				return
			}
			require.Equal(t, tc.then, argsOf(t, cli))
		})
	}
}

// heldHub is upgradeHub with what is installed on record, as the revision that finished has it, and an upgrade to 2.0.0 that
// has been held.
func heldHub(t *testing.T, funcs interceptor.Funcs, objs ...client.Object) client.Client {
	t.Helper()
	ctx := context.Background()
	cli := upgradeHub(funcs, append(objs, upgradeHook("", ""), recordOf(`{"size":"small"}`))...)
	app := addonX(t, cli)
	app.Spec.Components = []common.ApplicationComponent{{Name: "one", Type: "webservice"}}
	app.Annotations = map[string]string{oam.AnnotationPublishVersion: "first", oam.AnnotationAddonInstalledVersion: "0.9.0"}
	app.Labels[oam.LabelAddonRegistry] = "old"
	require.NoError(t, cli.Update(ctx, app))
	rev := &v1beta1.ApplicationRevision{}
	require.True(t, there(t, cli, rev, "addon-x-v1"))
	rev.Spec.Application = *app.DeepCopy()
	require.NoError(t, cli.Update(ctx, rev))
	app.Annotations[oam.AnnotationAddonInstalledVersion] = "1.0.0"
	require.NoError(t, cli.Update(ctx, app))
	require.NoError(t, enableTwo(t, cli, map[string]interface{}{"size": "big"}))
	app = addonX(t, cli)
	require.Equal(t, "2.0.0", app.Labels[oam.LabelAddonVersion])
	app.Status.SetConditions(condition.Condition{Type: operation.ConditionUpgradeHeld, Status: corev1.ConditionTrue})
	require.NoError(t, cli.Update(ctx, app))
	return cli
}

func TestCancellingAHeldUpgradePutsBackWhatWasThere(t *testing.T) {
	ctx := context.Background()
	ahead := &v1beta1.WorkflowStepDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "ahead", Labels: map[string]string{oam.LabelAddonPending: "addon-x"}}}
	cli := heldHub(t, interceptor.Funcs{}, ahead)
	require.NoError(t, CancelUpgrade(ctx, cli, "x"))
	app := addonX(t, cli)
	require.Equal(t, map[string]string{oam.LabelAddonName: "x", oam.LabelAddonVersion: "1.0.0", oam.LabelAddonRegistry: "old"}, app.Labels)
	require.Equal(t, map[string]string{oam.AnnotationPublishVersion: "first", oam.AnnotationAddonInstalledVersion: "1.0.0"}, app.Annotations)
	require.Equal(t, []common.ApplicationComponent{{Name: "one", Type: "webservice"}}, app.Spec.Components)
	require.Equal(t, map[string]interface{}{"size": "small"}, argsOf(t, cli))
	require.Empty(t, stagedSecrets(t, cli))
	require.False(t, there(t, cli, &v1beta1.WorkflowStepDefinition{}, "ahead"))
	require.True(t, there(t, cli, &v1beta1.TraitDefinition{}, "gone-idle"))
}

func TestOnlyAnUpgradeThatWaitsIsCancelled(t *testing.T) {
	ctx := context.Background()
	require.ErrorIs(t, CancelUpgrade(ctx, upgradeHub(interceptor.Funcs{}), "x"), ErrNoUpgradeHeld)
	require.True(t, apierrors.IsNotFound(CancelUpgrade(ctx, upgradeHub(interceptor.Funcs{}), "y")))

	cli := heldHub(t, interceptor.Funcs{})
	app := addonX(t, cli)
	op := operation.NewUpgrade("up", app, *operation.AddonTarget(app), v2alpha1.OperationUpgraded{UID: app.UID, Namespace: app.Namespace, From: "1.0.0", To: "2.0.0", Revision: "addon-x-v1"}, nil)
	op.Status.Phase = v2alpha1.OperationPhaseSucceeded
	require.NoError(t, cli.Create(ctx, op))
	err := CancelUpgrade(ctx, cli, "x")
	require.ErrorIs(t, err, ErrNoUpgradeHeld)
	require.ErrorContains(t, err, "has let version 2.0.0 go ahead")
	require.Equal(t, "2.0.0", addonX(t, cli).Labels[oam.LabelAddonVersion])
	require.Len(t, stagedSecrets(t, cli), 1)

	op.Status.Phase = v2alpha1.OperationPhaseFailed
	require.NoError(t, cli.Update(ctx, op))
	require.NoError(t, CancelUpgrade(ctx, cli, "x"))
}

func TestARevisionThatCannotBeReadPutsNothingBack(t *testing.T) {
	cli := heldHub(t, interceptor.Funcs{List: func(ctx context.Context, c client.WithWatch, list client.ObjectList, opts ...client.ListOption) error {
		err := c.List(ctx, list, opts...)
		if revs, ok := list.(*v1beta1.ApplicationRevisionList); ok {
			for i := range revs.Items {
				require.NoError(t, json.Unmarshal([]byte(`{"compression":{"type":"gzip","data":"bm90IGd6aXA="}}`), &revs.Items[i].Spec))
			}
		}
		return err
	}})
	require.ErrorContains(t, CancelUpgrade(context.Background(), cli, "x"), "read what is installed from ApplicationRevision addon-x-v1")
	require.Equal(t, "2.0.0", addonX(t, cli).Labels[oam.LabelAddonVersion])
}

func TestParametersThatCannotBeRecordedAreTriedAgain(t *testing.T) {
	ctx := context.Background()
	cli := heldHub(t, interceptor.Funcs{Patch: func(ctx context.Context, c client.WithWatch, obj client.Object, patch client.Patch, opts ...client.PatchOption) error {
		if obj.GetName() == "addon-secret-x" {
			return fmt.Errorf("the hub is away")
		}
		return c.Patch(ctx, obj, patch, opts...)
	}})
	_, err := ApplyStaged(ctx, ctx, cli, cli, addonX(t, cli))
	require.ErrorContains(t, err, "record the parameters of the new version")
	require.Len(t, stagedSecrets(t, cli), 1)
	require.Contains(t, addonX(t, cli).Annotations, oam.AnnotationAddonStaged)
}

func TestTheInstalledVersionIsTheOneThereWhileAnUpgradeIsHeld(t *testing.T) {
	refuse := false
	cli := heldHub(t, interceptor.Funcs{List: func(ctx context.Context, c client.WithWatch, list client.ObjectList, opts ...client.ListOption) error {
		if _, ok := list.(*v1beta1.ApplicationRevisionList); ok && refuse {
			return apierrors.NewForbidden(schema.GroupResource{Resource: "applicationrevisions"}, "", fmt.Errorf("no"))
		}
		return c.List(ctx, list, opts...)
	}})
	status, _, err := addonStatus(context.Background(), cli, "x")
	require.NoError(t, err)
	require.Equal(t, "1.0.0", status.InstalledVersion)
	require.Equal(t, "old", status.InstalledRegistry)
	require.Equal(t, map[string]interface{}{"size": "small"}, status.Parameters)
	refuse = true
	status, _, err = addonStatus(context.Background(), cli, "x")
	require.NoError(t, err)
	require.Equal(t, "2.0.0", status.InstalledVersion, "whoever may not read revisions is told what the Application says")
}
