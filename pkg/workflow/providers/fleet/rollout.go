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
	"cmp"
	"context"
	"errors"
	"fmt"
	"time"

	"k8s.io/apimachinery/pkg/api/equality"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	oamprovidertypes "github.com/oam-dev/kubevela/pkg/workflow/providers/types"
)

// RolloutCluster is how one cluster of a rollout stands.
type RolloutCluster struct {
	Name         string `json:"name"`
	Step         string `json:"step"`
	From         string `json:"from"`
	To           string `json:"to"`
	MovedAt      string `json:"movedAt"`
	HealthySince string `json:"healthySince"`
	PutBack      bool   `json:"putBack"`
	Status       string `json:"status"`
	Message      string `json:"message"`
}

// RolloutClusters is what a step gets back of the clusters it asked about.
type RolloutClusters struct {
	Names    []string         `json:"names"`
	Clusters []RolloutCluster `json:"clusters"`
}

func stamp(t *metav1.Time) string {
	if t == nil {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

func clustersOf(of []v1beta1.ClusterRolloutCluster) RolloutClusters {
	out := RolloutClusters{Names: []string{}, Clusters: []RolloutCluster{}}
	for _, c := range of {
		out.Names = append(out.Names, c.Name)
		out.Clusters = append(out.Clusters, RolloutCluster{Name: c.Name, Step: c.Step, From: c.From, To: c.To, MovedAt: stamp(c.MovedAt),
			HealthySince: stamp(c.HealthySince), PutBack: c.PutBack, Status: string(c.Status), Message: c.Message})
	}
	return out
}

// Rollout is a ClusterRollout.
type Rollout struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	Blueprint string `json:"blueprint"`
	// Revision is empty until the rollout starts.
	Revision string `json:"revision"`
	// Blueprints are those that a rollout of others is for, each with its revision.
	Blueprints []Target `json:"blueprints"`
	Phase      string   `json:"phase"`
	Message    string   `json:"message"`
	RolloutClusters
}

// Target is a blueprint, and the revision of it that clusters are moved to.
type Target struct {
	Name     string `json:"name"`
	Revision string `json:"revision"`
}

// FoundRollout is what #GetRollout, #WaitRollout and #RunRollout return.
type FoundRollout struct {
	Rollout
	Found bool `json:"found"`
	Over  bool `json:"over"`
}

func rolloutOf(ro *v1beta1.ClusterRollout) Rollout {
	blueprint := ""
	if target := ro.Spec.TargetBlueprint; target != nil {
		blueprint = target.Name
	}
	blueprints := []Target{}
	for _, b := range ro.Status.TargetBlueprints {
		blueprints = append(blueprints, Target(b))
	}
	return Rollout{Name: ro.Name, Namespace: ro.Namespace, Blueprint: blueprint, Revision: ro.Status.TargetRevision, Blueprints: blueprints,
		Phase: string(ro.Status.Phase), Message: ro.Status.Message, RolloutClusters: clustersOf(ro.Status.Clusters)}
}

// PickVars are the parameters of #SelectClusters.
type PickVars struct {
	MatchLabels map[string]string `json:"matchLabels,omitempty"`
	MaxClusters int               `json:"maxClusters,omitempty"`
}

// MoveVars are the parameters of #MoveClusters.
type MoveVars struct {
	Clusters []string `json:"clusters"`
	Timeout  string   `json:"timeout,omitempty"`
}

// heldFor is how long a cluster may wait for what it requires where the step does not say.
const heldFor = "10m"

// GoodVars say when a moved cluster is good.
type GoodVars struct {
	Timeout    string `json:"timeout"`
	HealthyFor string `json:"healthyFor,omitempty"`
}

// WaitVars are the parameters of #WaitClusters.
type WaitVars struct {
	Clusters []string `json:"clusters,omitempty"`
	GoodVars
}

// RollVars are the parameters of #RollClusters.
type RollVars struct {
	PickVars
	GoodVars
	BatchSize int `json:"batchSize,omitempty"`
}

// UndoVars are the parameters of #UndoRollout.
type UndoVars struct {
	Clusters []string `json:"clusters,omitempty"`
	Timeout  string   `json:"timeout"`
}

// errGiven is something the step gave that waiting does not mend.
type errGiven struct{ error }

func (p PickVars) pick() oamprovidertypes.RolloutPick {
	return oamprovidertypes.RolloutPick{MatchLabels: p.MatchLabels, MaxClusters: p.MaxClusters}
}

func duration(name, given string, least time.Duration) (time.Duration, error) {
	d, err := time.ParseDuration(given)
	if err != nil || d < least {
		return 0, errGiven{fmt.Errorf("%s %q is not a duration such as 10m", name, given)}
	}
	return d, nil
}

func (g GoodVars) good() (oamprovidertypes.RolloutGood, error) {
	timeout, err := duration("timeout", g.Timeout, 1)
	if err != nil || g.HealthyFor == "" {
		return oamprovidertypes.RolloutGood{Timeout: timeout}, err
	}
	healthyFor, err := duration("healthyFor", g.HealthyFor, 0)
	return oamprovidertypes.RolloutGood{Timeout: timeout, HealthyFor: healthyFor}, err
}

// within calls ask with the running rollout, for a step of one.
func within[T any](ctx context.Context, params *oamprovidertypes.Params[T], do string, ask func(ro oamprovidertypes.ClusterRollout, step string) (oamprovidertypes.RolloutClusters, error)) (*oamprovidertypes.Returns[RolloutClusters], error) {
	step := callerOf(ctx, params.RuntimeParams, do).step
	switch {
	case params.ClusterRollout == nil:
		return nil, fmt.Errorf("vela/fleet.%s works in a step of a ClusterRollout only", do)
	case step == "":
		return nil, fmt.Errorf("vela/fleet.%s: the step has no name", do)
	}
	got, err := ask(params.ClusterRollout, step)
	var given errGiven
	if errors.As(err, &given) {
		got, err = oamprovidertypes.RolloutClusters{Outcome: failed("%s", given.error)}, nil
	}
	return returns(params, got.Outcome, clustersOf(got.Clusters), err)
}

// CurrentRollout is the rollout that the step is of.
func CurrentRollout(_ context.Context, params *oamprovidertypes.Params[struct{}]) (*oamprovidertypes.Returns[Rollout], error) {
	if params.ClusterRollout == nil {
		return nil, fmt.Errorf("vela/fleet.#CurrentRollout works in a step of a ClusterRollout only")
	}
	return &oamprovidertypes.Returns[Rollout]{Returns: rolloutOf(params.ClusterRollout.Current())}, nil
}

// SelectClusters takes clusters of the rollout for the step.
func SelectClusters(ctx context.Context, params *oamprovidertypes.Params[PickVars]) (*oamprovidertypes.Returns[RolloutClusters], error) {
	return within(ctx, params, "#SelectClusters", func(ro oamprovidertypes.ClusterRollout, step string) (oamprovidertypes.RolloutClusters, error) {
		return ro.Select(step, params.Params.pick())
	})
}

// MoveClusters assigns the rollout's revision to clusters of it.
func MoveClusters(ctx context.Context, params *oamprovidertypes.Params[MoveVars]) (*oamprovidertypes.Returns[RolloutClusters], error) {
	return within(ctx, params, "#MoveClusters", func(ro oamprovidertypes.ClusterRollout, step string) (oamprovidertypes.RolloutClusters, error) {
		timeout, err := duration("timeout", cmp.Or(params.Params.Timeout, heldFor), 1)
		if err != nil {
			return oamprovidertypes.RolloutClusters{}, err
		}
		return ro.Move(step, params.Params.Clusters, timeout)
	})
}

// WaitClusters has the step wait until moved clusters are healthy.
func WaitClusters(ctx context.Context, params *oamprovidertypes.Params[WaitVars]) (*oamprovidertypes.Returns[RolloutClusters], error) {
	return within(ctx, params, "#WaitClusters", func(ro oamprovidertypes.ClusterRollout, _ string) (oamprovidertypes.RolloutClusters, error) {
		good, err := params.Params.good()
		if err != nil {
			return oamprovidertypes.RolloutClusters{}, err
		}
		return ro.Wait(params.Params.Clusters, good)
	})
}

// RollClusters selects clusters, moves them and waits, some at a time.
func RollClusters(ctx context.Context, params *oamprovidertypes.Params[RollVars]) (*oamprovidertypes.Returns[RolloutClusters], error) {
	return within(ctx, params, "#RollClusters", func(ro oamprovidertypes.ClusterRollout, step string) (oamprovidertypes.RolloutClusters, error) {
		good, err := params.Params.good()
		if err != nil {
			return oamprovidertypes.RolloutClusters{}, err
		}
		return ro.Roll(step, params.Params.pick(), params.Params.BatchSize, good)
	})
}

// UndoRollout puts back clusters that were moved, and has the step wait until they are healthy.
func UndoRollout(ctx context.Context, params *oamprovidertypes.Params[UndoVars]) (*oamprovidertypes.Returns[RolloutClusters], error) {
	return within(ctx, params, "#UndoRollout", func(ro oamprovidertypes.ClusterRollout, step string) (oamprovidertypes.RolloutClusters, error) {
		timeout, err := duration("timeout", params.Params.Timeout, 1)
		if err != nil {
			return oamprovidertypes.RolloutClusters{}, err
		}
		return ro.Undo(step, params.Params.Clusters, timeout)
	})
}

// StartVars are the parameters of #StartRollout and #RunRollout.
type StartVars struct {
	// Name is of the ClusterRollout. Without one it is made of the workflow's and the run of the step.
	Name        string            `json:"name,omitempty"`
	Namespace   string            `json:"namespace,omitempty"`
	Blueprint   string            `json:"blueprint"`
	Revision    string            `json:"revision,omitempty"`
	Strategy    string            `json:"strategy,omitempty"`
	MatchLabels map[string]string `json:"matchLabels,omitempty"`
	// BreakRequirements is spec.breakRequirements of the ClusterRollout.
	BreakRequirements bool `json:"breakRequirements,omitempty"`
}

// starts is start or, in a step of a ClusterRollout, has that one start the rollout as its own.
func starts(ctx context.Context, params *oamprovidertypes.Params[StartVars], do string) (*v1beta1.ClusterRollout, outcome, error) {
	c, v := callerOf(ctx, params.RuntimeParams, do), params.Params
	switch {
	case params.ClusterRollout == nil:
		return c.start(ctx, v)
	case c.step == "":
		return nil, outcome{}, fmt.Errorf("%s: the step has no name", c.do)
	case v.Namespace != "" && v.Namespace != c.namespace:
		return nil, failed("a ClusterRollout starts others in its own namespace"), nil
	}
	return params.ClusterRollout.Start(c.step, oamprovidertypes.RolloutStart{Name: v.Name, Blueprint: v.Blueprint, Revision: v.Revision, Strategy: v.Strategy,
		MatchLabels: v.MatchLabels, BreakRequirements: v.BreakRequirements})
}

// start creates the rollout that v asks for, or finds the one that this call of the step created. It returns nil and says why
// where it cannot.
func (c *caller) start(ctx context.Context, v StartVars) (*v1beta1.ClusterRollout, outcome, error) {
	ns, err := c.in(v.Namespace)
	if err != nil {
		return nil, outcome{}, err
	}
	name := v.Name
	if name == "" {
		if c.name == "" || c.session == "" {
			return nil, outcome{}, fmt.Errorf("%s: name is required outside a workflow", c.do)
		}
		name = c.name[:min(len(c.name), 200)] + "-" + c.session
	}
	if v.Blueprint == "" {
		return nil, failed("blueprint is required"), nil
	}
	if err := c.may(ctx, kindRollout, ns, name); err != nil {
		return nil, outcome{}, err
	}
	want := &v1beta1.ClusterRollout{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name}, Spec: v1beta1.ClusterRolloutSpec{
		TargetBlueprint: &v1beta1.ClusterRolloutTarget{Name: v.Blueprint, Revision: v.Revision}, BreakRequirements: v.BreakRequirements}}
	if v.Strategy != "" {
		want.Spec.StrategyRef = &v1beta1.ClusterRolloutStrategyReference{Name: v.Strategy}
	}
	if len(v.MatchLabels) > 0 {
		want.Spec.ClusterSelector = &metav1.LabelSelector{MatchLabels: v.MatchLabels}
	}
	ro := &v1beta1.ClusterRollout{}
	found, err := c.get(ctx, kindRollout, ns, name, ro)
	if err != nil {
		return nil, outcome{}, err
	}
	if !found {
		if c.recall(kindRollout, ns, name) != "" {
			return nil, failed("ClusterRollout %s was deleted", name), nil
		}
		ro = want.DeepCopy()
		if err := c.Create(ctx, ro); kerrors.IsAlreadyExists(err) {
			return nil, outcome{Waiting: true, Message: "ClusterRollout " + name + " was just created"}, nil
		} else if err != nil {
			return nil, outcome{}, fmt.Errorf("%s: %w", c.do, err)
		}
	}
	is := ro.Spec.DeepCopy()
	is.Invoker, is.Paused = nil, false
	if !equality.Semantic.DeepEqual(is, &want.Spec) {
		return nil, failed("ClusterRollout %s is there already, and rolls out something else: give this one another name", name), nil
	}
	c.keep(name, kindRollout, ns, name)
	return ro, outcome{Message: "ClusterRollout " + name + " started"}, nil
}

// StartRollout creates a ClusterRollout.
func StartRollout(ctx context.Context, params *oamprovidertypes.Params[StartVars]) (*oamprovidertypes.Returns[Named], error) {
	ro, got, err := starts(ctx, params, "#StartRollout")
	out := Named{Namespace: callerOf(ctx, params.RuntimeParams, "#StartRollout").namespace}
	if ro != nil {
		out = Named{Name: ro.Name, Namespace: ro.Namespace}
	}
	return returns(params, got, out, err)
}

// GetRollout reads a ClusterRollout.
func GetRollout(ctx context.Context, params *oamprovidertypes.Params[Named]) (*oamprovidertypes.Returns[FoundRollout], error) {
	out, err := callerOf(ctx, params.RuntimeParams, "#GetRollout").rollout(ctx, params.ClusterRollout, params.Params)
	if err != nil {
		return nil, err
	}
	return &oamprovidertypes.Returns[FoundRollout]{Returns: out}, nil
}

// rollout reads what. The steps of a rollout need no Role to read those that it started: of says how they stand.
func (c *caller) rollout(ctx context.Context, of oamprovidertypes.ClusterRollout, what Named) (FoundRollout, error) {
	ns, err := c.in(what.Namespace)
	if err != nil {
		return FoundRollout{}, err
	}
	if of != nil && ns == c.namespace {
		if ro, err := of.Started(what.Name); err != nil {
			return FoundRollout{}, err
		} else if ro != nil {
			return FoundRollout{Rollout: rolloutOf(ro), Found: true, Over: ro.Over()}, nil
		}
		if notStarted(of, what) {
			return FoundRollout{Rollout: rolloutOf(&v1beta1.ClusterRollout{})}, nil
		}
	}
	ro := &v1beta1.ClusterRollout{}
	found, err := c.get(ctx, kindRollout, ns, what.Name, ro)
	if err != nil {
		return FoundRollout{}, err
	}
	ro.Name, ro.Namespace = what.Name, ns
	return FoundRollout{Rollout: rolloutOf(ro), Found: found, Over: ro.Over()}, nil
}

// notStarted reports whether what is the empty name that #StartRollout returns where the running rollout is not for the
// blueprint.
func notStarted(of oamprovidertypes.ClusterRollout, what Named) bool {
	return of != nil && what.Name == "" && len(of.Current().Status.TargetBlueprints) > 0
}

// ends is what ro makes of a step that waits for it.
func (ro FoundRollout) ends() outcome {
	says := "ClusterRollout " + ro.Name + " is " + ro.Phase
	if ro.Phase == "" {
		says += string(v1beta1.RolloutPending)
	}
	if ro.Message != "" {
		says += ": " + ro.Message
	}
	switch {
	case !ro.Found:
		return failed("there is no ClusterRollout %s in %s", ro.Name, ro.Namespace)
	case !ro.Over:
		return outcome{Waiting: true, Message: says}
	}
	return outcome{Failed: ro.Phase != string(v1beta1.RolloutSucceeded), Message: says}
}

// WaitRollout has the step wait until a ClusterRollout is over, and fail where that did.
func WaitRollout(ctx context.Context, params *oamprovidertypes.Params[Named]) (*oamprovidertypes.Returns[FoundRollout], error) {
	out, err := callerOf(ctx, params.RuntimeParams, "#WaitRollout").rollout(ctx, params.ClusterRollout, params.Params)
	if err == nil && notStarted(params.ClusterRollout, params.Params) {
		// The step says already why there is nothing to wait for.
		return &oamprovidertypes.Returns[FoundRollout]{Returns: out}, nil
	}
	return returns(params, out.ends(), out, err)
}

// RunRollout creates a ClusterRollout, and has the step wait until it is over.
func RunRollout(ctx context.Context, params *oamprovidertypes.Params[StartVars]) (*oamprovidertypes.Returns[FoundRollout], error) {
	ro, got, err := starts(ctx, params, "#RunRollout")
	if ro == nil {
		return returns(params, got, FoundRollout{Rollout: rolloutOf(&v1beta1.ClusterRollout{})}, err)
	}
	out := FoundRollout{Rollout: rolloutOf(ro), Found: true, Over: ro.Over()}
	return returns(params, out.ends(), out, nil)
}
