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
	"fmt"
	"strings"

	authnv1 "k8s.io/api/authentication/v1"
	authzv1 "k8s.io/api/authorization/v1"
	"k8s.io/apiserver/pkg/authentication/serviceaccount"
	"k8s.io/apiserver/pkg/authentication/user"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/auth"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// DefaultServiceAccount is the ServiceAccount, in a template's namespace, that steps run as when the template names none
// and the Operation's namespace has no project to run as (--default-operation-service-account).
var DefaultServiceAccount string

// ProjectsRunSteps reports whether a template that names no account runs as the project it acts on: on a hub with Tenants
// whose access model is enforced.
func ProjectsRunSteps() bool {
	return utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableTenants) && access.AccessMode == access.ModeEnforce
}

// ErrProjectNotRead says the project to run as could not be read just now.
var ErrProjectNotRead = errors.New("the namespace's project could not be read")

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

// AsInvoker reports whether steps with runAs act as whoever the run is for.
func AsInvoker(runAs *v2alpha1.OperationRunAs) bool {
	return utilfeature.DefaultMutableFeatureGate.Enabled(features.OperationsRunAsInvoker) || (runAs != nil && runAs.Mode == v2alpha1.OperationRunAsInvoker)
}

// RunsAs is who the steps of an Operation in namespace act as, for invoker, with a template in templateNamespace. It is
// never KubeVela itself: with nobody to act as, it is an error.
func RunsAs(ctx context.Context, namespace, templateNamespace string, runAs *v2alpha1.OperationRunAs, invoker *v2alpha1.OperationInvoker) (user.Info, error) {
	if err := CheckRunAs(runAs); err != nil {
		return nil, err
	}
	if AsInvoker(runAs) {
		if invoker == nil || invoker.User == "" {
			return nil, errors.New("the Operation names no invoker to run as")
		}
		return &user.DefaultInfo{Name: invoker.User, Groups: invoker.Groups}, nil
	}
	if runAs != nil && runAs.ServiceAccountName != "" {
		return serviceAccount(templateNamespace, runAs.ServiceAccountName), nil
	}
	if ProjectsRunSteps() {
		// Applications of the hub's own project act as KubeVela, so ProjectIdentity does not name it.
		if namespace == oam.SystemDefinitionNamespace {
			return serviceAccount(namespace, access.ProjectServiceAccount), nil
		}
		if auth.ProjectIdentity != nil {
			if u, ok := auth.ProjectIdentity(ctx, namespace); ok {
				if u.GetName() == tenancy.UnreadProject {
					return nil, ErrProjectNotRead
				}
				return u, nil
			}
		}
	}
	if DefaultServiceAccount == "" {
		return nil, errors.New("the template names no runAs.serviceAccountName, and no --default-operation-service-account is configured (operations.defaultServiceAccount in the chart)")
	}
	return serviceAccount(templateNamespace, DefaultServiceAccount), nil
}

// RunsAwayAs is who the steps of an Operation in namespace act as on joined clusters, for one that runs as who on the hub,
// or nil for KubeVela's own access. It goes by what an Application there does with its components: they are the project's
// in a project, and somebody's where Applications are authenticated.
func RunsAwayAs(ctx context.Context, namespace string, who user.Info) (user.Info, error) {
	if utilfeature.DefaultMutableFeatureGate.Enabled(features.AuthenticateOperation) {
		return who, nil
	}
	if auth.ProjectIdentity != nil {
		if u, ok := auth.ProjectIdentity(ctx, namespace); ok {
			if u.GetName() == tenancy.UnreadProject {
				return nil, ErrProjectNotRead
			}
			return u, nil
		}
	}
	if utilfeature.DefaultMutableFeatureGate.Enabled(features.AuthenticateApplication) {
		return who, nil
	}
	return nil, nil
}

func serviceAccount(namespace, name string) user.Info {
	return &user.DefaultInfo{Name: access.ServiceAccountUser(namespace, name)}
}

// MaxAccessChecks is how many single accesses runAs.requires may come to: each is asked of the API server when an
// Operation is created.
const MaxAccessChecks = 100

// accesses is each single access requires comes to.
func accesses(requires []v2alpha1.OperationAccess) []authzv1.ResourceAttributes {
	var out []authzv1.ResourceAttributes
	for _, r := range requires {
		names := r.ResourceNames
		if len(names) == 0 {
			names = []string{""}
		}
		for _, group := range r.APIGroups {
			for _, resource := range r.Resources {
				resource, subresource, _ := strings.Cut(resource, "/")
				for _, name := range names {
					for _, verb := range r.Verbs {
						out = append(out, authzv1.ResourceAttributes{Verb: verb, Group: group, Resource: resource, Subresource: subresource, Name: name})
					}
				}
			}
		}
	}
	return out
}

// CheckRequires says why runAs.requires cannot be checked, or returns nil.
func CheckRequires(runAs *v2alpha1.OperationRunAs) error {
	if runAs == nil {
		return nil
	}
	if n := len(accesses(runAs.Requires)); n > MaxAccessChecks {
		return fmt.Errorf("comes to %d combinations of verb, group, resource and name, over the limit of %d", n, MaxAccessChecks)
	}
	return nil
}

// Lacks is what runAs.requires lists that who may not do in namespace, each as "<verb> <resource>".
func Lacks(ctx context.Context, c client.Client, namespace string, who user.Info, runAs *v2alpha1.OperationRunAs) ([]string, error) {
	if runAs == nil {
		return nil, nil
	}
	groups := who.GetGroups()
	if ns, _, err := serviceaccount.SplitUsername(who.GetName()); err == nil && len(groups) == 0 {
		// The groups the API server gives an impersonated ServiceAccount, which a review does not add.
		groups = append(serviceaccount.MakeGroupNames(ns), user.AllAuthenticated)
	}
	var lacks []string
	for _, a := range accesses(runAs.Requires) {
		a.Namespace = namespace
		ok, err := auth.UserCan(ctx, c, authnv1.UserInfo{Username: who.GetName(), Groups: groups}, a)
		if err != nil {
			return nil, err
		}
		if !ok {
			lacks = append(lacks, describe(a))
		}
	}
	return lacks, nil
}

func describe(a authzv1.ResourceAttributes) string {
	s := a.Resource
	if a.Group != "" {
		s += "." + a.Group
	}
	if a.Subresource != "" {
		s += "/" + a.Subresource
	}
	if a.Name != "" {
		s += " " + a.Name
	}
	return a.Verb + " " + s
}
