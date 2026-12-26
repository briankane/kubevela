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

package access

import (
	"context"
	"fmt"

	authorizationv1 "k8s.io/api/authorization/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// Review decides by asking the API server with a SubjectAccessReview, so every authorizer the hub runs
// (RBAC, webhooks) has its say.
type Review struct {
	Client client.Client
}

// Decide implements Decider.
func (r Review) Decide(ctx context.Context, req Request) (Decision, error) {
	sar := &authorizationv1.SubjectAccessReview{Spec: authorizationv1.SubjectAccessReviewSpec{
		User:   req.Subject.User,
		Groups: req.Subject.Groups,
		ResourceAttributes: &authorizationv1.ResourceAttributes{
			Verb: req.Verb, Group: req.Group, Resource: resourceOnly(req.Resource), Subresource: subresourceOnly(req.Resource),
			Name: req.Name, Namespace: req.Namespace,
		},
	}}
	if err := r.Client.Create(ctx, sar); err != nil {
		return Decision{}, fmt.Errorf("could not review %s: %w", req, err)
	}
	return Decision{Allowed: sar.Status.Allowed, Reason: sar.Status.Reason, Decider: "review"}, nil
}

func resourceOnly(r string) string {
	for i := 0; i < len(r); i++ {
		if r[i] == '/' {
			return r[:i]
		}
	}
	return r
}

func subresourceOnly(r string) string {
	for i := 0; i < len(r); i++ {
		if r[i] == '/' {
			return r[i+1:]
		}
	}
	return ""
}
