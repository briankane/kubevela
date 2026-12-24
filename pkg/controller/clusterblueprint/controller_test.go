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
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/envtest"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	"github.com/kubevela/pkg/cue/cuex"
	pkgmulticluster "github.com/kubevela/pkg/multicluster"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// cmTemplate makes a ConfigMap, healthy at once unless slow, which waits for an annotation.
const cmTemplate = `
output: {apiVersion: "v1", kind: "ConfigMap", metadata: name: parameter.name, metadata: labels: made: "by-" + context.name, data: parameter.data}
parameter: {name: *context.name | string, data: *{} | {[string]: string}, slow: *false | bool}`

const cmHealth = `isHealth: context.output.data.slow == _|_ || context.output.metadata.annotations.ok != _|_`

const secretTemplate = `
output: {apiVersion: "v1", kind: "Secret", metadata: name: context.name, stringData: password: "hunter2"}
parameter: {}`

var admin client.WithWatch

func TestMain(m *testing.M) {
	if os.Getenv("KUBEBUILDER_ASSETS") == "" {
		fmt.Println("KUBEBUILDER_ASSETS not set: only the tests that need no API server run")
		os.Exit(m.Run())
	}
	cuex.EnableExternalPackageForDefaultCompiler = false
	crds := filepath.Join("..", "..", "..", "charts", "vela-core", "crds")
	var paths []string
	for _, n := range []string{"spokeclusters", "clusterplanes", "clusterplanerevisions", "clusterblueprints", "clusterblueprintrevisions", "resourcetrackers", "componentdefinitions", "definitionrevisions"} {
		paths = append(paths, filepath.Join(crds, "core.oam.dev_"+n+".yaml"))
	}
	te := &envtest.Environment{CRDInstallOptions: envtest.CRDInstallOptions{Paths: paths, ErrorIfPathMissing: true}}
	cfg, err := te.Start()
	if err != nil {
		panic(err)
	}
	s := runtime.NewScheme()
	_ = clientgoscheme.AddToScheme(s)
	_ = v1alpha1.AddToScheme(s)
	_ = v1beta1.AddToScheme(s)
	if admin, err = client.NewWithWatch(cfg, client.Options{Scheme: s}); err != nil {
		panic(err)
	}
	code := m.Run()
	_ = te.Stop()
	os.Exit(code)
}

type env struct {
	*testing.T
	client.Client
	ns      string
	r       *Reconciler
	publish *Publisher
	// astray are what planes made on the wrong cluster.
	astray []string
	// applied counts the writes to a cluster.
	applied int
}

func raw(s string) *runtime.RawExtension { return &runtime.RawExtension{Raw: []byte(s)} }

func start(t *testing.T) *env {
	t.Helper()
	if admin == nil {
		t.Skip("KUBEBUILDER_ASSETS not set")
	}
	t.Parallel()
	e := &env{T: t, ns: "t-" + strings.ToLower(strings.TrimPrefix(t.Name(), "Test"))}
	check := func(ctx context.Context, o client.Object) {
		if o.GetLabels()[LabelPlane] == "" {
			return
		}
		e.applied++
		if at, _ := pkgmulticluster.ClusterFrom(ctx); at != e.ns {
			e.astray = append(e.astray, at+"/"+o.GetName())
		}
	}
	e.Client = interceptor.NewClient(admin, interceptor.Funcs{
		Create: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.CreateOption) error {
			check(ctx, o)
			return c.Create(ctx, o, opts...)
		},
		Patch: func(ctx context.Context, c client.WithWatch, o client.Object, p client.Patch, opts ...client.PatchOption) error {
			check(ctx, o)
			return c.Patch(ctx, o, p, opts...)
		},
		Update: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.UpdateOption) error {
			check(ctx, o)
			return c.Update(ctx, o, opts...)
		},
	})
	e.r = &Reconciler{Client: e.Client, Deliverer: &Push{Client: e.Client}}
	e.publish = &Publisher{Client: e.Client}
	e.create(&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: e.ns}})
	e.define("cm", "configmaps", cmTemplate, cmHealth)
	e.define("secret", "secrets", secretTemplate, "")
	// The cluster and the namespace of its SpokeCluster share a name, which tells the tests apart on one API server.
	sc := &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: e.ns, Name: e.ns, Labels: map[string]string{"region": "eu"}},
		Spec: v1beta1.SpokeClusterSpec{Mode: "connect", Credential: v1beta1.CredentialSpec{Type: v1beta1.CredentialTypeCredentialProvider, CredentialProvider: &v1beta1.CredentialProviderCredential{Name: "x"}}}}
	e.create(sc)
	e.connected(v1beta1.ConnectionStateConnected)
	t.Cleanup(func() { require.Empty(t, e.astray, "written to another cluster") })
	return e
}

func (e *env) create(objs ...client.Object) {
	e.Helper()
	for _, o := range objs {
		require.NoError(e, e.Create(context.Background(), o), o.GetName())
	}
}

// define writes a definition and the revision its controller would.
func (e *env) define(name, resource, template, health string) {
	e.Helper()
	def := &v1beta1.ComponentDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: e.ns, Name: name}, Spec: v1beta1.ComponentDefinitionSpec{
		Workload: common.WorkloadTypeDescriptor{Type: resource}, Schematic: &common.Schematic{CUE: &common.CUE{Template: template}}}}
	if health != "" {
		def.Spec.Status = &common.Status{HealthPolicy: health}
	}
	e.create(def, &v1beta1.DefinitionRevision{ObjectMeta: metav1.ObjectMeta{Namespace: e.ns, Name: name + "-v1", Labels: map[string]string{"componentdefinition.oam.dev/name": name}},
		Spec: v1beta1.DefinitionRevisionSpec{Revision: 1, DefinitionType: common.ComponentType, ComponentDefinition: v1beta1.ComponentDefinition{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: e.ns}, Spec: def.Spec}}})
	def.Status.LatestRevision = &common.Revision{Name: name + "-v1", Revision: 1}
	require.NoError(e, e.Status().Update(context.Background(), def))
}

func cm(name, props string, after ...string) common.ApplicationComponent {
	return common.ApplicationComponent{Name: name, Type: "cm", Properties: raw(props), DependsOn: after}
}

func (e *env) plane(name, version, parameter string, cs ...common.ApplicationComponent) *v1beta1.ClusterPlane {
	return &v1beta1.ClusterPlane{ObjectMeta: metav1.ObjectMeta{Namespace: e.ns, Name: name, Annotations: map[string]string{v1alpha1.AnnotationPlaneVersion: version}},
		Spec: v1beta1.ClusterPlaneSpec{Namespace: e.ns, Parameter: parameter, Components: cs}}
}

func in(name, version string, after ...string) v1beta1.ClusterBlueprintPlane {
	p := v1beta1.ClusterBlueprintPlane{Name: name, Ref: v1beta1.BlueprintReference{Name: name}, DependsOn: after}
	if version != "" {
		p.Ref.Revision = name + "-v" + version
	}
	return p
}

func (e *env) blueprint(version string, planes ...v1beta1.ClusterBlueprintPlane) *v1beta1.ClusterBlueprint {
	return &v1beta1.ClusterBlueprint{ObjectMeta: metav1.ObjectMeta{Namespace: e.ns, Name: "std", Annotations: map[string]string{v1alpha1.AnnotationBlueprintVersion: version}},
		Spec: v1beta1.ClusterBlueprintSpec{Planes: planes}}
}

// republish changes a template's spec and publishes it at version.
func (e *env) republish(o client.Object, key, version string, change func()) {
	e.Helper()
	require.NoError(e, e.Get(context.Background(), client.ObjectKeyFromObject(o), o))
	change()
	o.GetAnnotations()[key] = version
	require.NoError(e, e.Update(context.Background(), o))
}

func (e *env) spoke() *v1beta1.SpokeCluster {
	e.Helper()
	sc := &v1beta1.SpokeCluster{}
	require.NoError(e, e.Get(context.Background(), client.ObjectKey{Namespace: e.ns, Name: e.ns}, sc))
	return sc
}

func (e *env) change(f func(sc *v1beta1.SpokeCluster)) {
	e.Helper()
	sc := e.spoke()
	f(sc)
	require.NoError(e, e.Update(context.Background(), sc))
}

func (e *env) follow(revision string) {
	e.Helper()
	e.change(func(sc *v1beta1.SpokeCluster) {
		sc.Spec.BlueprintRef = &v1beta1.BlueprintReference{Name: "std", Revision: revision}
	})
}

func (e *env) connected(state v1beta1.ConnectionState) {
	e.Helper()
	sc := e.spoke()
	sc.Status.Connection = state
	require.NoError(e, e.Status().Update(context.Background(), sc))
}

func (e *env) once() {
	e.Helper()
	_, err := e.r.Reconcile(context.Background(), reconcile.Request{NamespacedName: client.ObjectKey{Namespace: e.ns, Name: e.ns}})
	require.NoError(e, err)
	// No garbage collector runs here to finish a foreground deletion.
	var list corev1.ConfigMapList
	require.NoError(e, e.List(context.Background(), &list, client.InNamespace(e.ns)))
	for i := range list.Items {
		if c := &list.Items[i]; controllerutil.RemoveFinalizer(c, metav1.FinalizerDeleteDependents) {
			require.NoError(e, admin.Update(context.Background(), c))
		}
	}
}

// pass runs the controllers until they have had time to settle.
func (e *env) pass() {
	e.Helper()
	// The publisher covers every test's namespace, so it may meet a template another test is writing.
	for i := 0; ; i++ {
		_, err := e.publish.Reconcile(context.Background(), everything)
		if err == nil {
			break
		}
		require.True(e, i < 50 && (apierrors.IsConflict(err) || apierrors.IsNotFound(err)), "%v", err)
	}
	for i := 0; i < 4; i++ {
		e.once()
	}
}

func (e *env) cm(name string) *corev1.ConfigMap {
	e.Helper()
	c := &corev1.ConfigMap{}
	err := e.Get(context.Background(), client.ObjectKey{Namespace: e.ns, Name: name}, c)
	if apierrors.IsNotFound(err) {
		return nil
	}
	require.NoError(e, err)
	return c
}

// ok makes a slow ConfigMap healthy.
func (e *env) ok(name string) {
	e.Helper()
	c := e.cm(name)
	require.NotNil(e, c, name)
	metav1.SetMetaDataAnnotation(&c.ObjectMeta, "ok", "yes")
	require.NoError(e, admin.Update(context.Background(), c))
}

func (e *env) phases() string {
	e.Helper()
	var out []string
	for _, p := range e.spoke().Status.Planes {
		out = append(out, p.Name+"="+string(p.Phase)+"@"+strings.TrimPrefix(p.Revision, p.Name+"-"))
	}
	return strings.Join(out, " ")
}

func (e *env) trackers() []v1beta1.ResourceTracker {
	e.Helper()
	var list v1beta1.ResourceTrackerList
	require.NoError(e, e.List(context.Background(), &list, client.MatchingLabels{"owner.oam.dev/kind": "SpokeCluster", "owner.oam.dev/name": e.ns}))
	return list.Items
}

const slow = `{"data":{"slow":"yes"}}`

// Planes go in order, a plane reads what the one before it put out, and status says how each is.
func TestOrder(t *testing.T) {
	e := start(t)
	net := e.plane("net", "1.0.0", `range: *"10.0.0.0/8" | string`, cm("cni", `{"data":{"slow":"yes","range":"$(parameter.range)","where":"$(context.cluster.name)-$(context.cluster.labels.region)"}}`), cm("dns", `{}`, "cni"))
	net.Spec.Outputs = []v1beta1.ClusterPlaneOutput{{Name: "range", ValueFrom: v1beta1.ClusterPlaneOutputFrom{Component: "cni", FieldPath: "data.range"}}}
	mon := in("mon", "", "net")
	netIn := in("net", "")
	netIn.Values = raw(`{"range":"10.9.0.0/16"}`)
	// Listed the wrong way round: the order is dependsOn's.
	e.create(net, e.plane("mon", "2.0.0", "", cm("agent", `{"data":{"scrape":"$(context.planes.net.range)"}}`)), e.blueprint("1.0.0", mon, netIn))
	e.follow("")
	e.pass()

	require.Equal(t, "net=Progressing@v1.0.0 mon=Waiting@", e.phases())
	require.Nil(t, e.cm("dns"), "it waits for the component before it")
	require.Nil(t, e.cm("agent"))
	sc := e.spoke()
	require.Equal(t, "std-v1.0.0", sc.Status.DispatchedRevision)
	require.Equal(t, v1beta1.SpokeProgressing, sc.Status.Health.Status)
	require.Equal(t, "plane net: component cni", sc.Status.Health.Message)

	e.ok("cni")
	e.pass()
	require.Equal(t, "net=Healthy@v1.0.0 mon=Healthy@v2.0.0", e.phases())
	require.Equal(t, map[string]string{"slow": "yes", "range": "10.9.0.0/16", "where": e.ns + "-eu"}, e.cm("cni").Data)
	require.Equal(t, "10.9.0.0/16", e.cm("agent").Data["scrape"])
	sc = e.spoke()
	require.Equal(t, map[string]string{"range": "10.9.0.0/16"}, sc.Status.Planes[0].Outputs)
	require.Equal(t, v1beta1.SpokeHealthy, sc.Status.Health.Status)
	require.Equal(t, []int{2, 2}, []int{sc.Status.Health.PlanesHealthy, sc.Status.Health.PlanesTotal})

	// The revision has the definition's own, and never changes.
	rev := &v1beta1.ClusterPlaneRevision{}
	require.NoError(t, e.Get(context.Background(), client.ObjectKey{Namespace: e.ns, Name: "net-v1.0.0"}, rev))
	require.Equal(t, "cm@v1", rev.Spec.Plane.Components[0].Type)
	rev.Spec.Plane.Components[0].Name = "other"
	require.ErrorContains(t, e.Update(context.Background(), rev), "never changes")

	// Nothing changed, so nothing is applied, or written, again.
	applied, version := e.applied, e.spoke().ResourceVersion
	e.pass()
	require.Equal(t, applied, e.applied)
	require.Equal(t, version, e.spoke().ResourceVersion)

	e.cmBreaks("cni")
	e.pass()
	require.Equal(t, "net=Degraded@v1.0.0 mon=Waiting@v2.0.0", e.phases())
	require.Equal(t, v1beta1.SpokeDegraded, e.spoke().Status.Health.Status)
	require.NotNil(t, e.cm("agent"), "what is there stays")
}

func (e *env) cmBreaks(name string) {
	e.Helper()
	c := e.cm(name)
	delete(c.Annotations, "ok")
	require.NoError(e, admin.Update(context.Background(), c))
}

// A cluster pinned to a revision stays on it, and moves plane by plane. What a plane no longer makes goes once the plane is
// healthy at its new revision.
func TestNewRevision(t *testing.T) {
	e := start(t)
	net, app := e.plane("net", "1.0.0", "", cm("cni", `{}`), cm("old", `{}`)), e.plane("app", "1.0.0", "", cm("web", `{"data":{"v":"1"}}`))
	bp := e.blueprint("1.0.0", in("net", ""), in("app", "", "net"))
	e.create(net, app, bp)
	e.follow("std-v1.0.0")
	e.pass()
	require.Equal(t, "net=Healthy@v1.0.0 app=Healthy@v1.0.0", e.phases())

	e.republish(net, v1alpha1.AnnotationPlaneVersion, "1.1.0", func() { net.Spec.Components = []common.ApplicationComponent{cm("cni", slow)} })
	e.republish(app, v1alpha1.AnnotationPlaneVersion, "1.1.0", func() { app.Spec.Components[0].Properties = raw(`{"data":{"v":"2"}}`) })
	e.pass()
	e.republish(bp, v1alpha1.AnnotationBlueprintVersion, "1.1.0", func() { bp.Spec.Description = "newer planes" })
	e.pass()
	require.Equal(t, "net=Healthy@v1.0.0 app=Healthy@v1.0.0", e.phases(), "pinned")

	e.follow("std-v1.1.0")
	e.pass()
	require.Equal(t, "net=Progressing@v1.1.0 app=Waiting@v1.0.0", e.phases())
	require.Equal(t, "std-v1.1.0", e.spoke().Status.DispatchedRevision)
	require.Equal(t, "1", e.cm("web").Data["v"])
	require.NotNil(t, e.cm("old"))
	e.ok("cni")
	e.pass()
	require.Equal(t, "net=Healthy@v1.1.0 app=Healthy@v1.1.0", e.phases())
	require.Equal(t, "2", e.cm("web").Data["v"])
	require.Nil(t, e.cm("old"))

	e.follow("std-v9.0.0")
	e.pass()
	require.Equal(t, "ClusterBlueprint std has no revision std-v9.0.0", e.spoke().Status.Health.Message)
	require.NotNil(t, e.cm("web"), "what is there stays")
}

// A plane the blueprint drops goes, but not while something says it still uses it, nor the planes under it.
func TestHold(t *testing.T) {
	e := start(t)
	bp := e.blueprint("1.0.0", in("base", ""), in("mesh", "", "base"), in("keep", ""))
	e.create(e.plane("base", "1.0.0", "", cm("crds", `{}`)), e.plane("mesh", "1.0.0", "", cm("mesh", `{}`), cm("gw", `{}`, "mesh")), e.plane("keep", "1.0.0", "", cm("keep", `{}`)), bp)
	e.follow("")
	e.change(func(sc *v1beta1.SpokeCluster) {
		metav1.SetMetaDataAnnotation(&sc.ObjectMeta, v1beta1.AnnotationHoldPlanesPrefix+"tenants", "other, mesh")
	})
	e.pass()
	e.republish(bp, v1alpha1.AnnotationBlueprintVersion, "2.0.0", func() { bp.Spec.Planes = bp.Spec.Planes[2:] })
	e.pass()
	require.Equal(t, "keep=Healthy@v1.0.0 mesh=Held@v1.0.0 base=Waiting@v1.0.0", e.phases())
	require.Equal(t, "still used by tenants", e.spoke().Status.Planes[1].Message)
	require.NotNil(t, e.cm("mesh"))
	require.NotNil(t, e.cm("crds"), "what the held plane was set up after stays with it")
	require.Equal(t, v1beta1.SpokeHealthy, e.spoke().Status.Health.Status)

	e.change(func(sc *v1beta1.SpokeCluster) { delete(sc.Annotations, v1beta1.AnnotationHoldPlanesPrefix+"tenants") })
	e.once()
	require.Contains(t, e.phases(), "mesh=Removing")
	require.NotNil(t, e.cm("mesh"), "it says so before anything goes")
	e.pass()
	e.pass()
	require.Equal(t, "keep=Healthy@v1.0.0", e.phases())
	require.Nil(t, e.cm("mesh"))
	require.Nil(t, e.cm("crds"))
	require.NotNil(t, e.cm("keep"))
}

// A hold set while a pass is under way counts, although the pass read the cluster before it.
func TestHoldMeanwhile(t *testing.T) {
	e := start(t)
	bp := e.blueprint("1.0.0", in("mesh", ""), in("keep", ""))
	e.create(e.plane("mesh", "1.0.0", "", cm("mesh", `{}`)), e.plane("keep", "1.0.0", "", cm("keep", `{}`)), bp)
	e.follow("")
	e.pass()
	e.republish(bp, v1alpha1.AnnotationBlueprintVersion, "2.0.0", func() { bp.Spec.Planes = bp.Spec.Planes[1:] })
	held := false
	e.r.Client = interceptor.NewClient(e.Client.(client.WithWatch), interceptor.Funcs{SubResourcePatch: func(ctx context.Context, c client.Client, sub string, o client.Object, p client.Patch, opts ...client.SubResourcePatchOption) error {
		if sc, ok := o.(*v1beta1.SpokeCluster); ok && !held && planeStatus(sc.Status.Planes, "mesh").Phase == v1beta1.SpokePlaneRemoving {
			held = true
			e.change(func(sc *v1beta1.SpokeCluster) {
				metav1.SetMetaDataAnnotation(&sc.ObjectMeta, v1beta1.AnnotationHoldPlanesPrefix+"tenants", "mesh")
			})
		}
		return c.SubResource(sub).Patch(ctx, o, p, opts...)
	}})
	e.pass()
	require.True(t, held)
	require.Equal(t, "keep=Healthy@v1.0.0 mesh=Held@v1.0.0", e.phases())
	require.NotNil(t, e.cm("mesh"))
}

// Each Tenant on a cluster holds what it uses, so a hold is worth a pass only where it may let a plane go.
func TestHoldsAreCheap(t *testing.T) {
	update := func(phase v1beta1.SpokePlanePhase, before, after map[string]string) bool {
		sc := func(a map[string]string) *v1beta1.SpokeCluster {
			return &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Annotations: a}, Status: v1beta1.SpokeClusterStatus{Planes: []v1beta1.SpokeClusterPlane{{Name: "mesh", Phase: phase}}}}
		}
		return worthALook.Update(event.UpdateEvent{ObjectOld: sc(before), ObjectNew: sc(after)})
	}
	hold := map[string]string{v1beta1.AnnotationHoldPlanesPrefix + "retail": "mesh"}
	require.False(t, update(v1beta1.SpokePlaneHealthy, nil, hold))
	require.False(t, update(v1beta1.SpokePlaneHealthy, hold, nil))
	require.False(t, update(v1beta1.SpokePlaneHeld, hold, hold))
	require.True(t, update(v1beta1.SpokePlaneHeld, hold, nil))
}

// What changed or went on the cluster is put back at the resync, with nothing having changed on the hub.
func TestDrift(t *testing.T) {
	e := start(t)
	e.create(e.plane("net", "1.0.0", "", cm("cni", `{"data":{"mtu":"1400"}}`), cm("dns", `{}`, "cni")), e.blueprint("1.0.0", in("net", "")))
	e.follow("")
	e.pass()
	require.Equal(t, "net=Healthy@v1.0.0", e.phases())

	c := e.cm("cni")
	c.Data["mtu"], c.Data["theirs"] = "9000", "stays"
	require.NoError(t, admin.Update(context.Background(), c))
	require.NoError(t, admin.Delete(context.Background(), e.cm("dns")))
	push := e.r.Deliverer.(*Push)
	for _, s := range push.sent {
		s.at = s.at.Add(-resync)
	}
	e.pass()
	require.Equal(t, map[string]string{"mtu": "1400", "theirs": "stays"}, e.cm("cni").Data)
	require.NotNil(t, e.cm("dns"))
	require.Equal(t, "net=Healthy@v1.0.0", e.phases())

	applied := e.applied
	e.pass()
	require.Equal(t, applied, e.applied, "it is done once")
}

// Components go in the reverse of the order they came, each once what was made after it has gone.
func TestRemovalOrder(t *testing.T) {
	e := start(t)
	e.create(e.plane("mesh", "1.0.0", "", cm("operator", `{}`), cm("cr", `{}`, "operator")), e.blueprint("1.0.0", in("mesh", "")))
	e.follow("")
	e.pass()
	cr := e.cm("cr")
	cr.Finalizers = []string{"test.dev/busy"}
	require.NoError(t, admin.Update(context.Background(), cr))

	// Taking the reference away takes everything away.
	e.change(func(sc *v1beta1.SpokeCluster) { sc.Spec.BlueprintRef = nil })
	e.pass()
	require.Equal(t, "mesh=Removing@v1.0.0", e.phases())
	require.NotNil(t, e.cm("cr").DeletionTimestamp)
	require.Nil(t, e.cm("operator").DeletionTimestamp, "it runs until its custom resource has gone")
	cr = e.cm("cr")
	cr.Finalizers = nil
	require.NoError(t, admin.Update(context.Background(), cr))
	e.pass()
	require.Nil(t, e.cm("operator"))
	sc := e.spoke()
	require.Empty(t, sc.Status.Planes)
	require.Nil(t, sc.Status.Health)
	require.NotContains(t, sc.Finalizers, Finalizer)
	require.Empty(t, e.trackers())
}

// Letting go of a cluster leaves what it was given running, and nothing of it on the hub.
func TestDetach(t *testing.T) {
	e := start(t)
	e.create(e.plane("net", "1.0.0", "", cm("cni", `{}`)), e.blueprint("1.0.0", in("net", "")))
	e.follow("")
	e.pass()
	require.Len(t, e.trackers(), 1)
	require.NoError(t, e.Delete(context.Background(), e.spoke()))
	e.once()
	require.True(t, apierrors.IsNotFound(e.Get(context.Background(), client.ObjectKey{Namespace: e.ns, Name: e.ns}, &v1beta1.SpokeCluster{})))
	require.Empty(t, e.trackers())
	require.NotNil(t, e.cm("cni"))
	require.Nil(t, e.cm("cni").DeletionTimestamp)
}

// A cluster that is not connected is left alone, and says its health is not known.
func TestDisconnected(t *testing.T) {
	e := start(t)
	net := e.plane("net", "1.0.0", "", cm("cni", `{}`))
	e.create(net, e.blueprint("1.0.0", in("net", "")))
	e.follow("")
	e.pass()
	e.connected(v1beta1.ConnectionStateDisconnected)
	e.change(func(sc *v1beta1.SpokeCluster) { sc.Spec.BlueprintRef = nil })
	e.pass()
	require.NotNil(t, e.cm("cni"))
	require.Equal(t, v1beta1.SpokeHealthUnknown, e.spoke().Status.Health.Status)
	require.Equal(t, 1, e.spoke().Status.Health.PlanesHealthy, "as last read")
	require.Equal(t, "net=Healthy@v1.0.0", e.phases())
}

// An object that is somebody else's is not taken, nor one another plane makes.
func TestNotOurs(t *testing.T) {
	e := start(t)
	e.create(&corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: e.ns, Name: "theirs"}, Data: map[string]string{"a": "b"}},
		e.plane("a", "1.0.0", "", cm("same", `{}`)), e.plane("b", "1.0.0", "", cm("same", `{}`)), e.plane("c", "1.0.0", "", cm("theirs", `{}`)),
		e.blueprint("1.0.0", in("a", ""), in("b", ""), in("c", "")))
	e.follow("")
	e.pass()
	require.Equal(t, "a=Healthy@v1.0.0 b=Failed@v1.0.0 c=Failed@v1.0.0", e.phases())
	require.Equal(t, "plane a makes the ConfigMap same too", e.spoke().Status.Planes[1].Message)
	require.Equal(t, map[string]string{"a": "b"}, e.cm("theirs").Data)
	require.Equal(t, v1beta1.SpokeDegraded, e.spoke().Status.Health.Status)
}

// An output is kept in status, so a Secret never gives one.
func TestSecretOutput(t *testing.T) {
	e := start(t)
	p := e.plane("db", "1.0.0", "", common.ApplicationComponent{Name: "creds", Type: "secret"})
	p.Spec.Outputs = []v1beta1.ClusterPlaneOutput{{Name: "password", ValueFrom: v1beta1.ClusterPlaneOutputFrom{Component: "creds", Kind: "Secret", FieldPath: "data.password"}}}
	require.ErrorContains(t, e.Create(context.Background(), p), "cannot come from a Secret")
	p.Spec.Outputs[0].ValueFrom.Kind = ""
	e.create(p, e.blueprint("1.0.0", in("db", "")))
	e.follow("")
	e.pass()
	st := e.spoke().Status
	require.Equal(t, "output password: an output is kept in status, so it cannot come from a Secret", st.Planes[0].Message)
	require.Empty(t, st.Planes[0].Outputs)
}

// What cannot be published says why, and a version is published once.
func TestPublish(t *testing.T) {
	e := start(t)
	p := e.plane("net", "1.0.0", "", cm("a", `{}`, "b"), cm("b", `{}`, "a"))
	draft := e.plane("draft", "", "", cm("a", `{}`))
	bp := e.blueprint("1.0.0", in("net", ""))
	e.create(p, draft, bp)
	e.pass()
	said := func(o client.Object, s *v1alpha1.PublishedStatus) string {
		require.NoError(t, e.Get(context.Background(), client.ObjectKeyFromObject(o), o))
		return s.Conditions[0].Reason + ": " + s.Conditions[0].Message
	}
	require.Contains(t, said(p, &p.Status), "Invalid: component ")
	require.Contains(t, said(p, &p.Status), "depends on itself")
	require.Contains(t, said(draft, &draft.Status), "Draft: ")
	require.Equal(t, "Waiting: waiting: ClusterPlane net has no published revision", said(bp, &bp.Status))

	e.republish(p, v1alpha1.AnnotationPlaneVersion, "1.0.0", func() { p.Spec.Components = []common.ApplicationComponent{cm("a", `{}`)} })
	e.pass()
	require.Equal(t, "Published: version 1.0.0", said(p, &p.Status))
	require.Equal(t, "net-v1.0.0", p.Status.LatestRevision)
	require.Equal(t, "Published: version 1.0.0", said(bp, &bp.Status))
	e.republish(p, v1alpha1.AnnotationPlaneVersion, "1.0.0", func() { p.Spec.Description = "changed" })
	e.pass()
	require.Contains(t, said(p, &p.Status), "VersionChanged: ")
}

// A blueprint in a project's namespace is not set up: a plane renders and applies as KubeVela, which the project is not.
func TestProjectNamespace(t *testing.T) {
	e := start(t)
	e.r.InProject = func(_ context.Context, ns string) bool { return ns == e.ns }
	e.create(e.plane("net", "1.0.0", "", cm("cni", `{}`)), e.blueprint("1.0.0", in("net", "")))
	e.follow("")
	e.pass()
	require.Nil(t, e.cm("cni"))
	require.Equal(t, v1beta1.SpokeDegraded, e.spoke().Status.Health.Status)
	require.Contains(t, e.spoke().Status.Health.Message, "belongs to a project")
}

func TestReadPath(t *testing.T) {
	obj := map[string]any{"status": map[string]any{"ip": "10.0.0.1", "n": int64(3), "list": []any{"a", "b"}, "conditions": []any{map[string]any{"type": "Ready", "status": "True"}}, "big": strings.Repeat("x", outputLimit+1)}}
	for path, want := range map[string]string{"status.ip": "10.0.0.1", ".status.n": "3", "status.list": `["a","b"]`, `status.conditions[?(@.type=="Ready")].status`: "True"} {
		got, err := readPath(obj, path)
		require.NoError(t, err, path)
		require.Equal(t, want, got, path)
	}
	for path, want := range map[string]string{"status.gone": "is not set yet", "status.big": "is over 1024 bytes"} {
		_, err := readPath(obj, path)
		require.ErrorContains(t, err, want, path)
	}
}
