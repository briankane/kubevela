/*
Copyright 2024 The KubeVela Authors.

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
	"errors"
	"fmt"
	"testing"

	"cuelang.org/go/cue"
	"github.com/stretchr/testify/assert"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"

	monitorContext "github.com/kubevela/pkg/monitor/context"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/composition"
	appvalidation "github.com/oam-dev/kubevela/pkg/webhook/core.oam.dev/v1beta1/application"
)

func Test_applyComponentHealthToServices(t *testing.T) {
	tests := []struct {
		name            string
		components      []common.ApplicationComponent
		services        []common.ApplicationComponentStatus
		healthCheckFunc func(string) *common.ApplicationComponentStatus
		healthCheckErr  error
		verifyFunc      func(*testing.T, []common.ApplicationComponentStatus)
	}{
		{
			name: "each service gets its matching component's health status",
			components: []common.ApplicationComponent{
				{Name: "frontend", Type: "webservice", Properties: &runtime.RawExtension{Raw: []byte(`{}`)}},
				{Name: "backend", Type: "webservice", Properties: &runtime.RawExtension{Raw: []byte(`{}`)}},
				{Name: "database", Type: "webservice", Properties: &runtime.RawExtension{Raw: []byte(`{}`)}},
			},
			services: []common.ApplicationComponentStatus{
				{Name: "frontend", Namespace: "default", Cluster: "local"},
				{Name: "backend", Namespace: "default", Cluster: "local"},
				{Name: "database", Namespace: "default", Cluster: "local"},
			},
			healthCheckFunc: func(name string) *common.ApplicationComponentStatus {
				switch name {
				case "frontend":
					return &common.ApplicationComponentStatus{
						Healthy: true,
						Message: "frontend is healthy",
					}
				case "backend":
					return &common.ApplicationComponentStatus{
						Healthy: false,
						Message: "backend is unhealthy",
					}
				case "database":
					return &common.ApplicationComponentStatus{
						Healthy: true,
						Message: "database is healthy",
					}
				default:
					return nil
				}
			},
			verifyFunc: func(t *testing.T, services []common.ApplicationComponentStatus) {
				assert.True(t, services[0].Healthy, "frontend service should be healthy")
				assert.Equal(t, "frontend is healthy", services[0].Message)
				assert.False(t, services[1].Healthy, "backend service should be unhealthy")
				assert.Equal(t, "backend is unhealthy", services[1].Message)
				assert.True(t, services[2].Healthy, "database service should be healthy")
				assert.Equal(t, "database is healthy", services[2].Message)
			},
		},
		{
			name: "unmatched services remain unchanged",
			components: []common.ApplicationComponent{
				{Name: "app", Type: "webservice", Properties: &runtime.RawExtension{Raw: []byte(`{}`)}},
			},
			services: []common.ApplicationComponentStatus{
				{Name: "app", Namespace: "default", Cluster: "local"},
				{Name: "orphan", Namespace: "default", Cluster: "local", Healthy: true, Message: "pre-existing"},
			},
			healthCheckFunc: func(name string) *common.ApplicationComponentStatus {
				if name == "app" {
					return &common.ApplicationComponentStatus{
						Healthy: false,
						Message: "app checked",
					}
				}
				return nil
			},
			verifyFunc: func(t *testing.T, services []common.ApplicationComponentStatus) {
				assert.False(t, services[0].Healthy, "app service should be unhealthy")
				assert.Equal(t, "app checked", services[0].Message)
				assert.True(t, services[1].Healthy, "orphan service should remain healthy")
				assert.Equal(t, "pre-existing", services[1].Message)
			},
		},
		{
			name: "performance test - 100 components and services",
			components: func() []common.ApplicationComponent {
				comps := make([]common.ApplicationComponent, 100)
				for i := 0; i < 100; i++ {
					comps[i] = common.ApplicationComponent{
						Name:       fmt.Sprintf("comp-%d", i),
						Type:       "webservice",
						Properties: &runtime.RawExtension{Raw: []byte(`{}`)},
					}
				}
				return comps
			}(),
			services: func() []common.ApplicationComponentStatus {
				svcs := make([]common.ApplicationComponentStatus, 100)
				for i := 0; i < 100; i++ {
					svcs[i] = common.ApplicationComponentStatus{
						Name:      fmt.Sprintf("comp-%d", i),
						Namespace: "default",
						Cluster:   "local",
					}
				}
				return svcs
			}(),
			healthCheckFunc: func(name string) *common.ApplicationComponentStatus {
				return &common.ApplicationComponentStatus{
					Healthy: true,
					Message: name + " is healthy",
				}
			},
			verifyFunc: func(t *testing.T, services []common.ApplicationComponentStatus) {
				for i, svc := range services {
					expectedMsg := fmt.Sprintf("comp-%d is healthy", i)
					assert.True(t, svc.Healthy, "Service %d should be healthy", i)
					assert.Equal(t, expectedMsg, svc.Message, "Service %d message", i)
				}
			},
		},
		{
			// The health check renders the component without values the workflow
			// supplied, such as an override policy, so a failed check says nothing
			// about the workload. It is logged and the recorded status stands.
			name: "a health check that fails leaves the service status unchanged",
			components: []common.ApplicationComponent{
				{Name: "myweb", Type: "webservice", Properties: &runtime.RawExtension{Raw: []byte(`{}`)}},
			},
			services: []common.ApplicationComponentStatus{
				{Name: "myweb", Namespace: "default", Cluster: "local", Healthy: true, Message: "applied by the workflow"},
			},
			healthCheckErr: errors.New("GenerateComponentManifest: cannot generate manifests from component myweb:\nparameter.image: incomplete value string"),
			verifyFunc: func(t *testing.T, services []common.ApplicationComponentStatus) {
				assert.True(t, services[0].Healthy, "the status the workflow recorded should stand")
				assert.Equal(t, "applied by the workflow", services[0].Message)
			},
		},
		{
			name: "a health check that returns no status leaves the service status unchanged",
			components: []common.ApplicationComponent{
				{Name: "myweb", Type: "webservice", Properties: &runtime.RawExtension{Raw: []byte(`{}`)}},
			},
			services: []common.ApplicationComponentStatus{
				{Name: "myweb", Namespace: "default", Cluster: "local", Healthy: true, Message: "applied by the workflow"},
			},
			healthCheckFunc: func(string) *common.ApplicationComponentStatus { return nil },
			verifyFunc: func(t *testing.T, services []common.ApplicationComponentStatus) {
				assert.True(t, services[0].Healthy)
				assert.Equal(t, "applied by the workflow", services[0].Message)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := monitorContext.NewTraceContext(context.Background(), "test")

			app := &v1beta1.Application{
				Spec: v1beta1.ApplicationSpec{
					Components: tt.components,
				},
			}

			handler := &AppHandler{
				app:      app,
				services: make([]common.ApplicationComponentStatus, len(tt.services)),
			}
			copy(handler.services, tt.services)

			componentMap := make(map[string]common.ApplicationComponent, len(tt.components))
			for _, component := range tt.components {
				componentMap[component.Name] = component
			}

			mockHealthCheck := func(ctx context.Context, comp common.ApplicationComponent, patcher *cue.Value, clusterName string, overrideNamespace string) (bool, *common.ApplicationComponentStatus, *unstructured.Unstructured, []*unstructured.Unstructured, error) {
				if tt.healthCheckErr != nil {
					return false, nil, nil, nil, tt.healthCheckErr
				}
				status := tt.healthCheckFunc(comp.Name)
				return false, status, nil, nil, nil
			}

			applyComponentHealthToServices(ctx, handler, componentMap, mockHealthCheck)

			if tt.verifyFunc != nil {
				tt.verifyFunc(t, handler.services)
			}
		})
	}
}

func TestHealthIsNotKeptWhereTheProjectLostAccess(t *testing.T) {
	forbidden := kerrors.NewForbidden(schema.GroupResource{Group: "cluster.core.oam.dev", Resource: "clustergateways/proxy"}, "eu", errors.New("no binding"))
	services := []common.ApplicationComponentStatus{
		{Name: "api", Namespace: "shop", Cluster: "eu", Healthy: true, WorkloadHealthy: true, Message: "Ready:1/1"},
		{Name: "api", Namespace: "shop", Cluster: "us", Healthy: true, WorkloadHealthy: true, Message: "Ready:1/1"},
	}
	components := map[string]common.ApplicationComponent{"api": {Name: "api"}}
	check := func(checkErr error, lost string, lostErr error) ([]common.ApplicationComponentStatus, []string) {
		var asked []string
		handler := &AppHandler{app: &v1beta1.Application{}, services: append([]common.ApplicationComponentStatus{}, services...),
			lostPlace: func(_ context.Context, cluster, namespace string) (string, error) {
				asked = append(asked, cluster+"/"+namespace)
				return lost, lostErr
			}}
		applyComponentHealthToServices(monitorContext.NewTraceContext(context.Background(), "test"), handler, components,
			func(_ context.Context, _ common.ApplicationComponent, _ *cue.Value, cluster, _ string) (bool, *common.ApplicationComponentStatus, *unstructured.Unstructured, []*unstructured.Unstructured, error) {
				if cluster == "eu" {
					return false, nil, nil, nil, checkErr
				}
				return true, &common.ApplicationComponentStatus{Healthy: true, Message: "Ready:1/1"}, nil, nil, nil
			})
		return handler.services, asked
	}

	got, asked := check(fmt.Errorf("get template context error: %w", forbidden), "This project no longer has access to this cluster", nil)
	assert.Equal(t, []string{"eu/shop"}, asked, "asked only where the check was refused")
	assert.False(t, got[0].Healthy)
	assert.False(t, got[0].WorkloadHealthy)
	assert.Equal(t, "This project no longer has access to this cluster", got[0].Message)
	assert.True(t, got[1].Healthy, "the clusters it still has are judged as ever")
	assert.False(t, isHealthy(got))

	got, _ = check(forbidden, "", nil)
	assert.Equal(t, services[0], got[0], "refused somewhere still the project's: the last answer stands")
	got, _ = check(forbidden, "", errors.New("the API server is away"))
	assert.Equal(t, services[0], got[0], "what could not be asked changes nothing")
	got, asked = check(errors.New("dial tcp: i/o timeout"), "This project no longer has access to this cluster", nil)
	assert.Equal(t, services[0], got[0], "an unreachable cluster is not a lost one")
	assert.Empty(t, asked)
}

func TestALostPlaceIsForgottenOnceAccessIsBack(t *testing.T) {
	handler := &AppHandler{app: &v1beta1.Application{}, services: []common.ApplicationComponentStatus{
		{Name: "api", Namespace: "shop", Cluster: "eu", Message: appvalidation.LostClusterMessage}}}
	components := map[string]common.ApplicationComponent{"api": {Name: "api"}}
	run := func(err error) common.ApplicationComponentStatus {
		applyComponentHealthToServices(monitorContext.NewTraceContext(context.Background(), "test"), handler, components,
			func(_ context.Context, comp common.ApplicationComponent, _ *cue.Value, cluster, namespace string) (bool, *common.ApplicationComponentStatus, *unstructured.Unstructured, []*unstructured.Unstructured, error) {
				if err != nil {
					return false, nil, nil, nil, err
				}
				// As collectHealthStatus does, start from what is kept: a definition with no message leaves it as it was.
				status := handler.getServiceStatus(common.ApplicationComponentStatus{Name: comp.Name, Cluster: cluster, Namespace: namespace})
				status.Healthy = true
				return true, &status, nil, nil, nil
			})
		return handler.services[0]
	}
	assert.Equal(t, appvalidation.LostClusterMessage, run(errors.New("dial tcp: i/o timeout")).Message, "still lost as far as is known")
	got := run(nil)
	assert.True(t, got.Healthy)
	assert.Empty(t, got.Message)
}

func TestFilterRemovedComponentsFromStatus(t *testing.T) {
	tests := []struct {
		name             string
		components       []common.ApplicationComponent
		statusServices   []common.ApplicationComponentStatus
		expectedServices []string
		servicesRemoved  bool
	}{
		{
			name: "removed component is filtered from services",
			components: []common.ApplicationComponent{
				{Name: "backend", Type: "webservice"},
			},
			statusServices: []common.ApplicationComponentStatus{
				{Name: "frontend", Namespace: "default"},
				{Name: "backend", Namespace: "default"},
			},
			expectedServices: []string{"backend"},
			servicesRemoved:  true,
		},
		{
			name:       "all components removed results in empty services",
			components: []common.ApplicationComponent{},
			statusServices: []common.ApplicationComponentStatus{
				{Name: "frontend", Namespace: "default"},
				{Name: "backend", Namespace: "default"},
			},
			expectedServices: []string{},
			servicesRemoved:  true,
		},
		{
			name: "no components removed keeps all services",
			components: []common.ApplicationComponent{
				{Name: "frontend", Type: "webservice"},
				{Name: "backend", Type: "webservice"},
			},
			statusServices: []common.ApplicationComponentStatus{
				{Name: "frontend", Namespace: "default"},
				{Name: "backend", Namespace: "default"},
			},
			expectedServices: []string{"frontend", "backend"},
			servicesRemoved:  false,
		},
		{
			name: "a composition's parts go with their component",
			components: []common.ApplicationComponent{
				{Name: "db", Type: "app-database"},
			},
			statusServices: []common.ApplicationComponentStatus{
				{Name: "db", Namespace: "default"},
				{Name: "db/user", Namespace: "default"},
				{Name: "gone/user", Namespace: "default"},
			},
			expectedServices: []string{"db", "db/user"},
			servicesRemoved:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filteredServices, servicesRemoved := filterRemovedComponentsFromStatus(
				tt.components,
				tt.statusServices,
			)

			assert.Equal(t, tt.servicesRemoved, servicesRemoved,
				"servicesRemoved flag should match expected value")

			assert.Equal(t, len(tt.expectedServices), len(filteredServices),
				"filtered services count should match expected")
			for i, expectedName := range tt.expectedServices {
				assert.Equal(t, expectedName, filteredServices[i].Name,
					fmt.Sprintf("service at index %d should be %s", i, expectedName))
			}
		})
	}
}

// A composition's health check rewrites its parts' entries in the services it
// is iterating, so each status lands on the entry it names, not on whatever
// entry now sits at that position.
func TestApplyComponentHealthFollowsEntriesTheCheckRewrites(t *testing.T) {
	ctx := monitorContext.NewTraceContext(context.Background(), "test")
	handler := &AppHandler{
		app: &v1beta1.Application{Spec: v1beta1.ApplicationSpec{Components: []common.ApplicationComponent{
			{Name: "orders", Type: "dbaas"}, {Name: "repo", Type: "github-repo"},
		}}},
		// A part's entry can sit ahead of its component's, as an earlier
		// reconcile's status left them.
		services: []common.ApplicationComponentStatus{
			{Name: "orders/db", Cluster: "local"},
			{Name: "orders", Cluster: "local"},
			{Name: "repo", Cluster: "local"},
		},
	}
	componentMap := map[string]common.ApplicationComponent{
		"orders": {Name: "orders", Type: "dbaas"}, "repo": {Name: "repo", Type: "github-repo"},
	}
	check := func(_ context.Context, comp common.ApplicationComponent, _ *cue.Value, cluster, ns string) (bool, *common.ApplicationComponentStatus, *unstructured.Unstructured, []*unstructured.Unstructured, error) {
		if comp.Name == "orders" {
			handler.recordCompositionStatus("orders", cluster, ns, &composition.Result{
				Healthy: true, Outputs: map[string]any{"host": "db.internal"},
				Parts: []composition.Part{{Path: "orders/db", Healthy: true, Outputs: map[string]any{"host": "db.internal"}}},
			})
		}
		details := map[string]string{"owner": comp.Name}
		if comp.Name == "orders" {
			details = map[string]string{"host": "db.internal"}
		}
		return true, &common.ApplicationComponentStatus{Name: comp.Name, Cluster: cluster, Healthy: true, Details: details}, nil, nil, nil
	}

	applyComponentHealthToServices(ctx, handler, componentMap, check)

	got := map[string]map[string]string{}
	for _, svc := range handler.services {
		got[svc.Name] = svc.Details
	}
	assert.Equal(t, map[string]string{"host": "db.internal"}, got["orders"])
	assert.Equal(t, map[string]string{"host": "db.internal"}, got["orders/db"])
	assert.Equal(t, map[string]string{"owner": "repo"}, got["repo"])
}
