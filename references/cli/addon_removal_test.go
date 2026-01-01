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
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/condition"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	velacommon "github.com/oam-dev/kubevela/pkg/utils/common"
)

// addonHeld is addon name's Application, whose RemovalHeld is held, or which has none.
func addonHeld(name string, held corev1.ConditionStatus) *v1beta1.Application {
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "addon-" + name, Labels: map[string]string{oam.LabelAddonName: name}}}
	if held != "" {
		app.Status.SetConditions(condition.Condition{Type: tenancy.ConditionRemovalHeld, Status: held, Message: "waits for Operation vela-system/remove-" + name})
	}
	return app
}

func addonRemovalTemplate(name, addon string) *v2alpha1.OperationTemplate {
	return &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: name}, Spec: v2alpha1.OperationTemplateSpec{
		Attach: v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeAddon, Hook: &v2alpha1.OperationHook{Remove: &v2alpha1.OperationRemoval{Addon: addon}}}}}
}

func removalClient(objs ...client.Object) client.WithWatch {
	return fake.NewClientBuilder().WithScheme(velacommon.Scheme).WithObjects(objs...).Build()
}

// withoutOperations is cli on a hub that has no Operations installed.
func withoutOperations(cli client.WithWatch) client.Client {
	return interceptor.NewClient(cli, interceptor.Funcs{List: func(ctx context.Context, c client.WithWatch, list client.ObjectList, opts ...client.ListOption) error {
		if _, ok := list.(*v2alpha1.OperationTemplateList); ok {
			return &meta.NoKindMatchError{GroupKind: schema.GroupKind{Group: "core.oam.dev", Kind: "OperationTemplate"}}
		}
		return c.List(ctx, list, opts...)
	}})
}

func TestDisableSaysWhatAnAddonWaitsFor(t *testing.T) {
	was := removalSaid
	removalSaid = 300 * time.Millisecond
	defer func() { removalSaid = was }()
	const done = "Successfully disable addon:kafka"
	drain := addonRemovalTemplate("drain", "kafka")
	for name, tc := range map[string]struct {
		cli  client.Client
		want string
	}{
		"nothing to run":           {removalClient(addonHeld("kafka", "")), done},
		"another addon's":          {removalClient(addonHeld("kafka", corev1.ConditionTrue), addonRemovalTemplate("drain", "redis")), done},
		"no Operations":            {withoutOperations(removalClient(addonHeld("kafka", corev1.ConditionTrue))), done},
		"gone already":             {removalClient(drain), done},
		"let go":                   {removalClient(drain, addonHeld("kafka", corev1.ConditionFalse)), done},
		"nobody says":              {removalClient(drain, addonHeld("kafka", "")), done},
		"held":                     {removalClient(drain, addonHeld("kafka", corev1.ConditionTrue)), "Addon kafka is not removed yet: waits for Operation vela-system/remove-kafka\nTo see how it goes: vela addon status kafka"},
		"held by two that collide": {removalClient(drain, addonRemovalTemplate("empty", "kafka"), addonHeld("kafka", corev1.ConditionTrue)), "Addon kafka is not removed yet: waits for Operation vela-system/remove-kafka\nTo see how it goes: vela addon status kafka"},
	} {
		t.Run(name, func(t *testing.T) {
			require.Equal(t, tc.want, disabledMessage(context.Background(), tc.cli, "kafka"))
		})
	}
}

func TestUninstallWaitsForWhatAddonsRunFirst(t *testing.T) {
	drain := addonRemovalTemplate("drain", "kafka")
	for name, tc := range map[string]struct {
		cli  client.Client
		want string
	}{
		"no addons":        {removalClient(drain), ""},
		"nothing to run":   {removalClient(addonHeld("redis", ""), drain), ""},
		"no Operations":    {withoutOperations(removalClient(addonHeld("kafka", ""))), ""},
		"let go":           {removalClient(addonHeld("kafka", corev1.ConditionFalse), drain), ""},
		"one to run":       {removalClient(addonHeld("redis", ""), addonHeld("kafka", ""), drain), "kafka: runs OperationTemplate drain when it is removed: disable it with vela addon disable kafka, or delete the template"},
		"one that waits":   {removalClient(addonHeld("kafka", corev1.ConditionTrue)), "kafka: waits for Operation vela-system/remove-kafka"},
		"two that collide": {removalClient(addonHeld("kafka", ""), drain, addonRemovalTemplate("empty", "kafka")), "for the removal of addon kafka: drain, empty"},
	} {
		t.Run(name, func(t *testing.T) {
			err := checkRemovalHooks(context.Background(), tc.cli)
			if tc.want == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorContains(t, err, tc.want)
		})
	}
}

func TestAddonStatusSaysWhatTheRemovalWaitsFor(t *testing.T) {
	for name, tc := range map[string]struct {
		held corev1.ConditionStatus
		says bool
	}{"held": {corev1.ConditionTrue, true}, "let go": {corev1.ConditionFalse, false}, "neither": {"", false}} {
		t.Run(name, func(t *testing.T) {
			info, _, err := generateAddonInfo(removalClient(addonHeld("kafka", tc.held)), "kafka")
			require.NoError(t, err)
			if tc.says {
				require.Contains(t, info, "Removal Held")
				require.Contains(t, info, "waits for Operation vela-system/remove-kafka")
				return
			}
			require.NotContains(t, info, "Removal Held")
		})
	}
}
