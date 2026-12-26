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
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"k8s.io/apiserver/pkg/authentication/user"
	"k8s.io/apiserver/pkg/endpoints/request"

	"github.com/kubevela/pkg/util/singleton"
	wfcontext "github.com/kubevela/workflow/pkg/context"
	"github.com/kubevela/workflow/pkg/cue/model"
	"github.com/kubevela/workflow/pkg/cue/process"
	wferrors "github.com/kubevela/workflow/pkg/errors"
	"github.com/kubevela/workflow/pkg/mock"
	providertypes "github.com/kubevela/workflow/pkg/providers/types"

	"github.com/oam-dev/kubevela/pkg/oam/renderscope"
	"github.com/oam-dev/kubevela/pkg/workflow/providers/fleet"
	oamprovidertypes "github.com/oam-dev/kubevela/pkg/workflow/providers/types"
)

// kept is what a workflow keeps of its steps.
type kept struct {
	wfcontext.Context
	values map[string]string
}

func (k kept) GetMutableValue(path ...string) string { return k.values[strings.Join(path, ".")] }

func (k kept) SetMutableValue(value string, path ...string) {
	k.values[strings.Join(path, ".")] = value
}

// A step that waits for a pool goes by what this controller writes of it.
func TestAStepReplacesAMemberAndScales(t *testing.T) {
	w := newWorld(t, nil)
	singleton.KubeClient.Set(w.Client)
	w.turn(8)
	ctx := request.WithUser(renderscope.WithAppNamespace(context.Background(), "infra"), &user.DefaultInfo{Name: "ann"})
	p := process.NewContext(process.ContextData{Namespace: "infra"})
	p.PushData(model.ContextStepSessionID, "abc")
	ctx = providertypes.WithRuntimeParams(ctx, providertypes.RuntimeParams{ProcessContext: p, WorkflowContext: kept{values: map[string]string{}}})
	web := fleet.Named{Name: "web", Namespace: "infra"}
	goes := w.spokes()[0].Name
	replace := func() bool {
		t.Helper()
		act := &mock.Action{}
		_, err := fleet.ReplaceMemberAndWait(ctx, &oamprovidertypes.Params[fleet.ReplaceVars]{Params: fleet.ReplaceVars{Named: web, Member: goes},
			RuntimeParams: oamprovidertypes.RuntimeParams{Action: act, KubeClient: w.Client}})
		if err != nil {
			require.Equal(t, wferrors.GenericActionError(wferrors.ActionWait), err)
		}
		return err == nil
	}
	var there []bool
	looks := 0
	for ; looks < 40 && !replace(); looks++ {
		there = append(there, w.joined(goes))
		w.turn(1)
	}
	require.Contains(t, there, false, "it waits for the one that takes its place too")
	require.Equal(t, "2 wanted, 2 there, 2 ready", w.counts())
	require.False(t, w.joined(goes))
	require.Len(t, w.spokes(), 2)

	scale := func() bool {
		t.Helper()
		_, err := fleet.ScalePoolAndWait(ctx, &oamprovidertypes.Params[fleet.ScaleVars]{Params: fleet.ScaleVars{Named: web, Replicas: 3},
			RuntimeParams: oamprovidertypes.RuntimeParams{Action: &mock.Action{}, KubeClient: w.Client}})
		if err != nil {
			require.Equal(t, wferrors.GenericActionError(wferrors.ActionWait), err)
		}
		return err == nil
	}
	for looks = 0; looks < 20 && !scale(); looks++ {
		w.turn(1)
	}
	require.Greater(t, looks, 1)
	require.Equal(t, "3 wanted, 3 there, 3 ready", w.counts())
}

// joined reports whether the member called name has its SpokeCluster.
func (w *world) joined(name string) bool {
	w.Helper()
	for _, sc := range w.spokes() {
		if sc.Name == name {
			return true
		}
	}
	return false
}
