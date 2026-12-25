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

package clusterplane

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"slices"
	"strconv"

	jsonpatch "github.com/evanphx/json-patch/v5"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
)

// writeAttempts bounds how often a run is written while others write the rest of its cluster.
const writeAttempts = 5

var applications = schema.GroupResource{Group: v1beta1.Group, Resource: "applications"}

// Run is a client that has one Application more than the hub does: the one that a plane is deployed to a cluster as. Its
// status is kept in the cluster's status.planes, and what is written to it is refused where that changed since it was read,
// as the API server would. Everything else goes to the client it is made from.
type Run struct {
	client.Client
	live  client.Reader
	sc    *v1beta1.SpokeCluster
	plane string
	// is is what the Application is to be. Without it, it is as it was last deployed.
	is *v1beta1.Application
	// leaving has the Application be one that is being deleted.
	leaving bool
}

// NewRun is the run of plane on sc, which may be shared infrastructure. live reads the hub past any cache, and may be nil.
// What is written is written to sc too.
func NewRun(cli client.Client, live client.Reader, sc *v1beta1.SpokeCluster, plane string) *Run {
	if live == nil {
		live = cli
	}
	return &Run{Client: cli, live: live, sc: sc, plane: plane}
}

// As has the Application be app, whose name, UID, generation and status are the run's whatever app's are.
func (r *Run) As(app *v1beta1.Application) *Run {
	out := *r
	out.is = app
	return &out
}

// Leaving has the Application be one that is being deleted.
func (r *Run) Leaving() *Run {
	out := *r
	out.leaving = true
	return &out
}

// Owner controls the records kept for the run.
func (r *Run) Owner() metav1.OwnerReference {
	kind := "SpokeCluster"
	if clusterrequires.IsShared(r.sc) {
		kind = v1beta1.SharedInfrastructureKind
	}
	return metav1.OwnerReference{APIVersion: v1beta1.SchemeGroupVersion.String(), Kind: kind, Name: r.sc.Name, UID: r.sc.UID}
}

// State is the run as the cluster read or written last has it, or nil.
func (r *Run) State() *v1beta1.SpokeClusterPlaneRun {
	if at := planeAt(r.sc, r.plane); at >= 0 {
		return r.sc.Status.Planes[at].Run
	}
	return nil
}

// Application is the run as an Application.
func (r *Run) Application(ctx context.Context) (*v1beta1.Application, error) {
	return r.application(ctx, r.State())
}

// Begin has the run be of version, and named name where it is the first. The Application it is the run of has a new
// generation.
func (r *Run) Begin(ctx context.Context, name, version string) error {
	order := r.next()
	return r.write(ctx, Version(r.State()), func(was *v1beta1.SpokeClusterPlaneRun) *v1beta1.SpokeClusterPlaneRun {
		if was == nil {
			was = &v1beta1.SpokeClusterPlaneRun{Name: name, Order: order}
		}
		was.Version = version
		was.Generation++
		return was
	})
}

// Inherit has the run be how app, which was stored, is, as version.
func (r *Run) Inherit(ctx context.Context, app *v1beta1.Application, version string) error {
	state := &v1beta1.SpokeClusterPlaneRun{Name: app.Name, Version: version, Generation: app.Generation, Order: r.next(), Status: *app.Status.DeepCopy()}
	return r.write(ctx, "", func(*v1beta1.SpokeClusterPlaneRun) *v1beta1.SpokeClusterPlaneRun { return state })
}

// next is the order of a plane that comes after all that are there.
func (r *Run) next() int64 {
	order := int64(1)
	for _, p := range r.sc.Status.Planes {
		if p.Run != nil && p.Run.Order >= order {
			order = p.Run.Order + 1
		}
	}
	return order
}

// Put has the run be state, whatever it was.
func (r *Run) Put(ctx context.Context, state *v1beta1.SpokeClusterPlaneRun) error {
	return r.write(ctx, Version(r.State()), func(*v1beta1.SpokeClusterPlaneRun) *v1beta1.SpokeClusterPlaneRun { return state })
}

// Version stands for all that run says.
func Version(run *v1beta1.SpokeClusterPlaneRun) string {
	if run == nil {
		return ""
	}
	raw, _ := json.Marshal(run)
	h := fnv.New64a()
	_, _ = h.Write(raw)
	return strconv.FormatUint(h.Sum64(), 10)
}

func planeAt(sc *v1beta1.SpokeCluster, plane string) int {
	return slices.IndexFunc(sc.Status.Planes, func(p v1beta1.SpokeClusterPlane) bool { return p.Name == plane })
}

// read is the cluster as it is on the hub now.
func (r *Run) read(ctx context.Context) (*v1beta1.SpokeCluster, error) {
	key := client.ObjectKeyFromObject(r.sc)
	if clusterrequires.IsShared(r.sc) {
		si := &v1beta1.SharedInfrastructure{}
		if err := r.live.Get(ctx, key, si); err != nil {
			return nil, err
		}
		return clusterrequires.Shared(si), nil
	}
	sc := &v1beta1.SpokeCluster{}
	return sc, r.live.Get(ctx, key, sc)
}

// write changes the run, unless it is no longer at version. Whatever else changed of the cluster meanwhile stays.
func (r *Run) write(ctx context.Context, version string, change func(*v1beta1.SpokeClusterPlaneRun) *v1beta1.SpokeClusterPlaneRun) error {
	for attempt := 1; ; attempt++ {
		now, err := r.read(ctx)
		if err != nil {
			return err
		}
		if now.UID != r.sc.UID {
			return apierrors.NewNotFound(schema.GroupResource{Group: v1beta1.Group, Resource: "spokeclusters"}, r.sc.Name)
		}
		was := now.DeepCopy()
		at := planeAt(now, r.plane)
		if at < 0 {
			at = len(now.Status.Planes)
			now.Status.Planes = append(now.Status.Planes, v1beta1.SpokeClusterPlane{Name: r.plane, Phase: v1beta1.SpokePlaneProgressing})
		}
		entry := &now.Status.Planes[at]
		if is := Version(entry.Run); is != version {
			return apierrors.NewConflict(applications, r.plane, errors.New("the plane's run has changed since it was read"))
		}
		if entry.Run = change(entry.Run); Version(entry.Run) == version {
			if entry.Run != nil {
				r.keep(was, now)
			}
			return nil
		}
		err = clusterrequires.PatchStatus(ctx, r.Client, now, was, true)
		if apierrors.IsConflict(err) && attempt < writeAttempts {
			continue
		}
		if err != nil {
			return err
		}
		r.keep(was, now)
		return nil
	}
}

// keep has sc say what was written. It is only as new as that where nobody else had written the cluster since sc was read.
func (r *Run) keep(was, now *v1beta1.SpokeCluster) {
	if r.sc.ResourceVersion == was.ResourceVersion {
		r.sc.ResourceVersion = now.ResourceVersion
	}
	written := now.Status.Planes[planeAt(now, r.plane)]
	if at := planeAt(r.sc, r.plane); at >= 0 {
		r.sc.Status.Planes[at].Run = written.Run
		return
	}
	r.sc.Status.Planes = append(r.sc.Status.Planes, written)
}

func (r *Run) application(ctx context.Context, state *v1beta1.SpokeClusterPlaneRun) (*v1beta1.Application, error) {
	if state == nil {
		return nil, apierrors.NewNotFound(applications, r.plane)
	}
	app := &v1beta1.Application{}
	if r.is != nil {
		app = r.is.DeepCopy()
	} else if err := r.last(ctx, state, app); err != nil && !r.leaving {
		return nil, err
	} else if err != nil && !errors.Is(err, ErrNotRecorded) {
		return nil, err
	}
	app.ObjectMeta = metav1.ObjectMeta{Namespace: r.sc.Namespace, Name: state.Name, UID: r.sc.UID, Labels: app.Labels, Annotations: app.Annotations,
		Generation: state.Generation, CreationTimestamp: r.sc.CreationTimestamp, ResourceVersion: Version(state), Finalizers: []string{oam.FinalizerResourceTracker}}
	metav1.SetMetaDataAnnotation(&app.ObjectMeta, oam.AnnotationPublishVersion, state.Version)
	if r.leaving {
		now := metav1.Now()
		app.DeletionTimestamp = &now
	}
	app.Status = *state.Status.DeepCopy()
	return app, nil
}

// ErrNotRecorded is that there is no telling what the run deploys. What it did deploy is in its ResourceTrackers.
var ErrNotRecorded = errors.New("it has not started yet")

// last has app be what the run deployed last, as its ApplicationRevision has it.
func (r *Run) last(ctx context.Context, state *v1beta1.SpokeClusterPlaneRun, app *v1beta1.Application) error {
	if state.Status.LatestRevision == nil {
		return ErrNotRecorded
	}
	rev := &v1beta1.ApplicationRevision{}
	err := r.live.Get(ctx, client.ObjectKey{Namespace: r.sc.Namespace, Name: state.Status.LatestRevision.Name}, rev)
	if apierrors.IsNotFound(err) || (err == nil && !r.leaving && rev.Annotations[oam.AnnotationPublishVersion] != state.Version) {
		return ErrNotRecorded
	}
	if err != nil {
		return err
	}
	app.Spec, app.Labels, app.Annotations = rev.Spec.Application.Spec, rev.Labels, rev.Annotations
	delete(app.Labels, oam.LabelAppName)
	delete(app.Labels, oam.LabelAppRevisionHash)
	delete(app.Annotations, oam.AnnotationAppGeneration)
	return nil
}

// has is o as the run's Application, where it is that.
func (r *Run) has(o client.Object) (*v1beta1.Application, bool) {
	app, ok := o.(*v1beta1.Application)
	if !ok || app.Namespace != r.sc.Namespace {
		return nil, false
	}
	state := r.State()
	return app, state != nil && state.Name == app.Name
}

// Get implements client.Client.
func (r *Run) Get(ctx context.Context, key client.ObjectKey, o client.Object, opts ...client.GetOption) error {
	app, ok := o.(*v1beta1.Application)
	if state := r.State(); !ok || state == nil || key.Namespace != r.sc.Namespace || key.Name != state.Name {
		return r.Client.Get(ctx, key, o, opts...)
	}
	now, err := r.read(ctx)
	if err != nil {
		return err
	}
	var state *v1beta1.SpokeClusterPlaneRun
	if at := planeAt(now, r.plane); at >= 0 && now.UID == r.sc.UID {
		state = now.Status.Planes[at].Run
	}
	is, err := r.application(ctx, state)
	if err != nil {
		return err
	}
	*app = *is
	return nil
}

// Update implements client.Client. The run's Application is worked out anew each time, so all there is to write of it is that
// it may go.
func (r *Run) Update(ctx context.Context, o client.Object, opts ...client.UpdateOption) error {
	app, ok := r.has(o)
	if !ok {
		return r.Client.Update(ctx, o, opts...)
	}
	if r.leaving && !slices.Contains(app.Finalizers, oam.FinalizerResourceTracker) {
		return r.write(ctx, app.ResourceVersion, func(*v1beta1.SpokeClusterPlaneRun) *v1beta1.SpokeClusterPlaneRun { return nil })
	}
	return nil
}

// Patch implements client.Client.
func (r *Run) Patch(ctx context.Context, o client.Object, patch client.Patch, opts ...client.PatchOption) error {
	if _, ok := r.has(o); ok {
		return nil
	}
	return r.Client.Patch(ctx, o, patch, opts...)
}

// Delete implements client.Client.
func (r *Run) Delete(ctx context.Context, o client.Object, opts ...client.DeleteOption) error {
	if _, ok := r.has(o); ok {
		return fmt.Errorf("plane %s goes when its blueprint no longer has it", r.plane)
	}
	return r.Client.Delete(ctx, o, opts...)
}

// Status implements client.Client.
func (r *Run) Status() client.SubResourceWriter {
	return &runStatus{SubResourceWriter: r.Client.Status(), run: r}
}

type runStatus struct {
	client.SubResourceWriter
	run *Run
}

// Update implements client.SubResourceWriter.
func (s *runStatus) Update(ctx context.Context, o client.Object, opts ...client.SubResourceUpdateOption) error {
	app, ok := s.run.has(o)
	if !ok {
		return s.SubResourceWriter.Update(ctx, o, opts...)
	}
	return s.set(ctx, app, app.ResourceVersion, app.Status)
}

// Patch implements client.SubResourceWriter.
func (s *runStatus) Patch(ctx context.Context, o client.Object, patch client.Patch, opts ...client.SubResourcePatchOption) error {
	app, ok := s.run.has(o)
	if !ok {
		return s.SubResourceWriter.Patch(ctx, o, patch, opts...)
	}
	data, err := patch.Data(o)
	if err != nil {
		return err
	}
	var says struct {
		Metadata struct {
			ResourceVersion string `json:"resourceVersion"`
		} `json:"metadata"`
	}
	if err := json.Unmarshal(data, &says); err != nil {
		return err
	}
	for attempt := 1; ; attempt++ {
		now, err := s.run.read(ctx)
		if err != nil {
			return err
		}
		at := planeAt(now, s.run.plane)
		if at < 0 || now.Status.Planes[at].Run == nil {
			return apierrors.NewNotFound(applications, app.Name)
		}
		state := now.Status.Planes[at].Run
		version := Version(state)
		if want := says.Metadata.ResourceVersion; want != "" && want != version {
			return apierrors.NewConflict(applications, app.Name, errors.New("the plane's run has changed since it was read"))
		}
		was, err := json.Marshal(&v1beta1.Application{Status: state.Status})
		if err != nil {
			return err
		}
		merged, err := jsonpatch.MergePatch(was, data)
		if err != nil {
			return err
		}
		next := &v1beta1.Application{}
		if err := json.Unmarshal(merged, next); err != nil {
			return err
		}
		if err = s.set(ctx, app, version, next.Status); apierrors.IsConflict(err) && says.Metadata.ResourceVersion == "" && attempt < writeAttempts {
			continue
		}
		return err
	}
}

// set writes status and has app be what is there then.
func (s *runStatus) set(ctx context.Context, app *v1beta1.Application, version string, status common.AppStatus) error {
	stored, err := asStored(status)
	if err != nil {
		return err
	}
	if err := s.run.write(ctx, version, func(was *v1beta1.SpokeClusterPlaneRun) *v1beta1.SpokeClusterPlaneRun {
		if was != nil {
			was.Status = stored
		}
		return was
	}); err != nil {
		return err
	}
	state := s.run.State()
	if state == nil {
		return apierrors.NewNotFound(applications, app.Name)
	}
	app.Status, app.ResourceVersion = *state.Status.DeepCopy(), Version(state)
	return nil
}

// asStored is status as it reads back: times are to the second.
func asStored(status common.AppStatus) (common.AppStatus, error) {
	var out common.AppStatus
	raw, err := json.Marshal(status)
	if err != nil {
		return out, err
	}
	return out, json.Unmarshal(raw, &out)
}

// HasRun reports whether a plane is deployed as the Application at key, to any cluster or as shared infrastructure.
func HasRun(ctx context.Context, cli client.Reader, key client.ObjectKey) (bool, error) {
	all, err := clusterrequires.List(ctx, cli, key.Namespace)
	if meta.IsNoMatchError(err) {
		return false, nil
	}
	return slices.ContainsFunc(all, func(sc v1beta1.SpokeCluster) bool {
		return slices.ContainsFunc(sc.Status.Planes, func(p v1beta1.SpokeClusterPlane) bool { return p.Run != nil && p.Run.Name == key.Name })
	}), err
}

// Deployed are the Applications that the planes in namespace, or everywhere where that is empty, are deployed as. One that
// has not started yet is not among them.
func Deployed(ctx context.Context, cli client.Client, namespace string) ([]v1beta1.Application, error) {
	all, err := clusterrequires.List(ctx, cli, namespace)
	if meta.IsNoMatchError(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []v1beta1.Application
	for i := range all {
		for _, p := range all[i].Status.Planes {
			if p.Run == nil {
				continue
			}
			app, err := NewRun(cli, nil, &all[i], p.Name).Application(ctx)
			if errors.Is(err, ErrNotRecorded) {
				continue
			}
			if err != nil {
				return nil, err
			}
			out = append(out, *app)
		}
	}
	return out, nil
}
