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
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	velaprocess "github.com/oam-dev/kubevela/pkg/cue/process"
)

// factsTemplate reads a ConfigMap beside the cluster.
const factsTemplate = `
import "vela/kube"

schema: {
	data: [string]: string
	// +sensitive
	token?: string
}
$internal: {key: "facts", keyInputs: ["appNamespace"]}
parameter: name: string
_cm: kube.#Get & {$params: {cluster: "local", resource: {apiVersion: "v1", kind: "ConfigMap", metadata: {name: parameter.name, namespace: context.appNamespace}}}}
output: {
	data: _cm.$returns.data
	if _cm.$returns.data.token != _|_ {token: _cm.$returns.data.token}
}`

// facts writes the definition, its revision and what it reads.
func (e *env) facts(data map[string]string) {
	e.Helper()
	def := &v1beta1.SourceDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: e.ns, Name: "facts"},
		Spec: v1beta1.SourceDefinitionSpec{Schematic: &common.Schematic{CUE: &common.CUE{Template: factsTemplate}}}}
	e.create(def, &v1beta1.DefinitionRevision{ObjectMeta: metav1.ObjectMeta{Namespace: e.ns, Name: "facts-v1", Labels: map[string]string{"sourcedefinition.oam.dev/name": "facts"}},
		Spec: v1beta1.DefinitionRevisionSpec{Revision: 1, DefinitionType: common.SourceType, SourceDefinition: v1beta1.SourceDefinition{ObjectMeta: metav1.ObjectMeta{Name: "facts", Namespace: e.ns}, Spec: def.Spec}}})
	def.Status.LatestRevision = &common.Revision{Name: "facts-v1", Revision: 1}
	require.NoError(e, e.Status().Update(context.Background(), def))
	e.fact("registry-eu", data)
}

func (e *env) fact(name string, data map[string]string) {
	e.Helper()
	c := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: e.ns, Name: name}, Data: data}
	if was := e.cm(name); was != nil {
		was.Data = data
		require.NoError(e, admin.Update(context.Background(), was))
		return
	}
	require.NoError(e, admin.Create(context.Background(), c))
}

func from(name, props string) v1beta1.ClusterPlaneSource {
	return v1beta1.ClusterPlaneSource{Name: name, Type: "facts", Properties: raw(props)}
}

// reader is a plane that writes what its source gives into the ConfigMap web, and the blueprint of it.
func (e *env) reader(change func(p *v1beta1.ClusterPlane)) (*v1beta1.ClusterPlane, *v1beta1.ClusterBlueprint) {
	p := e.plane("app", "1.0.0", "", cm("web", `{"data":{"image":"$(source.registry.data.host)/web"}}`))
	p.Spec.Sources = []v1beta1.ClusterPlaneSource{from("registry", `{"name":"registry-$(context.cluster.labels.region)"}`)}
	if change != nil {
		change(p)
	}
	return p, e.blueprint("1.0.0", in("app", ""))
}

func (e *env) planeSources() []v1beta1.SpokeClusterPlaneSource {
	e.Helper()
	require.Len(e, e.spoke().Status.Planes, 1)
	return e.spoke().Status.Planes[0].Sources
}

func (e *env) secret() *corev1.Secret {
	e.Helper()
	s := &corev1.Secret{}
	err := e.Get(context.Background(), client.ObjectKey{Namespace: e.ns, Name: "cluster-sources." + e.ns}, s)
	if apierrors.IsNotFound(err) {
		return nil
	}
	require.NoError(e, err)
	return s
}

// A changed value waits for the next blueprint revision, and a cluster that is put back gets the value it had.
func TestSourceValueWaitsForARollout(t *testing.T) {
	e := start(t)
	e.facts(map[string]string{"host": "one.example"})
	p, bp := e.reader(nil)
	e.create(p, bp)
	e.follow("std-v1.0.0")
	e.pass()
	require.Equal(t, "app=Healthy@v1.0.0", e.phases(), e.spoke().Status.Planes)
	require.Equal(t, "one.example/web", e.cm("web").Data["image"])
	require.Len(t, e.planeSources(), 1)
	require.NotNil(t, e.planeSources()[0].ReadAt)
	require.False(t, e.planeSources()[0].UpdateAvailable)
	require.True(t, metav1.IsControlledBy(e.secret(), e.spoke()))

	// The published plane keeps the definition it was published with.
	rev := &v1beta1.ClusterPlaneRevision{}
	require.NoError(t, e.Get(context.Background(), client.ObjectKey{Namespace: e.ns, Name: "app-v1.0.0"}, rev))
	require.Equal(t, []v1beta1.ClusterPlaneSourceDefinition{{Type: "facts", Namespace: e.ns, Revision: "facts-v1"}}, rev.Spec.SourceDefinitions)

	e.fact("registry-eu", map[string]string{"host": "two.example"})
	e.pass()
	require.Equal(t, "one.example/web", e.cm("web").Data["image"])
	require.Equal(t, "app=Healthy@v1.0.0", e.phases())
	require.True(t, e.planeSources()[0].UpdateAvailable)
	version := e.spoke().ResourceVersion
	e.pass()
	require.Equal(t, version, e.spoke().ResourceVersion, "nothing more to say")

	// A field that nothing reads does not matter.
	e.fact("registry-eu", map[string]string{"host": "one.example", "other": "x"})
	e.pass()
	require.False(t, e.planeSources()[0].UpdateAvailable)
	e.fact("registry-eu", map[string]string{"host": "two.example"})

	// Another version of the blueprint takes it, with the planes as they were.
	e.republish(bp, v1alpha1.AnnotationBlueprintVersion, "1.0.1", func() {})
	e.pass()
	require.Equal(t, "one.example/web", e.cm("web").Data["image"], "it is not on it yet")
	e.follow("std-v1.0.1")
	e.pass()
	require.Equal(t, "two.example/web", e.cm("web").Data["image"])
	require.False(t, e.planeSources()[0].UpdateAvailable)

	e.follow("std-v1.0.0")
	e.pass()
	require.Equal(t, "one.example/web", e.cm("web").Data["image"], "as it was")
	require.True(t, e.planeSources()[0].UpdateAvailable)
	e.follow("std-v1.0.1")
	e.pass()
	require.Equal(t, "two.example/web", e.cm("web").Data["image"])

	// Following nothing leaves no value behind.
	e.change(func(sc *v1beta1.SpokeCluster) { sc.Spec.BlueprintRef = nil })
	e.pass()
	require.Nil(t, e.secret())
}

func TestSourceAutoUpdate(t *testing.T) {
	e := start(t)
	e.facts(map[string]string{"host": "one.example"})
	p, bp := e.reader(func(p *v1beta1.ClusterPlane) { p.Spec.Sources[0].AutoUpdate = true })
	e.create(p, bp)
	e.follow("")
	e.pass()
	e.fact("registry-eu", map[string]string{"host": "two.example"})
	e.pass()
	require.Equal(t, "two.example/web", e.cm("web").Data["image"])
	require.False(t, e.planeSources()[0].UpdateAvailable)
}

// Once a cluster has a value it does without the source. Until then the plane is not set up.
func TestSourceUnreadable(t *testing.T) {
	for _, auto := range []bool{false, true} {
		t.Run(map[bool]string{false: "held", true: "auto"}[auto], func(t *testing.T) {
			e := start(t)
			e.facts(map[string]string{"other": "x"})
			p, bp := e.reader(func(p *v1beta1.ClusterPlane) { p.Spec.Sources[0].AutoUpdate = auto })
			e.create(p, bp)
			e.follow("")
			e.pass()
			require.Equal(t, "app=Failed@", e.phases())
			require.Contains(t, e.spoke().Status.Planes[0].Message, "source registry: it has no data.host")
			require.Nil(t, e.cm("web"))

			e.fact("registry-eu", map[string]string{"host": "one.example"})
			e.pass()
			require.Equal(t, "one.example/web", e.cm("web").Data["image"])
			require.NoError(t, admin.Delete(context.Background(), e.cm("registry-eu")))
			e.pass()
			require.Equal(t, "app=Healthy@v1.0.0", e.phases())
			require.Equal(t, "one.example/web", e.cm("web").Data["image"])
			require.Contains(t, e.planeSources()[0].Message, "not found")
		})
	}
}

// expired is a source cache in which everything is past its time.
type expired map[string]map[string]any

func (c expired) Read(_ context.Context, key string, _ time.Duration) (velaprocess.SourceCacheRead, error) {
	return velaprocess.SourceCacheRead{Data: c[key], Found: c[key] != nil, Stale: true, ExpiresAt: time.Now().Add(-time.Minute)}, nil
}

func (c expired) Write(_ context.Context, key, _ string, data map[string]any, _ velaprocess.SourceCacheWriteMeta) error {
	c[key] = data
	return nil
}

// A definition may have the cache answer for a source that can't be read, which is not to pass for a read.
func TestSourceAnsweredFromAnExpiredCache(t *testing.T) {
	e := start(t)
	cache := expired{}
	e.r.SourceCache = func(context.Context, client.Client, string, map[string]*v1beta1.SourceDefinition) velaprocess.SourceCacheStore {
		return cache
	}
	e.facts(map[string]string{"host": "one.example"})
	p, bp := e.reader(nil)
	e.create(p, bp)
	e.follow("")
	e.pass()
	require.Equal(t, "one.example/web", e.cm("web").Data["image"])
	require.NotEmpty(t, cache)
	require.NoError(t, admin.Delete(context.Background(), e.cm("registry-eu")))
	e.pass()
	require.Equal(t, "app=Healthy@v1.0.0", e.phases())
	require.Equal(t, "one.example/web", e.cm("web").Data["image"])
	require.Contains(t, e.planeSources()[0].Message, "not found")
	require.False(t, e.planeSources()[0].UpdateAvailable)
}

// A source asked with something else is another read, at once, as any other change to what a plane reads is.
func TestSourceAskedAnew(t *testing.T) {
	e := start(t)
	e.facts(map[string]string{"host": "eu.example"})
	e.fact("registry-us", map[string]string{"host": "us.example"})
	e.create(first(e.reader(nil)), e.blueprint("1.0.0", in("app", "")))
	e.follow("")
	e.pass()
	e.change(func(sc *v1beta1.SpokeCluster) { sc.Labels["region"] = "us" })
	e.pass()
	require.Equal(t, "us.example/web", e.cm("web").Data["image"])
}

func first(p *v1beta1.ClusterPlane, _ *v1beta1.ClusterBlueprint) *v1beta1.ClusterPlane { return p }

// A source reads another, and a value is never read as an expression itself.
func TestSourceChain(t *testing.T) {
	e := start(t)
	e.facts(map[string]string{"next": "facts-b", "bad": "$(source.first-one.data.next)"})
	e.fact("facts-b", map[string]string{"host": "b.example", "text": "$(context.cluster.name)"})
	p, bp := e.reader(func(p *v1beta1.ClusterPlane) {
		p.Spec.Sources = []v1beta1.ClusterPlaneSource{from("second", `{"name":"$(source.first-one.data.next)"}`), from("first-one", `{"name":"registry-eu"}`)}
		p.Spec.Components = []common.ApplicationComponent{cm("web", `{"data":{"image":"$(source.second.data.host)","text":"$(source.second.data.text)"}}`)}
	})
	e.create(p, bp)
	e.follow("")
	e.pass()
	require.Equal(t, map[string]string{"image": "b.example", "text": "$(context.cluster.name)"}, e.cm("web").Data, e.spoke().Status.Planes)

	e.republish(p, v1alpha1.AnnotationPlaneVersion, "1.0.1", func() { p.Spec.Sources[0].Properties = raw(`{"name":"$(source.first-one.data.bad)"}`) })
	e.pass()
	e.republish(bp, v1alpha1.AnnotationBlueprintVersion, "1.0.1", func() {})
	e.pass()
	e.follow("std-v1.0.1")
	e.pass()
	require.Contains(t, e.spoke().Status.Planes[0].Message, "source second: its properties can only have")
}

// What a definition marks sensitive is in no status, and no output gives it away.
func TestSourceSensitive(t *testing.T) {
	e := start(t)
	e.facts(map[string]string{"host": "one.example", "token": "hunter2hunter2"})
	p, bp := e.reader(func(p *v1beta1.ClusterPlane) {
		p.Spec.Components = []common.ApplicationComponent{cm("web", `{"data":{"image":"$(source.registry.data.host)","url":"https://$(source.registry.token)@x"}}`)}
		p.Spec.Outputs = []v1beta1.ClusterPlaneOutput{{Name: "url", ValueFrom: v1beta1.ClusterPlaneOutputFrom{Component: "web", FieldPath: "data.url"}}}
	})
	e.create(p, bp)
	e.follow("")
	e.pass()
	require.Equal(t, "https://hunter2hunter2@x", e.cm("web").Data["url"])
	st := e.spoke().Status.Planes[0]
	require.Empty(t, st.Outputs)
	require.Contains(t, st.Message, "output url: it would show a sensitive value")
	said, err := json.Marshal(e.spoke())
	require.NoError(t, err)
	require.NotContains(t, string(said), "hunter2")
}

// The Secret of another owner is not taken for the cluster's.
func TestSourceSecretOfAnother(t *testing.T) {
	e := start(t)
	e.facts(map[string]string{"host": "one.example"})
	e.create(&corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: e.ns, Name: "cluster-sources." + e.ns}})
	p, bp := e.reader(nil)
	e.create(p, bp)
	e.follow("")
	e.pass()
	require.Contains(t, e.spoke().Status.Planes[0].Message, "is not the one for this SpokeCluster")
	require.Nil(t, e.cm("web"))
}

// Shared infrastructure reads sources as a cluster does.
func TestSourceOfSharedInfrastructure(t *testing.T) {
	e := start(t).onHub()
	e.facts(map[string]string{"host": "10.0.0.0/16"})
	vpc, bp := e.network("1.0.0")
	vpc.Spec.Sources = []v1beta1.ClusterPlaneSource{from("ranges", `{"name":"registry-$(context.infrastructure.labels.region)"}`)}
	vpc.Spec.Components = []common.ApplicationComponent{cm("net", `{"data":{"id":"vpc","cidr":"$(source.ranges.data.host)"}}`)}
	e.create(vpc, bp, e.shared("eu-net", nil))
	e.settle("eu-net")
	require.Equal(t, "10.0.0.0/16", e.cm("net").Data["cidr"])
	e.fact("registry-eu", map[string]string{"host": "10.1.0.0/16"})
	e.settle("eu-net")
	require.Equal(t, "10.0.0.0/16", e.cm("net").Data["cidr"])
	require.True(t, e.si("eu-net").Status.Planes[0].Sources[0].UpdateAvailable)
}

func TestSourcesProblem(t *testing.T) {
	read := func(s string) []common.ApplicationComponent {
		return []common.ApplicationComponent{cm("web", `{"data":{"x":"`+s+`"}}`)}
	}
	one := from("one", `{"name":"$(context.cluster.name)"}`)
	for name, tc := range map[string]struct {
		sources    []v1beta1.ClusterPlaneSource
		components []common.ApplicationComponent
		want       string
	}{
		"fine":        {[]v1beta1.ClusterPlaneSource{one}, read("$(source.one.data.a)"), ""},
		"shell":       {nil, read("$(source ./env.sh)"), ""},
		"not there":   {[]v1beta1.ClusterPlaneSource{one}, read("$(source.two.data.a)"), "the plane has no source two"},
		"no sources":  {nil, read("$(source.two.data.a)"), "the plane has no source two"},
		"whole":       {[]v1beta1.ClusterPlaneSource{one}, read("$(source.one)"), "$(source.<name>.<field>)"},
		"brackets":    {[]v1beta1.ClusterPlaneSource{one}, read("$(source['one'].a)"), "can't be read"},
		"CEL":         {[]v1beta1.ClusterPlaneSource{one}, read("$(source.one.a + 'b')"), "can't be read"},
		"twice":       {[]v1beta1.ClusterPlaneSource{one, one}, read("x"), "declared twice"},
		"reads none":  {[]v1beta1.ClusterPlaneSource{from("a", `{"name":"$(source.b.x)"}`)}, read("x"), "source a depends on b, which is not there"},
		"reads round": {[]v1beta1.ClusterPlaneSource{from("a", `{"name":"$(source.b.x)"}`), from("b", `{"name":"$(source.a.x)"}`)}, read("x"), "depends on itself"},
	} {
		t.Run(name, func(t *testing.T) {
			err := sourcesProblem(v1beta1.ClusterPlaneSpec{Sources: tc.sources, Components: tc.components})
			if tc.want == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorContains(t, err, tc.want)
		})
	}
}

func TestGivesAway(t *testing.T) {
	secret := []string{"eu", "hunter2hunter2"}
	require.True(t, givesAway("eu", secret))
	require.False(t, givesAway("neutral", secret), "a short value is in many outputs")
	require.True(t, givesAway("https://hunter2hunter2@x", secret))
	require.False(t, givesAway("x", nil))
}
