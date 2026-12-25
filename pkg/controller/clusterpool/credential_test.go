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
package clusterpool

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam"
)

// reading is a world with one member, whose credential has config.
func reading(t *testing.T, config string) *world {
	t.Helper()
	return newWorld(t, func(p *v1beta1.ClusterPool) {
		p.Spec.Replicas = ptr.To(int32(1))
		p.Spec.Template.Spec.Credential.CredentialProvider.Config = &runtime.RawExtension{Raw: []byte(config)}
	})
}

// made has the member's component be healthy or not, with o as its workload, or as its output called as.
func (w *world) made(o client.Object, as string, healthy bool) {
	w.Helper()
	ctx := context.Background()
	name := w.pool().Status.Members[0].Name
	o.SetNamespace("infra")
	o.SetLabels(map[string]string{})
	if as != "" {
		o.GetLabels()[oam.TraitResource] = as
	}
	had := o.DeepCopyObject().(client.Object)
	if err := w.Get(ctx, client.ObjectKeyFromObject(o), had); err == nil {
		o.SetResourceVersion(had.GetResourceVersion())
		require.NoError(w, w.Update(ctx, o))
	} else {
		require.NoError(w, w.Create(ctx, o))
	}
	gvk, err := w.GroupVersionKindFor(o)
	require.NoError(w, err)
	rt := &v1beta1.ResourceTracker{ObjectMeta: metav1.ObjectMeta{Name: name + "-" + o.GetName() + as, Labels: map[string]string{oam.LabelAppName: name, oam.LabelAppNamespace: "infra", oam.LabelAppUID: name}}}
	rt.Spec.ManagedResources = []v1beta1.ManagedResource{{OAMObjectReference: common.OAMObjectReference{Component: "cluster"},
		ClusterObjectReference: common.ClusterObjectReference{ObjectReference: corev1.ObjectReference{APIVersion: gvk.GroupVersion().String(), Kind: gvk.Kind, Namespace: "infra", Name: o.GetName()}}}}
	require.NoError(w, client.IgnoreAlreadyExists(w.Create(ctx, rt)))
	a := w.app("infra", name)
	a.Status.Services = []common.ApplicationComponentStatus{{Name: "cluster", Healthy: healthy}}
	require.NoError(w, w.Status().Update(ctx, a))
}

func facts(data map[string]string) *corev1.ConfigMap {
	return &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: "facts"}, Data: data}
}

func (w *world) config() string {
	w.Helper()
	require.Len(w, w.spokes(), 1)
	return string(w.spokes()[0].Spec.Credential.CredentialProvider.Config.Raw)
}

const endpointConfig = `{"name":"$(context.cluster.name)","url":"https://$(component.cluster.output.data.host):6443"}`

// A member joins once what its credential reads is there, and with all of it.
func TestCredentialWaitsForItsComponent(t *testing.T) {
	w := reading(t, endpointConfig)
	w.turn(3)
	says := func() string { return w.pool().Status.Members[0].Message }
	require.Empty(t, w.spokes())
	require.Equal(t, "waiting to join: component cluster is not healthy", says())
	w.made(facts(nil), "", false)
	w.turn(1)
	require.Equal(t, "waiting to join: component cluster is not healthy", says())
	w.made(facts(nil), "", true)
	w.turn(1)
	require.Equal(t, "waiting to join: $(component.cluster.output.data.host) has no value yet", says())
	w.made(facts(map[string]string{"host": ""}), "", true)
	w.turn(1)
	require.Empty(t, w.spokes(), "an empty value is not one yet")
	w.made(facts(map[string]string{"host": "a.example"}), "", true)
	w.turn(1)
	require.JSONEq(t, `{"name":"`+w.spokes()[0].Name+`","url":"https://a.example:6443"}`, w.config())
	w.turn(8)
	require.Equal(t, "1 wanted, 1 there, 1 ready", w.counts())
	require.Zero(t, w.pool().Status.OutdatedReplicas)
}

// A member follows a value that changes, and keeps the last one while there is none.
func TestCredentialFollowsItsComponent(t *testing.T) {
	w := reading(t, endpointConfig)
	w.turn(1)
	w.made(facts(map[string]string{"host": "a.example"}), "", true)
	w.turn(8)
	first := w.config()
	name := w.spokes()[0].Name
	w.turn(2)
	require.Equal(t, first, w.config())

	for _, missing := range []func(){
		func() { w.made(facts(nil), "", true) },
		func() { w.made(facts(map[string]string{"host": "b.example"}), "", false) },
		func() { w.made(facts(map[string]string{"host": ""}), "", true) },
		func() {
			gone := facts(nil)
			gone.Namespace = "infra"
			require.NoError(t, w.Delete(context.Background(), gone))
		},
	} {
		missing()
		w.turn(1)
		require.Equal(t, first, w.config())
		m := w.pool().Status.Members[0]
		require.Equal(t, v1beta1.PoolMemberReady, m.Phase)
		require.Contains(t, m.Message, "keeping its last credential settings: ")
		require.NotContains(t, m.Message, "b.example")
	}
	w.made(facts(map[string]string{"host": "c.example"}), "", true)
	w.turn(1)
	require.JSONEq(t, `{"name":"`+name+`","url":"https://c.example:6443"}`, w.config())
	require.Equal(t, "", w.pool().Status.Members[0].Message)
	require.Len(t, w.spokes(), 1)
	require.Equal(t, name, w.spokes()[0].Name, "no other member is made for it")
}

// One made from an older template is not given what the new one reads.
func TestCredentialOfAnOutdatedMember(t *testing.T) {
	w := reading(t, endpointConfig)
	w.turn(1)
	w.made(facts(map[string]string{"host": "a.example"}), "", true)
	w.turn(8)
	first := w.config()
	w.edit(func(p *v1beta1.ClusterPool) {
		p.Spec.UpdateStrategy = &v1beta1.ClusterPoolUpdateStrategy{Type: v1beta1.PoolOnDelete}
		p.Spec.Template.Spec.Credential.CredentialProvider.Config.Raw = []byte(`{"url":"$(component.cluster.output.data.host)"}`)
	})
	w.made(facts(map[string]string{"host": "b.example"}), "", true)
	w.turn(2)
	require.Equal(t, first, w.config())
}

// A Secret is never read, whichever way it is named, and nothing of it is said.
func TestCredentialReadsNoSecret(t *testing.T) {
	for as, path := range map[string]string{"": "output", "keys": "outputs.keys"} {
		w := reading(t, `{"token":"$(component.cluster.`+path+`.data.token)"}`)
		w.turn(1)
		w.made(&corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: "admin"}, Data: map[string][]byte{"token": []byte("hunter2")}}, as, true)
		w.turn(1)
		require.Empty(t, w.spokes())
		m := w.pool().Status.Members[0].Message
		require.Contains(t, m, "$(component.cluster."+path+".data.token) is in a Secret")
		require.NotContains(t, m, "hunter2")
		require.NotContains(t, m, "aHVudGVyMg")
	}
}

// A named output is read, and keeps its type.
func TestCredentialReadsANamedOutput(t *testing.T) {
	w := reading(t, `{"port":"$(component.cluster.outputs.api.spec.ports[0].port)","zone":"$(has(component.cluster.outputs.api.spec.externalName) ? component.cluster.outputs.api.spec.externalName : 'none')"}`)
	w.turn(1)
	w.made(facts(nil), "", true)
	w.turn(1)
	require.Empty(t, w.spokes())
	w.made(&corev1.Service{ObjectMeta: metav1.ObjectMeta{Name: "api"}, Spec: corev1.ServiceSpec{Ports: []corev1.ServicePort{{Port: 6443}}}}, "api", true)
	w.turn(1)
	require.JSONEq(t, `{"port":6443,"zone":"none"}`, w.config())
}

// What fails on a value does not show it.
func TestCredentialFailureShowsNoValue(t *testing.T) {
	w := reading(t, `{"port":"$(int(component.cluster.output.data.port))"}`)
	w.turn(1)
	w.made(facts(map[string]string{"port": "not-a-port"}), "", true)
	w.turn(1)
	require.Empty(t, w.spokes())
	m := w.pool().Status.Members[0].Message
	require.Contains(t, m, "$(int(component.cluster.output.data.port))")
	require.NotContains(t, m, "not-a-port")
}

// A template that can't be read as it is written makes no cluster.
func TestCredentialReadsRefused(t *testing.T) {
	for config, says := range map[string]string{
		`{"a":"$(component.vpc.output.data.host)"}`:                       "the template has no component vpc",
		`{"a":"$(component.cluster.output)"}`:                             "name a field",
		`{"a":"$(component.cluster.outputs.api)"}`:                        "name a field",
		`{"a":"$(component.cluster.status.host)"}`:                        "component.<name>.output",
		`{"a":"$(component.cluster.cluster('x').output.data.host)"}`:      "component.<name>.output",
		`{"a":"$(source.x.y)"}`:                                           "reads source",
		`{"a":"$(component.cluster.output.data.host)$(context.nothing)"}`: "nothing",
	} {
		w := reading(t, config)
		w.turn(2)
		require.Empty(t, w.pool().Status.Members, config)
		require.Contains(t, w.pool().Status.Message, says, config)
	}
	w := newWorld(t, func(p *v1beta1.ClusterPool) {
		p.Spec.Template.Components[0].Properties.Raw = []byte(`{"a":"$(component.cluster.output.data.host)"}`)
	})
	w.turn(2)
	require.Empty(t, w.pool().Status.Members)
	require.Contains(t, w.pool().Status.Message, "only spec.credential can read component")
}

// Where the tracker has recorded what was applied, that says which object an output is, a Secret included.
func TestCredentialReadsWhatIsRecorded(t *testing.T) {
	for kind, says := range map[string]string{"ConfigMap": "", "Secret": "is in a Secret"} {
		w := reading(t, `{"host":"$(component.cluster.outputs.keys.data.host)"}`)
		w.turn(1)
		w.made(&corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: "facts"}, Data: map[string]string{"host": "a.example"}}, "", true)
		rt := &v1beta1.ResourceTracker{}
		require.NoError(t, w.Get(context.Background(), client.ObjectKey{Name: w.pool().Status.Members[0].Name + "-facts"}, rt))
		rt.Spec.ManagedResources[0].Kind = kind
		rt.Spec.ManagedResources[0].Data = &runtime.RawExtension{Raw: []byte(`{"apiVersion":"v1","kind":"` + kind + `","metadata":{"name":"facts","namespace":"infra","labels":{"` + oam.TraitResource + `":"keys"}}}`)}
		require.NoError(t, w.Update(context.Background(), rt))
		w.turn(1)
		if says == "" {
			require.JSONEq(t, `{"host":"a.example"}`, w.config())
			continue
		}
		require.Empty(t, w.spokes())
		require.Contains(t, w.pool().Status.Members[0].Message, says)
	}
}

// A refusal of settings, which may quote them, is told without what was read.
func TestRefusalWithoutValues(t *testing.T) {
	refused := errors.New(`admission denied: config.url: Invalid value: "a.example"`)
	require.NotContains(t, without([]string{"a.example"}, refused).Error(), "a.example")
	require.Equal(t, refused, without([]string{"b.example"}, refused))
	require.Equal(t, refused, without(nil, refused))
}

// The name of a kubeconfig's Secret can be read, which is no credential.
func TestCredentialNamesAKubeconfig(t *testing.T) {
	w := newWorld(t, func(p *v1beta1.ClusterPool) {
		p.Spec.Replicas = ptr.To(int32(1))
		p.Spec.Template.Spec.Credential = v1beta1.CredentialSpec{Type: v1beta1.CredentialTypeKubeconfig, Kubeconfig: &v1beta1.KubeconfigCredential{}}
		p.Spec.Template.Spec.Credential.Kubeconfig.SecretRef.Name = "$(component.cluster.output.data.secret)"
	})
	w.turn(1)
	w.made(facts(map[string]string{"secret": "eks-kubeconfig"}), "", true)
	w.turn(1)
	require.Equal(t, "eks-kubeconfig", w.spokes()[0].Spec.Credential.Kubeconfig.SecretRef.Name)
}
