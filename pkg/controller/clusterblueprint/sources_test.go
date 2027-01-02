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
	"io"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	wfv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/workflow/operation"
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

// A changed value waits for another version of the plane: one of the blueprint alone leaves the plane as it is. A cluster put
// back on the version before reads what there is now.
func TestSourceValueWaitsForThePlane(t *testing.T) {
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

	e.fact("registry-eu", map[string]string{"host": "two.example"})
	e.pass()
	require.Equal(t, "one.example/web", e.cm("web").Data["image"])
	require.Equal(t, "app=Healthy@v1.0.0", e.phases())
	require.True(t, e.planeSources()[0].UpdateAvailable)
	e.r.Deliverer.(*eager).patient = true
	e.pass()
	version := e.spoke().ResourceVersion
	e.pass()
	require.Equal(t, version, e.spoke().ResourceVersion, "nothing more to say")
	e.r.Deliverer.(*eager).patient = false

	// A field that nothing reads does not matter.
	e.fact("registry-eu", map[string]string{"host": "one.example", "other": "x"})
	e.pass()
	require.False(t, e.planeSources()[0].UpdateAvailable)
	e.fact("registry-eu", map[string]string{"host": "two.example"})

	// Another version of the blueprint, with the plane as it was, does not run it.
	ran := e.running("app").State().Version
	e.republish(bp, v1alpha1.AnnotationBlueprintVersion, "1.0.1", func() {})
	e.follow("std-v1.0.1")
	e.pass()
	e.pass()
	require.Equal(t, "app=Healthy@v1.0.0", e.phases())
	require.Equal(t, ran, e.running("app").State().Version)
	require.Equal(t, "one.example/web", e.cm("web").Data["image"])
	require.True(t, e.planeSources()[0].UpdateAvailable)

	// Another version of the plane does, with nothing else about it changed.
	e.republish(p, v1alpha1.AnnotationPlaneVersion, "1.0.1", func() {})
	e.republish(bp, v1alpha1.AnnotationBlueprintVersion, "1.0.2", func() {})
	e.pass()
	require.Equal(t, "one.example/web", e.cm("web").Data["image"], "it is not on it yet")
	e.follow("std-v1.0.2")
	e.pass()
	e.pass()
	require.Equal(t, "two.example/web", e.cm("web").Data["image"])
	e.pass()
	require.False(t, e.planeSources()[0].UpdateAvailable)

	e.fact("registry-eu", map[string]string{"host": "three.example"})
	e.follow("std-v1.0.1")
	e.pass()
	require.Equal(t, "three.example/web", e.cm("web").Data["image"])
}

// Running the plane again takes the value, with nothing else changed.
func TestSourceTakenByARestart(t *testing.T) {
	e := start(t)
	e.facts(map[string]string{"host": "one.example"})
	p, bp := e.reader(nil)
	e.create(p, bp)
	e.follow("")
	e.pass()
	e.fact("registry-eu", map[string]string{"host": "two.example"})
	e.pass()
	require.True(t, e.planeSources()[0].UpdateAvailable)
	app := e.app("app")
	require.NoError(t, operation.NewApplicationWorkflowOperator(e.running("app"), io.Discard, app).Restart(context.Background()))
	e.pass()
	require.Equal(t, "two.example/web", e.cm("web").Data["image"])
	e.pass()
	require.False(t, e.planeSources()[0].UpdateAvailable)
}

// A held value waits, whether or not the component that reads it reads an automatic one too.
func TestSourceHeldBesideAnAutomaticOne(t *testing.T) {
	e := start(t)
	e.facts(map[string]string{"host": "one.example"})
	e.fact("notice", map[string]string{"text": "a"})
	p, bp := e.reader(func(p *v1beta1.ClusterPlane) {
		auto := from("notice", `{"name":"notice"}`)
		auto.AutoUpdate = true
		p.Spec.Sources = append(p.Spec.Sources, auto)
		p.Spec.Components = []common.ApplicationComponent{cm("web", `{"data":{"image":"$(source.registry.data.host)","text":"$(source.notice.data.text)"}}`)}
	})
	e.create(p, bp)
	e.follow("")
	e.pass()
	e.fact("registry-eu", map[string]string{"host": "two.example"})
	e.pass()
	require.Equal(t, "one.example", e.cm("web").Data["image"])
	require.True(t, e.planeSources()[1].UpdateAvailable)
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
			require.Equal(t, "app=Failed@v1.0.0", e.phases())
			require.Contains(t, e.spoke().Status.Planes[0].Message, `"source.registry.data.host": no such key: host`)
			require.Nil(t, e.cm("web"))

			e.fact("registry-eu", map[string]string{"host": "one.example"})
			e.pass()
			require.Equal(t, "one.example/web", e.cm("web").Data["image"])
			require.NoError(t, admin.Delete(context.Background(), e.cm("registry-eu")))
			e.pass()
			require.Equal(t, "app=Healthy@v1.0.0", e.phases())
			require.Equal(t, "one.example/web", e.cm("web").Data["image"])
			require.Contains(t, e.planeSources()[0].Message, "not found")
			require.NotContains(t, e.planeSources()[0].Message, "function call")
			require.False(t, e.planeSources()[0].UpdateAvailable)
		})
	}
}

// A source asked with something else is another read, at once, as any other change to what a plane reads is.
func TestSourceAskedAnew(t *testing.T) {
	e := start(t)
	e.facts(map[string]string{"host": "eu.example"})
	e.fact("registry-us", map[string]string{"host": "us.example"})
	e.create(planeOf(e.reader(nil)), e.blueprint("1.0.0", in("app", "")))
	e.follow("")
	e.pass()
	e.change(func(sc *v1beta1.SpokeCluster) { sc.Labels["region"] = "us" })
	e.pass()
	require.Equal(t, "us.example/web", e.cm("web").Data["image"])
}

func planeOf(p *v1beta1.ClusterPlane, _ *v1beta1.ClusterBlueprint) *v1beta1.ClusterPlane { return p }

// A source reads another, and a value is never read as an expression itself.
func TestSourceChain(t *testing.T) {
	e := start(t)
	e.facts(map[string]string{"next": "facts-b", "bad": "$(source.first.data.next)"})
	e.fact("facts-b", map[string]string{"host": "b.example", "text": "$(context.cluster.name)", "with-hyphen": "x"})
	p, bp := e.reader(func(p *v1beta1.ClusterPlane) {
		p.Spec.Sources = []v1beta1.ClusterPlaneSource{from("second", `{"name":"$(source.first.data.next)"}`), from("first", `{"name":"registry-eu"}`)}
		p.Spec.Components = []common.ApplicationComponent{cm("web", `{"data":{"image":"$(source.second.data.host)","text":"$(source.second.data.text)","more":"$(source.second.data.with-hyphen)"}}`)}
	})
	e.create(p, bp)
	e.follow("")
	e.pass()
	require.Equal(t, map[string]string{"image": "b.example", "text": "$(context.cluster.name)", "more": "x"}, e.cm("web").Data, e.spoke().Status.Planes)

	require.ErrorContains(t, e.Create(context.Background(), planeOf(e.reader(func(p *v1beta1.ClusterPlane) { p.Name, p.Spec.Sources[0].Name = "hyphen", "a-b" }))), "spec.sources[0].name")

	e.republish(p, v1alpha1.AnnotationPlaneVersion, "1.0.1", func() { p.Spec.Sources[0].Properties = raw(`{"name":"$(source.first.data.bad)"}`) })
	e.pass()
	e.republish(bp, v1alpha1.AnnotationBlueprintVersion, "1.0.1", func() {})
	e.pass()
	e.follow("std-v1.0.1")
	e.pass()
	require.Contains(t, e.spoke().Status.Planes[0].Message, "$(source.first.data.next)\" not found", "what a source gives is never read as an expression")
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

	// A new one is said to be there, and no more than that.
	e.fact("registry-eu", map[string]string{"host": "one.example", "token": "swordfish"})
	e.pass()
	require.True(t, e.planeSources()[0].UpdateAvailable)
	said, err = json.Marshal(e.spoke())
	require.NoError(t, err)
	require.NotContains(t, string(said), "swordfish")
	require.NotContains(t, string(said), "hunter2")
}

// An output shows nothing that was read of a sensitive field, however it was read.
func TestSourceSensitiveRoundabout(t *testing.T) {
	for name, tc := range map[string]struct {
		web  string
		more func(s *v1beta1.ClusterPlaneSpec)
		want string
	}{
		"a-parameter-in-it":    {web: "$(string($(parameter.of)))"},
		"a-parameter-is-it":    {web: "$($(parameter.of))"},
		"a-parameter-names-it": {web: "$(component['$(parameter.name)'].output.data.t)"},
		"through-a-component":  {web: "$(component.first.output.data.t)"},
		"through-two":          {web: "$(string(component.second.output.data.t))"},
		"by-an-input": {web: "y", more: func(s *v1beta1.ClusterPlaneSpec) {
			s.Components[1].Outputs = wfv1alpha1.StepOutputs{{Name: "t", ValueFrom: "output.data.t"}}
			s.Components[0].Inputs = wfv1alpha1.StepInputs{{From: "t", ParameterKey: "data.x"}}
		}},
		"of-a-component-without-it": {web: "$(component.plain.output.data.t)", want: "one.example"},
	} {
		t.Run(name, func(t *testing.T) {
			e := start(t)
			e.facts(map[string]string{"host": "one.example", "token": "hunter2hunter2"})
			p, bp := e.reader(func(p *v1beta1.ClusterPlane) {
				p.Spec.Parameter = "of: *\"source.registry.token\" | string\nname: *\"first\" | string"
				p.Spec.Components = []common.ApplicationComponent{
					cm("web", `{"data":{"x":"`+tc.web+`"}}`),
					cm("first", `{"data":{"t":"$(source.registry.token)"}}`),
					cm("second", `{"data":{"t":"$(component.first.output.data.t)"}}`),
					cm("plain", `{"data":{"t":"$(source.registry.data.host)"}}`)}
				p.Spec.Outputs = []v1beta1.ClusterPlaneOutput{{Name: "x", ValueFrom: v1beta1.ClusterPlaneOutputFrom{Component: "web", FieldPath: "data.x"}}}
				if tc.more != nil {
					tc.more(&p.Spec)
				}
			})
			e.create(p, bp)
			e.follow("")
			e.pass()
			e.pass()
			require.NotNil(t, e.cm("web"), e.spoke().Status.Planes)
			st := e.spoke().Status.Planes[0]
			if tc.want != "" {
				require.Equal(t, map[string]string{"x": tc.want}, st.Outputs, st.Message)
				return
			}
			require.Equal(t, "hunter2hunter2", e.cm("web").Data["x"])
			require.Empty(t, st.Outputs)
			require.Contains(t, st.Message, "output x: it would show a sensitive value")
			said, err := json.Marshal(e.spoke())
			require.NoError(t, err)
			require.NotContains(t, string(said), "hunter2")
		})
	}
}

// Shared infrastructure reads sources as a cluster does.
func TestSourceOfSharedInfrastructure(t *testing.T) {
	e := start(t).onHub()
	e.facts(map[string]string{"host": "10.0.0.0/16"})
	e.create(e.shared("eu-net", func(si *v1beta1.SharedInfrastructure) {
		si.Spec.Plane.Sources = []v1beta1.ClusterPlaneSource{from("ranges", `{"name":"registry-$(context.infrastructure.labels.region)"}`)}
		si.Spec.Plane.Components = []common.ApplicationComponent{cm("net", `{"data":{"id":"vpc","cidr":"$(source.ranges.data.host)"}}`)}
	}))
	e.settle("eu-net")
	require.Equal(t, "10.0.0.0/16", e.cm("net").Data["cidr"])
	e.fact("registry-eu", map[string]string{"host": "10.1.0.0/16"})
	e.settle("eu-net")
	require.Equal(t, "10.0.0.0/16", e.cm("net").Data["cidr"])
	require.True(t, e.si("eu-net").Status.Sources[0].UpdateAvailable)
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
		"fine":         {[]v1beta1.ClusterPlaneSource{one}, read("$(source.one.data.a)"), ""},
		"shell":        {nil, read("$(source ./env.sh)"), ""},
		"not there":    {[]v1beta1.ClusterPlaneSource{one}, read("$(source.two.data.a)"), "the plane has no source two"},
		"no sources":   {nil, read("$(source.two.data.a)"), "the plane has no source two"},
		"whole":        {[]v1beta1.ClusterPlaneSource{one}, read("$(source.one)"), "$(source.<name>.<field>)"},
		"brackets":     {[]v1beta1.ClusterPlaneSource{one}, read("$(source['one'].a)"), "can't be read"},
		"CEL":          {[]v1beta1.ClusterPlaneSource{one}, read("$(source.one.a + 'b')"), "can't be read"},
		"in a call":    {[]v1beta1.ClusterPlaneSource{one}, read("$(string(source.one.a))"), "$(string(source.one.a)) can't be read: write $(source.<name>.<field>)"},
		"guarded":      {[]v1beta1.ClusterPlaneSource{one}, read("$(has(source.one.a) ? 'y' : 'n')"), "can't be read"},
		"in a list":    {[]v1beta1.ClusterPlaneSource{one}, read("$([source.one][0].a)"), "can't be read"},
		"all of them":  {[]v1beta1.ClusterPlaneSource{one}, read("$({'a': source}.a)"), "can't be read"},
		"by another":   {[]v1beta1.ClusterPlaneSource{one, from("two", `{"name":"$(string(source.one.a))"}`)}, read("x"), "can't be read"},
		"beside one":   {[]v1beta1.ClusterPlaneSource{one}, read("$(source.one.a) $(string(source.one.a))"), "$(string(source.one.a)) can't be read"},
		"on two lines": {[]v1beta1.ClusterPlaneSource{one}, read(`$(source\n.one.a)`), "can't be read"},
		"text":         {nil, read("$(string(source.one.a))"), ""},
		"a file":       {[]v1beta1.ClusterPlaneSource{one}, read("$(cat source.txt)"), ""},
		"escaped":      {[]v1beta1.ClusterPlaneSource{one}, read("$$(string(source.one.a))"), ""},
		"a hyphen":     {[]v1beta1.ClusterPlaneSource{one}, read("$(source.one.with-hyphen)"), ""},
		"twice":        {[]v1beta1.ClusterPlaneSource{one, one}, read("x"), "declared twice"},
		"reads none":   {[]v1beta1.ClusterPlaneSource{from("a", `{"name":"$(source.b.x)"}`)}, read("x"), "source a depends on b, which is not there"},
		"reads round":  {[]v1beta1.ClusterPlaneSource{from("a", `{"name":"$(source.b.x)"}`), from("b", `{"name":"$(source.a.x)"}`)}, read("x"), "depends on itself"},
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

func TestSensitiveComponents(t *testing.T) {
	masks := map[string]map[string]struct{}{"one": {"token": {}, "members.key": {}}}
	for name, tc := range map[string]struct {
		reads string
		want  bool
	}{
		"the field":            {"source.one.token", true},
		"in brackets":          {"source['one']['token']", true},
		"under it":             {"source.one.token.part", true},
		"beside it":            {"source.one.tokens", false},
		"in a list":            {"source.one.members[0].key", true},
		"beside it in a list":  {"source.one.members[0].name", false},
		"one of a list":        {"source.one.members[0]", true},
		"the list":             {"source.one.members", true},
		"all of the source":    {"source.one", true},
		"every source":         {"source", true},
		"a field worked out":   {"source.one[context.name]", true},
		"another source":       {"source.two.token", false},
		"a source worked out":  {"source[context.name].token", true},
		"every component":      {"component", true},
		"what doesn't compile": {"nothing(source.two.token)", true},
		"what doesn't parse":   {"source.one.name", true},
		"nothing of a source":  {"context.name", false},
	} {
		t.Run(name, func(t *testing.T) {
			at := `{"x":"$(` + tc.reads + `)"}`
			if name == "what doesn't parse" {
				at = `{"x":"$(` + tc.reads + `"}`
			}
			got := sensitiveComponents([]common.ApplicationComponent{cm("web", at)}, masks)
			require.Equal(t, tc.want, got["web"])
			require.Empty(t, sensitiveComponents([]common.ApplicationComponent{cm("web", at)}, nil))
		})
	}

	trait := cm("web", `{}`)
	trait.Traits = []common.ApplicationTrait{{Type: "x", Properties: raw(`{"x":"$(source.one.token)"}`)}}
	require.True(t, sensitiveComponents([]common.ApplicationComponent{trait}, masks)["web"])

	// A step's output may be anything the step read.
	step := cm("web", `{}`)
	step.Inputs = wfv1alpha1.StepInputs{{From: "t", ParameterKey: "x"}}
	require.True(t, sensitiveComponents([]common.ApplicationComponent{step}, masks)["web"])
	gives := cm("plain", `{}`)
	gives.Outputs = wfv1alpha1.StepOutputs{{Name: "t", ValueFrom: "output.data.t"}}
	require.False(t, sensitiveComponents([]common.ApplicationComponent{step, gives}, masks)["web"])
}
