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

package multicluster

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	wfTypesv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"

	clustercommon "github.com/oam-dev/cluster-gateway/pkg/common"
	apicommon "github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/appkeeper"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

func TestLeavers(t *testing.T) {
	was, wasNS := multicluster.ClusterGatewaySecretNamespace, types.DefaultKubeVelaNS
	multicluster.ClusterGatewaySecretNamespace = wasNS
	defer func() { multicluster.ClusterGatewaySecretNamespace = was }()

	raw := func(s string) *runtime.RawExtension { return &runtime.RawExtension{Raw: []byte(s)} }
	topology := func(name, properties string) v1beta1.AppPolicy {
		return v1beta1.AppPolicy{Name: name, Type: "topology", Properties: raw(properties)}
	}
	app := func(components string, policies ...v1beta1.AppPolicy) *v1beta1.Application {
		a := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "shop", Generation: 1}}
		for _, c := range []apicommon.ApplicationComponent{{Name: "db", Type: "postgres@v1"}, {Name: "web", Type: "webservice"}} {
			if components == c.Name || components == "" {
				a.Spec.Components = append(a.Spec.Components, c)
			}
		}
		a.Spec.Policies = policies
		return a
	}
	step := func(name, typ, properties string) wfTypesv1alpha1.WorkflowStep {
		return wfTypesv1alpha1.WorkflowStep{WorkflowStepBase: wfTypesv1alpha1.WorkflowStepBase{Name: name, Type: typ, Properties: raw(properties)}}
	}
	with := func(a *v1beta1.Application, change func(*v1beta1.Application)) *v1beta1.Application {
		change(a)
		return a
	}
	both := topology("both", `{"clusters":["east","west"]}`)
	live := app("", both)
	live.Status.Services = []apicommon.ApplicationComponentStatus{{Name: "db", Cluster: "east", Namespace: "team"}, {Name: "web", Cluster: "east", Namespace: "team"},
		{Name: "db", Cluster: "west", Namespace: "team"}, {Name: "web", Cluster: "west", Namespace: "team"}}
	rt, err := appkeeper.NewAppResourceTracker(live).NewTracker(v1beta1.ResourceTrackerTypeVersioned)
	require.NoError(t, err)
	rt.SetLabels(appkeeper.NewAppResourceTracker(live).TrackerLabels())
	for _, s := range live.Status.Services {
		mr := v1beta1.ManagedResource{OAMObjectReference: apicommon.OAMObjectReference{Component: s.Name}}
		mr.APIVersion, mr.Kind, mr.Namespace, mr.Name, mr.Cluster = "v1", "ConfigMap", s.Namespace, s.Name, s.Cluster
		rt.Spec.ManagedResources = append(rt.Spec.ManagedResources, mr)
	}
	template := func(name string, attach v2alpha1.OperationAttach) *v2alpha1.OperationTemplate {
		tmpl := &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: wasNS, Name: name}}
		tmpl.Spec.Attach = attach
		return tmpl
	}
	removal := v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeComponent, AllowedComponentTypes: []string{"postgres"},
		Hook: &v2alpha1.OperationHook{Remove: &v2alpha1.OperationRemoval{}}}
	migration := v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeComponent,
		Hook: &v2alpha1.OperationHook{Migrate: &v2alpha1.OperationMigration{From: "postgres", To: "aurora"}}}
	backup := template("last-backup", removal)
	aurora := func(a *v1beta1.Application) { a.Spec.Components[0].Type = "aurora" }

	for name, tc := range map[string]struct {
		now   *v1beta1.Application
		there []client.Object
		want  []string
		fails string
	}{
		"nothing changes":          {now: app("", both)},
		"a component is taken out": {now: app("web", both), there: []client.Object{backup}, want: []string{"db postgres east last-backup", "db postgres west last-backup"}},
		"a cluster is taken out":   {now: app("", topology("one", `{"clusters":["east"]}`)), there: []client.Object{backup}, want: []string{"db postgres west last-backup", "web webservice west"}},
		"another namespace of the same cluster": {now: app("", topology("both", `{"clusters":["east","west"],"namespace":"other"}`)),
			want: []string{"db postgres east/team", "db postgres west/team", "web webservice east/team", "web webservice west/team"}},
		"it is moved to the hub":              {now: app(""), want: []string{"db postgres east", "db postgres west", "web webservice east", "web webservice west"}},
		"it is deleted":                       {there: []client.Object{backup}, want: []string{"db postgres east last-backup", "db postgres west last-backup", "web webservice east", "web webservice west"}},
		"another version of its type":         {now: with(app("", both), func(a *v1beta1.Application) { a.Spec.Components[0].Type = "postgres@v2" })},
		"another type":                        {now: with(app("", both), aurora), there: []client.Object{backup}, want: []string{"db postgres east last-backup", "db postgres west last-backup"}},
		"another type that it is migrated to": {now: with(app("", both), aurora), there: []client.Object{backup, template("to-aurora", migration)}},
		"two templates for it":                {now: app("web", both), there: []client.Object{backup, template("goodbye", removal)}, want: []string{"db postgres east refused", "db postgres west refused"}},
		"what was there is kept":              {now: app("web", both, v1beta1.AppPolicy{Name: "keep", Type: "garbage-collect", Properties: raw(`{"keepLegacyResource":true}`)})},
		"a step that is not run by a selector": {now: with(app("", both, v1beta1.AppPolicy{Name: "web-only", Type: "override", Properties: raw(`{"selector":["web"]}`)}),
			func(a *v1beta1.Application) {
				a.Spec.Workflow = &v1beta1.Workflow{Steps: []wfTypesv1alpha1.WorkflowStep{step("go", "deploy", `{"policies":["both","web-only"]}`)}}
			}), want: []string{"db postgres east", "db postgres west"}},
		"each is applied by a step": {now: with(app(""), func(a *v1beta1.Application) {
			a.Spec.Workflow = &v1beta1.Workflow{Steps: []wfTypesv1alpha1.WorkflowStep{step("db", "apply-component", `{"component":"db","cluster":"east"}`), step("web", "apply-component", `{"component":"web","cluster":"west"}`)}}
		}), want: []string{"db postgres west", "web webservice east"}},
		"a step of the platform's own may place it": {now: with(app(""), func(a *v1beta1.Application) {
			a.Spec.Workflow = &v1beta1.Workflow{Steps: []wfTypesv1alpha1.WorkflowStep{step("go", "roll-out", `{}`)}}
		})},
		"a policy there is not": {now: with(app(""), func(a *v1beta1.Application) {
			a.Spec.Workflow = &v1beta1.Workflow{Steps: []wfTypesv1alpha1.WorkflowStep{step("go", "deploy", `{"policies":["gone"]}`)}}
		}), fails: "external policy gone not found"},
	} {
		t.Run(name, func(t *testing.T) {
			objs := append([]client.Object{rt.DeepCopy()}, tc.there...)
			for _, c := range []string{"east", "west"} {
				objs = append(objs, &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: wasNS, Name: c, Labels: map[string]string{clustercommon.LabelKeyClusterCredentialType: "X509Certificate"}}, Data: map[string][]byte{"endpoint": []byte("https://" + c)}})
			}
			got, err := Leavers(context.Background(), fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(objs...).Build(), live.DeepCopy(), tc.now)
			if tc.fails != "" {
				require.ErrorContains(t, err, tc.fails)
				return
			}
			require.NoError(t, err)
			var said []string
			for _, l := range got {
				s := l.Component + " " + l.Type + " " + l.Cluster
				if l.Namespace != "" {
					s += "/" + l.Namespace
				}
				if l.Template != nil {
					s += " " + l.Template.Name
				}
				if l.Refused != "" {
					s += " refused"
				}
				said = append(said, s)
			}
			require.ElementsMatch(t, tc.want, said)
		})
	}

	kept := live.DeepCopy()
	kept.Finalizers = []string{oam.FinalizerOrphanResource}
	got, err := Leavers(context.Background(), fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(rt.DeepCopy(), backup).Build(), kept, nil)
	require.NoError(t, err)
	require.Empty(t, got, "a deletion that leaves everything where it is")
}
