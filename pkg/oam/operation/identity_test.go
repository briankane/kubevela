/*
 Copyright 2026. The KubeVela Authors.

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
	"k8s.io/apiserver/pkg/authentication/user"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/auth"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

func TestRunsAs(t *testing.T) {
	account := func(ns, name string) string { return "system:serviceaccount:" + ns + ":" + name }
	named := &v2alpha1.OperationRunAs{Mode: v2alpha1.OperationRunAsPlatform, ServiceAccountName: "backup"}
	invoker := &v2alpha1.OperationRunAs{Mode: v2alpha1.OperationRunAsInvoker}
	for name, tc := range map[string]struct {
		// template is the template's namespace; the Operation is in payments.
		template                     string
		in                           string
		runAs                        *v2alpha1.OperationRunAs
		noDefault                    bool
		authenticate, forced, tenant bool
		want, refused                string
	}{
		"the account the template names, where the template is": {template: "vela-system", runAs: named, want: account("vela-system", "backup")},
		"the default account":                            {template: "vela-system", want: account("vela-system", "vela-operations")},
		"the default, for a mode with no account":        {template: "payments", runAs: &v2alpha1.OperationRunAs{Mode: v2alpha1.OperationRunAsPlatform}, want: account("payments", "vela-operations")},
		"never KubeVela, with no default":                {template: "payments", noDefault: true, refused: "--default-operation-service-account"},
		"the invoker, with the gate off":                 {template: "payments", runAs: invoker, refused: "AuthenticateOperation"},
		"the invoker":                                    {template: "payments", runAs: invoker, authenticate: true, want: "ann"},
		"the invoker, whatever the template says":        {template: "payments", authenticate: true, forced: true, want: "ann"},
		"a named account where all run as their invoker": {template: "payments", runAs: named, authenticate: true, forced: true, refused: "OperationsRunAsInvoker"},
		"the project a hub template acts on":             {template: "vela-system", tenant: true, noDefault: true, want: account("payments", "vela-project")},
		"the project its own template acts on":           {template: "payments", tenant: true, noDefault: true, want: account("payments", "vela-project")},
		"the hub's own project":                          {template: "vela-system", in: "vela-system", tenant: true, noDefault: true, want: account("vela-system", "vela-project")},
		"the default, in a namespace of no project":      {template: "vela-system", in: "team", tenant: true, want: account("vela-system", "vela-operations")},
		"a named account in a project":                   {template: "vela-system", runAs: named, tenant: true, want: account("vela-system", "backup")},
	} {
		t.Run(name, func(t *testing.T) {
			account, mode, project := DefaultServiceAccount, access.AccessMode, auth.ProjectIdentity
			t.Cleanup(func() { DefaultServiceAccount, access.AccessMode, auth.ProjectIdentity = account, mode, project })
			DefaultServiceAccount = "vela-operations"
			if tc.noDefault {
				DefaultServiceAccount = ""
			}
			featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.AuthenticateOperation, tc.authenticate)
			featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.OperationsRunAsInvoker, tc.forced)
			featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableTenants, tc.tenant)
			if tc.tenant {
				access.AccessMode = access.ModeEnforce
				auth.ProjectIdentity = func(_ context.Context, ns string) (user.Info, bool) {
					return &user.DefaultInfo{Name: "system:serviceaccount:" + ns + ":vela-project"}, ns == "payments"
				}
			}
			if tc.in == "" {
				tc.in = "payments"
			}
			got, err := RunsAs(context.Background(), tc.in, tc.template, tc.runAs, &v2alpha1.OperationInvoker{User: "ann", Groups: []string{"devs"}})
			if tc.refused != "" {
				require.ErrorContains(t, err, tc.refused)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.want, got.GetName())
			if tc.want == "ann" {
				require.Equal(t, []string{"devs"}, got.GetGroups())
			}
		})
	}
}

func TestRunsAwayAs(t *testing.T) {
	for name, tc := range map[string]struct {
		in                       string
		operations, apps, tenant bool
		want                     string
		refused                  string
	}{
		"as KubeVela, as components do":               {in: "payments"},
		"as the run, with Operations authenticated":   {in: "payments", operations: true, want: "runner"},
		"as the run, with Applications authenticated": {in: "payments", apps: true, want: "runner"},
		"as the project, in one":                      {in: "payments", tenant: true, want: "system:serviceaccount:payments:vela-project"},
		"as the project, whatever Applications do":    {in: "payments", tenant: true, apps: true, want: "system:serviceaccount:payments:vela-project"},
		"as the run in a project, authenticated":      {in: "payments", tenant: true, operations: true, want: "runner"},
		"as KubeVela, outside every project":          {in: "team", tenant: true},
		"as nobody, with the project unread":          {in: "unread", tenant: true, refused: ErrProjectNotRead.Error()},
	} {
		t.Run(name, func(t *testing.T) {
			project := auth.ProjectIdentity
			t.Cleanup(func() { auth.ProjectIdentity = project })
			featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.AuthenticateOperation, tc.operations)
			featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.AuthenticateApplication, tc.apps)
			auth.ProjectIdentity = nil
			if tc.tenant {
				auth.ProjectIdentity = func(_ context.Context, ns string) (user.Info, bool) {
					if ns == "unread" {
						return &user.DefaultInfo{Name: tenancy.UnreadProject}, true
					}
					return &user.DefaultInfo{Name: "system:serviceaccount:" + ns + ":vela-project"}, ns == "payments"
				}
			}
			got, err := RunsAwayAs(context.Background(), tc.in, &user.DefaultInfo{Name: "runner"})
			if tc.refused != "" {
				require.ErrorContains(t, err, tc.refused)
				return
			}
			require.NoError(t, err)
			if tc.want == "" {
				require.Nil(t, got)
				return
			}
			require.NotNil(t, got)
			require.Equal(t, tc.want, got.GetName())
		})
	}
}
