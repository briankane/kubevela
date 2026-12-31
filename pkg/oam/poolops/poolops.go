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
// Package poolops runs the Operations that a ClusterPool has at a point in the life of a member, and says when that may
// go on.
package poolops

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	celengine "github.com/kubevela/pkg/cel"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apiserver/pkg/authentication/serviceaccount"
	"k8s.io/apiserver/pkg/authentication/user"
	"k8s.io/apiserver/pkg/endpoints/request"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/definition/celexpr"
	"github.com/oam-dev/kubevela/pkg/definition/propexpr"
	"github.com/oam-dev/kubevela/pkg/oam/clusterpool"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
	"github.com/oam-dev/kubevela/pkg/oam/fleet"
)

// Runner starts the Operations of a pool, each as its ServiceAccount.
type Runner struct {
	Client client.Client
	// Live reads past the cache, so that an Operation just started is not started again.
	Live client.Reader
}

// Has is whether pool runs anything at when.
func Has(pool *v1beta1.ClusterPool, when v1beta1.ClusterPoolOperationWhen) bool {
	return slices.ContainsFunc(pool.Spec.Operations, func(o v1beta1.ClusterPoolOperation) bool { return o.When == when })
}

// State is whether what a pool runs at a point is over.
type State struct {
	// Over is that each has succeeded or was skipped.
	Over bool
	// Failed is that one ended otherwise, and somebody has to restart or skip it.
	Failed bool
	// Says is what is waited for.
	Says string
}

// Over runs what pool has at when for sc, one after another. change tells one time from another: each has Operations of its own. What came of them is
// kept in sc's status, which is refused with a conflict where sc has changed since it was read.
func (r Runner) Over(ctx context.Context, pool *v1beta1.ClusterPool, sc *v1beta1.SpokeCluster, when v1beta1.ClusterPoolOperationWhen, change string) (State, error) {
	if !Has(pool, when) {
		return State{Over: true}, nil
	}
	if waits, err := r.earlier(ctx, sc, when, change); err != nil || waits != "" {
		return State{Says: waits}, err
	}
	for _, o := range pool.Spec.Operations {
		if o.When != when {
			continue
		}
		name, err := nameOf(sc, o, change)
		if err != nil {
			return State{}, err
		}
		if i := recorded(sc, name); i >= 0 && over(sc.Status.PoolOperations[i].Result) {
			continue
		}
		is := v1beta1.SpokeClusterPoolOperation{Operation: name, When: when, For: change, Template: o.Template}
		going, err := r.look(ctx, pool, sc, o, &is)
		if err != nil {
			return State{}, err
		}
		if going {
			return State{Over: true}, nil
		}
		if err := r.record(ctx, sc, is); err != nil {
			return State{}, err
		}
		if !over(is.Result) {
			return State{Failed: is.Result == v1beta1.PoolOperationFailed, Says: says(is)}, nil
		}
	}
	return State{Over: true}, nil
}

// BeforeUpdate runs what pool has for sc before it is changed in place to what to tells from others.
func (r Runner) BeforeUpdate(ctx context.Context, pool *v1beta1.ClusterPool, sc *v1beta1.SpokeCluster, to string) (State, error) {
	if !Has(pool, v1beta1.PoolBeforeUpdate) {
		return State{Over: true}, nil
	}
	since, is, _ := strings.Cut(sc.Annotations[v1beta1.AnnotationPoolMemberUpdating], " ")
	if since == "" || is != to {
		since = time.Now().UTC().Format(time.RFC3339Nano)
		if err := clusterpool.Annotate(ctx, r.Client, sc, v1beta1.AnnotationPoolMemberUpdating, since+" "+to); err != nil {
			return State{}, err
		}
	}
	return r.Over(ctx, pool, sc, v1beta1.PoolBeforeUpdate, since)
}

// Updated notes in sc, for the caller to write with the change or ahead of it, that it is changed in place.
func Updated(pool *v1beta1.ClusterPool, sc *v1beta1.SpokeCluster) {
	delete(sc.Annotations, v1beta1.AnnotationPoolMemberUpdated)
	if Has(pool, v1beta1.PoolAfterUpdate) {
		metav1.SetMetaDataAnnotation(&sc.ObjectMeta, v1beta1.AnnotationPoolMemberUpdated, time.Now().UTC().Format(time.RFC3339Nano))
	}
}

// AfterUpdate runs what pool has for sc, which is healthy, since it was changed in place.
func (r Runner) AfterUpdate(ctx context.Context, pool *v1beta1.ClusterPool, sc *v1beta1.SpokeCluster) (State, error) {
	since := sc.Annotations[v1beta1.AnnotationPoolMemberUpdated]
	if since == "" {
		return State{Over: true}, nil
	}
	is, err := r.Over(ctx, pool, sc, v1beta1.PoolAfterUpdate, since)
	if err != nil || !is.Over {
		return is, err
	}
	return is, r.Forget(ctx, sc)
}

// Forget has sc wait for nothing that is run before or after an update.
func (r Runner) Forget(ctx context.Context, sc *v1beta1.SpokeCluster) error {
	was := sc.DeepCopy()
	delete(sc.Annotations, v1beta1.AnnotationPoolMemberUpdating)
	delete(sc.Annotations, v1beta1.AnnotationPoolMemberUpdated)
	if len(sc.Annotations) == len(was.Annotations) {
		return nil
	}
	return client.IgnoreNotFound(clusterrequires.Patch(ctx, r.Client, sc, was, false))
}

// earlier says what of an earlier change still runs. One that failed is not waited for.
func (r Runner) earlier(ctx context.Context, sc *v1beta1.SpokeCluster, when v1beta1.ClusterPoolOperationWhen, change string) (string, error) {
	for _, was := range sc.Status.PoolOperations {
		if was.When != when || was.For == change || over(was.Result) {
			continue
		}
		op := &v2alpha1.Operation{}
		err := r.Live.Get(ctx, client.ObjectKey{Namespace: sc.Namespace, Name: was.Operation}, op)
		if client.IgnoreNotFound(err) != nil {
			return "", err
		}
		if err == nil && !op.IsTerminal() {
			return fmt.Sprintf("waiting for Operation %s, of an earlier change", was.Operation), nil
		}
	}
	return "", nil
}

// look starts the Operation of o, or sees how it stands, and puts that in is. It is true where the namespace is being
// deleted, which no Operation can be made in.
func (r Runner) look(ctx context.Context, pool *v1beta1.ClusterPool, sc *v1beta1.SpokeCluster, o v1beta1.ClusterPoolOperation, is *v1beta1.SpokeClusterPoolOperation) (bool, error) {
	refused := func(why string) (bool, error) {
		is.Result, is.Message = v1beta1.PoolOperationRefused, why
		return false, nil
	}
	as := serviceaccount.MakeUsername(sc.Namespace, o.ServiceAccountName)
	op := &v2alpha1.Operation{}
	err := r.Live.Get(ctx, client.ObjectKey{Namespace: sc.Namespace, Name: is.Operation}, op)
	if apierrors.IsNotFound(err) {
		params, err := parameters(pool, sc, o)
		if err != nil {
			return refused("its parameters: " + err.Error())
		}
		target, err := fleet.TargetIn(ctx, r.Live, sc.Namespace, o.Template, sc.Name)
		if err != nil {
			return false, err
		}
		op = &v2alpha1.Operation{
			ObjectMeta: metav1.ObjectMeta{Namespace: sc.Namespace, Name: is.Operation, Labels: map[string]string{fleet.LabelOperationPool: pool.Name, fleet.LabelOperationCluster: sc.Name}},
			Spec: v2alpha1.OperationSpec{Template: o.Template, Target: target, Clusters: []string{sc.Name}, Parameters: params,
				Pool: &v2alpha1.OperationPool{Name: pool.Name, Cluster: sc.Name, When: string(o.When), Timeout: o.Timeout}}}
		err = r.Client.Create(request.WithUser(ctx, &user.DefaultInfo{Name: as}), op)
		if err == nil || apierrors.IsAlreadyExists(err) {
			is.Result = v1beta1.PoolOperationRunning
			return false, nil
		}
		ns := &corev1.Namespace{}
		if nerr := r.Live.Get(ctx, client.ObjectKey{Name: sc.Namespace}, ns); nerr == nil && ns.DeletionTimestamp != nil {
			return true, nil
		}
		return refused(err.Error())
	}
	if err != nil {
		return false, err
	}
	if p := op.Spec.Pool; p == nil || p.Name != pool.Name || p.Cluster != sc.Name || p.When != string(o.When) || op.Spec.Template != o.Template ||
		!slices.Equal(op.Spec.Clusters, []string{sc.Name}) || op.Spec.Invoker == nil || op.Spec.Invoker.User != as {
		return refused("another Operation has its name")
	}
	switch {
	case op.Status.Skipped != nil:
		is.Result = v1beta1.PoolOperationSkipped
	case op.LetsGo():
		is.Result = v1beta1.PoolOperationSucceeded
	case op.IsTerminal():
		is.Result, is.Message = v1beta1.PoolOperationFailed, op.Status.Message
	case op.AwaitsApproval():
		is.Result, is.Message = v1beta1.PoolOperationRunning, "waiting for an approval"
	default:
		is.Result = v1beta1.PoolOperationRunning
		if sc.Status.Connection == v1beta1.ConnectionStateDisconnected {
			is.Message = "the cluster is not connected"
		}
	}
	return false, nil
}

// record keeps is in sc's status, in place of those of an earlier change.
func (r Runner) record(ctx context.Context, sc *v1beta1.SpokeCluster, is v1beta1.SpokeClusterPoolOperation) error {
	was := sc.DeepCopy()
	all := slices.DeleteFunc(slices.Clone(sc.Status.PoolOperations), func(o v1beta1.SpokeClusterPoolOperation) bool { return o.When == is.When && o.For != is.For })
	if i := slices.IndexFunc(all, func(o v1beta1.SpokeClusterPoolOperation) bool { return o.Operation == is.Operation }); i >= 0 {
		all[i] = is
	} else {
		all = append(all, is)
	}
	if equality.Semantic.DeepEqual(all, was.Status.PoolOperations) {
		return nil
	}
	sc.Status.PoolOperations = all
	if err := clusterrequires.PatchStatus(ctx, r.Client, sc, was, true); err != nil {
		sc.Status.PoolOperations = was.Status.PoolOperations
		return err
	}
	return nil
}

func recorded(sc *v1beta1.SpokeCluster, name string) int {
	return slices.IndexFunc(sc.Status.PoolOperations, func(o v1beta1.SpokeClusterPoolOperation) bool { return o.Operation == name })
}

func over(r v1beta1.PoolOperationResult) bool {
	return r == v1beta1.PoolOperationSucceeded || r == v1beta1.PoolOperationSkipped
}

// says is what a member waits for in is.
func says(is v1beta1.SpokeClusterPoolOperation) string {
	out := "waiting for Operation " + is.Operation
	switch is.Result {
	case v1beta1.PoolOperationFailed:
		out = fmt.Sprintf("Operation %s failed", is.Operation)
	case v1beta1.PoolOperationRefused:
		out = fmt.Sprintf("the Operation of template %s can't be created", is.Template)
	case v1beta1.PoolOperationRunning, v1beta1.PoolOperationSucceeded, v1beta1.PoolOperationSkipped:
	}
	if is.Message != "" {
		out += ": " + is.Message
	}
	return out
}

// nameOf is another for each cluster, change and content of o, so one that is corrected after it failed runs as it is now.
func nameOf(sc *v1beta1.SpokeCluster, o v1beta1.ClusterPoolOperation, change string) (string, error) {
	raw, err := json.Marshal(o)
	if err != nil {
		return "", err
	}
	return fleet.OperationName(sc.Name, o.Template, fmt.Sprintf("%s/%s/%s/%s", sc.UID, o.When, change, raw)), nil
}

// parameters are those of o with its expressions worked out for sc.
func parameters(pool *v1beta1.ClusterPool, sc *v1beta1.SpokeCluster, o v1beta1.ClusterPoolOperation) (*runtime.RawExtension, error) {
	if o.Parameters == nil {
		return nil, nil
	}
	labels := map[string]any{}
	for k, v := range sc.Labels {
		labels[k] = v
	}
	cluster := map[string]any{"name": sc.Name, "labels": labels}
	if i := clusterpool.Index(sc); i != nil {
		cluster["index"] = int64(*i)
	}
	out := &runtime.RawExtension{}
	if err := Evaluate(o.Parameters, map[string]any{"cluster": cluster, "pool": map[string]any{"name": pool.Name}}, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Evaluate works out the expressions in what is given, over context, into out.
func Evaluate(given any, over map[string]any, out any) error {
	raw, err := json.Marshal(given)
	if err != nil {
		return err
	}
	plan, err := celexpr.Vela.PlanJSON(raw)
	if err != nil {
		return err
	}
	for _, root := range celexpr.Roots {
		if root.Name != propexpr.ContextIdent && len(plan.Reads(root.Name)) > 0 {
			return fmt.Errorf("an expression reads %s, and only context is there to be read", root.Name)
		}
	}
	is, err := plan.Eval(context.Background(), map[string]celengine.Resolver{propexpr.ContextIdent: celengine.Static(over)}, celengine.TreeOptions{})
	if err != nil {
		return err
	}
	if raw, err = json.Marshal(is); err != nil {
		return err
	}
	return json.Unmarshal(raw, out)
}
