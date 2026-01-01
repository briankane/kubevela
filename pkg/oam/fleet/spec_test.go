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

package fleet

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	velatypes "github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

const overriding = `{"components":[{"name":"gw","properties":{"a":1},"traits":[{"type":"scaler"}],"type":"helmchart"}]}`

func given(s string) *runtime.RawExtension { return &runtime.RawExtension{Raw: []byte(s)} }

// anIngress is a plane published at 1.0.0 as KubeVela does it, with its definitions at their versions.
func anIngress() (*v1beta1.ClusterPlane, *v1beta1.ClusterPlaneRevision) {
	p := &v1beta1.ClusterPlane{ObjectMeta: named("ingress"), Spec: v1beta1.ClusterPlaneSpec{Description: "Gateway", Parameter: "// +usage=How many\nreplicas: *2 | int\ndomain: string\n",
		Components: []common.ApplicationComponent{{Name: "gw", Type: "helmchart", Properties: given(`{"chart":"envoy","password":"` + neverShown + `","version":"1.5.0"}`),
			Traits: []common.ApplicationTrait{{Type: "scaler", Properties: given(`{"replicas":2}`)}}}},
		Sources:  []v1beta1.ClusterPlaneSource{{Name: "allow", Type: "http-get"}},
		Policies: []v1beta1.AppPolicy{{Name: "less", Type: "override", Properties: given(overriding)}},
		Triggers: []v1beta1.ClusterPlaneTrigger{{Name: "nightly", Source: v1beta1.ClusterPlaneTriggerSource{Type: v1beta1.PlaneTriggerSchedule, Properties: given(`{"schedule":"0 1 * * *"}`)},
			Operation: v1beta1.ClusterPlaneTriggerOperation{Template: "backup", ServiceAccountName: "ops", Parameters: given(`{"token":"` + neverShown + `"}`)}}}}}
	p.Annotations = map[string]string{v1alpha1.AnnotationPlaneVersion: "1.0.0"}
	r := &v1beta1.ClusterPlaneRevision{ObjectMeta: named("ingress-v1.0.0"), Spec: v1beta1.ClusterPlaneRevisionSpec{Version: "1.0.0", Hash: tenancy.SpecHash(p.Spec), Plane: *p.Spec.DeepCopy()}}
	at := &r.Spec.Plane
	at.Components[0].Type, at.Components[0].Traits[0].Type, at.Sources[0].Type = "helmchart@v1.2.0", "scaler@v1.0.0", "http-get@v2.0.0"
	at.Policies[0].Properties = given(strings.NewReplacer(`"scaler"`, `"scaler@v1.0.0"`, `"helmchart"`, `"helmchart@v1.2.0"`).Replace(overriding))
	return p, r
}

func specOf(t *testing.T, cli client.Client, of Kind, name string) *Spec {
	t.Helper()
	got, err := GetSpec(ctx, cli, of, ns, name)
	require.NoError(t, err)
	return got
}

func planeNow(t *testing.T, cli client.Client, name string) *v1beta1.ClusterPlane {
	t.Helper()
	p := &v1beta1.ClusterPlane{}
	require.NoError(t, cli.Get(ctx, client.ObjectKey{Namespace: ns, Name: name}, p))
	return p
}

func bumped(is any) (any, error) {
	p := is.(v1beta1.ClusterPlaneSpec)
	p.Components[0].Properties = given(strings.Replace(string(p.Components[0].Properties.Raw), "1.5.0", "1.6.0", 1))
	return p, nil
}

func TestEditPublishAndDiscard(t *testing.T) {
	p, r := anIngress()
	cli := hub(nil, p, r)
	was := specOf(t, cli, KindPlane, "ingress")
	require.True(t, was.AsPublished())
	require.Empty(t, was.Changes, "the versions that publishing puts on definitions are not changes")
	require.Equal(t, "1.0.0", was.Newest)
	require.Equal(t, r.Spec.Hash, tenancy.SpecHash(was.Published), "the version is given as it was written")

	_, err := EditSpec(ctx, cli, KindPlane, ns, "ingress", was.State, bumped, client.DryRunAll)
	require.NoError(t, err)
	require.Equal(t, was.State, specOf(t, cli, KindPlane, "ingress").State, "a dry run keeps nothing")

	state, err := EditSpec(ctx, cli, KindPlane, ns, "ingress", was.State, bumped)
	require.NoError(t, err)
	require.Empty(t, planeNow(t, cli, "ingress").Annotations, "nothing is published by an edit")
	now := specOf(t, cli, KindPlane, "ingress")
	require.Equal(t, state, now.State)
	require.False(t, now.AsPublished())
	require.Equal(t, []SpecChange{{Section: "components", Name: "gw", Kind: "changed", Fields: []FieldChange{{Path: "properties.version", Kind: "changed", From: "1.5.0", To: "1.6.0"}}}}, now.Changes)

	_, err = EditSpec(ctx, cli, KindPlane, ns, "ingress", was.State, bumped)
	require.ErrorIs(t, err, ErrSpecChanged)
	for version, want := range map[string]error{"1.0.0": ErrVersionPublished, "v1.0.0": ErrVersionPublished, "1.1": ErrPublishVersion, "": ErrPublishVersion} {
		_, err = PublishSpec(ctx, cli, KindPlane, ns, "ingress", version, state)
		require.ErrorIs(t, err, want, version)
	}
	state, err = PublishSpec(ctx, cli, KindPlane, ns, "ingress", "v1.1.0", state)
	require.NoError(t, err)
	require.Equal(t, "1.1.0", planeNow(t, cli, "ingress").Annotations[v1alpha1.AnnotationPlaneVersion])

	_, err = DiscardSpec(ctx, cli, KindPlane, ns, "ingress", state)
	require.NoError(t, err)
	back := planeNow(t, cli, "ingress")
	require.Equal(t, r.Spec.Hash, tenancy.SpecHash(back.Spec))
	require.Equal(t, "1.0.0", back.Annotations[v1alpha1.AnnotationPlaneVersion], "it is that version again")

	_, err = GetSpec(ctx, cli, KindPlane, ns, "none")
	require.True(t, missing(err, KindPlane))
	_, err = GetSpec(ctx, hub(refuse("patch"), p.DeepCopy(), r.DeepCopy()), KindPlane, ns, "ingress")
	require.True(t, apierrors.IsForbidden(err), "every value is for who may change it")
}

func TestWhatIsPublishedIsToldOnceItIsThere(t *testing.T) {
	p, r := anIngress()
	p.Annotations[v1alpha1.AnnotationPlaneVersion] = "2.0.0"
	for reason, want := range map[string]string{"Draft": "", "VersionChanged": "", "Invalid": "why"} {
		p.Status.Conditions = []metav1.Condition{{Type: "Published", Status: metav1.ConditionFalse, Reason: reason, Message: "why"}}
		cli := hub(nil, p.DeepCopy(), r.DeepCopy())
		there, problem, err := Publishing(ctx, cli, KindPlane, ns, "ingress", "2.0.0")
		require.NoError(t, err)
		require.False(t, there)
		require.Equal(t, want, problem, reason)
		got, err := GetPlane(ctx, cli, ns, "ingress", "")
		require.NoError(t, err)
		require.Equal(t, "2.0.0", got.Unpublished.Publishing)
		require.Equal(t, want, got.Unpublished.Problem, reason)
		there, _, err = Publishing(ctx, cli, KindPlane, ns, "ingress", "v1.0.0")
		require.NoError(t, err)
		require.True(t, there)
	}
}

func TestWhyAnEarlierEditWasNotPublishedIsNotWhyThisOneIsNot(t *testing.T) {
	p, r := anIngress()
	p.Annotations[v1alpha1.AnnotationPlaneVersion], p.Generation = "2.0.0", 2
	for seen, want := range map[int64]string{1: "", 2: "why"} {
		p.Status.Conditions = []metav1.Condition{{Type: "Published", Status: metav1.ConditionFalse, Reason: "Invalid", Message: "why", ObservedGeneration: seen}}
		_, problem, err := Publishing(ctx, hub(nil, p.DeepCopy(), r.DeepCopy()), KindPlane, ns, "ingress", "2.0.0")
		require.NoError(t, err)
		require.Equal(t, want, problem, seen)
	}
}

func TestCreateASpec(t *testing.T) {
	cli := hub(nil)
	at := metav1.ObjectMeta{Namespace: ns, Name: "std", Labels: map[string]string{"team": "net"}, Annotations: map[string]string{v1alpha1.AnnotationBlueprintVersion: "1.0.0", "a": "b"}}
	require.NoError(t, CreateSpec(ctx, cli, KindBlueprint, at, v1beta1.ClusterBlueprintSpec{Description: "New"}))
	b := &v1beta1.ClusterBlueprint{}
	require.NoError(t, cli.Get(ctx, client.ObjectKey{Namespace: ns, Name: "std"}, b))
	require.Equal(t, map[string]string{"a": "b"}, b.Annotations, "it is not published")
	require.Equal(t, "net", b.Labels["team"])
	require.Contains(t, at.Annotations, v1alpha1.AnnotationBlueprintVersion)
	_, err := DiscardSpec(ctx, cli, KindBlueprint, ns, "std", specOf(t, cli, KindBlueprint, "std").State)
	require.ErrorIs(t, err, ErrNeverPublished)

	var invalid *InvalidSpecError
	require.ErrorAs(t, CreateSpec(ctx, cli, KindPlane, at, v1beta1.ClusterBlueprintSpec{}), &invalid)
	_, err = DecodeSpec(KindPlane, []byte(`{"componnets":[]}`))
	require.ErrorAs(t, err, &invalid, "a field that is not there is refused")
	got, err := DecodeSpec(KindBlueprint, []byte(`{"description":"x"}`))
	require.NoError(t, err)
	require.Equal(t, v1beta1.ClusterBlueprintSpec{Description: "x"}, got)
}

func TestTheDefinitionsThatPublishingWouldKeep(t *testing.T) {
	p, r := anIngress()
	p.Spec.Components = append(p.Spec.Components, common.ApplicationComponent{Name: "limits", Type: "gateway/v1alpha1/rate-limit"}, common.ApplicationComponent{Name: "old", Type: "worker@v1.0.0"})
	inSystem := func(name string) metav1.ObjectMeta { return metav1.ObjectMeta{Namespace: "vela-system", Name: name} }
	cli := hub(nil, p, r, &v1beta1.ComponentDefinition{ObjectMeta: inSystem("helmchart"), Spec: v1beta1.ComponentDefinitionSpec{Version: "1.2.0"}}, &v1beta1.TraitDefinition{ObjectMeta: inSystem("scaler")})
	require.Equal(t, []UsedDefinition{
		{Kind: "component", Name: "helmchart", UsedBy: []string{"gw"}, Version: "v1.2.0"},
		{Kind: "component", Name: "gateway/v1alpha1/rate-limit", UsedBy: []string{"limits"}, Version: "v1alpha1"},
		{Kind: "component", Name: "worker", UsedBy: []string{"old"}, Version: "v1.0.0"},
		{Kind: "trait", Name: "scaler", UsedBy: []string{"gw"}, Latest: true},
		{Kind: "source", Name: "http-get", UsedBy: []string{"allow"}},
		{Kind: "policy", Name: "override", UsedBy: []string{"less"}, Latest: true},
	}, specOf(t, cli, KindPlane, "ingress").Definitions, "one that can't be read is neither")
}

func TestTheNextVersion(t *testing.T) {
	for newest, want := range map[string]string{"": "1.0.0", "3.2.5": "3.3.0", "v1.9.0-rc.1": "1.10.0"} {
		require.Equal(t, want, NextVersion(newest), newest)
	}
}

func TestBlueprintAsWritten(t *testing.T) {
	plane := func(name, revision string) v1beta1.ClusterBlueprintPlane {
		return v1beta1.ClusterBlueprintPlane{Name: name, Ref: v1beta1.BlueprintReference{Name: name, Revision: revision}}
	}
	wrote := v1beta1.ClusterBlueprintSpec{Planes: []v1beta1.ClusterBlueprintPlane{plane("gateway", "gateway-v1.3.0"), plane("portal", ""), plane("dns", "")}}
	published := &v1beta1.ClusterBlueprintRevision{Spec: v1beta1.ClusterBlueprintRevisionSpec{Hash: tenancy.SpecHash(wrote), Blueprint: v1beta1.ClusterBlueprintSpec{
		Planes: []v1beta1.ClusterBlueprintPlane{plane("gateway", "gateway-v1.3.0"), plane("portal", "portal-v1.0.0"), plane("dns", "dns-v1.0.0")}}}}

	require.Equal(t, wrote, BlueprintAsWritten(published, wrote), "some name a version and some take the newest")
	now := *wrote.DeepCopy()
	now.Planes[0].Ref.Revision, now.Planes[1].Ref.Revision = "", "portal-v1.0.0"
	require.Equal(t, wrote, BlueprintAsWritten(published, now), "whatever is written since")
	published.Spec.Hash = "another"
	require.Equal(t, published.Spec.Blueprint, BlueprintAsWritten(published, now))

	many := v1beta1.ClusterBlueprintSpec{}
	pinned := v1beta1.ClusterBlueprintSpec{}
	for i := range 40 {
		name := fmt.Sprintf("p%d", i)
		is := plane(name, name+"-v1.0.0")
		pinned.Planes = append(pinned.Planes, is)
		if i%2 == 0 {
			is.Ref.Revision = ""
		}
		many.Planes = append(many.Planes, is)
	}
	published.Spec.Hash, published.Spec.Blueprint = tenancy.SpecHash(many), pinned
	require.Equal(t, many, BlueprintAsWritten(published, many), "with more planes than can be tried one by one")
}

func TestPlaneParameters(t *testing.T) {
	all := []PlaneParameter{{Name: "domain", Type: "string", Required: true, Description: "Where it answers"}, {Name: "replicas", Type: "int", Default: float64(2)}, {Name: "text", Type: "string", Default: `a "b" \(c)`}, {Name: "maybe", Type: "bool"}}
	text, err := ParameterCUE(all)
	require.NoError(t, err)
	got, plain := PlaneParameters(text)
	require.True(t, plain)
	require.Equal(t, all, got)
	got, plain = PlaneParameters(`size: *"s" | "l"` + "\ntags: [...string]\n")
	require.False(t, plain)
	require.Equal(t, []PlaneParameter{{Name: "size", Type: "string", Default: "s"}, {Name: "tags"}}, got)
	_, err = ParameterCUE([]PlaneParameter{{Name: "a-b", Type: "int"}})
	require.EqualError(t, err, `parameter "a-b" needs a name of letters, digits and underscores`)
}

func TestWhatDiffersIsSaidWithoutValues(t *testing.T) {
	p, r := anIngress()
	p.Spec.Workflow = &v1beta1.Workflow{Steps: secretSteps()}
	p.Spec.Components[0].Properties = given(`{"chart":"envoy","password":"` + neverShown + `2","version":"1.5.0"}`)
	p.Spec.Triggers = nil
	got := SpecChanges(PlaneAsWritten(r), p.Spec, false)
	require.Equal(t, []SpecChange{
		{Section: "components", Name: "gw", Kind: "changed", Fields: []FieldChange{{Path: "properties.password", Kind: "changed"}}},
		{Section: "workflow", Name: "all", Kind: "added"}, {Section: "workflow", Name: "each", Kind: "added"},
		{Section: "triggers", Name: "nightly", Kind: "removed"}}, got)
	turned := p.Spec.DeepCopy()
	turned.Workflow.Steps[0], turned.Workflow.Steps[1] = turned.Workflow.Steps[1], turned.Workflow.Steps[0]
	require.Equal(t, []SpecChange{{Section: "workflow", Kind: "moved"}}, SpecChanges(p.Spec, *turned, false))
}

func TestVersionsAreCompared(t *testing.T) {
	p, r := anIngress()
	later := r.DeepCopy()
	later.Name, later.Spec.Version = "ingress-v1.1.0", "1.1.0"
	wrote, err := bumped(*p.Spec.DeepCopy())
	require.NoError(t, err)
	later.Spec.Hash, later.Spec.Plane.Components[0].Properties = tenancy.SpecHash(wrote), wrote.(v1beta1.ClusterPlaneSpec).Components[0].Properties
	p.Spec.Description = "Gateways"
	cli := hub(nil, p, r, later)
	diff := func(from, to string, values bool) []SpecChange {
		t.Helper()
		got, err := DiffSpec(ctx, cli, KindPlane, ns, "ingress", from, to, values)
		require.NoError(t, err)
		return got.Changes
	}
	require.Equal(t, []FieldChange{{Path: "properties.version", Kind: "changed", From: "1.5.0", To: "1.6.0"}}, diff("1.0.0", "v1.1.0", true)[0].Fields)
	require.Equal(t, []FieldChange{{Path: "properties.version", Kind: "changed"}}, diff("1.0.0", "1.1.0", false)[0].Fields)
	require.Equal(t, "details", diff("1.0.0", "", false)[0].Section, "what is written now")
	require.Equal(t, []FieldChange{{Path: "properties.version", Kind: "changed", From: "1.6.0", To: "1.5.0"}}, diff("", "1.0.0", true)[0].Fields, "from the newest")
	_, err = DiffSpec(ctx, cli, KindPlane, ns, "ingress", "3.0.0", "", false)
	require.EqualError(t, err, "plane ingress has no version 3.0.0: it has 1.1.0, 1.0.0")
	_, err = DiffSpec(ctx, hub(nil, &v1beta1.ClusterPlane{ObjectMeta: named("new")}), KindPlane, ns, "new", "", "", false)
	require.EqualError(t, err, "plane new has no published version")
	_, err = DiffSpec(ctx, hub(refuse("patch"), p.DeepCopy(), r.DeepCopy()), KindPlane, ns, "ingress", "", "", true)
	require.True(t, apierrors.IsForbidden(err))
}

func TestListsAreComparedByWhatTheyHold(t *testing.T) {
	with := func(properties string) v1beta1.ClusterPlaneSpec {
		return v1beta1.ClusterPlaneSpec{Components: []common.ApplicationComponent{{Name: "a", Type: "k8s-objects", Properties: given(properties)}}}
	}
	object := func(name, key string) string {
		return `{"apiVersion":"v1","kind":"ConfigMap","metadata":{"name":"` + name + `"},"data":{"key":"` + key + `"}}`
	}
	long := strings.Repeat("long ", 20)
	for name, tc := range map[string]struct {
		was, is string
		want    []FieldChange
	}{
		"objects by their kind and name": {`{"objects":[` + object("one", "a") + `,` + object("two", "a") + `]}`, `{"objects":[` + object("two", "b") + `,` + object("three", "a") + `]}`, []FieldChange{
			{Path: "properties.objects.ConfigMap/one", Kind: "removed"}, {Path: "properties.objects.ConfigMap/three", Kind: "added"},
			{Path: "properties.objects.ConfigMap/two.data.key", Kind: "changed", From: "a", To: "b"}}},
		"others by their place": {`{"rules":[{"port":80},{"port":81}]}`, `{"rules":[{"port":80},{"port":82},{"port":83}]}`, []FieldChange{
			{Path: "properties.rules.1.port", Kind: "changed", From: float64(81), To: float64(82)}, {Path: "properties.rules.2", Kind: "added", To: `{"port":83}`}}},
		"values as they are": {`{"zones":["a","b"]}`, `{"zones":["b"]}`, []FieldChange{{Path: "properties.zones", Kind: "changed", From: `["a","b"]`, To: `["b"]`}}},
		"but not at length":  {`{"zones":["a"]}`, `{"zones":["` + long + `"]}`, []FieldChange{{Path: "properties.zones", Kind: "changed", From: `["a"]`}}},
	} {
		got := SpecChanges(with(tc.was), with(tc.is), true)
		require.Len(t, got, 1, name)
		require.Equal(t, tc.want, got[0].Fields, name)
		for _, f := range SpecChanges(with(tc.was), with(tc.is), false)[0].Fields {
			require.Nil(t, f.From, name)
			require.Nil(t, f.To, name)
		}
	}
}

func TestASpecIsGivenAsTheHubKeepsIt(t *testing.T) {
	p, r := anIngress()
	p.Spec.Namespace = velatypes.DefaultKubeVelaNS
	cli := interceptor.NewClient(hub(nil, p, r).(client.WithWatch), interceptor.Funcs{Update: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.UpdateOption) error {
		if p := o.(*v1beta1.ClusterPlane); p.Spec.Namespace == "" {
			p.Spec.Namespace = velatypes.DefaultKubeVelaNS
		}
		return c.Update(ctx, o, opts...)
	}})
	was := specOf(t, cli, KindPlane, "ingress")
	file := was.Spec.(v1beta1.ClusterPlaneSpec)
	file.Namespace = ""
	kept, err := SetSpec(ctx, cli, KindPlane, ns, "ingress", was.State, file, client.DryRunAll)
	require.NoError(t, err)
	require.Empty(t, SpecChanges(was.Spec, kept, false))
	_, err = SetSpec(ctx, cli, KindPlane, ns, "ingress", "another", file)
	require.ErrorIs(t, err, ErrSpecChanged)
}
