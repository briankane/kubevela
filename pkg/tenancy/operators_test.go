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
package tenancy

import (
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access/roles"
)

func TestWhoRunsAndApproves(t *testing.T) {
	above, own := &v1alpha1.Tenant{}, &v1alpha1.Tenant{}
	dev := func() Operator { return Operators([]*v1alpha1.Tenant{above, own}, roles.FreshInstall())[1] }
	hub := dev()
	require.NoError(t, SetOperator(above, "developer", []v1alpha1.OperationImpact{"disruptive", "safe"}, nil))
	require.Equal(t, Operator{Role: "developer", Run: []string{"safe", "disruptive"}, Approve: hub.Approve}, dev(), "as the level above has it")
	require.NoError(t, SetOperator(own, "developer", []v1alpha1.OperationImpact{}, []v1alpha1.OperationImpact{"safe"}))
	require.Equal(t, Operator{Role: "developer", Run: []string{}, Approve: []string{"safe"}}, dev(), "nothing is not the same as the level above")
	require.NoError(t, SetOperator(own, "developer", nil, nil))
	require.Nil(t, own.Spec.ProjectRoles)
	require.Error(t, SetOperator(own, "viewer", nil, nil))

	own.Spec.ProjectRoles = map[v1alpha1.ProjectRole]v1alpha1.ProjectRoleSettings{"developer": {Sessions: &v1alpha1.SessionLimits{}}}
	require.NoError(t, SetOperator(own, "developer", nil, nil))
	require.NotNil(t, own.Spec.ProjectRoles["developer"].Sessions, "its session rules are not this one's to drop")
}

func TestWhereOperationsRun(t *testing.T) {
	p := &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "api"}, Status: v1alpha1.ProjectStatus{Destinations: []string{"prod/api", "local/api", "dev/api"}}}
	all := []string{"admin", "developer", "operator"}
	require.Equal(t, []OperatedCluster{{"local", all}, {"dev", all}, {"prod", all}}, OperatedClusters(p))
	require.NoError(t, SetOperatedCluster(p, "prod", []v1alpha1.ProjectRole{"operator"}))
	require.NoError(t, SetOperatedCluster(p, "dev", []v1alpha1.ProjectRole{"operator", "admin"}))
	require.Equal(t, []OperatedCluster{{"local", all}, {"dev", []string{"admin", "operator"}}, {"prod", []string{"operator"}}}, OperatedClusters(p))
	require.NoError(t, SetOperatedCluster(p, "dev", OperatorRoles))
	require.NoError(t, SetOperatedCluster(p, "prod", OperatorRoles))
	require.Nil(t, p.Spec.OperateClusters)
	require.ErrorContains(t, SetOperatedCluster(p, "prod", nil), "at least one role")
	require.ErrorContains(t, SetOperatedCluster(p, "mars", OperatorRoles), "does not deploy to mars")
	require.ErrorContains(t, SetOperatedCluster(p, "prod", []v1alpha1.ProjectRole{"viewer"}), "viewer")
}
