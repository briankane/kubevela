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
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"time"

	ctrlrec "github.com/kubevela/pkg/controller/reconciler"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/util/rand"
	"k8s.io/client-go/util/jsonpath"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	wfTypes "github.com/kubevela/workflow/pkg/types"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/condition"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/clusterplane"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// The Application of a plane on a cluster says which plane and revision it is of. What it is for, a cluster or shared
// infrastructure, is LabelTriggerCluster or LabelTriggerInfrastructure.
const (
	LabelPlane         = "cluster.oam.dev/plane"
	LabelPlaneRevision = "cluster.oam.dev/plane-revision"
)

const (
	// resync is how often a cluster is looked at again with nothing having changed on the hub.
	resync = 5 * time.Minute
	// outputLimit bounds one output, since every one is kept in status.
	outputLimit = 1024
)

// Delivery is a plane worked out for one cluster.
type Delivery struct {
	// Plane is its name in the blueprint, Revision its ClusterPlaneRevision.
	Plane, Revision string
	// Blueprint is the revision whose sending has its sources read again. Empty where it has none.
	Blueprint string
	// Namespace is where what names none goes.
	Namespace string
	Spec      v1beta1.ApplicationSpec
	Outputs   []v1beta1.ClusterPlaneOutput
	// Sensitive are the components that read what a source marks sensitive.
	Sensitive map[string]bool
	// Expressions has the Application work out the expressions left in Spec.
	Expressions bool
}

// Delivered is how a plane is on a cluster.
type Delivered struct {
	Phase v1beta1.SpokePlanePhase
	// Message says what it waits for.
	Message     string
	Application string
	Components  []v1beta1.SpokeClusterPlaneComponent
	Sources     []v1beta1.SpokeClusterPlaneSource
	// Outputs are read once it is healthy.
	Outputs map[string]string
}

// Deliverer gets planes onto a cluster and keeps them there.
type Deliverer interface {
	// Open starts one pass over a cluster.
	Open(ctx context.Context, sc *v1beta1.SpokeCluster) (Pass, error)
	// Forget stops keeping what a cluster was given, and leaves it all there.
	Forget(ctx context.Context, sc *v1beta1.SpokeCluster) error
}

// Pass is one pass over a cluster. Planes are delivered in the order they depend on each other.
type Pass interface {
	// Deliver brings a plane to d.
	Deliver(ctx context.Context, d Delivery) (Delivered, error)
	// Planes are those with anything on the cluster, the last delivered last.
	Planes() []string
	// Remove takes a plane off the cluster, and reports whether it has all gone.
	Remove(ctx context.Context, plane string) (bool, error)
}

// Applications delivers each plane as an Application on the hub, beside the cluster and placed on it.
type Applications struct {
	Client client.Client
	// Reader reads the hub past the cache. Nil reads with Client.
	Reader client.Reader
}

type appsPass struct {
	*Applications
	sc *v1beta1.SpokeCluster
	// apps are the cluster's, the oldest first.
	apps []*v1beta1.Application
}

func (a *Applications) live() client.Reader {
	if a.Reader != nil {
		return a.Reader
	}
	return a.Client
}

// labelsFor are what every Application of a plane on sc has.
func labelsFor(sc *v1beta1.SpokeCluster) client.MatchingLabels {
	key := LabelTriggerCluster
	if clusterrequires.IsShared(sc) {
		key = LabelTriggerInfrastructure
	}
	return client.MatchingLabels{key: labelValue(sc.Name)}
}

// labelValue is name as a label can hold it.
func labelValue(name string) string { return shortened(name, longestName) }

// shortened is name within limit, a long one cut and given a hash of the whole.
func shortened(name string, limit int) string {
	if len(name) <= limit {
		return name
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(name))
	hash := rand.SafeEncodeString(fmt.Sprint(h.Sum32()))
	return strings.TrimRight(name[:limit-len(hash)-1], ".-") + "-" + hash
}

// Open implements Deliverer.
func (a *Applications) Open(ctx context.Context, sc *v1beta1.SpokeCluster) (Pass, error) {
	var list v1beta1.ApplicationList
	if err := a.live().List(ctx, &list, client.InNamespace(sc.Namespace), labelsFor(sc), client.HasLabels{LabelPlane}); err != nil {
		return nil, err
	}
	p := &appsPass{Applications: a, sc: sc}
	for i := range list.Items {
		p.apps = append(p.apps, &list.Items[i])
	}
	slices.SortStableFunc(p.apps, func(a, b *v1beta1.Application) int {
		return cmp.Or(a.CreationTimestamp.Compare(b.CreationTimestamp.Time), strings.Compare(a.Name, b.Name))
	})
	return p, nil
}

// Forget implements Deliverer. Nothing is asked of the cluster, which may be out of reach.
func (a *Applications) Forget(ctx context.Context, sc *v1beta1.SpokeCluster) error {
	pass, err := a.Open(ctx, sc)
	if err != nil {
		return err
	}
	for _, app := range pass.(*appsPass).apps {
		if !ctrlrec.IsPaused(app) {
			// So its controller does not take what it made away.
			was := app.DeepCopy()
			ctrlrec.SetPause(app, true)
			if err := a.Client.Patch(ctx, app, client.MergeFrom(was)); err != nil {
				return client.IgnoreNotFound(err)
			}
		}
		trackers, err := a.trackers(ctx, app)
		if err != nil {
			return err
		}
		for i := range trackers {
			if err := a.drop(ctx, &trackers[i]); err != nil {
				return err
			}
		}
		if err := a.drop(ctx, app); err != nil {
			return err
		}
	}
	return nil
}

// drop deletes o with nothing done for its finalizers.
func (a *Applications) drop(ctx context.Context, o client.Object) error {
	if len(o.GetFinalizers()) > 0 {
		was := o.DeepCopyObject().(client.Object)
		o.SetFinalizers(nil)
		if err := a.Client.Patch(ctx, o, client.MergeFrom(was)); err != nil {
			return client.IgnoreNotFound(err)
		}
	}
	return client.IgnoreNotFound(a.Client.Delete(ctx, o))
}

func (a *Applications) trackers(ctx context.Context, app *v1beta1.Application) ([]v1beta1.ResourceTracker, error) {
	var list v1beta1.ResourceTrackerList
	err := a.live().List(ctx, &list, client.MatchingLabels{oam.LabelAppName: app.Name, oam.LabelAppNamespace: app.Namespace})
	return slices.DeleteFunc(list.Items, func(rt v1beta1.ResourceTracker) bool {
		uid := rt.Labels[oam.LabelAppUID]
		return uid != "" && uid != string(app.UID)
	}), err
}

// cluster is where the planes go: shared infrastructure's stay on the hub.
func (p *appsPass) cluster() string {
	if clusterrequires.IsShared(p.sc) {
		return multicluster.ClusterLocalName
	}
	return p.sc.Name
}

func (p *appsPass) app(plane string) *v1beta1.Application {
	for _, app := range p.apps {
		if app.Labels[LabelPlane] == plane {
			return app
		}
	}
	return nil
}

// Planes implements Pass.
func (p *appsPass) Planes() []string {
	var out []string
	for _, app := range p.apps {
		out = append(out, app.Labels[LabelPlane])
	}
	return out
}

// Remove implements Pass.
func (p *appsPass) Remove(ctx context.Context, plane string) (bool, error) {
	app := p.app(plane)
	if app == nil {
		return true, nil
	}
	if app.DeletionTimestamp == nil {
		if err := p.Client.Delete(ctx, app); err != nil {
			return apierrors.IsNotFound(err), client.IgnoreNotFound(err)
		}
	}
	err := p.live().Get(ctx, client.ObjectKeyFromObject(app), &v1beta1.Application{})
	return apierrors.IsNotFound(err), client.IgnoreNotFound(err)
}

// Deliver implements Pass.
func (p *appsPass) Deliver(ctx context.Context, d Delivery) (Delivered, error) {
	if err := p.namespace(ctx, d.Namespace); err != nil {
		return Delivered{}, err
	}
	app := p.app(d.Plane)
	if app != nil && app.DeletionTimestamp != nil {
		return Delivered{Phase: v1beta1.SpokePlaneProgressing, Application: app.Name, Message: "waiting for its last Application to be deleted"}, nil
	}
	want, err := p.wanted(d)
	if err != nil {
		return Delivered{}, err
	}
	if app == nil {
		app, err = p.make(ctx, want)
	} else {
		app, err = p.bring(ctx, app, want)
	}
	if err != nil {
		return Delivered{}, err
	}
	out := state(app, d)
	if out.Phase != v1beta1.SpokePlaneHealthy {
		return out, nil
	}
	if out.Outputs, err = p.outputs(ctx, app, d); err != nil {
		out.Phase, out.Message = v1beta1.SpokePlaneProgressing, err.Error()
	}
	return out, nil
}

// wanted is the Application of d, all but its name.
func (p *appsPass) wanted(d Delivery) (*v1beta1.Application, error) {
	spec, err := clusterplane.Place(d.Spec, d.Namespace, p.cluster())
	if err != nil {
		return nil, err
	}
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: p.sc.Namespace, Labels: labelsFor(p.sc)}, Spec: spec}
	app.Labels[LabelPlane], app.Labels[LabelPlaneRevision] = d.Plane, labelValue(d.Revision)
	app.Annotations = map[string]string{
		oam.AnnotationPublishVersion:            "p" + tenancy.SpecHash([]any{d.Revision, d.Blueprint, d.Namespace, spec}),
		oam.AnnotationPlacementNamespaceDefault: "true",
	}
	if d.Expressions {
		app.Annotations[oam.AnnotationCelExpressions] = "true"
	}
	return app, nil
}

// make creates want. Its name is the cluster's and the plane's, with a hash where another Application has that.
func (p *appsPass) make(ctx context.Context, want *v1beta1.Application) (*v1beta1.Application, error) {
	name := p.sc.Name + "-" + want.Labels[LabelPlane]
	for _, name := range []string{shortened(name, longestName), shortened(name+"-"+tenancy.SpecHash([]string{p.sc.Name, want.Labels[LabelPlane]})[:6], longestName)} {
		app := want.DeepCopy()
		app.Name = name
		err := p.Client.Create(ctx, app)
		if err == nil {
			p.apps = append(p.apps, app)
			return app, nil
		}
		if !apierrors.IsAlreadyExists(err) {
			return nil, err
		}
	}
	return nil, fmt.Errorf("the Application %s is there already, and is not this plane's", name)
}

// bring has app be as want is.
func (p *appsPass) bring(ctx context.Context, app, want *v1beta1.Application) (*v1beta1.Application, error) {
	same := sameJSON(app.Spec, want.Spec)
	next := app.DeepCopy()
	next.Spec = want.Spec
	for k, v := range want.Labels {
		same = same && next.Labels[k] == v
		metav1.SetMetaDataLabel(&next.ObjectMeta, k, v)
	}
	for k, v := range want.Annotations {
		same = same && next.Annotations[k] == v
		metav1.SetMetaDataAnnotation(&next.ObjectMeta, k, v)
	}
	if _, on := want.Annotations[oam.AnnotationCelExpressions]; !on && next.Annotations[oam.AnnotationCelExpressions] != "" {
		delete(next.Annotations, oam.AnnotationCelExpressions)
		same = false
	}
	if same {
		return app, nil
	}
	return next, p.Client.Update(ctx, next)
}

func sameJSON(a, b any) bool {
	read := func(v any) (out any) {
		raw, err := json.Marshal(v)
		if err == nil {
			err = json.Unmarshal(raw, &out)
		}
		if err != nil {
			return err
		}
		return out
	}
	return reflect.DeepEqual(read(a), read(b))
}

// namespace makes the one a plane's objects go in by default. It is nobody's, and stays.
func (p *appsPass) namespace(ctx context.Context, name string) error {
	ctx = multicluster.ContextWithClusterName(ctx, p.cluster())
	err := p.Client.Get(ctx, client.ObjectKey{Name: name}, &corev1.Namespace{})
	if !apierrors.IsNotFound(err) {
		return err
	}
	err = p.Client.Create(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: name}})
	if apierrors.IsAlreadyExists(err) {
		return nil
	}
	return err
}

// state is how a plane is, going by its Application.
func state(app *v1beta1.Application, d Delivery) Delivered {
	st := app.Status
	out := Delivered{Phase: v1beta1.SpokePlaneProgressing, Application: app.Name}
	ran := st.Workflow != nil && st.Workflow.AppRevision == app.Annotations[oam.AnnotationPublishVersion]
	for _, s := range d.Spec.Sources {
		at := sourceState(st.Sources, s.Name)
		if ran && !ptr.Deref(s.AutoUpdate, false) && !st.Workflow.StartTime.IsZero() {
			// It is read as the workflow runs, and kept until it runs again.
			at.ReadAt = st.Workflow.StartTime.DeepCopy()
		}
		out.Sources = append(out.Sources, at)
	}
	slices.SortFunc(out.Sources, func(a, b v1beta1.SpokeClusterPlaneSource) int { return strings.Compare(a.Name, b.Name) })
	settled := ran && (st.Phase == common.ApplicationRunning || st.Phase == common.ApplicationUnhealthy)
	for _, c := range d.Spec.Components {
		s := v1beta1.SpokeClusterPlaneComponent{Name: c.Name, Phase: v1beta1.SpokePlaneWaiting}
		if i := slices.IndexFunc(st.Services, func(x common.ApplicationComponentStatus) bool { return x.Name == c.Name }); ran && i >= 0 {
			at := st.Services[i]
			s.Phase, s.Message = v1beta1.SpokePlaneProgressing, at.Message
			switch {
			case at.Healthy:
				s.Phase = v1beta1.SpokePlaneHealthy
			case settled:
				s.Phase = v1beta1.SpokePlaneDegraded
			}
			for _, t := range at.Traits {
				if !t.Healthy && at.Message == "" {
					s.Message = strings.TrimSuffix("trait "+atRevision.ReplaceAllString(t.Type, "")+": "+t.Message, ": ")
				}
			}
		}
		out.Components = append(out.Components, s)
		if s.Phase != v1beta1.SpokePlaneHealthy && s.Phase != v1beta1.SpokePlaneWaiting && out.Message == "" {
			out.Message = strings.TrimSuffix("component "+s.Name+": "+s.Message, ": ")
		}
	}
	if !ran {
		// It has not got as far as its workflow. The conditions of an older spec say nothing of this one.
		for _, c := range st.Conditions {
			if st.ObservedGeneration == app.Generation && c.Status == corev1.ConditionFalse && c.Type != condition.TypeReady && c.Message != "" {
				out.Phase, out.Message = v1beta1.SpokePlaneFailed, plainly(c.Message)
			}
		}
		return out
	}
	switch st.Phase {
	case common.ApplicationRunning:
		out.Phase, out.Message = v1beta1.SpokePlaneHealthy, ""
	case common.ApplicationUnhealthy:
		out.Phase = v1beta1.SpokePlaneDegraded
	case common.ApplicationWorkflowSuspending:
		out.Message = suspended(st.Workflow)
	case common.ApplicationWorkflowFailed, common.ApplicationWorkflowTerminated:
		_, said := unfinished(st.Workflow)
		out.Phase, out.Message = v1beta1.SpokePlaneFailed, cmp.Or(said, st.Workflow.Message, "its workflow was stopped")
	default:
		failed, said := unfinished(st.Workflow)
		if failed {
			// It is tried again until the workflow gives up on it.
			out.Phase, out.Message = v1beta1.SpokePlaneFailed, said
			break
		}
		out.Message = cmp.Or(out.Message, said, st.Workflow.Message)
	}
	return out
}

// suspended says which step waits for somebody.
func suspended(wf *common.WorkflowStatus) string {
	for _, s := range wf.Steps {
		for _, at := range append([]workflowv1alpha1.StepStatus{s.StepStatus}, s.SubStepsStatus...) {
			if at.Phase == workflowv1alpha1.WorkflowStepPhaseSuspending {
				return strings.TrimSuffix("suspended at step "+at.Name+": "+at.Message, ": ")
			}
		}
	}
	return "its workflow is suspended"
}

// unfinished is what the first step that failed says, or else the first that has not ended, and whether it failed.
func unfinished(wf *common.WorkflowStatus) (bool, string) {
	running := ""
	for _, s := range wf.Steps {
		said := strings.TrimSuffix("step "+s.Name+": "+plainly(s.Message), ": ")
		switch s.Phase {
		case workflowv1alpha1.WorkflowStepPhaseFailed:
			if s.Reason == wfTypes.StatusReasonTerminate {
				return true, "its workflow was terminated at step " + s.Name
			}
			return true, said
		case workflowv1alpha1.WorkflowStepPhaseRunning, workflowv1alpha1.WorkflowStepPhasePending:
			if s.Message != "" {
				running = cmp.Or(running, said)
			}
		}
	}
	return false, running
}

// innards are the parts of an Application's messages that name KubeVela's own functions.
var innards = regexp.MustCompile(`function call error(?: for \S+)?: |GenerateComponentManifest: |evaluate (?:base|trait) template (?:trait=\S+ )?app=\S+(?: in namespace=\S+)?: |Dispatch: |pre-dispatch dryrun failed: |Found \d+ errors\. |cannot apply ApplyOption: `)

// atRevision is what an Application's status adds to the name of a definition pinned to a version or a revision.
var atRevision = regexp.MustCompile(`-v\d+(\.\d+)*(-[0-9A-Za-z.-]+)?$`)

// plainly is message without them.
func plainly(message string) string {
	said := innards.ReplaceAllString(message, "")
	if inner, ok := strings.CutPrefix(said, "[("); ok && strings.HasSuffix(inner, ")]") && !strings.Contains(inner, "(") {
		return strings.TrimSuffix(inner, ")]")
	}
	return said
}

// outputs reads a healthy plane's outputs from the cluster.
func (p *appsPass) outputs(ctx context.Context, app *v1beta1.Application, d Delivery) (map[string]string, error) {
	out := map[string]string{}
	if len(d.Outputs) == 0 {
		return out, nil
	}
	trackers, err := p.trackers(ctx, app)
	if err != nil {
		return nil, err
	}
	for _, o := range d.Outputs {
		rec := made(trackers, o.ValueFrom.Component, o.ValueFrom.Kind)
		if rec == nil {
			return nil, fmt.Errorf("output %s: component %s makes no %s", o.Name, o.ValueFrom.Component, cmp.Or(o.ValueFrom.Kind, "object"))
		}
		if gvk := rec.GroupVersionKind(); gvk.Group == "" && gvk.Kind == "Secret" {
			return nil, fmt.Errorf("output %s: an output can't come from a Secret, because it is stored in status", o.Name)
		}
		if d.Sensitive[o.ValueFrom.Component] {
			// What the cluster filled in is not what the plane set.
			if _, err := readPath(rec.Object, o.ValueFrom.FieldPath); err == nil || len(rec.Object) <= 3 {
				return nil, fmt.Errorf("output %s: %w", o.Name, errSensitiveOutput)
			}
		}
		live := &unstructured.Unstructured{}
		live.SetGroupVersionKind(rec.GroupVersionKind())
		if err := p.Client.Get(multicluster.ContextWithClusterName(ctx, p.cluster()), client.ObjectKeyFromObject(rec), live); err != nil {
			return nil, fmt.Errorf("output %s: %w", o.Name, err)
		}
		if out[o.Name], err = readPath(live.Object, o.ValueFrom.FieldPath); err != nil {
			return nil, fmt.Errorf("output %s: %w", o.Name, err)
		}
	}
	return out, nil
}

var errSensitiveOutput = errors.New("it would show a sensitive value")

// made is the first object of a component, of kind if that is given, as it was last applied.
func made(trackers []v1beta1.ResourceTracker, component, kind string) *unstructured.Unstructured {
	newest := slices.SortedFunc(slices.Values(trackers), func(a, b v1beta1.ResourceTracker) int {
		return cmp.Compare(b.Spec.ApplicationGeneration, a.Spec.ApplicationGeneration)
	})
	for _, rt := range newest {
		for _, mr := range rt.Spec.ManagedResources {
			if mr.Component != component || mr.Deleted || (kind != "" && mr.Kind != kind) {
				continue
			}
			if rec, err := mr.ToUnstructuredWithData(); err == nil {
				return rec
			}
			return mr.ToUnstructured()
		}
	}
	return nil
}

func pathTemplate(path string) string { return "{." + strings.TrimPrefix(path, ".") + "}" }

// readPath is the value at path, a string as it is and anything else as JSON.
func readPath(obj map[string]any, path string) (string, error) {
	jp := jsonpath.New("output").AllowMissingKeys(true)
	if err := jp.Parse(pathTemplate(path)); err != nil {
		return "", err
	}
	found, err := jp.FindResults(obj)
	if err != nil {
		return "", err
	}
	if len(found) == 0 || len(found[0]) == 0 || !found[0][0].CanInterface() || found[0][0].Interface() == nil {
		return "", fmt.Errorf("%s is not set yet", path)
	}
	value, ok := found[0][0].Interface().(string)
	if !ok {
		var b bytes.Buffer
		if err := json.NewEncoder(&b).Encode(found[0][0].Interface()); err != nil {
			return "", err
		}
		value = strings.TrimSpace(b.String())
	}
	if len(value) > outputLimit {
		return "", fmt.Errorf("%s is over %d bytes", path, outputLimit)
	}
	return value, nil
}
