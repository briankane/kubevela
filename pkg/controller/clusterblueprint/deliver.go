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
	"slices"
	"strings"
	"sync"
	"time"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/util/jsonpath"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
	"github.com/oam-dev/kubevela/pkg/resourcekeeper"
	"github.com/oam-dev/kubevela/pkg/resourcetracker"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/tenancy/planes"
)

// What a plane makes on a cluster says which plane and revision it is of.
const (
	LabelPlane         = "cluster.oam.dev/plane"
	LabelPlaneRevision = "cluster.oam.dev/plane-revision"
)

const (
	// resync is how often what drifted on a cluster is put back, with nothing having changed on the hub.
	resync = 5 * time.Minute
	// outputLimit bounds one output, since every one is kept in status.
	outputLimit = 1024
)

// Delivery is a plane worked out for one cluster.
type Delivery struct {
	// Plane is its name in the blueprint, Revision its ClusterPlaneRevision.
	Plane, Revision string
	Namespace       string
	Components      []planes.Component
	Outputs         []v1beta1.ClusterPlaneOutput
	// Sources are how its sources were read.
	Sources []v1beta1.SpokeClusterPlaneSource
	// secret are the sensitive values among what they gave, which no output may show.
	secret []string
}

// Delivered is how a plane is on a cluster.
type Delivered struct {
	Healthy bool
	// Message says what it waits for.
	Message string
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
	// Deliver brings a plane to d. What the plane no longer makes goes once it is healthy.
	Deliver(ctx context.Context, d Delivery) (Delivered, error)
	// Planes are those with anything on the cluster, the last delivered last.
	Planes() []string
	// Remove takes a plane off the cluster, and reports whether it has all gone.
	Remove(ctx context.Context, plane string) (bool, error)
}

// Push delivers from the hub: it applies through cluster-gateway and records what it applied in a ResourceTracker.
type Push struct {
	Client client.Client

	mu sync.Mutex
	// sent is what each plane was last given, so what has not changed is not applied on every pass.
	sent map[sentKey]*sent
}

type sentKey struct {
	cluster types.UID
	plane   string
}

type sent struct {
	hash       string
	at         time.Time
	components map[string]bool
}

type pushPass struct {
	push  *Push
	sc    *v1beta1.SpokeCluster
	owner *spokeOwner
	// made is which plane made an object in this pass.
	made map[string]string
}

// spokeOwner is a SpokeCluster as the owner of what its planes make.
type spokeOwner struct {
	*resourcetracker.Base
	trackers resourcetracker.Trackers
}

// LoadTrackers implements resourcetracker.Tracked: a pass reads its tracker once.
func (o *spokeOwner) LoadTrackers(context.Context, client.Client) (resourcetracker.Trackers, error) {
	return o.trackers, nil
}

func ownerOf(sc *v1beta1.SpokeCluster) *spokeOwner {
	// One tracker for as long as the cluster follows a blueprint, so it has one generation: what is no longer wanted is
	// taken off it by name.
	return &spokeOwner{Base: resourcetracker.NewBase(resourcetracker.Owner{Kind: cmp.Or(clusterrequires.KindOf(sc), v1beta1.SpokeClusterKind), Namespace: sc.Namespace, Name: sc.Name, UID: sc.UID, Generation: 1})}
}

// Open implements Deliverer.
func (p *Push) Open(ctx context.Context, sc *v1beta1.SpokeCluster) (Pass, error) {
	owner := ownerOf(sc)
	var err error
	if owner.trackers, err = owner.Base.LoadTrackers(ctx, p.Client); err != nil {
		return nil, err
	}
	return &pushPass{push: p, sc: sc, owner: owner, made: map[string]string{}}, nil
}

// Forget implements Deliverer.
func (p *Push) Forget(ctx context.Context, sc *v1beta1.SpokeCluster) error {
	p.mu.Lock()
	for k := range p.sent {
		if k.cluster == sc.UID {
			delete(p.sent, k)
		}
	}
	p.mu.Unlock()
	trackers, err := ownerOf(sc).Base.LoadTrackers(ctx, p.Client)
	if err != nil || trackers.Current == nil {
		return err
	}
	rt := trackers.Current
	if controllerutil.RemoveFinalizer(rt, resourcetracker.Finalizer) {
		if err := p.Client.Update(ctx, rt); err != nil {
			return client.IgnoreNotFound(err)
		}
	}
	return client.IgnoreNotFound(p.Client.Delete(ctx, rt))
}

// last is what plane was given with hash, or an empty record where it was given something else, or too long ago.
func (p *Push) last(sc *v1beta1.SpokeCluster, plane, hash string) *sent {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.sent == nil {
		p.sent = map[sentKey]*sent{}
	}
	key := sentKey{cluster: sc.UID, plane: plane}
	if s := p.sent[key]; s != nil && s.hash == hash && time.Since(s.at) < resync-time.Minute {
		return s
	}
	p.sent[key] = &sent{hash: hash, at: time.Now(), components: map[string]bool{}}
	return p.sent[key]
}

// cluster is where the planes go: shared infrastructure's stay on the hub.
func (s *pushPass) cluster() string {
	if clusterrequires.IsShared(s.sc) {
		return multicluster.ClusterLocalName
	}
	return s.sc.Name
}

func (s *pushPass) on(ctx context.Context) context.Context {
	return multicluster.ContextWithClusterName(ctx, s.cluster())
}

// Deliver implements Pass.
func (s *pushPass) Deliver(ctx context.Context, d Delivery) (Delivered, error) {
	wanted := map[string]bool{}
	var objects []*unstructured.Unstructured
	for _, c := range d.Components {
		for _, o := range c.Objects {
			if isTenantPlane(o.GroupVersionKind()) {
				return Delivered{}, fmt.Errorf("component %s: a TenantPlane can only be delivered to the hub, by a %s component", c.Name, objectsType)
			}
			if cluster := cmp.Or(oam.GetCluster(o), s.cluster()); cluster != s.cluster() {
				return Delivered{}, fmt.Errorf("component %s: the %s %s is for cluster %s", c.Name, o.GetKind(), o.GetName(), cluster)
			}
			oam.SetCluster(o, s.cluster())
			key := objectKey(o)
			if other := s.made[key]; other != "" && other != d.Plane {
				return Delivered{}, fmt.Errorf("plane %s makes the %s %s too", other, o.GetKind(), o.GetName())
			}
			labels := o.GetLabels()
			if labels == nil {
				labels = map[string]string{}
			}
			labels[LabelPlane], labels[LabelPlaneRevision] = d.Plane, d.Revision
			o.SetLabels(labels)
			wanted[key] = true
			objects = append(objects, o)
		}
	}
	for key := range wanted {
		s.made[key] = d.Plane
	}
	if s.owner.trackers.Current == nil {
		var err error
		if s.owner.trackers.Current, err = resourcetracker.CreateTracker(ctx, s.push.Client, s.owner, v1beta1.ResourceTrackerTypeVersioned); err != nil {
			return Delivered{}, err
		}
	}
	last := s.push.last(s.sc, d.Plane, tenancy.SpecHash(objects))
	if err := s.namespace(ctx, d.Namespace); err != nil {
		return Delivered{}, err
	}
	keeper, err := resourcekeeper.New(ctx, s.push.Client, s.owner, resourcekeeper.Policies{}, resourcekeeper.Options{Requester: func(ctx context.Context) context.Context { return ctx }})
	if err != nil {
		return Delivered{}, err
	}
	message, err := s.components(ctx, keeper, d.Components, last)
	if err != nil || message != "" {
		return Delivered{Message: message}, err
	}
	outputs, err := s.outputs(ctx, d)
	if err != nil {
		return Delivered{Message: err.Error()}, nil //nolint:nilerr // an output that cannot be read yet is what the plane waits for
	}
	if _, err := s.takeOff(ctx, func(rec *unstructured.Unstructured) bool {
		return rec.GetLabels()[LabelPlane] == d.Plane && !wanted[objectKey(rec)]
	}); err != nil {
		return Delivered{}, err
	}
	return Delivered{Healthy: true, Outputs: outputs}, nil
}

// namespace makes the one a plane's objects go in by default. It is nobody's, and stays.
func (s *pushPass) namespace(ctx context.Context, name string) error {
	ns := &corev1.Namespace{}
	err := s.push.Client.Get(s.on(ctx), client.ObjectKey{Name: name}, ns)
	if !apierrors.IsNotFound(err) {
		return err
	}
	err = s.push.Client.Create(s.on(ctx), &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: name}})
	if apierrors.IsAlreadyExists(err) {
		return nil
	}
	return err
}

// components applies each component once those it depends on are healthy. The message says what the plane waits for, and is
// empty once all are healthy.
func (s *pushPass) components(ctx context.Context, keeper resourcekeeper.ResourceKeeper, all []planes.Component, last *sent) (string, error) {
	healthy, message := map[string]bool{}, ""
	for progress := true; progress; {
		progress = false
		for _, c := range all {
			if _, seen := healthy[c.Name]; seen || slices.ContainsFunc(c.DependsOn, func(d string) bool { return !healthy[d] }) {
				continue
			}
			progress = true
			if !last.components[c.Name] {
				objects := make([]*unstructured.Unstructured, len(c.Objects))
				for i, o := range c.Objects {
					objects[i] = o.DeepCopy()
				}
				if err := keeper.Dispatch(ctx, objects, nil); err != nil {
					return "", fmt.Errorf("component %s: %w", c.Name, err)
				}
				// Dispatch leaves an object alone while its manifest is the one last applied, whatever became of it since.
				if err := keeper.StateKeep(ctx, func(mr v1beta1.ManagedResource) bool {
					return !slices.ContainsFunc(c.Objects, func(o *unstructured.Unstructured) bool {
						return objectKey(o) == objectKey(mr.ToUnstructured())
					})
				}); err != nil {
					return "", fmt.Errorf("component %s: %w", c.Name, err)
				}
				last.components[c.Name] = true
			}
			ok, msg, err := c.Health(ctx, s.push.Client)
			if err != nil {
				// Something gone is applied again on the next pass.
				ok, msg, last.components[c.Name] = false, err.Error(), false
			}
			healthy[c.Name] = ok
			if !ok && message == "" {
				message = strings.TrimSuffix("component "+c.Name+": "+msg, ": ")
			}
		}
	}
	return message, nil
}

// outputs reads a healthy plane's outputs from the cluster.
func (s *pushPass) outputs(ctx context.Context, d Delivery) (map[string]string, error) {
	out := map[string]string{}
	for _, o := range d.Outputs {
		from := o.ValueFrom
		i := slices.IndexFunc(d.Components, func(c planes.Component) bool { return c.Name == from.Component })
		if i < 0 {
			return nil, fmt.Errorf("output %s: there is no component %s", o.Name, from.Component)
		}
		objects := d.Components[i].Objects
		at := slices.IndexFunc(objects, func(u *unstructured.Unstructured) bool { return from.Kind == "" || u.GetKind() == from.Kind })
		if at < 0 {
			return nil, fmt.Errorf("output %s: component %s makes no %s", o.Name, from.Component, cmp.Or(from.Kind, "object"))
		}
		obj := objects[at]
		if gvk := obj.GroupVersionKind(); gvk.Group == "" && gvk.Kind == "Secret" {
			return nil, fmt.Errorf("output %s: an output can't come from a Secret, because it is stored in status", o.Name)
		}
		live := &unstructured.Unstructured{}
		live.SetGroupVersionKind(obj.GroupVersionKind())
		if err := s.push.Client.Get(s.on(ctx), client.ObjectKeyFromObject(obj), live); err != nil {
			return nil, fmt.Errorf("output %s: %w", o.Name, err)
		}
		value, err := readPath(live.Object, from.FieldPath)
		if err != nil {
			return nil, fmt.Errorf("output %s: %w", o.Name, err)
		}
		if givesAway(value, d.secret) {
			return nil, fmt.Errorf("output %s: %w", o.Name, errSensitiveOutput)
		}
		out[o.Name] = value
	}
	return out, nil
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

// records are the tracker's, as they were applied and in the order they first were.
func (s *pushPass) records() []*unstructured.Unstructured {
	if s.owner.trackers.Current == nil {
		return nil
	}
	var out []*unstructured.Unstructured
	for _, mr := range s.owner.trackers.Current.Spec.ManagedResources {
		rec, err := mr.ToUnstructuredWithData()
		if err != nil {
			rec = mr.ToUnstructured()
		}
		oam.SetCluster(rec, mr.Cluster)
		out = append(out, rec)
	}
	return out
}

// Planes implements Pass.
func (s *pushPass) Planes() []string {
	var out []string
	for _, rec := range s.records() {
		if p := rec.GetLabels()[LabelPlane]; p != "" && !slices.Contains(out, p) {
			out = append(out, p)
		}
	}
	return out
}

// Remove implements Pass.
func (s *pushPass) Remove(ctx context.Context, plane string) (bool, error) {
	s.push.mu.Lock()
	delete(s.push.sent, sentKey{cluster: s.sc.UID, plane: plane})
	s.push.mu.Unlock()
	return s.takeOff(ctx, func(rec *unstructured.Unstructured) bool { return rec.GetLabels()[LabelPlane] == plane })
}

// takeOff deletes the recorded objects that match, a component at a time and the last applied first, so what a component
// made goes while those it depends on still run. It reports whether all have gone.
func (s *pushPass) takeOff(ctx context.Context, match func(rec *unstructured.Unstructured) bool) (bool, error) {
	going := ""
	for _, rec := range slices.Backward(s.records()) {
		if !match(rec) {
			continue
		}
		component := rec.GetLabels()[LabelPlane] + "/" + rec.GetLabels()[oam.LabelAppComponent]
		if going != "" && component != going {
			return false, nil
		}
		live := &unstructured.Unstructured{}
		live.SetGroupVersionKind(rec.GroupVersionKind())
		err := s.push.Client.Get(s.on(ctx), client.ObjectKeyFromObject(rec), live)
		if client.IgnoreNotFound(err) != nil && !meta.IsNoMatchError(err) {
			return false, err
		}
		if err == nil && resourcekeeper.IsResourceManaged(live, s.owner) {
			going = component
			if live.GetDeletionTimestamp() == nil {
				if err := client.IgnoreNotFound(s.push.Client.Delete(s.on(ctx), live, client.PropagationPolicy(metav1.DeletePropagationForeground), client.Preconditions{UID: ptr.To(live.GetUID())})); err != nil {
					return false, err
				}
			}
			continue
		}
		if err := resourcetracker.DeletedManifestInResourceTracker(ctx, s.push.Client, s.owner.trackers.Current, rec, true); err != nil {
			return false, err
		}
	}
	return going == "", nil
}

func objectKey(o *unstructured.Unstructured) string {
	gvk := o.GroupVersionKind()
	return strings.Join([]string{gvk.Group, gvk.Kind, o.GetNamespace(), o.GetName()}, "/")
}

// isRefusedRecord reports a tracker that would not take a record, which no plane can go on without.
func isRefusedRecord(err error) bool {
	var refused *resourcetracker.RecordRefusedError
	return errors.As(err, &refused)
}
