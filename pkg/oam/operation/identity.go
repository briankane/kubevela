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
	"errors"

	"k8s.io/apiserver/pkg/authentication/user"
	utilfeature "k8s.io/apiserver/pkg/util/feature"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/auth"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam"
)

// DefaultServiceAccount is the ServiceAccount, in a template's namespace, that steps run as when the template names none
// and its namespace has no project to run as (--default-operation-service-account).
var DefaultServiceAccount string

// ProjectsRunSteps reports whether a template that names no account runs as the project it is in: on a hub with Tenants
// whose access model is enforced.
func ProjectsRunSteps() bool {
	return utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableTenants) && access.AccessMode == access.ModeEnforce
}

// CheckRunAs says why no Operation can run as runAs asks, or returns nil.
func CheckRunAs(runAs *v2alpha1.OperationRunAs) error {
	switch forced := utilfeature.DefaultMutableFeatureGate.Enabled(features.OperationsRunAsInvoker); {
	case forced && runAs != nil && runAs.ServiceAccountName != "":
		return errors.New("serviceAccountName is not used here: the OperationsRunAsInvoker feature gate runs every Operation as its invoker")
	case runAs == nil || runAs.Mode != v2alpha1.OperationRunAsInvoker:
		return nil
	case runAs.ServiceAccountName != "":
		return errors.New("serviceAccountName does not go with mode Invoker")
	case !utilfeature.DefaultMutableFeatureGate.Enabled(features.AuthenticateOperation):
		return errors.New("mode Invoker needs the AuthenticateOperation feature gate")
	}
	return nil
}

// RunsAs is who the steps of a template in templateNamespace act as for invoker. It is never KubeVela itself: with
// nobody to act as, it is an error.
func RunsAs(ctx context.Context, templateNamespace string, runAs *v2alpha1.OperationRunAs, invoker *v2alpha1.OperationInvoker) (user.Info, error) {
	if err := CheckRunAs(runAs); err != nil {
		return nil, err
	}
	if utilfeature.DefaultMutableFeatureGate.Enabled(features.OperationsRunAsInvoker) || (runAs != nil && runAs.Mode == v2alpha1.OperationRunAsInvoker) {
		if invoker == nil || invoker.User == "" {
			return nil, errors.New("the Operation names no invoker to run as")
		}
		return &user.DefaultInfo{Name: invoker.User, Groups: invoker.Groups}, nil
	}
	if runAs != nil && runAs.ServiceAccountName != "" {
		return serviceAccount(templateNamespace, runAs.ServiceAccountName), nil
	}
	if ProjectsRunSteps() {
		if templateNamespace == oam.SystemDefinitionNamespace {
			return serviceAccount(templateNamespace, access.ProjectServiceAccount), nil
		}
		if auth.ProjectIdentity != nil {
			if u, ok := auth.ProjectIdentity(ctx, templateNamespace); ok {
				return u, nil
			}
		}
	}
	if DefaultServiceAccount == "" {
		return nil, errors.New("the template names no runAs.serviceAccountName, and no --default-operation-service-account is configured (operations.defaultServiceAccount in the chart)")
	}
	return serviceAccount(templateNamespace, DefaultServiceAccount), nil
}

func serviceAccount(namespace, name string) user.Info {
	return &user.DefaultInfo{Name: access.ServiceAccountUser(namespace, name)}
}
