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

package operation

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/appkeeper"
	"github.com/oam-dev/kubevela/pkg/cue/definition"
)

func TestPlacements(t *testing.T) {
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "shop", Generation: 3}}
	type at struct{ component, trait, ns, cluster string }
	tracker := func(kind v1beta1.ResourceTrackerType, generation int64, all ...at) client.Object {
		of := app.DeepCopy()
		of.Generation = generation
		tracked := appkeeper.NewAppResourceTracker(of)
		rt, err := tracked.NewTracker(kind)
		require.NoError(t, err)
		rt.SetLabels(tracked.TrackerLabels())
		for _, a := range all {
			mr := v1beta1.ManagedResource{OAMObjectReference: common.OAMObjectReference{Component: a.component, Trait: a.trait}}
			mr.APIVersion, mr.Kind, mr.Namespace, mr.Name, mr.Cluster = "v1", "ConfigMap", a.ns, a.component+a.trait, a.cluster
			mr.Deleted = a.trait == "deleted"
			if mr.Deleted {
				mr.Trait = ""
			}
			rt.Spec.ManagedResources = append(rt.Spec.ManagedResources, mr)
		}
		return rt
	}
	root := tracker(v1beta1.ResourceTrackerTypeRoot, 3, at{"web", "", "team", ""}, at{"db", "", "data", "east"}, at{"db", "", "data", "west"})
	placed := func(target *v2alpha1.OperationTarget, services []common.ApplicationComponentStatus, trackers ...client.Object) []Placement {
		s := runtime.NewScheme()
		require.NoError(t, v1beta1.AddToScheme(s))
		a := app.DeepCopy()
		a.Status.Services = services
		out, err := Placements(context.Background(), fake.NewClientBuilder().WithScheme(s).WithObjects(trackers...).Build(), a, target)
		require.NoError(t, err)
		return out
	}
	component := func(name string) *v2alpha1.OperationTarget {
		return &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: "shop", Name: name}
	}

	require.Equal(t, []Placement{{Cluster: "east", Recorded: "east"}, {Cluster: "local"}, {Cluster: "west", Recorded: "west"}},
		placed(&v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetApplication, Name: "shop"}, nil, root), "an Application is wherever a component of it is")
	require.Equal(t, []Placement{{Cluster: "local", Namespaces: []string{"team"}}}, placed(component("web"), nil, root), "the hub, left blank")
	require.Empty(t, placed(component("db"), nil), "nothing dispatched yet")
	require.Equal(t, []Placement{{Cluster: "east", Recorded: "east", Namespaces: []string{"data"}}}, placed(component("db"), nil,
		tracker(v1beta1.ResourceTrackerTypeVersioned, 2, at{"db", "", "data", "east"}), tracker(v1beta1.ResourceTrackerTypeVersioned, 3)), "what an earlier revision left there is there")
	require.Empty(t, placed(component("db"), nil, tracker(v1beta1.ResourceTrackerTypeRoot, 3, at{"db", "scaler", "data", "local"}, at{"db", "deleted", "data", "east"})),
		"neither a trait's object nor one that is gone")
	require.Len(t, placed(component("db"), nil, tracker(v1beta1.ResourceTrackerTypeRoot, 3, at{"db", definition.AuxiliaryWorkload, "data", "east"})), 1, "but an output of its own")

	two := tracker(v1beta1.ResourceTrackerTypeRoot, 3, at{"db", "", "data", "east"}, at{"db", "", "rbac", "east"})
	at2 := placed(component("db"), nil, two)[0]
	_, err := at2.Namespace()
	require.ErrorContains(t, err, "more than one namespace of cluster east (data, rbac)")
	require.Equal(t, []string{"data"}, placed(component("db"), []common.ApplicationComponentStatus{{Name: "db", Namespace: "data", Cluster: "east"}, {Name: "db", Namespace: "rbac", Cluster: "west"}}, two)[0].Namespaces,
		"an object in a namespace of its own does not place its component there")
	require.Equal(t, []string{"team"}, placed(component("db"), nil, tracker(v1beta1.ResourceTrackerTypeRoot, 3, at{"db", "", "rbac", "east"}, at{"db", "", "team", "east"}))[0].Namespaces)
}
