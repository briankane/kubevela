/*
Copyright 2023 The KubeVela Authors.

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

package application

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	ctrlEvent "sigs.k8s.io/controller-runtime/pkg/event"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/crate/naming"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
)

const aws, gcp, web = "aws/v1/bucket", "gcp/v1/bucket", "webservice"

// shop is an Application under way, whose component files changes type.
type shop struct {
	t    *testing.T
	app  *v1beta1.Application
	objs []client.Object
	now  *v1beta1.ApplicationRevision
}

func newShop(t *testing.T) *shop {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableOperations, true)
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "prod", Name: "shop", UID: "shop", Generation: 100}}
	return &shop{t: t, app: app}
}

// rev adds the revision name, with files as typ, whose rollout succeeded at the minute at, or failed then if that is below
// 0. It has yet to end if that is 0.
func (s *shop) rev(name, typ string, at int) *shop {
	rev := &v1beta1.ApplicationRevision{ObjectMeta: metav1.ObjectMeta{Namespace: "prod", Name: name, Labels: map[string]string{oam.LabelAppName: "shop"}}}
	rev.Spec.Application.Spec.Components = []common.ApplicationComponent{{Name: "files", Type: typ}, {Name: "web", Type: web}}
	if at != 0 {
		rev.Status.Succeeded = at > 0
		rev.Status.Workflow = &common.WorkflowStatus{EndTime: metav1.Date(2026, 1, 1, 0, max(at, -at), 0, 0, time.UTC)}
	}
	s.objs, s.now = append(s.objs, rev), rev
	return s
}

// kept adds the root tracker, which has what revs applied of files in the hub.
func (s *shop) kept(revs ...string) *shop {
	s.put("root", 0)
	rt := s.objs[len(s.objs)-1].(*v1beta1.ResourceTracker)
	for _, rev := range revs {
		mr := inTracker("files", "")
		mr.Name = "of-" + rev
		if rev != "" {
			mr.Data = &runtime.RawExtension{Raw: []byte(`{"metadata":{"labels":{"app.oam.dev/appRevision":"` + rev + `"}}}`)}
		}
		rt.Spec.ManagedResources = append(rt.Spec.ManagedResources, mr)
	}
	return s
}

// put adds a tracker of what rev applied of files in clusters.
func (s *shop) put(rev string, generation int64, clusters ...string) *shop {
	rt := &v1beta1.ResourceTracker{ObjectMeta: metav1.ObjectMeta{Name: rev + "-rt", Labels: map[string]string{
		oam.LabelAppName: "shop", oam.LabelAppNamespace: "prod", oam.LabelAppUID: "shop", oam.LabelAppRevision: rev}}}
	rt.Spec.Type, rt.Spec.ApplicationGeneration = v1beta1.ResourceTrackerTypeVersioned, generation
	if generation == 0 {
		rt.Spec.Type = v1beta1.ResourceTrackerTypeRoot
	}
	for _, c := range clusters {
		rt.Spec.ManagedResources = append(rt.Spec.ManagedResources, inTracker("files", c))
	}
	s.objs = append(s.objs, rt)
	return s
}

// composed has the root tracker have files in the hub as a composition of type typ, which rev last ran.
func (s *shop) composed(typ, rev string) *shop {
	s.put("root", 0)
	rt := s.objs[len(s.objs)-1].(*v1beta1.ResourceTracker)
	rt.Spec.Compositions = []v1beta1.CompositionEntry{{Path: "files", Type: typ, AppRevision: rev, Cluster: "local", Namespace: "prod"}, {Path: "files/part", Type: web, Cluster: "local"}}
	return s
}

func inTracker(component, cluster string) v1beta1.ManagedResource {
	mr := v1beta1.ManagedResource{OAMObjectReference: common.OAMObjectReference{Component: component}}
	mr.APIVersion, mr.Kind, mr.Namespace, mr.Name, mr.Cluster = "v1", "ConfigMap", "prod", component, cluster
	return mr
}

func (s *shop) moves(from, to string) *shop {
	tmpl := &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "move-" + string(rune('a'+len(s.objs)))}}
	tmpl.Spec.Attach.Hook = &v2alpha1.OperationHook{Migrate: &v2alpha1.OperationMigration{From: from, To: to, Leftovers: v2alpha1.OperationLeftoversKeep}}
	s.objs = append(s.objs, tmpl)
	return s
}

// replaces installs the definition by, which replaces was.
func (s *shop) replaces(was, by string) *shop {
	def := &v1beta1.ComponentDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: by,
		Labels: map[string]string{naming.ReplacesLabel(was): "true"}, Annotations: map[string]string{naming.AnnoReplacesKey: was}}}
	s.objs = append(s.objs, def)
	return s
}

func (s *shop) hub() client.Client {
	sch := runtime.NewScheme()
	require.NoError(s.t, v1beta1.AddToScheme(sch))
	require.NoError(s.t, v2alpha1.AddToScheme(sch))
	return fake.NewClientBuilder().WithScheme(sch).WithObjects(s.objs...).WithStatusSubresource(&v2alpha1.Operation{}).Build()
}

func (s *shop) find(cli client.Client) *migrations {
	h := &AppHandler{Client: cli, apiReader: cli, app: s.app, currentAppRev: s.now}
	m, err := h.findMigrations(context.Background())
	require.NoError(s.t, err)
	return m
}

func (s *shop) files() common.ApplicationComponent {
	typ, _ := typeIn(s.now, "files")
	return common.ApplicationComponent{Name: "files", Type: typ}
}

func operationsIn(t *testing.T, cli client.Client) []v2alpha1.Operation {
	list := &v2alpha1.OperationList{}
	require.NoError(t, cli.List(context.Background(), list))
	return list.Items
}

func TestWhichChangeOfTypeIsMigrated(t *testing.T) {
	for name, tc := range map[string]struct {
		shop func(*shop) *shop
		// from is what it is migrated from, if it is.
		from, revision string
		// says is why it is not applied, if it is not migrated either.
		says string
	}{
		"a type it had": {shop: func(s *shop) *shop { return s.rev("v1", aws, 1).put("v1", 1, "").rev("v2", gcp, 0).moves(aws, gcp) },
			from: aws, revision: "v1"},
		"pinned to a version": {shop: func(s *shop) *shop {
			return s.rev("v1", aws+"@1.0.0", 1).put("v1", 1, "").rev("v2", gcp+"@v2", 0).moves(aws, gcp)
		}, from: aws, revision: "v1"},
		"no template": {shop: func(s *shop) *shop { return s.rev("v1", aws, 1).put("v1", 1, "").rev("v2", gcp, 0).moves(web, gcp) },
			says: "a component can't change from aws/v1/bucket to gcp/v1/bucket, as no migration covers it"},
		"no template at all": {shop: func(s *shop) *shop { return s.rev("v1", aws, 1).put("v1", 1, "").rev("v2", gcp, 0) },
			says: "a component can't change from aws/v1/bucket to gcp/v1/bucket, as no migration covers it"},
		"no template, for an addon's": {shop: func(s *shop) *shop {
			s.app.Namespace, s.app.Labels = "vela-system", map[string]string{oam.LabelAddonName: "shop"}
			s.rev("v1", aws, 1).put("v1", 1, "").rev("v2", gcp, 0)
			for _, o := range s.objs {
				if o.GetNamespace() != "" {
					o.SetNamespace("vela-system")
				} else {
					o.GetLabels()[oam.LabelAppNamespace] = "vela-system"
				}
			}
			return s
		}},
		"no template, for the one that replaces it": {shop: func(s *shop) *shop {
			return s.rev("v1", "store", 1).put("v1", 1, "").rev("v2", "bucket", 0).replaces("store", "bucket")
		}},
		"no template, back to the one it replaces": {shop: func(s *shop) *shop {
			return s.rev("v1", "bucket", 1).put("v1", 1, "").rev("v2", "store", 0).replaces("store", "bucket")
		}},
		"another version": {shop: func(s *shop) *shop {
			return s.rev("v1", gcp+"@v1", 1).put("v1", 1, "").rev("v2", gcp+"@v2", 0).moves(aws, gcp)
		}},
		"in another cluster only":           {shop: func(s *shop) *shop { return s.rev("v1", aws, 1).put("v1", 1, "eu").rev("v2", gcp, 0).moves(aws, gcp) }},
		"the first rollout":                 {shop: func(s *shop) *shop { return s.rev("v1", gcp, 0).put("v1", 1, "").moves(aws, gcp) }},
		"the first, kept for good":          {shop: func(s *shop) *shop { return s.rev("v1", gcp, 0).kept("v1").moves(aws, gcp) }},
		"the first, kept with nothing said": {shop: func(s *shop) *shop { return s.rev("v1", gcp, 0).kept("").moves(aws, gcp) }},
		"kept for good only": {shop: func(s *shop) *shop { return s.rev("v1", aws, 1).kept("v1").rev("v2", gcp, 0).moves(aws, gcp) },
			from: aws, revision: "v1"},
		"kept with nothing said": {shop: func(s *shop) *shop { return s.rev("v1", aws, 1).kept("").rev("v2", gcp, 0).moves(aws, gcp) },
			from: aws, revision: "v1"},
		"kept, by one that never finished": {shop: func(s *shop) *shop { return s.rev("v1", aws, 0).kept("v1").rev("v2", gcp, 0).moves(aws, gcp) },
			from: aws, revision: "v1"},
		"kept of a type before the last": {shop: func(s *shop) *shop {
			return s.rev("v1", web, 1).rev("v2", aws, 2).put("v2", 2, "eu").kept("v1").rev("v3", gcp, 0).moves(aws, gcp).moves(web, gcp)
		}},
		"kept by this rollout, where it was not before": {shop: func(s *shop) *shop {
			return s.rev("v1", aws, 1).put("v1", 1, "eu").rev("v2", gcp, 0).kept("v2").rev("v3", gcp, 0).moves(aws, gcp)
		}},
		"applied by this rollout, where it was not before": {shop: func(s *shop) *shop {
			return s.rev("v1", aws, 1).put("v1", 1, "eu").rev("v2", gcp, 0).put("v2", 2, "").moves(aws, gcp)
		}},
		"and edited since": {shop: func(s *shop) *shop {
			return s.rev("v1", aws, 1).put("v1", 1, "eu").rev("v2", gcp, 0).put("v2", 2, "").rev("v3", gcp, 0).moves(aws, gcp)
		}},
		"left from two rollouts ago": {shop: func(s *shop) *shop {
			return s.rev("v1", aws, 1).put("v1", 1, "").rev("v2", web, 2).put("v2", 2, "").rev("v3", gcp, 0).moves(aws, gcp)
		}, says: "a component can't change from webservice to gcp/v1/bucket"},
		"back at an earlier revision, and on": {shop: func(s *shop) *shop {
			return s.rev("v2", gcp, 2).rev("v1", aws, 3).put("v1", 3, "").rev("v3", gcp, 0).moves(aws, gcp)
		}, from: aws, revision: "v1"},
		"after one that failed before it": {shop: func(s *shop) *shop {
			return s.rev("v1", aws, 1).put("v1", 1, "").rev("v2", gcp, -2).rev("v3", gcp, 0).moves(aws, gcp)
		}, from: aws, revision: "v1"},
		"nothing left of the last, and edited since": {shop: func(s *shop) *shop {
			return s.rev("v1", aws, 1).rev("v2", gcp, 0).put("v2", 2, "").rev("v3", gcp, 0).moves(aws, gcp)
		}},
		"only an older one's left": {shop: func(s *shop) *shop {
			return s.put("gone", 1, "").rev("v1", aws, 2).rev("v2", gcp, 0).moves(aws, gcp)
		}, from: aws, revision: "v1"},
		"collected already": {shop: func(s *shop) *shop {
			s.rev("v1", aws, 1).put("v1", 1, "")
			s.objs[1].(*v1beta1.ResourceTracker).Spec.ManagedResources[0].Deleted = true
			return s.rev("v2", gcp, 0).moves(aws, gcp)
		}},
		"one whose rollout never finished": {shop: func(s *shop) *shop { return s.rev("v1", aws, 0).put("v1", 1, "").rev("v2", gcp, 0).moves(aws, gcp) },
			from: aws, revision: "v1"},
		"one that came after the last to finish": {shop: func(s *shop) *shop {
			return s.rev("v1", web, 1).put("v1", 1, "").rev("v2", aws, 0).put("v2", 2, "").rev("v3", gcp, 0).moves(aws, gcp)
		}, says: "a component can't change from webservice to gcp/v1/bucket"},
		"the latest of the same type": {shop: func(s *shop) *shop {
			return s.rev("v1", aws, 1).put("v1", 1, "").rev("v2", aws, 0).put("v2", 2, "").rev("v3", gcp, 0).moves(aws, gcp)
		}, from: aws, revision: "v2"},
		"an edit half way": {shop: func(s *shop) *shop {
			return s.rev("v1", aws, 1).put("v1", 1, "").rev("v2", gcp, 0).put("v2", 2, "").rev("v3", gcp, 0).moves(aws, gcp)
		}, from: aws, revision: "v1"},
		"put back half way": {shop: func(s *shop) *shop {
			return s.rev("v1", aws, 1).put("v1", 1, "").rev("v2", gcp, 0).put("v2", 2, "").rev("v3", aws, 0).moves(aws, gcp).moves(gcp, aws)
		}},
		"back to an earlier revision": {shop: func(s *shop) *shop {
			return s.rev("v2", gcp, 2).put("v2", 2, "").rev("v1", aws, 1).moves(gcp, aws)
		}, from: gcp, revision: "v2"},
		"kept from before the last to finish": {shop: func(s *shop) *shop {
			return s.rev("v1", aws, 1).put("v1", 1, "").rev("v2", gcp, 2).put("v2", 2, "").rev("v3", gcp, 0).moves(aws, gcp)
		}},
		"a third type half way": {shop: func(s *shop) *shop {
			return s.rev("v1", web, 1).put("v1", 1, "").rev("v2", aws, 0).put("v2", 2, "").rev("v3", gcp, 0).moves(aws, gcp).moves(web, gcp)
		}, says: "it was half way from webservice to aws/v1/bucket when it was changed to gcp/v1/bucket"},
		"a composition": {shop: func(s *shop) *shop {
			return s.rev("shop-v1", aws, 1).composed(aws, "shop-v1").rev("shop-v2", gcp, 0).moves(aws, gcp)
		},
			from: aws, revision: "shop-v1"},
		"a composition whose rollout never finished": {shop: func(s *shop) *shop {
			return s.rev("shop-v1", aws, 0).composed(aws, "").rev("shop-v2", gcp, 0).moves(aws, gcp)
		},
			from: aws, revision: "shop-v1"},
		"a composition that came after the last to finish": {shop: func(s *shop) *shop {
			return s.rev("shop-v1", web, 1).rev("shop-v2", aws, 0).composed(aws, "shop-v2").rev("shop-v3", gcp, 0).moves(aws, gcp)
		}, from: aws, revision: "shop-v2"},
		"a composition left from two rollouts ago": {shop: func(s *shop) *shop {
			return s.rev("shop-v1", aws, 1).composed(aws, "shop-v1").rev("shop-v2", web, 2).put("shop-v2", 2, "").rev("shop-v3", gcp, 0).moves(aws, gcp)
		}, says: "a component can't change from webservice to gcp/v1/bucket"},
		"a composition of the type it is now": {shop: func(s *shop) *shop {
			return s.rev("shop-v1", gcp, 1).composed(gcp, "shop-v1").rev("shop-v2", gcp, 0).moves(aws, gcp)
		}},
		"a composition, the latest of the same type": {shop: func(s *shop) *shop {
			return s.rev("shop-v1", aws, 1).rev("shop-v2", aws, 0).composed(aws, "shop-v2").rev("shop-v3", gcp, 0).moves(aws, gcp)
		}, from: aws, revision: "shop-v2"},
		"nobody knows what it was": {shop: func(s *shop) *shop { return s.put("gone", 1, "").rev("v2", gcp, 0).moves(aws, gcp) },
			says: "is not there to say which type it was"},
		"nobody knows, and nothing migrates to it": {shop: func(s *shop) *shop {
			return s.put("gone", 1, "").rev("v2", "azure/v1/bucket", 0).moves(aws, web)
		}},
		"two templates": {shop: func(s *shop) *shop {
			return s.rev("v1", aws, 1).put("v1", 1, "").rev("v2", gcp, 0).moves("aws/v*/bucket", gcp).moves("aws/v?/bucket", gcp)
		}, says: "more than one OperationTemplate"},
	} {
		t.Run(name, func(t *testing.T) {
			s := tc.shop(newShop(t))
			cli := s.hub()
			why := s.find(cli).run(s.files(), "")
			ops := operationsIn(t, cli)
			if tc.from == "" {
				require.Empty(t, ops)
				if tc.says == "" {
					require.Empty(t, why)
				} else {
					require.Contains(t, why, tc.says)
				}
				return
			}
			require.Len(t, ops, 1)
			require.Contains(t, why, "waits for Operation "+ops[0].Name)
			require.Equal(t, &v2alpha1.OperationMove{From: tc.from, To: bare(s.files().Type), Revision: tc.revision}, ops[0].Spec.Migration)
			require.Equal(t, []string{"local"}, ops[0].Spec.Clusters)
			require.True(t, metav1.IsControlledBy(&ops[0], s.app))
			require.Zero(t, *ops[0].Spec.Retention.TTLSecondsAfterFinished, "it is kept")
		})
	}
}

// moving is an Application whose files go from aws to gcp in the hub and eu.
func moving(t *testing.T) *shop {
	return newShop(t).rev("v1", aws, 1).put("v1", 1, "", "eu").rev("v2", gcp, 0).moves(aws, gcp)
}

func setPhase(t *testing.T, cli client.Client, phase v2alpha1.OperationPhase, message string) {
	for _, op := range operationsIn(t, cli) {
		op.Status.Phase, op.Status.Message = phase, message
		require.NoError(t, cli.Status().Update(context.Background(), &op))
	}
}

func TestAMigrationStartsWhereTheRolloutIs(t *testing.T) {
	s := moving(t)
	cli := s.hub()
	m := s.find(cli)
	require.Equal(t, "is to be migrated from aws/v1/bucket to gcp/v1/bucket", m.hold(s.files(), ""))
	require.Empty(t, operationsIn(t, cli), "looking starts nothing")
	require.False(t, m.has(inTracker("files", "")), "it is kept from drifting until then")

	m.run(s.files(), "")
	require.Len(t, operationsIn(t, cli), 1)
	require.True(t, m.has(inTracker("files", "")))
	require.False(t, m.has(inTracker("files", "eu")))
	require.False(t, m.has(inTracker("web", "")))
	require.False(t, m.has(v1beta1.ManagedResource{}))

	s.find(cli).run(s.files(), "eu")
	ops := operationsIn(t, cli)
	require.Len(t, ops, 2)
	require.NotEqual(t, ops[0].Spec.Clusters, ops[1].Spec.Clusters)

	s.find(cli).run(s.files(), "eu")
	require.Len(t, operationsIn(t, cli), 2, "it goes on with the one it started")
	require.Empty(t, m.run(common.ApplicationComponent{Name: "web", Type: web}, ""))

	cli = s.hub()
	require.Empty(t, s.find(cli).run(common.ApplicationComponent{Name: "files", Type: "azure/v1/bucket"}, ""), "an override's type is not the component's")
	require.Empty(t, operationsIn(t, cli))

	s = newShop(t).rev("v1", aws, 1).put("v1", 1, "").rev("v2", web, 0).moves(aws, gcp).moves(gcp, web)
	cli = s.hub()
	require.Empty(t, s.find(cli).run(common.ApplicationComponent{Name: "files", Type: gcp}, ""), "nor where that type has a migration")
	require.Empty(t, operationsIn(t, cli))
}

func TestAComponentWaitsUntilItsMigrationSucceeded(t *testing.T) {
	for phase, says := range map[v2alpha1.OperationPhase]string{
		"":                               "waits for Operation",
		v2alpha1.OperationPhaseRunning:   "waits for Operation",
		v2alpha1.OperationPhaseSuspended: ", which is Suspended (no such bucket), to migrate it from",
		v2alpha1.OperationPhaseFailed:    "is Failed: no such bucket. Restart it, skip it, or go back to aws/v1/bucket",
		v2alpha1.OperationPhaseCancelled: "is Cancelled: no such bucket. Restart it",
		v2alpha1.OperationPhaseSucceeded: "",
	} {
		t.Run(string(phase), func(t *testing.T) {
			s := moving(t)
			cli := s.hub()
			s.find(cli).run(s.files(), "")
			setPhase(t, cli, phase, "no such bucket")
			m := s.find(cli)
			why := m.run(s.files(), "")
			require.Equal(t, says == "", why == "", why)
			require.Contains(t, why, says)
			require.Equal(t, why, m.hold(s.files(), ""))
			require.Equal(t, says != "", m.has(inTracker("files", "")))
			require.Len(t, operationsIn(t, cli), 1)
		})
	}
}

func TestAComponentIsAppliedOnceItsMigrationIsSkipped(t *testing.T) {
	for _, phase := range []v2alpha1.OperationPhase{v2alpha1.OperationPhaseFailed, v2alpha1.OperationPhaseCancelled} {
		s := moving(t)
		cli := s.hub()
		s.find(cli).run(s.files(), "")
		setPhase(t, cli, phase, "no such bucket")
		op := operationsIn(t, cli)[0]
		was := op.DeepCopy()
		op.Status.Skipped = &v2alpha1.OperationSkipped{By: "ann", Time: metav1.Now()}
		require.True(t, migrationMoved(ctrlEvent.UpdateEvent{ObjectOld: was, ObjectNew: &op}))
		require.NoError(t, cli.Status().Update(context.Background(), &op))
		m := s.find(cli)
		require.Empty(t, m.run(s.files(), ""))
		require.False(t, m.has(inTracker("files", "")))
		require.Len(t, operationsIn(t, cli), 1)
	}
}

func TestAStartedMigrationOutlivesItsTemplate(t *testing.T) {
	s := moving(t)
	cli := s.hub()
	s.find(cli).run(s.files(), "")
	require.NoError(t, cli.DeleteAllOf(context.Background(), &v2alpha1.OperationTemplate{}, client.InNamespace("vela-system")))
	require.Contains(t, s.find(cli).run(s.files(), ""), "to migrate it from aws/v1/bucket to gcp/v1/bucket")
}

func TestAStartedMigrationOutlivesWhatItReplaced(t *testing.T) {
	s := newShop(t).rev("v1", aws, 1).kept("v1").rev("v2", gcp, 0).moves(aws, gcp)
	cli := s.hub()
	s.find(cli).run(s.files(), "")
	for _, obj := range s.objs {
		if rt, ok := obj.(*v1beta1.ResourceTracker); ok {
			require.NoError(t, cli.Delete(context.Background(), rt))
		}
	}
	s.kept("v2")
	require.NoError(t, cli.Create(context.Background(), s.objs[len(s.objs)-1]))
	require.Contains(t, s.find(cli).run(s.files(), ""), "to migrate it from aws/v1/bucket to gcp/v1/bucket")
}

func TestWhatItHadIsReadPastTheCache(t *testing.T) {
	s := moving(t)
	cli := s.hub()
	behind := moving(t)
	behind.objs[0].(*v1beta1.ApplicationRevision).Status.Succeeded = false
	h := &AppHandler{Client: behind.hub(), apiReader: cli, app: s.app, currentAppRev: s.now}
	m, err := h.findMigrations(context.Background())
	require.NoError(t, err)
	had, err := m.had("files", gcp, "local")
	require.NoError(t, err)
	require.Len(t, had, 1)
	require.False(t, had[0].finished.IsZero())
}

func TestAnUnwantedMigrationIsEnded(t *testing.T) {
	for name, tc := range map[string]struct {
		change func(*shop)
		until  string
		// says is why it is not applied once that has ended, if it is not.
		says string
	}{
		"put back": {change: func(s *shop) { s.now = s.objs[0].(*v1beta1.ApplicationRevision) }, until: "to end"},
		"a type past it": {change: func(s *shop) {
			s.now = s.now.DeepCopy()
			s.now.Name, s.now.Spec.Application.Spec.Components[0].Type = "v3", web
		}, until: "to end", says: "can't change from aws/v1/bucket to webservice"},
		"component taken out": {change: func(s *shop) {
			s.now = s.now.DeepCopy()
			s.now.Name, s.now.Spec.Application.Spec.Components = "v3", nil
		}},
	} {
		t.Run(name, func(t *testing.T) {
			s := moving(t)
			cli := s.hub()
			s.find(cli).run(s.files(), "")
			tc.change(s)
			m := s.find(cli)
			ops := operationsIn(t, cli)
			require.Len(t, ops, 1)
			require.Equal(t, v2alpha1.OperationActionTerminate, ops[0].Status.Request.Action)
			require.Equal(t, "Application shop", ops[0].Status.Request.By)
			if tc.until != "" {
				require.Contains(t, m.run(s.files(), ""), tc.until, "what it still does and the rollout would get in each other's way")
			}
			setPhase(t, cli, v2alpha1.OperationPhaseCancelled, "")
			why := s.find(cli).run(s.files(), "")
			require.Contains(t, why, tc.says)
			require.Equal(t, tc.says == "", why == "")
		})
	}
}

func TestAWorkflowThatIsDoneEndsWhatItNoLongerWaitsFor(t *testing.T) {
	s := moving(t)
	cli := s.hub()
	m := s.find(cli)
	require.Empty(t, m.end())
	m.run(s.files(), "")
	require.Contains(t, s.find(cli).end(), "has yet to end")
	require.NotNil(t, operationsIn(t, cli)[0].Status.Request)
	setPhase(t, cli, v2alpha1.OperationPhaseCancelled, "")
	require.Empty(t, s.find(cli).end())
}

func TestAnOperationOfThatNameIsNotTakenForIt(t *testing.T) {
	s := moving(t)
	cli := s.hub()
	s.find(cli).run(s.files(), "")
	op := operationsIn(t, cli)[0]
	op.OwnerReferences = nil
	require.NoError(t, cli.Update(context.Background(), &op))
	require.Contains(t, s.find(cli).run(s.files(), ""), "which is not the migration")
}

func TestMigrationsAreLookedForInARolloutOnly(t *testing.T) {
	var none *migrations
	require.Empty(t, none.run(common.ApplicationComponent{}, ""))
	require.Empty(t, none.end())
	require.False(t, none.has(inTracker("files", "")))

	s := moving(t)
	cli := s.hub()
	s.app.Status.Workflow = &common.WorkflowStatus{Finished: true}
	require.Nil(t, s.find(cli))
	s.app.Status.Workflow = nil
	s.find(cli).run(s.files(), "")
	s.app.Status.Workflow = &common.WorkflowStatus{Finished: true}
	require.NotNil(t, s.find(cli), "one that runs is seen to")
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableOperations, false)
	require.Nil(t, s.find(cli))
}

func TestWhatWakesAnApplicationThatWaits(t *testing.T) {
	op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: "prod", Name: "op"}}
	op.Spec.Target = &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: "shop", Name: "files"}
	require.Empty(t, migratedApplication(context.Background(), op))
	require.False(t, migrationMoved(ctrlEvent.UpdateEvent{ObjectOld: op, ObjectNew: over(op)}))
	op.Spec.Migration = &v2alpha1.OperationMove{From: aws, To: gcp, Revision: "v1"}
	got := migratedApplication(context.Background(), op)
	require.Len(t, got, 1)
	require.Equal(t, "prod/shop", got[0].String())
	require.False(t, migrationMoved(ctrlEvent.UpdateEvent{ObjectOld: op, ObjectNew: op.DeepCopy()}))
	require.True(t, migrationMoved(ctrlEvent.UpdateEvent{ObjectOld: op, ObjectNew: over(op)}))

	addon := operation.NewRemoval("drain", v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetAddon, Name: "kafka"}, v2alpha1.OperationRemoved{UID: "1", Addon: &v2alpha1.OperationRemovedAddon{}})
	got = migratedApplication(context.Background(), addon)
	require.Len(t, got, 1)
	require.Equal(t, "vela-system/addon-kafka", got[0].String())
	removing := addon.DeepCopy()
	removing.Status.Workflows = []v2alpha1.OperationWorkflowStatus{{Steps: []v2alpha1.OperationWorkflowStepStatus{{WorkflowStepStatus: workflowv1alpha1.WorkflowStepStatus{
		StepStatus: workflowv1alpha1.StepStatus{ID: "s", Type: operation.RemoveStepType, Phase: workflowv1alpha1.WorkflowStepPhaseRunning}}}}}}
	require.True(t, migrationMoved(ctrlEvent.UpdateEvent{ObjectOld: addon, ObjectNew: removing}), "it lets the addon go")
	require.Empty(t, migratedApplication(context.Background(), operation.NewRemoval("goodbye", v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetTenant, Name: "acme"}, v2alpha1.OperationRemoved{UID: "1"})))
}

func over(op *v2alpha1.Operation) *v2alpha1.Operation {
	out := op.DeepCopy()
	out.Status.Phase = v2alpha1.OperationPhaseSucceeded
	return out
}

func TestWhatIsLeftOver(t *testing.T) {
	type entry struct {
		component, cluster, rev string
		// after is whether its tracker is newer than the Operation.
		after bool
	}
	left := entry{component: "files", cluster: "", rev: "v1"}
	for name, tc := range map[string]struct {
		change func(*v2alpha1.Operation, *shop)
		entry  entry
		keeps  bool
	}{
		"kept":                        {entry: left, keeps: true},
		"of a revision that is gone":  {entry: entry{"files", "local", "v0", false}, keeps: true},
		"another component":           {entry: entry{"web", "", "v0", false}},
		"no component":                {entry: entry{"", "", "v1", false}},
		"another cluster":             {entry: entry{"files", "eu", "v1", false}},
		"of the new type":             {entry: entry{"files", "", "v2", false}},
		"not said for which revision": {entry: entry{"files", "", "", false}},
		"of the old type, but since":  {entry: entry{"files", "", "v1", true}},
		"the template deletes them": {entry: left, change: func(op *v2alpha1.Operation, _ *shop) {
			op.Status.Template.Spec.Attach.Migration().Leftovers = v2alpha1.OperationLeftoversDelete
		}},
		"one that ran no template":      {entry: left, change: func(op *v2alpha1.Operation, _ *shop) { op.Status.Template = nil }},
		"the migration did not succeed": {entry: left, change: func(op *v2alpha1.Operation, _ *shop) { op.Status.Phase = v2alpha1.OperationPhaseFailed }},
		"somebody skipped it": {entry: left, keeps: true, change: func(op *v2alpha1.Operation, _ *shop) {
			op.Status.Phase, op.Status.Skipped = v2alpha1.OperationPhaseFailed, &v2alpha1.OperationSkipped{By: "ann"}
		}},
		"skipped, of a template that deletes them": {entry: left, change: func(op *v2alpha1.Operation, _ *shop) {
			op.Status.Phase, op.Status.Skipped = v2alpha1.OperationPhaseFailed, &v2alpha1.OperationSkipped{By: "ann"}
			op.Status.Template.Spec.Attach.Migration().Leftovers = v2alpha1.OperationLeftoversDelete
		}},
		"skipped before it had read its template": {entry: left, keeps: true, change: func(op *v2alpha1.Operation, _ *shop) {
			op.Status.Phase, op.Status.Skipped, op.Status.Template = v2alpha1.OperationPhaseCancelled, &v2alpha1.OperationSkipped{By: "ann"}, nil
		}},
		"the component is of that type again": {entry: left, change: func(_ *v2alpha1.Operation, s *shop) {
			s.app.Spec.Components = []common.ApplicationComponent{{Name: "files", Type: aws + "@v2"}}
		}},
		"another component is of the old type": {entry: left, keeps: true, change: func(_ *v2alpha1.Operation, s *shop) {
			s.app.Spec.Components = []common.ApplicationComponent{{Name: "more", Type: aws}}
		}},
	} {
		t.Run(name, func(t *testing.T) {
			s := moving(t)
			cli := s.hub()
			s.find(cli).run(s.files(), "")
			op := operationsIn(t, cli)[0]
			op.CreationTimestamp = metav1.Date(2026, 1, 1, 1, 0, 0, 0, time.UTC)
			require.NoError(t, cli.Update(context.Background(), &op))
			op.Status.Phase = v2alpha1.OperationPhaseSucceeded
			op.Status.Template = &v2alpha1.OperationTemplateSnapshot{}
			op.Status.Template.Spec.Attach.Hook = &v2alpha1.OperationHook{Migrate: &v2alpha1.OperationMigration{From: aws, To: gcp, Leftovers: v2alpha1.OperationLeftoversKeep}}
			if tc.change != nil {
				tc.change(&op, s)
			}
			require.NoError(t, cli.Status().Update(context.Background(), &op))

			rt := &v1beta1.ResourceTracker{ObjectMeta: metav1.ObjectMeta{CreationTimestamp: op.CreationTimestamp}}
			if tc.entry.after {
				rt.CreationTimestamp = metav1.NewTime(op.CreationTimestamp.Add(time.Minute))
			}
			obj := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{oam.LabelAppRevision: tc.entry.rev}}}
			keep := (&AppHandler{Client: cli, app: s.app}).leftovers(context.Background())
			got, err := keep(rt, inTracker(tc.entry.component, tc.entry.cluster), obj)
			require.NoError(t, err)
			require.Equal(t, tc.keeps, got)
			if tc.entry.after {
				rt.Spec.Type = v1beta1.ResourceTrackerTypeRoot
				got, err = keep(rt, inTracker(tc.entry.component, tc.entry.cluster), obj)
				require.NoError(t, err)
				require.True(t, got, "the root tracker is as old as the Application, whatever it records")
			}
		})
	}
}

func TestLeftoversAreCollectedWhereOperationsAreOff(t *testing.T) {
	s := newShop(t)
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableOperations, false)
	require.Nil(t, (&AppHandler{Client: s.hub(), app: s.app}).leftovers(context.Background()))
}

func TestAStepThatStartsOrEndsWakesTheRollout(t *testing.T) {
	was := &v2alpha1.Operation{Spec: v2alpha1.OperationSpec{Migration: &v2alpha1.OperationMove{}}}
	is := was.DeepCopy()
	is.Status.Workflows = []v2alpha1.OperationWorkflowStatus{{Steps: []v2alpha1.OperationWorkflowStepStatus{{}}}}
	step := &is.Status.Workflows[0].Steps[0].StepStatus
	step.ID, step.Type, step.Phase = "one", operation.MigrateStepType, "running"
	require.True(t, migrationMoved(ctrlEvent.UpdateEvent{ObjectOld: was, ObjectNew: is}))
	step.Type = "note"
	require.False(t, migrationMoved(ctrlEvent.UpdateEvent{ObjectOld: was, ObjectNew: is}))
}

func TestAPolicyDoesNotSayWhoChangedAType(t *testing.T) {
	for _, key := range []string{oam.AnnotationComponentTypeChangedBy, oam.AnnotationComponentChangedBy} {
		app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Annotations: map[string]string{key: "ann"}}}
		applyPolicyResult(app, RenderedPolicyResult{Enabled: true, Transforms: &PolicyOutput{Annotations: map[string]string{key: "bob", "team": "shop"}}})
		require.Equal(t, map[string]string{key: "ann", "team": "shop"}, app.Annotations)
		output := map[string]string{key: "bob"}
		require.Equal(t, []string{key}, dropWebhookAnnotations(output))
		require.Empty(t, output)
	}
}
