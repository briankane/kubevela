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
	"slices"
	"strings"
	"sync"
	"time"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/klog/v2"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/apiutil"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/utils"
	querytypes "github.com/oam-dev/kubevela/pkg/utils/types"
	"github.com/oam-dev/kubevela/pkg/workflow/providers/query"
)

// planeResourcesAtOnce bounds the resources read together, and ResourcesWait how long all of them are waited for.
const (
	planeResourcesAtOnce = 8
	ResourcesWait        = 15 * time.Second
)

// SecretKind is what is named and never read.
var SecretKind = corev1.SchemeGroupVersion.WithKind("Secret").GroupKind()

// PlaneResource is an object a plane made in a cluster, with what was made for it below. A Secret is named and never read.
type PlaneResource struct {
	Plane      string `json:"plane"`
	Component  string `json:"component"`
	Cluster    string `json:"cluster"`
	APIVersion string `json:"apiVersion"`
	Kind       string `json:"kind"`
	Namespace  string `json:"namespace,omitempty"`
	Name       string `json:"name"`
	// Missing is set for one that is recorded and not there, and Unread for one that could not be read.
	Missing      bool                         `json:"missing,omitempty"`
	Unread       bool                         `json:"unread,omitempty"`
	ResourceTree *querytypes.ResourceTreeNode `json:"resourceTree"`
}

// Resources is what the planes made in sc or, for shared infrastructure, on the hub, and how it is.
func Resources(ctx context.Context, cli client.Client, sc *v1beta1.SpokeCluster) ([]PlaneResource, error) {
	out, err := Recorded(ctx, cli, sc)
	if err != nil {
		return nil, err
	}
	ReadLive(ctx, cli, sc, out)
	return out, nil
}

// FindNode is the first of resources, or of what was made for them, that is what is looked for.
func FindNode(resources []PlaneResource, is func(*querytypes.ResourceTreeNode) bool) *querytypes.ResourceTreeNode {
	var in func(nodes []*querytypes.ResourceTreeNode) *querytypes.ResourceTreeNode
	in = func(nodes []*querytypes.ResourceTreeNode) *querytypes.ResourceTreeNode {
		for _, n := range nodes {
			if is(n) {
				return n
			}
			if found := in(n.LeafNodes); found != nil {
				return found
			}
		}
		return nil
	}
	for i := range resources {
		if found := in([]*querytypes.ResourceTreeNode{resources[i].ResourceTree}); found != nil {
			return found
		}
	}
	return nil
}

// Recorded is what KubeVela recorded of what the planes made in sc, each by its run. A record holds the whole object,
// a Secret's data too, so only what names it is taken.
func Recorded(ctx context.Context, cli client.Reader, sc *v1beta1.SpokeCluster) ([]PlaneResource, error) {
	out := []PlaneResource{}
	planes := map[string]string{}
	for _, p := range sc.Status.Planes {
		if p.Run != nil {
			planes[p.Run.Name] = p.Name
		}
	}
	if len(planes) == 0 {
		return out, nil
	}
	var trackers v1beta1.ResourceTrackerList
	if err := cli.List(ctx, &trackers, client.HasLabels{oam.LabelAppName}, client.MatchingLabels{oam.LabelAppNamespace: sc.Namespace}); err != nil {
		return nil, err
	}
	// The newest says whether an object that several have is still kept.
	slices.SortStableFunc(trackers.Items, func(a, b v1beta1.ResourceTracker) int {
		return cmp.Compare(b.Spec.ApplicationGeneration, a.Spec.ApplicationGeneration)
	})
	seen := map[PlaneResource]bool{}
	for _, rt := range trackers.Items {
		plane := planes[rt.Labels[oam.LabelAppName]]
		if plane == "" || rt.Spec.Type == v1beta1.ResourceTrackerTypeComponentRevision || cmp.Or(rt.Labels[oam.LabelAppUID], string(sc.UID)) != string(sc.UID) {
			continue
		}
		for _, mr := range rt.Spec.ManagedResources {
			r := PlaneResource{Plane: plane, Cluster: cmp.Or(mr.Cluster, multicluster.ClusterLocalName),
				APIVersion: mr.APIVersion, Kind: mr.Kind, Namespace: mr.Namespace, Name: mr.Name}
			if seen[r] {
				continue
			}
			seen[r] = true
			if mr.Deleted {
				continue
			}
			r.Component = mr.Component
			r.ResourceTree = &querytypes.ResourceTreeNode{Cluster: r.Cluster, APIVersion: r.APIVersion, Kind: r.Kind, Namespace: r.Namespace, Name: r.Name}
			out = append(out, r)
		}
	}
	slices.SortStableFunc(out, func(a, b PlaneResource) int {
		return cmp.Or(strings.Compare(a.Plane, b.Plane), strings.Compare(a.Namespace, b.Namespace), strings.Compare(a.Kind, b.Kind), strings.Compare(a.Name, b.Name))
	})
	return out, nil
}

// ReadLive fills in how each resource is and what was made for it, as the person asking. A Secret stays as it was recorded.
func ReadLive(ctx context.Context, hub client.Client, sc *v1beta1.SpokeCluster, resources []PlaneResource) {
	ctx, cancel := context.WithTimeout(ctx, ResourcesWait)
	defer cancel()
	cli := WithoutSecrets{hub}
	working := make(chan struct{}, planeResourcesAtOnce)
	var wg sync.WaitGroup
	for i := range resources {
		r := &resources[i]
		if schema.FromAPIVersionAndKind(r.APIVersion, r.Kind).GroupKind() == SecretKind {
			continue
		}
		if sc.Status.Connection != v1beta1.ConnectionStateConnected {
			r.Unread = true
			continue
		}
		working <- struct{}{}
		wg.Add(1)
		go func() {
			defer func() { <-working; wg.Done() }()
			tree, err := query.ResourceTree(ctx, cli, *r.ResourceTree)
			switch {
			case err == nil:
				r.ResourceTree = tree
			case apierrors.IsNotFound(err):
				r.Missing = true
			default:
				r.Unread = true
				klog.V(4).InfoS("reading what a plane made in a cluster", "cluster", utils.Sanitize(sc.Name), "kind", r.Kind, "name", r.Name, "err", err)
			}
		}()
	}
	wg.Wait()
}

// WithoutSecrets reads anything but Secrets. What is made for an object may include one, and the list leaves out a kind
// that may not be read.
type WithoutSecrets struct {
	client.Client
}

func (w WithoutSecrets) refuse(o runtime.Object) error {
	gvk, err := apiutil.GVKForObject(o, w.Scheme())
	if err != nil {
		return err
	}
	if gvk.Group == SecretKind.Group && strings.TrimSuffix(gvk.Kind, "List") == SecretKind.Kind {
		return apierrors.NewForbidden(schema.GroupResource{Resource: "secrets"}, "", errors.New("a Secret is never read here"))
	}
	return nil
}

func (w WithoutSecrets) Get(ctx context.Context, key client.ObjectKey, o client.Object, opts ...client.GetOption) error {
	if err := w.refuse(o); err != nil {
		return err
	}
	return w.Client.Get(ctx, key, o, opts...)
}

func (w WithoutSecrets) List(ctx context.Context, l client.ObjectList, opts ...client.ListOption) error {
	if err := w.refuse(l); err != nil {
		return err
	}
	return w.Client.List(ctx, l, opts...)
}
