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
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	ctrlrec "github.com/kubevela/pkg/controller/reconciler"
	"github.com/kubevela/pkg/controller/sharding"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/klog/v2"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam"
)

const (
	// annotationTakenOver is on an Application that a plane is to be deployed without, and since when nothing else is to
	// touch what it deployed.
	annotationTakenOver = "cluster.oam.dev/taken-over-at"
	// settleTime is how long whoever was reconciling such an Application has to finish.
	settleTime = 15 * time.Second
)

// former are the Applications that planes of sc are deployed as, which KubeVela stored one of for each plane at first. The
// oldest is first.
func (a *Deployer) former(ctx context.Context, sc *v1beta1.SpokeCluster) ([]v1beta1.Application, error) {
	var list v1beta1.ApplicationList
	if err := a.live().List(ctx, &list, client.InNamespace(sc.Namespace), labelsFor(sc), client.HasLabels{LabelPlane}); err != nil {
		return nil, err
	}
	slices.SortStableFunc(list.Items, func(a, b v1beta1.Application) int {
		return cmp.Or(a.CreationTimestamp.Compare(b.CreationTimestamp.Time), strings.Compare(a.Name, b.Name))
	})
	return list.Items, nil
}

// takeOver has sc have what its planes' Applications did, and deletes them. It says by plane what it waits for of those that
// are still there.
func (a *Deployer) takeOver(ctx context.Context, sc *v1beta1.SpokeCluster) (map[string]string, error) {
	if _, done := a.takenOver.Load(sc.UID); done {
		return nil, nil
	}
	apps, err := a.former(ctx, sc)
	if err != nil {
		return nil, err
	}
	waits := map[string]string{}
	for i := range apps {
		app := &apps[i]
		plane := app.Labels[LabelPlane]
		since, marked := app.Annotations[annotationTakenOver]
		if !marked {
			if ctrlrec.IsPaused(app) && app.DeletionTimestamp == nil {
				waits[plane] = "Application " + app.Name + ", which has set it up so far, is paused: resume it to have the plane updated"
				continue
			}
			was := app.DeepCopy()
			ctrlrec.SetPause(app, true)
			metav1.SetMetaDataAnnotation(&app.ObjectMeta, annotationTakenOver, time.Now().UTC().Format(time.RFC3339Nano))
			if err := a.Client.Patch(ctx, app, client.MergeFrom(was)); client.IgnoreNotFound(err) != nil {
				return nil, err
			}
		}
		if at, err := time.Parse(time.RFC3339Nano, since); !marked || (err == nil && time.Since(at) < a.settle()) {
			waits[plane] = "taking over what Application " + app.Name + " deployed"
			continue
		}
		if err := a.inherit(ctx, sc, plane, app); err != nil {
			return nil, fmt.Errorf("cannot take over what Application %s deployed: %w", app.Name, err)
		}
		klog.InfoS("A plane is no longer deployed as an Application", "cluster", klog.KObj(sc), "plane", plane, "application", app.Name)
	}
	if len(waits) == 0 {
		a.takenOver.Store(sc.UID, true)
	}
	return waits, nil
}

func (a *Deployer) settle() time.Duration {
	if a.Settle > 0 {
		return a.Settle
	}
	return settleTime
}

// inherit has a plane carry on from where app is, and deletes app. Each step may be done again.
func (a *Deployer) inherit(ctx context.Context, sc *v1beta1.SpokeCluster, plane string, app *v1beta1.Application) error {
	run := a.run(sc, plane)
	if run.State() == nil {
		if err := run.Inherit(ctx, app, app.Annotations[oam.AnnotationPublishVersion]); err != nil {
			return err
		}
	}
	if err := a.handOver(ctx, sc, app); err != nil {
		return err
	}
	if err := a.drop(ctx, app); err != nil {
		return err
	}
	// What was still being written as the first look was taken.
	return a.handOver(ctx, sc, app)
}

// handOver has the records of app be sc's.
func (a *Deployer) handOver(ctx context.Context, sc *v1beta1.SpokeCluster, app *v1beta1.Application) error {
	var trackers v1beta1.ResourceTrackerList
	if err := a.live().List(ctx, &trackers, client.MatchingLabels{oam.LabelAppName: app.Name, oam.LabelAppNamespace: app.Namespace}); err != nil {
		return err
	}
	var revisions v1beta1.ApplicationRevisionList
	var maps corev1.ConfigMapList
	var secrets corev1.SecretList
	for _, list := range []client.ObjectList{&revisions, &maps, &secrets} {
		if err := a.live().List(ctx, list, client.InNamespace(app.Namespace)); err != nil {
			return err
		}
	}
	var all []client.Object
	for i := range trackers.Items {
		all = append(all, &trackers.Items[i])
	}
	for i := range revisions.Items {
		all = append(all, &revisions.Items[i])
	}
	for i := range maps.Items {
		all = append(all, &maps.Items[i])
	}
	for i := range secrets.Items {
		all = append(all, &secrets.Items[i])
	}
	to := a.run(sc, app.Labels[LabelPlane]).Owner()
	for _, o := range all {
		was, theirs := o.DeepCopyObject().(client.Object), false
		if o.GetLabels()[oam.LabelAppUID] == string(app.UID) {
			o.GetLabels()[oam.LabelAppUID], theirs = string(sc.UID), true
		}
		refs := o.GetOwnerReferences()
		for i := range refs {
			if refs[i].UID == app.UID {
				refs[i].APIVersion, refs[i].Kind, refs[i].Name, refs[i].UID, theirs = to.APIVersion, to.Kind, to.Name, to.UID, true
			}
		}
		if !theirs {
			continue
		}
		o.SetOwnerReferences(refs)
		if _, scheduled := sharding.GetScheduledShardID(o); scheduled {
			sharding.SetScheduledShardID(o, sharding.ShardID)
		}
		if err := client.IgnoreNotFound(a.Client.Patch(ctx, o, client.MergeFrom(was))); err != nil {
			return err
		}
	}
	return nil
}

// leave has whatever the planes' Applications deployed stay, with nothing kept of them.
func (a *Deployer) leave(ctx context.Context, sc *v1beta1.SpokeCluster) error {
	apps, err := a.former(ctx, sc)
	if err != nil {
		return err
	}
	for i := range apps {
		app := &apps[i]
		if !ctrlrec.IsPaused(app) {
			// So its controller does not take what it made away.
			was := app.DeepCopy()
			ctrlrec.SetPause(app, true)
			if err := a.Client.Patch(ctx, app, client.MergeFrom(was)); err != nil {
				return client.IgnoreNotFound(err)
			}
		}
		trackers, err := a.trackers(ctx, app.Name, app.Namespace, app.UID)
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
