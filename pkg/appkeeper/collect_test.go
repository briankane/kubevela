/*
Copyright 2021 The KubeVela Authors.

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

package appkeeper

import (
	"context"
	"testing"

	"github.com/crossplane/crossplane-runtime/v2/pkg/test"
	"github.com/pkg/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apiserver/pkg/authentication/user"
	"k8s.io/apiserver/pkg/endpoints/request"
	"sigs.k8s.io/controller-runtime/pkg/client"

	apicommon "github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/resourcekeeper"
	"github.com/oam-dev/kubevela/pkg/resourcetracker"
)

func TestApplicationRevisionsAreCollectedToTheLimit(t *testing.T) {
	type fields struct {
		resourceKeeper *resourceKeeperFixture
		cfg            *gcConfigFixture
	}
	tests := []struct {
		name    string
		fields  fields
		wantErr bool
	}{
		{
			name: "cleanUpApplicationRevision and cleanUpWorkflowComponentRevision success",
			fields: fields{
				resourceKeeper: &resourceKeeperFixture{
					Client: test.NewMockClient(),
					app:    &v1beta1.Application{},
				},
				cfg: &gcConfigFixture{
					disableApplicationRevisionGC: false,
					disableComponentRevisionGC:   false,
				},
			},
		},
		{
			name: "failed",
			fields: fields{
				resourceKeeper: &resourceKeeperFixture{
					Client: &test.MockClient{
						MockGet:         test.NewMockGetFn(errors.New("mock")),
						MockList:        test.NewMockListFn(errors.New("mock")),
						MockCreate:      test.NewMockCreateFn(errors.New("mock")),
						MockDelete:      test.NewMockDeleteFn(errors.New("mock")),
						MockDeleteAllOf: test.NewMockDeleteAllOfFn(errors.New("mock")),
						MockUpdate:      test.NewMockUpdateFn(errors.New("mock")),
						MockPatch:       test.NewMockPatchFn(errors.New("mock")),
					},
					app: &v1beta1.Application{},
				},
				cfg: &gcConfigFixture{
					disableApplicationRevisionGC: false,
					disableComponentRevisionGC:   false,
				},
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := &gcHandlerFixture{
				resourceKeeper: tt.fields.resourceKeeper,
				cfg:            tt.fields.cfg,
			}
			c, st := h.collector()
			if err := c.gcRevisions(context.Background(), st); (err != nil) != tt.wantErr {
				t.Errorf("gcRevisions() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func Test_cleanUpApplicationRevision(t *testing.T) {
	type args struct {
		h *gcHandlerFixture
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{
			name: "clean up app-v2",
			args: args{
				h: &gcHandlerFixture{
					resourceKeeper: &resourceKeeperFixture{
						Client: &test.MockClient{
							MockList: func(ctx context.Context, list client.ObjectList, opts ...client.ListOption) error {
								l, _ := list.(*v1beta1.ApplicationRevisionList)
								l.Items = []v1beta1.ApplicationRevision{
									{
										ObjectMeta: metav1.ObjectMeta{
											Name: "app-v1",
										},
									},
									{
										ObjectMeta: metav1.ObjectMeta{
											Name: "app-v2",
										},
									},
									{
										ObjectMeta: metav1.ObjectMeta{
											Name: "app-v3",
										},
									},
								}
								return nil
							},
							MockDelete: test.NewMockDeleteFn(nil),
						},
						app: &v1beta1.Application{
							Status: apicommon.AppStatus{
								LatestRevision: &apicommon.Revision{
									Name: "app-v1",
								},
							},
						},
					},
					cfg: &gcConfigFixture{
						disableApplicationRevisionGC: false,
						appRevisionLimit:             1,
					},
				},
			},
		},
		{
			name: "disabled",
			args: args{
				h: &gcHandlerFixture{
					cfg: &gcConfigFixture{
						disableApplicationRevisionGC: true,
					},
				},
			},
		},
		{
			name: "list failed",
			args: args{
				h: &gcHandlerFixture{
					resourceKeeper: &resourceKeeperFixture{
						Client: &test.MockClient{
							MockList: test.NewMockListFn(errors.New("mock")),
						},
						app: &v1beta1.Application{},
					},
					cfg: &gcConfigFixture{
						disableApplicationRevisionGC: false,
						appRevisionLimit:             1,
					},
				},
			},
			wantErr: true,
		},
		{
			name: "delete failed",
			args: args{
				h: &gcHandlerFixture{
					resourceKeeper: &resourceKeeperFixture{
						Client: &test.MockClient{
							MockList: func(ctx context.Context, list client.ObjectList, opts ...client.ListOption) error {
								l, _ := list.(*v1beta1.ApplicationRevisionList)
								l.Items = []v1beta1.ApplicationRevision{
									{
										ObjectMeta: metav1.ObjectMeta{
											Name: "app-v1",
										},
									},
									{
										ObjectMeta: metav1.ObjectMeta{
											Name: "app-v2",
										},
									},
									{
										ObjectMeta: metav1.ObjectMeta{
											Name: "app-v3",
										},
									},
								}
								return nil
							},
							MockDelete: test.NewMockDeleteFn(errors.New("mock")),
						},
						app: &v1beta1.Application{
							Status: apicommon.AppStatus{
								LatestRevision: &apicommon.Revision{
									Name: "app-v1",
								},
							},
						},
					},
					cfg: &gcConfigFixture{
						disableApplicationRevisionGC: false,
						appRevisionLimit:             1,
					},
				},
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, st := tt.args.h.collector()
			if err := c.cleanUpApplicationRevision(context.Background(), st); (err != nil) != tt.wantErr {
				t.Errorf("cleanUpApplicationRevision() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func Test_cleanUpWorkflowComponentRevision(t *testing.T) {
	type args struct {
		h *gcHandlerFixture
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{
			name: "clean up found revisions",
			args: args{
				h: &gcHandlerFixture{
					resourceKeeper: &resourceKeeperFixture{
						_crRT: &v1beta1.ResourceTracker{},
						Client: &test.MockClient{
							MockGet: func(ctx context.Context, key client.ObjectKey, obj client.Object) error {
								if key.Name == "revision3" {
									return kerrors.NewNotFound(schema.GroupResource{}, "")
								}
								o, _ := obj.(*unstructured.Unstructured)
								o.SetLabels(map[string]string{
									oam.LabelAppComponentRevision: "revision1",
								})
								return nil
							},
							MockDelete: test.NewMockDeleteFn(nil),
							MockUpdate: test.NewMockUpdateFn(nil),
							MockList: func(ctx context.Context, list client.ObjectList, opts ...client.ListOption) error {
								l, _ := list.(*appsv1.ControllerRevisionList)
								l.Items = []appsv1.ControllerRevision{
									{
										ObjectMeta: metav1.ObjectMeta{Name: "revision1", Namespace: "default"},
										Revision:   1,
									},
									{
										ObjectMeta: metav1.ObjectMeta{Name: "revision2", Namespace: "default"},
										Revision:   2,
									},
									{
										ObjectMeta: metav1.ObjectMeta{Name: "revision3", Namespace: "default"},
										Revision:   3,
									},
								}
								return nil
							},
						},
						app: &v1beta1.Application{
							Status: apicommon.AppStatus{
								AppliedResources: []apicommon.ClusterObjectReference{
									{
										ObjectReference: corev1.ObjectReference{
											Namespace:  "default",
											Name:       "revision1",
											APIVersion: appsv1.SchemeGroupVersion.String(),
											Kind:       "Deployment",
										},
									},
									{
										ObjectReference: corev1.ObjectReference{
											Namespace:  "default",
											Name:       "revision3",
											APIVersion: appsv1.SchemeGroupVersion.String(),
											Kind:       "Deployment",
										},
									},
								},
							},
							ObjectMeta: metav1.ObjectMeta{}}},
					cfg: &gcConfigFixture{
						disableComponentRevisionGC: false,
						appRevisionLimit:           1,
					},
				},
			},
		},
		{
			name: "no need clean up",
			args: args{
				h: &gcHandlerFixture{
					resourceKeeper: &resourceKeeperFixture{
						_crRT: &v1beta1.ResourceTracker{},
						Client: &test.MockClient{
							MockGet: func(ctx context.Context, key client.ObjectKey, obj client.Object) error {
								o, _ := obj.(*unstructured.Unstructured)
								o.SetLabels(map[string]string{
									oam.LabelAppComponentRevision: "revision1",
								})
								return nil
							},
							MockDelete: test.NewMockDeleteFn(nil),
							MockUpdate: test.NewMockUpdateFn(nil),
							MockList: func(ctx context.Context, list client.ObjectList, opts ...client.ListOption) error {
								l, _ := list.(*appsv1.ControllerRevisionList)
								l.Items = []appsv1.ControllerRevision{
									{
										ObjectMeta: metav1.ObjectMeta{Name: "revision1", Namespace: "default"},
										Revision:   1,
									},
								}
								return nil
							},
						},
						app: &v1beta1.Application{
							Status: apicommon.AppStatus{
								AppliedResources: []apicommon.ClusterObjectReference{
									{},
								},
							},
							ObjectMeta: metav1.ObjectMeta{}}},
					cfg: &gcConfigFixture{
						disableComponentRevisionGC: false,
						appRevisionLimit:           1,
					},
				},
			},
		},
		{
			name: "disabled",
			args: args{
				h: &gcHandlerFixture{
					cfg: &gcConfigFixture{
						disableComponentRevisionGC: true,
					},
				},
			},
		},
		{
			name: "get failed",
			args: args{
				h: &gcHandlerFixture{
					resourceKeeper: &resourceKeeperFixture{
						Client: &test.MockClient{
							MockGet: test.NewMockGetFn(errors.New("mock")),
						},
						app: &v1beta1.Application{
							Status: apicommon.AppStatus{
								AppliedResources: []apicommon.ClusterObjectReference{
									{},
								},
							},
							ObjectMeta: metav1.ObjectMeta{}}},
					cfg: &gcConfigFixture{
						disableComponentRevisionGC: false,
						appRevisionLimit:           1,
					},
				},
			},
			wantErr: true,
		},
		{
			name: "list failed",
			args: args{
				h: &gcHandlerFixture{
					resourceKeeper: &resourceKeeperFixture{
						Client: &test.MockClient{
							MockGet: func(ctx context.Context, key client.ObjectKey, obj client.Object) error {
								o, _ := obj.(*unstructured.Unstructured)
								o.SetLabels(map[string]string{
									oam.LabelAppComponentRevision: "revision1",
								})
								return nil
							},
							MockList: test.NewMockListFn(errors.New("mock")),
						},
						app: &v1beta1.Application{
							Status: apicommon.AppStatus{
								AppliedResources: []apicommon.ClusterObjectReference{
									{},
								},
							},
							ObjectMeta: metav1.ObjectMeta{}}},
					cfg: &gcConfigFixture{
						disableComponentRevisionGC: false,
						appRevisionLimit:           1,
					},
				},
			},
			wantErr: true,
		},
		{
			name: "deleteComponentRevision failed",
			args: args{
				h: &gcHandlerFixture{
					resourceKeeper: &resourceKeeperFixture{
						_crRT: &v1beta1.ResourceTracker{},
						Client: &test.MockClient{
							MockGet: func(ctx context.Context, key client.ObjectKey, obj client.Object) error {
								o, _ := obj.(*unstructured.Unstructured)
								o.SetLabels(map[string]string{
									oam.LabelAppComponentRevision: "revision1",
								})
								return nil
							},
							MockDelete: test.NewMockDeleteFn(errors.New("mock")),
							MockUpdate: test.NewMockUpdateFn(nil),
							MockList: func(ctx context.Context, list client.ObjectList, opts ...client.ListOption) error {
								l, _ := list.(*appsv1.ControllerRevisionList)
								l.Items = []appsv1.ControllerRevision{
									{
										ObjectMeta: metav1.ObjectMeta{Name: "revision1", Namespace: "default"},
										Revision:   1,
									},
									{
										ObjectMeta: metav1.ObjectMeta{Name: "revision2", Namespace: "default"},
										Revision:   2,
									},
									{
										ObjectMeta: metav1.ObjectMeta{Name: "revisio3", Namespace: "default"},
										Revision:   3,
									},
								}
								return nil
							},
						},
						app: &v1beta1.Application{
							Status: apicommon.AppStatus{
								AppliedResources: []apicommon.ClusterObjectReference{
									{},
								},
							},
							ObjectMeta: metav1.ObjectMeta{}}},
					cfg: &gcConfigFixture{
						disableComponentRevisionGC: false,
						appRevisionLimit:           1,
					},
				},
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, st := tt.args.h.collector()
			if err := c.cleanUpComponentRevision(context.Background(), st); (err != nil) != tt.wantErr {
				t.Errorf("cleanUpComponentRevision() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// Fixtures for the Application collector: the trackers a garbage-collection pass would have
// marked, as the CollectState the keeper hands to Options.Collect.
type resourceKeeperFixture struct {
	Client client.Client
	app    *v1beta1.Application
	_crRT  *v1beta1.ResourceTracker
}

type gcConfigFixture struct {
	disableApplicationRevisionGC bool
	disableComponentRevisionGC   bool
	appRevisionLimit             int
}

type gcHandlerFixture struct {
	resourceKeeper *resourceKeeperFixture
	cfg            *gcConfigFixture
}

func (h *gcHandlerFixture) collector() (*appCollector, resourcekeeper.CollectState) {
	if h.resourceKeeper == nil { // cases that return before touching the keeper
		h.resourceKeeper = &resourceKeeperFixture{app: &v1beta1.Application{}}
	}
	app := h.resourceKeeper.app
	c := &appCollector{cli: h.resourceKeeper.Client, app: app, tracked: NewAppResourceTracker(app), crRT: h.resourceKeeper._crRT}
	return c, resourcekeeper.CollectState{
		Trackers:                   resourcetracker.Trackers{ComponentRevision: h.resourceKeeper._crRT},
		RevisionLimit:              h.cfg.appRevisionLimit,
		DisableRevisionGC:          h.cfg.disableApplicationRevisionGC,
		DisableComponentRevisionGC: h.cfg.disableComponentRevisionGC,
	}
}

// A component whose kind is no longer served (its CRD deleted, as a crate that
// ships the CRD and its resources leaves on removal) is gone, not a failure.
func TestComponentRevisionCleanupTreatsAnUnservedKindAsGone(t *testing.T) {
	gvk := schema.GroupVersionKind{Group: "kit.example.com", Version: "v1alpha1", Kind: "WidgetClass"}
	deleted := map[string]bool{}
	h := &gcHandlerFixture{
		resourceKeeper: &resourceKeeperFixture{
			_crRT: &v1beta1.ResourceTracker{},
			Client: &test.MockClient{
				MockGet: func(ctx context.Context, key client.ObjectKey, obj client.Object) error {
					return &meta.NoKindMatchError{GroupKind: gvk.GroupKind(), SearchedVersions: []string{gvk.Version}}
				},
				MockDelete: func(ctx context.Context, obj client.Object, _ ...client.DeleteOption) error {
					deleted[obj.GetName()] = true
					return nil
				},
				MockUpdate: test.NewMockUpdateFn(nil),
				MockList: func(ctx context.Context, list client.ObjectList, opts ...client.ListOption) error {
					l, _ := list.(*appsv1.ControllerRevisionList)
					l.Items = []appsv1.ControllerRevision{
						{ObjectMeta: metav1.ObjectMeta{Name: "widget-v1", Namespace: "default"}, Revision: 1},
						{ObjectMeta: metav1.ObjectMeta{Name: "widget-v2", Namespace: "default"}, Revision: 2},
					}
					return nil
				},
			},
			app: &v1beta1.Application{Status: apicommon.AppStatus{AppliedResources: []apicommon.ClusterObjectReference{{
				ObjectReference: corev1.ObjectReference{Namespace: "default", Name: "widget", APIVersion: gvk.GroupVersion().String(), Kind: gvk.Kind},
			}}}},
		},
		cfg: &gcConfigFixture{appRevisionLimit: 1},
	}
	c, st := h.collector()
	require.NoError(t, c.cleanUpComponentRevision(context.Background(), st))
	assert.True(t, deleted["widget-v1"], "the revisions past the limit are still collected")
}

// A component-revision tracker whose write fails keeps its records and finalizer in memory, so
// they still match the stored tracker.
func TestComponentRevisionTrackerKeptAsItWasAfterAFailedWrite(t *testing.T) {
	now := metav1.Now()
	rt := &v1beta1.ResourceTracker{ObjectMeta: metav1.ObjectMeta{Name: "app-comp-rev", DeletionTimestamp: &now, Finalizers: []string{resourcetracker.Finalizer}}}
	cli := &test.MockClient{MockUpdate: test.NewMockUpdateFn(errors.New("simulated update failure"))}
	c := &appCollector{cli: cli, app: &v1beta1.Application{}, crRT: rt}
	err := c.gcComponentRevisionTracker(context.Background(), resourcekeeper.CollectState{InUseComponents: func() map[string]bool { return nil }})
	require.Error(t, err)
	require.Equal(t, []string{resourcetracker.Finalizer}, rt.GetFinalizers())
}

// An Application whose project lost a cluster still finishes: what it applied there is looked up, and the component
// revisions of its own collected, as KubeVela. Another Application's revision stays the requester's to delete.
func TestComponentRevisionsAreCollectedOnAClusterItLost(t *testing.T) {
	someone := func(ctx context.Context) bool { u, ok := request.UserFrom(ctx); return ok && u != nil }
	resourcekeeper.SetDeletesAsSelf(someone)
	t.Cleanup(func() { resourcekeeper.SetDeletesAsSelf(nil) })
	forbidden := kerrors.NewForbidden(schema.GroupResource{Resource: "clustergateways"}, "lost", nil)
	refuse := func(ctx context.Context) error {
		if someone(ctx) {
			return forbidden
		}
		return nil
	}
	for name, tc := range map[string]struct {
		app     string
		refused bool
	}{"its own": {app: "a"}, "another's": {app: "b", refused: true}} {
		t.Run(name, func(t *testing.T) {
			app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: "a", Namespace: "default"}}
			app.Status.AppliedResources = []apicommon.ClusterObjectReference{{Cluster: "lost",
				ObjectReference: corev1.ObjectReference{Namespace: "default", Name: "web", APIVersion: "apps/v1", Kind: "Deployment"}}}
			rev := metav1.ObjectMeta{Name: "web-v1", Namespace: "default", ResourceVersion: "1",
				Labels: map[string]string{oam.LabelAppName: tc.app, oam.LabelAppNamespace: "default"}}
			var deleted []string
			cli := &test.MockClient{
				MockGet: func(ctx context.Context, key client.ObjectKey, obj client.Object) error {
					if cr, ok := obj.(*appsv1.ControllerRevision); ok {
						cr.ObjectMeta = rev
					}
					return refuse(ctx)
				},
				MockList: func(ctx context.Context, list client.ObjectList, _ ...client.ListOption) error {
					list.(*appsv1.ControllerRevisionList).Items = []appsv1.ControllerRevision{{ObjectMeta: rev}}
					return refuse(ctx)
				},
				MockDelete: func(ctx context.Context, obj client.Object, _ ...client.DeleteOption) error {
					if err := refuse(ctx); err != nil {
						return err
					}
					deleted = append(deleted, obj.GetName())
					return nil
				},
				MockUpdate: test.NewMockUpdateFn(nil),
			}
			tracker := func() *v1beta1.ResourceTracker {
				rt := &v1beta1.ResourceTracker{}
				rt.Spec.ManagedResources = []v1beta1.ManagedResource{{ClusterObjectReference: apicommon.ClusterObjectReference{Cluster: "lost",
					ObjectReference: corev1.ObjectReference{Namespace: "default", Name: "web-v1", APIVersion: "apps/v1", Kind: "ControllerRevision"}}}}
				return rt
			}
			as := func(ctx context.Context) context.Context {
				return request.WithUser(ctx, &user.DefaultInfo{Name: "project"})
			}
			c := &appCollector{cli: cli, app: app, tracked: NewAppResourceTracker(app), requester: as, crRT: tracker()}
			for _, err := range []error{
				c.cleanUpComponentRevision(context.Background(), resourcekeeper.CollectState{}),
				func() error {
					c.crRT = tracker()
					return c.gcComponentRevisionTracker(context.Background(), resourcekeeper.CollectState{InUseComponents: func() map[string]bool { return nil }})
				}(),
			} {
				require.Equal(t, tc.refused, kerrors.IsForbidden(errors.Cause(err)), "%v", err)
			}
			require.Equal(t, !tc.refused, len(deleted) == 2, "%v", deleted)
		})
	}
}
