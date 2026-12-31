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

package access

import (
	"context"
	"errors"
	"testing"

	"cuelang.org/go/cue"
	"github.com/stretchr/testify/require"

	"github.com/kubevela/pkg/cue/cuex"
	cuexruntime "github.com/kubevela/pkg/cue/cuex/runtime"
	"github.com/kubevela/pkg/util/runtime"
	"github.com/kubevela/workflow/pkg/tasks/custom"
	"github.com/kubevela/workflow/pkg/types"

	oamprovidertypes "github.com/oam-dev/kubevela/pkg/workflow/providers/types"
)

// step notes how a step ended.
type step struct {
	types.Action
	failed []string
}

func (s *step) Fail(message string) { s.failed = append(s.failed, message) }

// compile runs template as a step's, and reports how often it got to its mark.#Now.
func compile(t *testing.T, may oamprovidertypes.Access, template string) (cue.Value, *step, int, error) {
	t.Helper()
	marks := 0
	mark := cuexruntime.GenericProviderFn[struct{}, struct{}](func(context.Context, *struct{}) (*struct{}, error) {
		marks++
		return &struct{}{}, nil
	})
	c := cuex.NewCompilerWithInternalPackages(
		runtime.Must(cuexruntime.NewInternalPackage(ProviderName, GetTemplate(), GetProviders())),
		runtime.Must(cuexruntime.NewInternalPackage("mark", `#Now: {#do: "now", #provider: "mark"}`, map[string]cuexruntime.ProviderFn{"now": mark})))
	s := &step{}
	ctx := oamprovidertypes.WithRuntimeParams(context.Background(), oamprovidertypes.RuntimeParams{Action: s, Access: may})
	v, err := c.CompileString(ctx, "import (\n\"vela/access\"\n\"vela/mark\"\n)\n"+template)
	return v, s, marks, err
}

func TestAStepAsksWhatItsRunnerMayDo(t *testing.T) {
	const no = "ann may not operate on cluster west for team"
	for name, c := range map[string]struct {
		call string
		want oamprovidertypes.AccessTo
	}{
		"a cluster":               {`access.#Cluster & {$params: {name: "west"`, oamprovidertypes.AccessTo{Kind: oamprovidertypes.AccessToCluster, Name: "west"}},
		"an Application":          {`access.#Application & {$params: {name: "shop"`, oamprovidertypes.AccessTo{Kind: oamprovidertypes.AccessToApplication, Name: "shop"}},
		"a template of the hub's": {`access.#OperationTemplate & {$params: {name: "backup"`, oamprovidertypes.AccessTo{Kind: oamprovidertypes.AccessToOperationTemplate, Namespace: "vela-system", Name: "backup"}},
		"a template of their own": {`access.#OperationTemplate & {$params: {name: "backup", namespace: "team"`, oamprovidertypes.AccessTo{Kind: oamprovidertypes.AccessToOperationTemplate, Namespace: "team", Name: "backup"}},
	} {
		t.Run(name, func(t *testing.T) {
			var asked []oamprovidertypes.AccessTo
			answer := func(refusal string) oamprovidertypes.Access {
				asked = nil
				return func(what oamprovidertypes.AccessTo) (string, error) {
					asked = append(asked, what)
					return refusal, nil
				}
			}

			v, s, marks, err := compile(t, answer(""), "may: "+c.call+"}}\nthen: mark.#Now")
			require.NoError(t, err)
			require.Equal(t, []oamprovidertypes.AccessTo{c.want}, asked)
			allowed, err := v.LookupPath(cue.ParsePath("may.$returns.allowed")).Bool()
			require.NoError(t, err)
			require.True(t, allowed)
			require.Empty(t, s.failed)
			require.Equal(t, 1, marks)

			_, s, marks, err = compile(t, answer(no), "may: "+c.call+"}}\nthen: mark.#Now")
			require.Equal(t, []string{no}, s.failed)
			require.NoError(t, custom.ResolveActionBreak(err), "the engine takes it as the step's own ending, not an error to try again")
			require.Zero(t, marks, "nothing after it runs")

			v, s, marks, err = compile(t, answer(no), "may: "+c.call+", optional: true}}\nif may.$returns.allowed {then: mark.#Now}\nif !may.$returns.allowed {why: may.$returns.reason}")
			require.NoError(t, err)
			require.Empty(t, s.failed)
			require.Zero(t, marks)
			why, err := v.LookupPath(cue.ParsePath("why")).String()
			require.NoError(t, err)
			require.Equal(t, no, why)
		})
	}
}

func TestNotBeingAbleToAskHasTheStepRunAgain(t *testing.T) {
	away := errors.New("away")
	for _, optional := range []string{"false", "true"} {
		_, s, marks, err := compile(t, func(oamprovidertypes.AccessTo) (string, error) { return "", away },
			`may: access.#Cluster & {$params: {name: "west", optional: `+optional+"}}\nthen: mark.#Now")
		require.ErrorContains(t, err, "away")
		require.Empty(t, s.failed)
		require.Zero(t, marks)
	}
}

func TestAskingTakesAnOperation(t *testing.T) {
	_, s, marks, err := compile(t, nil, `may: access.#Cluster & {$params: {name: "west", optional: true}}`+"\nthen: mark.#Now")
	require.Equal(t, []string{"vela/access works in a step of an Operation only"}, s.failed)
	require.NoError(t, custom.ResolveActionBreak(err))
	require.Zero(t, marks)
}

func TestAskingAboutNothingOrNobodyElse(t *testing.T) {
	for _, params := range []string{`{name: ""}`, `{}`, `{name: "west", user: "bob"}`} {
		v, _, marks, err := compile(t, func(oamprovidertypes.AccessTo) (string, error) {
			t.Error("asked", params)
			return "", nil
		}, "may: access.#Cluster & {$params: "+params+"}\nthen: mark.#Now")
		require.Error(t, errors.Join(err, v.Err()), params)
		require.Zero(t, marks, "%s: nothing after it runs", params)
	}
}
