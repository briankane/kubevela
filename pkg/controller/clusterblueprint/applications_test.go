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

package clusterblueprint

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	wfTypesv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	pkgmulticluster "github.com/kubevela/pkg/multicluster"
	clustercommon "github.com/oam-dev/cluster-gateway/pkg/common"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/workflow/operation"
)

func step(name, kind, props string) wfTypesv1alpha1.WorkflowStep {
	return wfTypesv1alpha1.WorkflowStep{WorkflowStepBase: wfTypesv1alpha1.WorkflowStepBase{Name: name, Type: kind, Properties: raw(props)}}
}

func policy(name, kind, props string) v1beta1.AppPolicy {
	return v1beta1.AppPolicy{Name: name, Type: kind, Properties: raw(props)}
}

func (e *env) app(plane string) *v1beta1.Application {
	e.Helper()
	for _, app := range e.planeApps() {
		if app.Labels[LabelPlane] == plane {
			return &app
		}
	}
	return nil
}

// trait writes a trait definition and the revision its controller would.
func (e *env) trait(name, template, health string) {
	e.Helper()
	def := &v1beta1.TraitDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: e.ns, Name: name}, Spec: v1beta1.TraitDefinitionSpec{
		Schematic: &common.Schematic{CUE: &common.CUE{Template: template}}}}
	if health != "" {
		def.Spec.Status = &common.Status{HealthPolicy: health}
	}
	e.create(def, &v1beta1.DefinitionRevision{ObjectMeta: metav1.ObjectMeta{Namespace: e.ns, Name: name + "-v1", Labels: map[string]string{"traitdefinition.oam.dev/name": name}},
		Spec: v1beta1.DefinitionRevisionSpec{Revision: 1, DefinitionType: common.TraitType, TraitDefinition: v1beta1.TraitDefinition{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: e.ns}, Spec: def.Spec}}})
	def.Status.LatestRevision = &common.Revision{Name: name + "-v1", Revision: 1}
	require.NoError(e, e.Status().Update(context.Background(), def))
}

// A plane's own workflow is followed, and one that waits for somebody says at which step.
func TestPlaneWorkflow(t *testing.T) {
	e := start(t)
	p := e.plane("mesh", "1.0.0", `size: *"s" | string`, cm("crds", `{}`), cm("mesh", `{"data":{"size":"$(parameter.size)"}}`, "crds"))
	p.Spec.Workflow = &v1beta1.Workflow{Steps: []wfTypesv1alpha1.WorkflowStep{
		step("first", "apply-component", `{"component":"crds"}`),
		step("approve", "suspend", `{"message":"check $(context.cluster.name)"}`),
		step("rest", "apply-component", `{"component":"mesh"}`)}}
	after := e.plane("app", "1.0.0", "", cm("web", `{}`))
	e.create(p, after, e.blueprint("1.0.0", in("mesh", ""), in("app", "", "mesh")))
	e.follow("")
	e.pass()
	require.Equal(t, "mesh=Progressing@v1.0.0 app=Waiting@", e.phases())
	st := e.spoke().Status.Planes[0]
	require.Equal(t, "suspended at step approve: check "+e.ns, st.Message)
	require.Equal(t, e.ns+"-mesh", st.Application)
	require.Equal(t, []v1beta1.SpokeClusterPlaneComponent{{Name: "crds", Phase: v1beta1.SpokePlaneHealthy}, {Name: "mesh", Phase: v1beta1.SpokePlaneWaiting}}, st.Components)
	require.NotNil(t, e.cm("crds"))
	require.Nil(t, e.cm("mesh"))

	require.NoError(t, operation.ResumeWorkflow(context.Background(), e.Client, e.app("mesh"), ""))
	e.pass()
	require.Equal(t, "mesh=Healthy@v1.0.0 app=Healthy@v1.0.0", e.phases())
	require.Equal(t, "s", e.cm("mesh").Data["size"])
	run := e.app("mesh").Status.Workflow.StartTime
	e.pass()
	require.Equal(t, run, e.app("mesh").Status.Workflow.StartTime, "it runs once")
}

// A workflow that somebody terminates says at which step, and not what that step asked.
func TestPlaneWorkflowTerminated(t *testing.T) {
	e := start(t)
	p := e.plane("mesh", "1.0.0", "", cm("mesh", `{}`))
	p.Spec.Workflow = &v1beta1.Workflow{Steps: []wfTypesv1alpha1.WorkflowStep{
		step("approve", "suspend", `{"message":"go on?"}`), step("mesh", "apply-component", `{"component":"mesh"}`)}}
	e.create(p, e.blueprint("1.0.0", in("mesh", "")))
	e.follow("")
	e.pass()
	require.NoError(t, operation.TerminateWorkflow(context.Background(), e.Client, e.app("mesh")))
	e.pass()
	require.Equal(t, "mesh=Failed@v1.0.0", e.phases())
	require.Equal(t, "its workflow was terminated at step approve", e.spoke().Status.Planes[0].Message)
	require.Nil(t, e.cm("mesh"))
}

// A step that fails has its plane fail, and another version of the plane starts afresh.
func TestPlaneWorkflowFails(t *testing.T) {
	e := start(t)
	p := e.plane("mesh", "1.0.0", "", cm("mesh", `{"data":{"n":1}}`))
	bp := e.blueprint("1.0.0", in("mesh", ""))
	e.create(p, bp)
	e.follow("")
	e.pass()
	require.Equal(t, "mesh=Failed@v1.0.0", e.phases())
	require.Contains(t, e.spoke().Status.Planes[0].Message, "step mesh: ")
	require.Equal(t, v1beta1.SpokeDegraded, e.spoke().Status.Health.Status)
	e.republish(p, v1alpha1.AnnotationPlaneVersion, "1.0.1", func() { p.Spec.Components[0].Properties = raw(`{"data":{"n":"1"}}`) })
	e.pass()
	e.republish(bp, v1alpha1.AnnotationBlueprintVersion, "1.0.1", func() {})
	e.pass()
	e.assign("std-v1.0.1")
	e.pass()
	require.Equal(t, "mesh=Healthy@v1.0.1", e.phases())
}

// Traits are rendered, applied, watched and removed with their component.
func TestPlaneTraits(t *testing.T) {
	e := start(t)
	e.trait("beside", `
outputs: extra: {apiVersion: "v1", kind: "ConfigMap", metadata: name: context.name + "-extra", data: parameter}
parameter: [string]: string`, `isHealth: context.outputs.extra.metadata.annotations.ok != _|_`)
	e.trait("marked", `
patch: metadata: labels: parameter
parameter: [string]: string`, "")
	c := cm("web", `{}`)
	c.Traits = []common.ApplicationTrait{{Type: "beside", Properties: raw(`{"at":"$(context.cluster.labels.region)"}`)}, {Type: "marked", Properties: raw(`{"team":"net"}`)}}
	e.create(e.plane("app", "1.0.0", "", c), e.blueprint("1.0.0", in("app", "")))
	e.follow("")
	e.pass()
	require.Equal(t, "net", e.cm("web").Labels["team"])
	require.Equal(t, map[string]string{"at": "eu"}, e.cm("web-extra").Data)
	require.Equal(t, "app=Progressing@v1.0.0", e.phases(), "it waits for the trait")
	require.Equal(t, "component web: trait beside", e.spoke().Status.Planes[0].Message)
	e.ok("web-extra")
	e.pass()
	require.Equal(t, "app=Healthy@v1.0.0", e.phases())
	rev := &v1beta1.ClusterPlaneRevision{}
	require.NoError(t, e.Get(context.Background(), client.ObjectKey{Namespace: e.ns, Name: "app-v1.0.0"}, rev))
	require.Equal(t, "beside", rev.Spec.Plane.Components[0].Traits[0].Type)
	e.change(func(sc *v1beta1.SpokeCluster) { sc.Spec.BlueprintRef = nil })
	e.pass()
	e.pass()
	require.Nil(t, e.cm("web-extra"))
	require.Nil(t, e.app("app"))
}

// An override reaches what a plane applies, and its garbage-collect policy is the one that counts.
func TestPlanePolicies(t *testing.T) {
	e := start(t)
	e.create(&corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: e.ns, Labels: map[string]string{clustercommon.LabelKeyClusterCredentialType: "X509Certificate", clustercommon.LabelKeyClusterEndpointType: "Const"}},
		Data: map[string][]byte{"endpoint": []byte("https://127.0.0.1:1")}})
	e.trait("beside", `
outputs: extra: {apiVersion: "v1", kind: "ConfigMap", metadata: name: context.name + "-extra", data: parameter}
parameter: [string]: string`, "")
	p := e.plane("app", "1.0.0", `size: *"s" | string`, cm("web", `{"data":{"size":"s","v":"1"}}`), cm("kept", `{}`, "web"))
	p.Spec.Components[0].Traits = []common.ApplicationTrait{{Type: "beside", Properties: raw(`{"a":"1","b":"1"}`)}}
	p.Spec.Policies = []v1beta1.AppPolicy{
		policy("sized", "override", `{"components":[{"name":"web","type":"cm","properties":{"data":{"size":"$(parameter.size)"}},"traits":[{"type":"beside","properties":{"b":"2"}}]}]}`),
		policy("keep", "garbage-collect", `{"rules":[{"selector":{"componentNames":["kept"]},"strategy":"never"}]}`)}
	bp := e.blueprint("1.0.0", in("app", ""))
	bp.Spec.Planes[0].Values = raw(`{"size":"xl"}`)
	e.create(p, bp)
	e.follow("")
	e.pass()
	require.Equal(t, "app=Healthy@v1.0.0", e.phases())
	require.Equal(t, map[string]string{"size": "xl", "v": "1"}, e.cm("web").Data)
	require.Equal(t, map[string]string{"a": "1", "b": "2"}, e.cm("web-extra").Data)
	require.Len(t, e.app("app").Status.Services[0].Traits, 1, "it is the trait that is there")
	e.change(func(sc *v1beta1.SpokeCluster) { sc.Spec.BlueprintRef = nil })
	e.pass()
	e.pass()
	require.Nil(t, e.app("app"))
	require.Nil(t, e.cm("web"))
	require.NotNil(t, e.cm("kept"))
}

// The plane's namespace is for what names none. What names its own goes there, and its health is read there.
func TestPlaneNamespaces(t *testing.T) {
	e := start(t)
	other := e.ns + "-other"
	e.create(&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: other, Annotations: map[string]string{"definition.oam.dev/writable-from": e.ns}}})
	e.define("far", "configmaps", `
output: {apiVersion: "v1", kind: "ConfigMap", metadata: {name: context.name, namespace: "`+other+`"}, data: ok: "yes"}
outputs: near: {apiVersion: "v1", kind: "ConfigMap", metadata: name: context.name + "-near", data: at: context.namespace}
parameter: {}`, `isHealth: context.output.data.ok != _|_ && context.outputs.near.data.at != _|_`)
	p := e.plane("app", "1.0.0", "", common.ApplicationComponent{Name: "web", Type: "far"})
	p.Spec.Outputs = []v1beta1.ClusterPlaneOutput{{Name: "ok", ValueFrom: v1beta1.ClusterPlaneOutputFrom{Component: "web", FieldPath: "data.ok"}}}
	e.create(p, e.blueprint("1.0.0", in("app", "")))
	e.follow("")
	e.pass()
	require.Equal(t, "app=Healthy@v1.0.0", e.phases())
	require.Equal(t, map[string]string{"ok": "yes"}, e.spoke().Status.Planes[0].Outputs)
	require.NotNil(t, e.cm("web-near"))
	require.Nil(t, e.cm("web"))
	far := &corev1.ConfigMap{}
	require.NoError(t, e.Get(context.Background(), client.ObjectKey{Namespace: other, Name: "web"}, far))
	e.change(func(sc *v1beta1.SpokeCluster) { sc.Spec.BlueprintRef = nil })
	e.pass()
	e.pass()
	require.True(t, apierrors.IsNotFound(e.Get(context.Background(), client.ObjectKeyFromObject(far), far)))
}

// What somebody changes in a plane's Application is put back, and one deleted is made again.
func TestPlaneApplicationIsKept(t *testing.T) {
	e := start(t)
	e.create(e.plane("app", "1.0.0", "", cm("web", `{"data":{"v":"1"}}`)), e.blueprint("1.0.0", in("app", "")))
	e.follow("")
	e.pass()
	app := e.app("app")
	app.Spec.Components[0].Properties = raw(`{"data":{"v":"9"}}`)
	app.Annotations["app.oam.dev/publishVersion"] = "mine"
	require.NoError(t, admin.Update(context.Background(), app))
	e.pass()
	require.Equal(t, "1", e.cm("web").Data["v"])
	require.Equal(t, "app=Healthy@v1.0.0", e.phases())
	require.NoError(t, admin.Delete(context.Background(), e.app("app")))
	e.pass()
	e.pass()
	require.NotNil(t, e.cm("web"))
	require.Equal(t, "app=Healthy@v1.0.0", e.phases())
}

// An Application that has a plane's name already is left as it is.
func TestPlaneApplicationName(t *testing.T) {
	e := start(t)
	theirs := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: e.ns, Name: e.ns + "-app"}, Spec: v1beta1.ApplicationSpec{Components: []common.ApplicationComponent{cm("other", `{}`)}}}
	e.create(theirs, e.plane("app", "1.0.0", "", cm("web", `{}`)), e.blueprint("1.0.0", in("app", "")))
	e.follow("")
	e.pass()
	require.Equal(t, "app=Healthy@v1.0.0", e.phases())
	require.Regexp(t, "^"+e.ns+"-app-[a-z0-9]{6}$", e.spoke().Status.Planes[0].Application)
	version := theirs.ResourceVersion
	require.NoError(t, e.Get(context.Background(), client.ObjectKeyFromObject(theirs), theirs))
	require.Equal(t, version, theirs.ResourceVersion)

	long := shortened(strings.Repeat("a", 40)+"-"+strings.Repeat("b", 40), longestName)
	require.LessOrEqual(t, len(long), longestName)
	require.NotEqual(t, long, shortened(strings.Repeat("a", 40)+"-"+strings.Repeat("b", 41), longestName))
}

// A cluster that is out of reach for good can still be let go of, and what it runs is left.
func TestDetachOutOfReach(t *testing.T) {
	e := start(t)
	e.create(e.plane("net", "1.0.0", "", cm("cni", `{}`)), e.blueprint("1.0.0", in("net", "")))
	e.follow("")
	e.pass()
	e.connected(v1beta1.ConnectionStateDisconnected)
	gone := func(ctx context.Context) error {
		if at, _ := pkgmulticluster.ClusterFrom(ctx); at == e.ns {
			return errors.New("no route to host")
		}
		return nil
	}
	away := interceptor.NewClient(e.Client.(client.WithWatch), interceptor.Funcs{
		Get: func(ctx context.Context, c client.WithWatch, key client.ObjectKey, o client.Object, opts ...client.GetOption) error {
			if err := gone(ctx); err != nil {
				return err
			}
			return c.Get(ctx, key, o, opts...)
		},
		Delete: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.DeleteOption) error {
			if err := gone(ctx); err != nil {
				return err
			}
			return c.Delete(ctx, o, opts...)
		}})
	e.r.Client, e.r.Deliverer, e.apps.Client = away, &Applications{Client: away}, away
	require.NoError(t, e.Delete(context.Background(), e.spoke()))
	e.once()
	require.True(t, apierrors.IsNotFound(e.Get(context.Background(), client.ObjectKey{Namespace: e.ns, Name: e.ns}, &v1beta1.SpokeCluster{})))
	require.Nil(t, e.app("net"))
	require.Empty(t, e.trackers())
	require.Nil(t, e.cm("cni").DeletionTimestamp)
}

// release writes the definition cm at a version, or at a revision where version is empty, writing wrote into its ConfigMap.
func (e *env) release(version string, revision int64, wrote string) {
	e.Helper()
	ctx := context.Background()
	def := &v1beta1.ComponentDefinition{}
	require.NoError(e, e.Get(ctx, client.ObjectKey{Namespace: e.ns, Name: "cm"}, def))
	def.Spec.Version = version
	def.Spec.Schematic.CUE.Template = `output: {apiVersion: "v1", kind: "ConfigMap", metadata: name: context.name, data: wrote: "` + wrote + `"}
parameter: {...}`
	require.NoError(e, e.Update(ctx, def))
	name := fmt.Sprintf("cm-v%d", revision)
	if version != "" {
		name = "cm-v" + version
	}
	e.create(&v1beta1.DefinitionRevision{ObjectMeta: metav1.ObjectMeta{Namespace: e.ns, Name: name, Labels: map[string]string{"componentdefinition.oam.dev/name": "cm"}},
		Spec: v1beta1.DefinitionRevisionSpec{Revision: revision, DefinitionType: common.ComponentType, ComponentDefinition: v1beta1.ComponentDefinition{ObjectMeta: metav1.ObjectMeta{Name: "cm", Namespace: e.ns}, Spec: def.Spec}}})
	def.Status.LatestRevision = &common.Revision{Name: name, Revision: revision}
	require.NoError(e, e.Status().Update(ctx, def))
}

// A published plane stays on the version of a definition. One with no version is the latest, from the plane's next run.
func TestDefinitionVersions(t *testing.T) {
	for name, tc := range map[string]struct{ first, second, typ, then string }{
		"versioned":   {"1.2.0", "1.3.0", "cm@v1.2.0", "one"},
		"unversioned": {"", "", "cm", "two"},
	} {
		t.Run(name, func(t *testing.T) {
			e := start(t)
			e.release(tc.first, 2, "one")
			p, bp := e.plane("app", "1.0.0", "", cm("web", `{"region":"$(context.cluster.labels.region)"}`)), e.blueprint("1.0.0", in("app", ""))
			e.create(p, bp)
			e.follow("std-v1.0.0")
			e.pass()
			rev := &v1beta1.ClusterPlaneRevision{}
			require.NoError(t, e.Get(context.Background(), client.ObjectKey{Namespace: e.ns, Name: "app-v1.0.0"}, rev))
			require.Equal(t, tc.typ, rev.Spec.Plane.Components[0].Type)
			require.Equal(t, "one", e.cm("web").Data["wrote"], e.spoke().Status.Planes)

			e.release(tc.second, 3, "two")
			e.pass()
			require.Equal(t, "one", e.cm("web").Data["wrote"], "it has not run again")
			e.change(func(sc *v1beta1.SpokeCluster) { sc.Labels["region"] = "us" })
			e.pass()
			require.Equal(t, tc.then, e.cm("web").Data["wrote"])
		})
	}
}
