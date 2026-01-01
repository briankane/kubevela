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

// Package clusterdata says which clusters have data on them that would go with the cluster.
package clusterdata

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	pkgmulticluster "github.com/kubevela/pkg/multicluster"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

const (
	// timeout is how long a cluster has to answer.
	timeout = 4 * time.Second
	// atOnce is how many clusters are asked at a time, and named how many claims of each are named.
	atOnce, named = 16, 3
)

// Data is what is on Cluster: volume claims that are bound, or Err where nobody can tell.
type Data struct {
	Cluster string
	Claims  []types.NamespacedName
	Err     error
}

func (d *Data) String() string { return fmt.Sprintf("%s (%s)", d.Cluster, d.What()) }

// What is what is on the cluster, without its name.
func (d *Data) What() string {
	if d.Err != nil {
		return "can't tell: " + d.Err.Error()
	}
	var says []string
	for _, c := range d.Claims[:min(named, len(d.Claims))] {
		says = append(says, c.String())
	}
	more := ""
	if n := len(d.Claims) - named; n > 0 {
		more = fmt.Sprintf(" and %d more", n)
	}
	return strings.Join(says, ", ") + more
}

// Says is all of them.
func Says(all []*Data) string {
	out := make([]string, len(all))
	for i, d := range all {
		out[i] = d.String()
	}
	return strings.Join(out, "; ")
}

// MayDelete is whether the cluster of sc may go with its data.
func MayDelete(sc *v1beta1.SpokeCluster) bool {
	return sc.Annotations[v1beta1.AnnotationDeleteData] == "true"
}

// NeverReached is whether nothing can have been put on the cluster of sc through the hub.
func NeverReached(sc *v1beta1.SpokeCluster) bool {
	return sc.Status.ClusterInfo == nil && sc.Status.Connection != v1beta1.ConnectionStateConnected &&
		!slices.ContainsFunc(sc.Status.Planes, func(p v1beta1.SpokeClusterPlane) bool {
			return p.Stage != v1beta1.ClusterPlaneProvision && p.Run != nil
		})
}

// AtStake are those of members that may have data to lose. Nothing is on one that Applications were never let on, and there is no
// going back for one that its pool is having taken down.
func AtStake(members []*v1beta1.SpokeCluster) []*v1beta1.SpokeCluster {
	return slices.DeleteFunc(slices.Clone(members), func(sc *v1beta1.SpokeCluster) bool {
		return sc.Annotations[v1beta1.AnnotationPoolMemberPlaced] == "" || sc.DeletionTimestamp != nil && sc.Annotations[v1beta1.AnnotationPoolMemberDrained] != ""
	})
}

// On is what is on cluster, in namespaces where any are given, or nil where that is nothing. cli has to reach it.
func On(ctx context.Context, cli client.Reader, cluster string, namespaces ...string) *Data {
	ctx, cancel := context.WithTimeout(pkgmulticluster.WithCluster(ctx, cluster), timeout)
	defer cancel()
	var claims corev1.PersistentVolumeClaimList
	if err := cli.List(ctx, &claims); err != nil {
		return &Data{Cluster: cluster, Err: err}
	}
	bound := slices.DeleteFunc(claims.Items, func(c corev1.PersistentVolumeClaim) bool {
		return len(namespaces) > 0 && !slices.Contains(namespaces, c.Namespace) || c.Status.Phase != corev1.ClaimBound || c.Annotations[v1beta1.AnnotationDisposableData] == "true"
	})
	if len(bound) == 0 {
		return nil
	}
	// Where namespaces can't be read, none of them is known to be disposable.
	disposable := map[string]bool{}
	var all corev1.NamespaceList
	if err := cli.List(ctx, &all); err == nil {
		for _, ns := range all.Items {
			disposable[ns.Name] = ns.Annotations[v1beta1.AnnotationDisposableData] == "true"
		}
	}
	out := &Data{Cluster: cluster}
	for _, c := range bound {
		if !disposable[c.Namespace] {
			out.Claims = append(out.Claims, client.ObjectKeyFromObject(&c))
		}
	}
	if len(out.Claims) == 0 {
		return nil
	}
	slices.SortFunc(out.Claims, func(a, b types.NamespacedName) int { return cmp.Compare(a.String(), b.String()) })
	return out
}

// Kept is what is on those of clusters that may not go with their data.
func Kept(ctx context.Context, cli client.Reader, clusters []*v1beta1.SpokeCluster) []*Data {
	all := make([]*Data, len(clusters))
	var wg sync.WaitGroup
	turn := make(chan struct{}, atOnce)
	for i, sc := range clusters {
		if MayDelete(sc) {
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			turn <- struct{}{}
			defer func() { <-turn }()
			all[i] = On(ctx, cli, sc.Name)
		}()
	}
	wg.Wait()
	return slices.DeleteFunc(all, func(d *Data) bool { return d == nil })
}
