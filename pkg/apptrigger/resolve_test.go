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

package apptrigger

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/sources"
)

const chartFromSource = `{"registry":"charts","chart":"$(source.cfg.chart)"}`

func TestATriggerWaitsUntilItsPropertiesResolve(t *testing.T) {
	a := app(registrySource("helm-repository", chartFromSource))

	b := Build(context.Background(), a, withSources(t), noop, Resolutions{"new-release": {For: []byte(chartFromSource), Waiting: "waiting for source cfg"}})
	require.Empty(t, b.Refused)
	require.Empty(t, b.Triggers, "a trigger does not run on properties it has not resolved")
	require.Equal(t, "waiting for source cfg", Status(a, nil, b)[0].Message)
}

func TestATriggerRunsOnItsResolvedProperties(t *testing.T) {
	a := app(registrySource("helm-repository", chartFromSource))
	res := Resolutions{"new-release": {
		For:        []byte(chartFromSource),
		Properties: &runtime.RawExtension{Raw: []byte(`{"registry":"charts","chart":"redis"}`)},
	}}

	b := Build(context.Background(), a, withSources(t), noop, res)
	require.Empty(t, b.Refused)
	require.Len(t, b.Triggers, 1)
	require.Equal(t, `helm-repository|shop|{"chart":"redis","registry":"charts"}`, b.Triggers[0].Source.Poll.Target.Key())

	// Resolved properties are checked as written ones are.
	res["new-release"] = Resolution{For: []byte(chartFromSource), Properties: &runtime.RawExtension{Raw: []byte(`{"registry":"charts"}`)}}
	b = Build(context.Background(), a, withSources(t), noop, res)
	require.Contains(t, b.Refused[0].Error(), "chart is required")
}

func TestAResolutionOfOtherPropertiesIsNotUsed(t *testing.T) {
	a := app(registrySource("helm-repository", chartFromSource))
	res := Resolutions{"new-release": {
		For:        []byte(`{"registry":"charts","chart":"$(source.old.chart)"}`),
		Properties: &runtime.RawExtension{Raw: []byte(`{"registry":"charts","chart":"redis"}`)},
	}}

	b := Build(context.Background(), a, withSources(t), noop, res)
	require.Empty(t, b.Triggers, "properties edited since they resolved wait for the next resolve")
	require.Contains(t, b.Waiting[0], "waiting")
}

func TestAWaitingTriggerKeepsWhatItFound(t *testing.T) {
	a := app(registrySource("helm-repository", chartFromSource))
	a.Status.Triggers = []common.ApplicationTriggerStatus{{Name: "new-release", Observed: map[string]string{"version": "1.0.0"}}}

	b := Build(context.Background(), a, withSources(t), noop, Resolutions{"new-release": {Waiting: "waiting"}})
	require.Equal(t, map[string]string{"version": "1.0.0"}, Status(a, nil, b)[0].Observed)
}

func TestValidateSourceReads(t *testing.T) {
	src := func(name, props string) v1beta1.ApplicationSource {
		return v1beta1.ApplicationSource{Name: name, Type: "configmap", Properties: &runtime.RawExtension{Raw: []byte(props)}}
	}
	named := func(name, props string) v1beta1.ApplicationTrigger {
		at := registrySource("helm-repository", props)
		at.Name = name
		return at
	}
	cases := map[string]struct {
		triggers []v1beta1.ApplicationTrigger
		sources  []v1beta1.ApplicationSource
		want     string
	}{
		"reads a source": {
			triggers: []v1beta1.ApplicationTrigger{named("a", chartFromSource)},
			sources:  []v1beta1.ApplicationSource{src("cfg", `{"name":"x"}`)},
		},
		"reads a source that reads another trigger": {
			triggers: []v1beta1.ApplicationTrigger{
				named("a", chartFromSource),
				named("b", `{"registry":"charts","chart":"redis"}`),
			},
			sources: []v1beta1.ApplicationSource{src("cfg", `{"name":"$(triggers.b.version)"}`)},
		},
		"reads triggers": {
			triggers: []v1beta1.ApplicationTrigger{named("a", `{"registry":"charts","chart":"$(triggers.b.chart)"}`)},
			want:     "cannot read triggers",
		},
		"reads a source that reads it back": {
			triggers: []v1beta1.ApplicationTrigger{named("a", chartFromSource)},
			sources:  []v1beta1.ApplicationSource{src("cfg", `{"name":"$(triggers.a.version)"}`)},
			want:     "(a -> a)",
		},
		"reads it back through a chained source": {
			triggers: []v1beta1.ApplicationTrigger{named("a", chartFromSource)},
			sources: []v1beta1.ApplicationSource{
				src("base", `{"name":"$(triggers.a.version)"}`),
				src("cfg", `{"name":"$(source.base.data.name)"}`),
			},
			want: "(a -> a)",
		},
		"reads it back through another trigger": {
			triggers: []v1beta1.ApplicationTrigger{
				named("a", chartFromSource),
				named("b", `{"registry":"charts","chart":"$(source.other.chart)"}`),
			},
			sources: []v1beta1.ApplicationSource{
				src("cfg", `{"name":"$(triggers.b.version)"}`),
				src("other", `{"name":"$(triggers.a.version)"}`),
			},
			want: "(a -> b -> a)",
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			a := app(c.triggers...)
			a.Spec.Sources = c.sources
			errs := ValidateSourceReads(a, sources.RootReads)
			if c.want == "" {
				require.Empty(t, errs)
				return
			}
			require.NotEmpty(t, errs)
			require.Contains(t, errs[0].Error(), c.want)
			require.Equal(t, "spec.triggers[0].source.properties", errs[0].Field)
			require.Contains(t, RefusedSourceReads(a, sources.RootReads)[c.triggers[0].Name], c.want)
		})
	}
}
