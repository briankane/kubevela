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
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	velaevent "github.com/crossplane/crossplane-runtime/v2/pkg/event"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/envtest"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
	"sigs.k8s.io/yaml"

	"github.com/kubevela/pkg/cue/cuex"
	pkgmulticluster "github.com/kubevela/pkg/multicluster"
	"github.com/kubevela/pkg/util/singleton"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	core "github.com/oam-dev/kubevela/pkg/controller/core.oam.dev"
	"github.com/oam-dev/kubevela/pkg/controller/core.oam.dev/v1beta1/application"
	tenancyctrl "github.com/oam-dev/kubevela/pkg/controller/tenancy"
	"github.com/oam-dev/kubevela/pkg/oam"
)

// cmTemplate makes a ConfigMap, healthy at once unless slow, which waits for an annotation.
const cmTemplate = `
output: {apiVersion: "v1", kind: "ConfigMap", metadata: name: parameter.name, metadata: labels: made: "by-" + context.name, data: parameter.data}
parameter: {name: *context.name | string, data: *{} | {[string]: string}, slow: *false | bool}`

const cmHealth = `isHealth: context.output.data.slow == _|_ || context.output.metadata.annotations.ok != _|_`

const secretTemplate = `
output: {apiVersion: "v1", kind: "Secret", metadata: name: context.name, stringData: password: "hunter2"}
parameter: {}`

var (
	admin      client.WithWatch
	restConfig *rest.Config
)

func TestMain(m *testing.M) {
	if os.Getenv("KUBEBUILDER_ASSETS") == "" {
		fmt.Println("KUBEBUILDER_ASSETS not set: only the tests that need no API server run")
		os.Exit(m.Run())
	}
	cuex.EnableExternalPackageForDefaultCompiler = false
	crds := filepath.Join("..", "..", "..", "charts", "vela-core", "crds")
	var paths []string
	for _, n := range []string{"spokeclusters", "sharedinfrastructures", "clusterpools", "clusterplanes", "clusterplanerevisions", "clusterblueprints", "clusterblueprintrevisions", "clusterrollouts", "resourcetrackers", "componentdefinitions", "sourcedefinitions", "definitionrevisions",
		"applications", "applicationrevisions", "policydefinitions", "traitdefinitions", "workflowstepdefinitions", "policies", "workflows",
		"tenants", "tenantplanes", "tenantplanerevisions", "tenantblueprints", "tenantblueprintrevisions", "operations", "operationtemplates"} {
		paths = append(paths, filepath.Join(crds, "core.oam.dev_"+n+".yaml"))
	}
	paths = append(paths, filepath.Join(crds, "config.oam.dev_configs.yaml"))
	te := &envtest.Environment{CRDInstallOptions: envtest.CRDInstallOptions{Paths: paths, ErrorIfPathMissing: true}}
	cfg, err := te.Start()
	if err != nil {
		panic(err)
	}
	restConfig = cfg
	s := runtime.NewScheme()
	_ = clientgoscheme.AddToScheme(s)
	_ = v1alpha1.AddToScheme(s)
	_ = v1beta1.AddToScheme(s)
	_ = v2alpha1.AddToScheme(s)
	_ = configv1alpha1.AddToScheme(s)
	if admin, err = client.NewWithWatch(cfg, client.Options{Scheme: s}); err != nil {
		panic(err)
	}
	singleton.KubeClient.Set(admin)
	singleton.KubeConfig.Set(cfg)
	if err := utilfeature.DefaultMutableFeatureGate.Set("EnableCelExpressions=true"); err != nil {
		panic(err)
	}
	if err := shipped(); err != nil {
		panic(err)
	}
	code := m.Run()
	_ = te.Stop()
	os.Exit(code)
}

// shipped installs the step definitions a plane's Application uses, as KubeVela's chart does.
func shipped() error {
	ctx := context.Background()
	if err := admin.Create(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "vela-system"}}); err != nil {
		return err
	}
	for _, name := range []string{"deploy", "apply-component", "suspend"} {
		file, err := os.ReadFile(filepath.Join("..", "..", "..", "charts", "vela-core", "definitions", name+".yaml"))
		if err != nil {
			return err
		}
		def := &v1beta1.WorkflowStepDefinition{}
		if err := yaml.Unmarshal(file, def); err != nil {
			return err
		}
		def.Namespace = "vela-system"
		if err := admin.Create(ctx, def); err != nil {
			return err
		}
	}
	return nil
}

type env struct {
	*testing.T
	client.Client
	ns      string
	r       *Reconciler
	publish *Publisher
	// astray are what planes made on the wrong cluster.
	astray []string
	// hub reconciles SharedInfrastructures.
	hub *Reconciler
	// making are the planes that make the cluster, on the hub.
	making map[string]bool
	// claims are the volume claims on the cluster, which can't be read where away says why.
	claims []corev1.PersistentVolumeClaim
	away   error
}

// deployer looks at every plane each time, as if its time had come, until it is patient.
func deployer(cli client.Client) *eager {
	return &eager{Deployer: &Deployer{Client: cli, Settle: 10 * time.Millisecond, Engine: application.NewReconciler(cli, cli, admin.Scheme(), velaevent.NewNopRecorder(), core.Args{})}}
}

type eager struct {
	*Deployer
	patient bool
}

func (d *eager) Open(ctx context.Context, sc *v1beta1.SpokeCluster) (Pass, error) {
	if !d.patient {
		d.looked.Clear()
	}
	return d.Deployer.Open(ctx, sc)
}

func raw(s string) *runtime.RawExtension { return &runtime.RawExtension{Raw: []byte(s)} }

func start(t *testing.T) *env {
	t.Helper()
	if admin == nil {
		t.Skip("KUBEBUILDER_ASSETS not set")
	}
	t.Parallel()
	e := &env{T: t, ns: "t-" + strings.ToLower(strings.ReplaceAll(strings.TrimPrefix(t.Name(), "Test"), "/", "-"))}
	check := func(ctx context.Context, o client.Object) {
		if o.GetLabels()[oam.LabelAppComponent] == "" || o.GetLabels()[oam.LabelAppName] == "" {
			return
		}
		want := e.ns
		if !strings.HasPrefix(o.GetLabels()[oam.LabelAppName], e.ns+"-") {
			// Shared infrastructure stays on the hub.
			want = pkgmulticluster.Local
		}
		if e.making[strings.TrimPrefix(o.GetLabels()[oam.LabelAppName], e.ns+"-")] {
			want = pkgmulticluster.Local
		}
		if at, _ := pkgmulticluster.ClusterFrom(ctx); at != want {
			e.astray = append(e.astray, at+"/"+o.GetName())
		}
	}
	e.Client = interceptor.NewClient(admin, interceptor.Funcs{
		List: func(ctx context.Context, c client.WithWatch, l client.ObjectList, opts ...client.ListOption) error {
			if claims, ok := l.(*corev1.PersistentVolumeClaimList); ok {
				claims.Items = e.claims
				return e.away
			}
			return c.List(ctx, l, opts...)
		},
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
	e.r = &Reconciler{Client: e.Client, Deliverer: deployer(e.Client)}
	e.publish = &Publisher{Client: e.Client, Live: e.Client}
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

// assign has the cluster on revision, as a rollout does.
func (e *env) assign(revision string) {
	e.Helper()
	sc := e.spoke()
	sc.Status.AssignedBlueprint = &v1beta1.BlueprintReference{Name: "std", Revision: revision}
	require.NoError(e, e.Status().Update(context.Background(), sc))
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
	require.Empty(e, e.planeApps(), "a plane is no Application")
	// No garbage collector runs here to finish a foreground deletion.
	var list corev1.ConfigMapList
	require.NoError(e, e.List(context.Background(), &list, client.InNamespace(e.ns)))
	for i := range list.Items {
		if c := &list.Items[i]; controllerutil.RemoveFinalizer(c, metav1.FinalizerDeleteDependents) {
			require.NoError(e, admin.Update(context.Background(), c))
		}
	}
}

func (e *env) planeApps() []v1beta1.Application {
	e.Helper()
	var list v1beta1.ApplicationList
	require.NoError(e, e.List(context.Background(), &list, client.InNamespace(e.ns), client.HasLabels{LabelPlane}))
	return list.Items
}

// pass runs the controllers until they have had time to settle.
func (e *env) pass() {
	e.Helper()
	e.published()
	for i := 0; i < 6; i++ {
		e.once()
	}
}

func (e *env) published() {
	e.Helper()
	// The publisher covers every test's namespace, so it may meet a template another test is writing, or one that another
	// test's publisher publishes first, which it waits a pass for. Some templates are meant to go on waiting.
	for i, waited := 0, 0; ; i++ {
		res, err := e.publish.Reconcile(context.Background(), everything)
		if err == nil && res.RequeueAfter > 0 && waited < 3 {
			waited++
			continue
		}
		if err == nil {
			break
		}
		require.True(e, i < 50 && (apierrors.IsConflict(err) || apierrors.IsNotFound(err)), "%v", err)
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
	for _, p := range e.spoke().Status.Planes {
		if p.Phase != v1beta1.SpokePlaneHealthy {
			e.Logf("%s: %s: %s", p.Name, p.Phase, p.Message)
		}
	}
	var out []string
	for _, p := range e.spoke().Status.Planes {
		out = append(out, p.Name+"="+string(p.Phase)+"@"+strings.TrimPrefix(p.Revision, p.Name+"-"))
	}
	return strings.Join(out, " ")
}

func (e *env) trackers() []v1beta1.ResourceTracker {
	e.Helper()
	var list v1beta1.ResourceTrackerList
	require.NoError(e, e.List(context.Background(), &list, client.MatchingLabels{oam.LabelAppNamespace: e.ns}))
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
	netIn.Properties = raw(`{"range":"10.9.0.0/16"}`)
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

	// The revision never changes.
	rev := &v1beta1.ClusterPlaneRevision{}
	require.NoError(t, e.Get(context.Background(), client.ObjectKey{Namespace: e.ns, Name: "net-v1.0.0"}, rev))
	require.Equal(t, "cm", rev.Spec.Plane.Components[0].Type)
	rev.Spec.Plane.Components[0].Name = "other"
	require.ErrorContains(t, e.Update(context.Background(), rev), "never changes")

	// Nothing changed, so nothing is written again.
	given, version := e.cm("cni").ResourceVersion, e.spoke().ResourceVersion
	e.pass()
	require.Equal(t, given, e.cm("cni").ResourceVersion)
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

// A rollout goes by how recent the last look is, so while it waits for a cluster every look is written.
func TestLooksAreWrittenForARollout(t *testing.T) {
	e := start(t)
	e.create(e.plane("net", "1.0.0", "", cm("cni", slow)), e.blueprint("1.0.0", in("net", "")))
	e.follow("std-v1.0.0")
	e.pass()
	require.Equal(t, "net=Progressing@v1.0.0", e.phases())
	ago := metav1.NewTime(time.Now().Add(-30 * time.Second)).Rfc3339Copy()
	look := func(rollout *v1beta1.SpokeClusterRollout) bool {
		sc := e.spoke()
		sc.Status.Rollout, sc.Status.Health.LastPulledAt = rollout, &ago
		require.NoError(t, e.Status().Update(context.Background(), sc))
		e.once()
		require.Equal(t, rollout != nil, e.spoke().Status.Rollout != nil, "it is not this controller's to write")
		return e.spoke().Status.Health.LastPulledAt.After(ago.Time)
	}
	moved := &v1beta1.SpokeClusterRollout{Name: "r", UID: "u", Step: "all", To: "std-v1.0.0", MovedAt: &ago}
	require.False(t, look(nil))
	require.True(t, look(moved))
	e.ok("cni")
	e.pass()
	require.False(t, look(moved), "healthy, so nothing waits for it")
}

// What is asked of a plane is done whether or not the cluster answers, and the plane goes on from it.
func TestWhatIsAskedOfAPlane(t *testing.T) {
	e := start(t)
	e.create(e.plane("net", "1.0.0", "", cm("cni", `{}`)), e.blueprint("1.0.0", in("net", "")))
	e.follow("std-v1.0.0")
	e.pass()
	require.Equal(t, "net=Healthy@v1.0.0", e.phases())
	ask := func(action v1beta1.ClusterPlaneAction) {
		before, sc := e.spoke(), e.spoke()
		sc.Status.PlaneRequest = &v1beta1.ClusterPlaneRequest{Action: action, Plane: "net", By: "ann"}
		require.NoError(t, e.Status().Update(context.Background(), sc))
		require.True(t, worthALook.Update(event.UpdateEvent{ObjectOld: before, ObjectNew: e.spoke()}))
		e.once()
		require.Nil(t, e.spoke().Status.PlaneRequest)
	}
	ran := e.spoke().Status.Planes[0].Run.Status.Workflow.StartTime
	time.Sleep(time.Until(ran.Add(time.Second)))
	ask(v1beta1.ClusterPlaneRestart)
	e.pass()
	require.Equal(t, "net=Healthy@v1.0.0", e.phases())
	require.True(t, e.spoke().Status.Planes[0].Run.Status.Workflow.StartTime.After(ran.Time), "it ran again")

	e.connected(v1beta1.ConnectionStateDisconnected)
	ask(v1beta1.ClusterPlaneRestart)
	require.Len(t, e.spoke().Status.PlaneRequests, 2)
	require.Nil(t, e.spoke().Status.Planes[0].Run.Status.Workflow)
}

// A cluster goes back from a revision that never came to be healthy to the one before it, and forward again.
func TestBackFromAnUnfinishedRevision(t *testing.T) {
	e := start(t)
	app := e.plane("app", "1.0.0", "", cm("web", `{"data":{"v":"1"}}`))
	bp := e.blueprint("1.0.0", in("app", ""))
	e.create(app, bp)
	e.follow("std-v1.0.0")
	e.pass()
	require.Equal(t, "app=Healthy@v1.0.0", e.phases())
	e.republish(app, v1alpha1.AnnotationPlaneVersion, "1.1.0", func() {
		app.Spec.Components = []common.ApplicationComponent{cm("web", `{"data":{"v":"2"}}`), cm("late", slow)}
	})
	e.pass()
	e.republish(bp, v1alpha1.AnnotationBlueprintVersion, "1.1.0", func() { bp.Spec.Description = "newer" })
	e.pass()

	for range 2 {
		e.follow("std-v1.1.0")
		e.pass()
		require.Equal(t, "app=Progressing@v1.1.0", e.phases())
		require.Equal(t, "2", e.cm("web").Data["v"])

		e.follow("std-v1.0.0")
		e.pass()
		require.Equal(t, "app=Healthy@v1.0.0", e.phases(), "%+v", e.spoke().Status.Health)
		require.Equal(t, "1", e.cm("web").Data["v"])
		require.Nil(t, e.cm("late"))
	}
	was := e.running("app").State().Generation
	e.pass()
	require.Equal(t, was, e.running("app").State().Generation, "nothing is deployed again")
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
	e.assign("std-v2.0.0")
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
	e.assign("std-v2.0.0")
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
	e.pass()
	require.Equal(t, map[string]string{"mtu": "1400", "theirs": "stays"}, e.cm("cni").Data)
	require.NotNil(t, e.cm("dns"))
	require.Equal(t, "net=Healthy@v1.0.0", e.phases())

	given := e.cm("cni").ResourceVersion
	e.pass()
	require.Equal(t, given, e.cm("cni").ResourceVersion, "it is done once")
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
	require.Contains(t, e.spoke().Status.Planes[1].Message, "is managed by other application "+e.ns+"/"+e.ns+"-a")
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
	require.Equal(t, "output password: an output can't come from a Secret, because it is stored in status", st.Planes[0].Message)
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

// afterList has then called once, after planes are first listed.
type afterList struct {
	client.Client
	then func()
}

func (c *afterList) List(ctx context.Context, list client.ObjectList, opts ...client.ListOption) error {
	err := c.Client.List(ctx, list, opts...)
	if _, ok := list.(*v1beta1.ClusterPlaneList); ok && c.then != nil {
		then := c.then
		c.then = nil
		then()
	}
	return err
}

// A blueprint that is published along with a plane has that version of the plane, whenever a pass reads them.
func TestPublishedWithItsPlane(t *testing.T) {
	e := start(t)
	net := e.plane("net", "1.0.0", "", cm("cni", `{}`))
	bp := e.blueprint("1.0.0", in("net", ""))
	e.create(net, bp)
	e.published()
	pass := &Publisher{Live: e.Client, Client: &afterList{Client: e.Client, then: func() {
		e.republish(net, v1alpha1.AnnotationPlaneVersion, "1.1.0", func() { net.Spec.Components[0] = cm("cni", `{"data":{"a":"b"}}`) })
		e.republish(bp, v1alpha1.AnnotationBlueprintVersion, "1.1.0", func() { bp.Spec.Description = "next" })
	}}}
	_, err := pass.Reconcile(context.Background(), everything)
	require.True(t, err == nil || apierrors.IsConflict(err) || apierrors.IsNotFound(err), "%v", err)
	e.published()
	rev := &v1beta1.ClusterBlueprintRevision{}
	require.NoError(t, e.Get(context.Background(), client.ObjectKey{Namespace: e.ns, Name: "std-v1.1.0"}, rev))
	require.Equal(t, "net-v1.1.0", rev.Spec.Blueprint.Planes[0].Ref.Revision)
}

// behind lists as a cache that is not up to date does.
type behind struct {
	client.Client
	change func(client.ObjectList)
}

func (c *behind) List(ctx context.Context, list client.ObjectList, opts ...client.ListOption) error {
	err := c.Client.List(ctx, list, opts...)
	c.change(list)
	return err
}

// A published blueprint never changes, so it does not take an older version of a plane because a cache is behind.
func TestPublishedFromCacheBehind(t *testing.T) {
	for _, which := range []string{"revisions", "planes"} {
		t.Run(which, func(t *testing.T) {
			e := start(t)
			net, bp := e.plane("net", "1.0.0", "", cm("cni", `{}`)), e.blueprint("1.0.0", in("net", ""))
			e.create(net, bp)
			e.published()
			require.NoError(t, e.Get(context.Background(), client.ObjectKeyFromObject(net), net))
			old := net.DeepCopy()
			e.republish(net, v1alpha1.AnnotationPlaneVersion, "1.1.0", func() { net.Spec.Components[0] = cm("cni", `{"data":{"a":"b"}}`) })
			if which == "revisions" {
				e.published()
			}
			e.republish(bp, v1alpha1.AnnotationBlueprintVersion, "1.1.0", func() { bp.Spec.Description = "next" })
			cached := &behind{Client: e.Client, change: func(list client.ObjectList) {
				switch l := list.(type) {
				case *v1beta1.ClusterPlaneRevisionList:
					l.Items = slices.DeleteFunc(l.Items, func(r v1beta1.ClusterPlaneRevision) bool {
						return which == "revisions" && r.Namespace == e.ns && r.Name == "net-v1.1.0"
					})
				case *v1beta1.ClusterPlaneList:
					for i := range l.Items {
						if which == "planes" && l.Items[i].Namespace == e.ns {
							l.Items[i] = *old
						}
					}
				}
			}}
			_, err := (&Publisher{Client: cached, Live: e.Client}).Reconcile(context.Background(), everything)
			require.True(t, err == nil || apierrors.IsConflict(err) || apierrors.IsNotFound(err), "%v", err)
			e.published()
			rev := &v1beta1.ClusterBlueprintRevision{}
			require.NoError(t, e.Get(context.Background(), client.ObjectKey{Namespace: e.ns, Name: "std-v1.1.0"}, rev))
			require.Equal(t, "net-v1.1.0", rev.Spec.Blueprint.Planes[0].Ref.Revision)
		})
	}
}

// A blueprint waits for a plane's version that is to be published, and not for one that can't be.
func TestPublishedWithoutItsPlane(t *testing.T) {
	for name, tc := range map[string]struct {
		version string
		change  func(p *v1beta1.ClusterPlane)
		waits   bool
	}{
		"draft":         {"", func(p *v1beta1.ClusterPlane) { p.Spec.Description = "next" }, false},
		"refused":       {"1.1.0", func(p *v1beta1.ClusterPlane) { p.Spec.Components = append(p.Spec.Components, cm("cni", `{}`)) }, false},
		"not-a-version": {"next", func(p *v1beta1.ClusterPlane) {}, false},
		"waiting": {"1.1.0", func(p *v1beta1.ClusterPlane) {
			p.Spec.Sources = []v1beta1.ClusterPlaneSource{{Name: "x", Type: "not-there"}}
		}, true},
	} {
		t.Run(name, func(t *testing.T) {
			e := start(t)
			net, bp := e.plane("net", "1.0.0", "", cm("cni", `{}`)), e.blueprint("1.0.0", in("net", ""))
			e.create(net, bp)
			e.published()
			e.republish(net, v1alpha1.AnnotationPlaneVersion, tc.version, func() { tc.change(net) })
			e.republish(bp, v1alpha1.AnnotationBlueprintVersion, "1.1.0", func() { bp.Spec.Description = "next" })
			e.published()
			rev := &v1beta1.ClusterBlueprintRevision{}
			err := e.Get(context.Background(), client.ObjectKey{Namespace: e.ns, Name: "std-v1.1.0"}, rev)
			if !tc.waits {
				require.NoError(t, err)
				require.Equal(t, "net-v1.0.0", rev.Spec.Blueprint.Planes[0].Ref.Revision)
				return
			}
			require.True(t, apierrors.IsNotFound(err), "%v", err)
			require.NoError(t, e.Get(context.Background(), client.ObjectKeyFromObject(bp), bp))
			require.Contains(t, meta.FindStatusCondition(bp.Status.Conditions, "Published").Message, "version 1.1.0 of ClusterPlane net is not published yet")
		})
	}
}

// A revision that turns up between the read and the create is the latest one, and is read again.
func TestPublishRevisionExists(t *testing.T) {
	e := start(t)
	p := e.plane("late", "1.0.0", "", cm("a", `{}`))
	e.create(p)
	wait, err := tenancyctrl.Publish(context.Background(), e.Client, tenancyctrl.Publication{Object: p, Status: &p.Status, Version: "1.0.0", Hash: "h",
		Create: func(at metav1.ObjectMeta, _, _ string) error {
			return apierrors.NewAlreadyExists(schema.GroupResource{Resource: "clusterplanerevisions"}, at.Name)
		}})
	require.NoError(t, err)
	require.True(t, wait)
	require.Equal(t, "late-v1.0.0", p.Status.LatestRevision)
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

// objects is a k8s-objects component.
func objects(name string, all []string, after ...string) common.ApplicationComponent {
	return common.ApplicationComponent{Name: name, Type: "k8s-objects", Properties: raw(`{"objects":[` + strings.Join(all, ",") + `]}`), DependsOn: after}
}

func tenantPlane(name, version, data string) string {
	return fmt.Sprintf(`{"apiVersion":"core.oam.dev/v1alpha1","kind":"TenantPlane","metadata":{"name":%q,"annotations":{"plane.oam.dev/publishVersion":%q}},
		"spec":{"scopes":{"destination":{"components":[{"name":"c","type":"cm","properties":{"data":{"x":%q,"env":"$(context.destination.env)"}}}]}}}}`, name, version, data)
}

// A TenantPlane that a ClusterPlane carries goes to the hub once, as it is written and at its own version, and to no cluster.
func TestCarried(t *testing.T) {
	e := start(t)
	e.define("k8s-objects", "autodetects.core.oam.dev", "output: {parameter.objects[0], ...}\nparameter: objects: [...{}]", "")
	said := func(o client.Object, s *v1alpha1.PublishedStatus) string {
		require.NoError(t, e.Get(context.Background(), client.ObjectKeyFromObject(o), o))
		return s.Conditions[0].Reason + ": " + s.Conditions[0].Message
	}
	tenants := func() {
		_, err := (&tenancyctrl.Publisher{Client: admin}).Reconcile(context.Background(), everything)
		require.NoError(t, err)
	}
	revision := func(name string) *v1alpha1.TenantPlaneRevision {
		rev := &v1alpha1.TenantPlaneRevision{}
		if err := e.Get(context.Background(), client.ObjectKey{Namespace: e.ns, Name: name}, rev); err != nil {
			return nil
		}
		return rev
	}
	conf := `{"apiVersion":"v1","kind":"ConfigMap","metadata":{"name":"conf"},"data":{"at":"$(context.cluster.name)"}}`
	net := e.plane("net", "1.0.0", "", objects("only", []string{tenantPlane("share", "1.0.0", "a")}), objects("both", []string{tenantPlane("tn", "1.4.0", "a"), conf}, "only"), cm("dns", `{}`, "both"))
	e.create(net, e.blueprint("1.0.0", in("net", "")))
	e.follow("")
	e.pass()
	require.Equal(t, "Waiting: waiting: TenantPlane share 1.0.0 is not published yet", said(net, &net.Status), "nothing follows the plane before its TenantPlanes can be named")
	require.Nil(t, e.cm("conf"))
	tenants()
	e.pass()
	tenants()
	e.pass()
	require.Equal(t, "Published: version 1.0.0", said(net, &net.Status))
	require.Equal(t, "net=Healthy@v1.0.0", e.phases())
	require.Equal(t, e.ns, e.cm("conf").Data["at"])
	require.NotNil(t, e.cm("dns"))
	rev := revision("tn-v1.4.0")
	require.NotNil(t, rev)
	require.Contains(t, string(rev.Spec.Plane.Scopes.Destination.Components[0].Properties.Raw), "$(context.destination.env)", "its expressions are its own")
	tp := &v1alpha1.TenantPlane{ObjectMeta: metav1.ObjectMeta{Namespace: e.ns, Name: "tn"}}
	require.NoError(t, e.Get(context.Background(), client.ObjectKeyFromObject(tp), tp))
	require.Equal(t, "net", tp.Labels[LabelCarriedBy])
	require.NotContains(t, tp.Labels, LabelPlane, "it is not what a cluster was given")
	require.Len(t, e.trackers(), 1)

	// The same version with another spec is refused, and so is the plane carrying it.
	both := func(version, data string) {
		net.Spec.Components[1] = objects("both", []string{tenantPlane("tn", version, data), conf}, "only")
	}
	e.republish(net, v1alpha1.AnnotationPlaneVersion, "1.1.0", func() { both("1.4.0", "b") })
	e.pass()
	require.Equal(t, "Invalid: TenantPlane tn 1.4.0 is published with another spec: a change needs a new version", said(net, &net.Status))
	e.republish(net, v1alpha1.AnnotationPlaneVersion, "1.1.0", func() { both("1.5.0", "b") })
	e.pass()
	tenants()
	e.pass()
	require.Equal(t, "Published: version 1.1.0", said(net, &net.Status))
	require.NotNil(t, revision("tn-v1.4.0"))
	require.NotNil(t, revision("tn-v1.5.0"))

	// An older one again changes nothing.
	e.republish(net, v1alpha1.AnnotationPlaneVersion, "1.0.1", func() { both("1.4.0", "a") })
	e.pass()
	require.Equal(t, "Published: version 1.0.1", said(net, &net.Status))
	require.NoError(t, e.Get(context.Background(), client.ObjectKeyFromObject(tp), tp))
	require.Equal(t, "1.5.0", tp.Annotations[v1alpha1.AnnotationPlaneVersion])

	// What is no longer carried stays, since blueprints may name it.
	e.republish(net, v1alpha1.AnnotationPlaneVersion, "2.0.0", func() { net.Spec.Components = []common.ApplicationComponent{cm("dns", `{}`)} })
	e.pass()
	require.Equal(t, "Published: version 2.0.0", said(net, &net.Status))
	require.NoError(t, e.Get(context.Background(), client.ObjectKeyFromObject(tp), tp))
}

func TestCarriedRefused(t *testing.T) {
	e := start(t)
	e.define("k8s-objects", "autodetects.core.oam.dev", "output: {parameter.objects[0], ...}\nparameter: objects: [...{}]", "")
	var theirs v1alpha1.TenantPlane
	require.NoError(t, json.Unmarshal([]byte(tenantPlane("theirs", "1.0.0", "a")), &theirs))
	theirs.Namespace = e.ns
	e.create(&theirs)
	elsewhere := strings.Replace(tenantPlane("x", "1.0.0", "a"), `"name":"x"`, `"name":"x","namespace":"other"`, 1)
	for name, tc := range map[string]struct {
		objects []string
		want    string
	}{
		"theirs":    {[]string{tenantPlane("theirs", "1.0.0", "a")}, "there is a TenantPlane theirs that this ClusterPlane does not carry"},
		"elsewhere": {[]string{elsewhere}, "is for namespace other"},
		"draft":     {[]string{tenantPlane("x", "", "a")}, "needs the annotation"},
		"twice":     {[]string{tenantPlane("x", "1.0.0", "a"), tenantPlane("x", "1.1.0", "a")}, "is declared twice"},
		"misspelt":  {[]string{strings.Replace(tenantPlane("x", "1.0.0", "a"), "destination", "destinations", 1)}, "unknown field"},
	} {
		p := e.plane(name, "1.0.0", "", objects("tp", tc.objects))
		e.create(p)
		e.pass()
		require.NoError(t, e.Get(context.Background(), client.ObjectKeyFromObject(p), p))
		require.Equal(t, "Invalid", p.Status.Conditions[0].Reason, name)
		require.Contains(t, p.Status.Conditions[0].Message, tc.want, name)
	}
	var list v1alpha1.TenantPlaneList
	require.NoError(t, e.List(context.Background(), &list, client.InNamespace(e.ns)))
	require.Len(t, list.Items, 1, "nothing of a refused plane is written")
}

func TestReadPath(t *testing.T) {
	obj := map[string]any{"status": map[string]any{"ip": "10.0.0.1", "host": "", "n": int64(3), "list": []any{"a", "b"}, "conditions": []any{map[string]any{"type": "Ready", "status": "True"}}, "big": strings.Repeat("x", outputLimit+1)}}
	for path, want := range map[string]string{"status.ip": "10.0.0.1", ".status.n": "3", "status.list": `["a","b"]`, `status.conditions[?(@.type=="Ready")].status`: "True"} {
		got, err := readPath(obj, path)
		require.NoError(t, err, path)
		require.Equal(t, want, got, path)
	}
	for path, want := range map[string]string{"status.gone": "is not set yet", "status.host": "is not set yet", "status.big": "is over 1024 bytes"} {
		_, err := readPath(obj, path)
		require.ErrorContains(t, err, want, path)
	}
}

func TestAssigned(t *testing.T) {
	e := start(t)
	e.create(e.plane("base", "1.0.0", "", cm("one", `{"data":"a"}`)), e.blueprint("1.0.0", in("base", "1.0.0")))
	e.follow("")
	e.pass()
	at := func(revision string) {
		t.Helper()
		sc := e.spoke()
		require.Equal(t, &v1beta1.BlueprintReference{Name: "std", Revision: revision}, sc.Status.AssignedBlueprint)
		require.Equal(t, revision, sc.Status.DispatchedRevision)
	}
	at("std-v1.0.0")

	bp := &v1beta1.ClusterBlueprint{}
	require.NoError(t, e.Get(context.Background(), client.ObjectKey{Namespace: e.ns, Name: "std"}, bp))
	e.republish(bp, v1alpha1.AnnotationBlueprintVersion, "1.1.0", func() { bp.Spec.Description = "newer" })
	e.pass()
	at("std-v1.0.0")

	before := e.spoke()
	e.assign("std-v1.1.0")
	require.True(t, worthALook.Update(event.UpdateEvent{ObjectOld: before, ObjectNew: e.spoke()}), "a rollout moved it")
	e.pass()
	at("std-v1.1.0")
	require.Empty(t, e.spoke().Spec.BlueprintRef.Revision)

	e.follow("std-v1.0.0")
	e.pass()
	at("std-v1.0.0")
	e.follow("")
	e.pass()
	at("std-v1.0.0")

	e.assign("std-v9.0.0")
	e.pass()
	require.Contains(t, e.spoke().Status.Health.Message, "no revision std-v9.0.0", "it is not updated to another by itself")
	require.Equal(t, "std-v1.0.0", e.spoke().Status.DispatchedRevision)
}

func TestAnotherBlueprintStartsOnItsNewest(t *testing.T) {
	e := start(t)
	alt := e.blueprint("3.0.0", in("base", "1.0.0"))
	alt.Name = "alt"
	e.create(e.plane("base", "1.0.0", "", cm("one", `{}`)), e.blueprint("1.0.0", in("base", "1.0.0")), alt)
	e.follow("")
	e.pass()
	require.Equal(t, "std-v1.0.0", e.spoke().Assigned())
	e.change(func(sc *v1beta1.SpokeCluster) { sc.Spec.BlueprintRef.Name = "alt" })
	require.Empty(t, e.spoke().Assigned(), "it is assigned nothing of this one yet")
	e.pass()
	require.Equal(t, "alt-v3.0.0", e.spoke().Assigned())
	require.Equal(t, "alt-v3.0.0", e.spoke().Status.DispatchedRevision)
}

// betweenReads has another publisher publish the planes alone, once, between the reads of the revisions and of the planes.
type betweenReads struct {
	client.Client
	done bool
}

func (c *betweenReads) List(ctx context.Context, list client.ObjectList, opts ...client.ListOption) error {
	if _, ok := list.(*v1beta1.ClusterPlaneList); ok && !c.done {
		c.done = true
		_, _ = (&Publisher{Client: planesAlone{c.Client}, Live: c.Client}).Reconcile(ctx, everything)
	}
	return c.Client.List(ctx, list, opts...)
}

// planesAlone has no blueprints to list.
type planesAlone struct{ client.Client }

func (c planesAlone) List(ctx context.Context, list client.ObjectList, opts ...client.ListOption) error {
	if _, ok := list.(*v1beta1.ClusterBlueprintList); ok {
		return nil
	}
	return c.Client.List(ctx, list, opts...)
}

// published publishes a blueprint where another test's publisher gets to its plane first.
func TestPublishedBesideAnotherPublisher(t *testing.T) {
	e := start(t)
	e.create(e.plane("net", "1.0.0", "", cm("cni", `{}`)), e.blueprint("1.0.0", in("net", "")))
	e.publish = &Publisher{Client: &betweenReads{Client: e.Client}, Live: e.Client}
	e.published()
	require.NoError(t, e.Get(context.Background(), client.ObjectKey{Namespace: e.ns, Name: "std-v1.0.0"}, &v1beta1.ClusterBlueprintRevision{}))
}
