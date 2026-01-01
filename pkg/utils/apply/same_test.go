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

package apply

import (
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/yaml"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam"
)

func object(t *testing.T, s string) *unstructured.Unstructured {
	t.Helper()
	o := &unstructured.Unstructured{}
	require.NoError(t, yaml.Unmarshal([]byte(s), &o.Object))
	return o
}

func TestSharedIfSame(t *testing.T) {
	const recorded = `{"kind":"Quota","metadata":{"name":"x","labels":{"app.oam.dev/name":"one"}},"spec":{"cpu":2,"tier":"a"}}`
	for name, tc := range map[string]struct{ existing, desired, applied, want string }{
		"the same, with defaults the server filled in":   {existing: "{kind: Quota, spec: {cpu: 2, tier: a, more: 1}}", desired: "{kind: Quota, spec: {cpu: 2, tier: a}}", applied: recorded},
		"its owner has a field that this one leaves out": {existing: "{kind: Quota, spec: {cpu: 2, tier: a}}", desired: "{kind: Quota, spec: {cpu: 2}}", applied: recorded, want: "spec.tier"},
		"other values":       {existing: "{kind: Quota, spec: {cpu: 2, tier: a}}", desired: "{kind: Quota, metadata: {labels: {team: x}}, spec: {cpu: 3, tier: a}}", applied: recorded, want: "metadata.labels.team, spec.cpu"},
		"nothing on record":  {existing: "{kind: Quota, spec: {cpu: 2, tier: a}}", desired: "{kind: Quota, spec: {cpu: 3}}", want: "spec.cpu"},
		"other data":         {existing: "{kind: ConfigMap, data: {a: '1', b: '2'}}", desired: "{kind: ConfigMap, data: {a: '1'}}", want: "data.b"},
		"a Secret as text":   {existing: "{kind: Secret, data: {p: aHVudGVyMg==}}", desired: "{kind: Secret, stringData: {p: hunter2}}"},
		"another Secret":     {existing: "{kind: Secret, data: {p: aHVudGVyMg==}}", desired: "{kind: Secret, stringData: {p: other}}", want: "data.p"},
		"more than it names": {existing: "{kind: ConfigMap}", desired: "{kind: ConfigMap, data: {a: '1', b: '1', c: '1', d: '1', e: '1', f: '1', g: '1'}}", want: "and 2 more"},
	} {
		t.Run(name, func(t *testing.T) {
			existing, desired := object(t, tc.existing), object(t, tc.desired)
			existing.SetName("x")
			desired.SetName("x")
			existing.SetLabels(map[string]string{oam.LabelAppName: "one", oam.LabelAppNamespace: "infra"})
			annotations := map[string]string{oam.AnnotationAppSharedBy: "infra/one"}
			if tc.applied != "" {
				annotations[oam.AnnotationLastAppliedConfig] = tc.applied
			}
			existing.SetAnnotations(annotations)
			share := func(name string) error {
				app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: name}}
				return CheckApplyOptions(existing, desired.DeepCopy(), sharedByApp(app), SharedIfSame(appOwner{app}))
			}
			require.NoError(t, share("one"), "its owner may change it")
			err := share("two")
			if tc.want == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorContains(t, err, " x is shared with infra/one, which wants it otherwise: ")
			require.ErrorContains(t, err, tc.want)
			require.NotContains(t, err.Error(), "hunter2")
		})
	}
}
