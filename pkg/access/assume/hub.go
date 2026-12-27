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
package assume

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	authnv1 "k8s.io/api/authentication/v1"
	authzv1 "k8s.io/api/authorization/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apiserver/pkg/authentication/serviceaccount"
	"sigs.k8s.io/controller-runtime/pkg/client"

	accessv1alpha1 "github.com/oam-dev/kubevela/apis/access.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/sessions"
	views "github.com/oam-dev/kubevela/pkg/apiserver/apis/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// usual is a session's length when none is asked for and the role allows it.
const usual = 30 * time.Minute

// Hub is a hub as one person reaches it, with the sessions they keep on this machine.
type Hub struct {
	client.Client
	Server string
	Who    authnv1.UserInfo
	Kept   *Store
}

// Reuse is the session kept for role while it is open with a minute left, or nil.
func (h *Hub) Reuse(ctx context.Context, role Role) (*Saved, error) {
	kept, err := h.Kept.Get(role.Namespace, role.Name)
	if err != nil || kept == nil || time.Until(kept.ExpiresAt) < time.Minute {
		return nil, err
	}
	var s accessv1alpha1.AccessSession
	if err := h.Get(ctx, client.ObjectKey{Namespace: kept.Namespace, Name: kept.Session}, &s); err != nil {
		if apierrors.IsNotFound(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("checking that session %s/%s is still open: %w", kept.Namespace, kept.Session, err)
	}
	if s.Status.Phase != accessv1alpha1.SessionOpen {
		return nil, nil
	}
	return kept, nil
}

// Assume opens a session in role, or picks up one asked for earlier that was waiting for approval. It gives a *Pending
// for one still waiting.
func (h *Hub) Assume(ctx context.Context, role Role, ask Ask) (*Saved, error) {
	kept, err := h.Kept.Get(role.Namespace, role.Name)
	if err != nil {
		return nil, err
	}
	if kept != nil && kept.Token == "" && len(kept.Private) == 32 {
		s := &accessv1alpha1.AccessSession{}
		err := h.Get(ctx, client.ObjectKey{Namespace: kept.Namespace, Name: kept.Session}, s)
		if err == nil {
			var priv [32]byte
			copy(priv[:], kept.Private)
			return h.settle(ctx, s, kept.PublicKey, &priv, ask.Wait)
		}
		if !apierrors.IsNotFound(err) {
			return nil, fmt.Errorf("reading session %s/%s, which was waiting for approval: %w", kept.Namespace, kept.Session, err)
		}
	}
	pub, priv, err := sessions.NewKey()
	if err != nil {
		return nil, err
	}
	d := ask.For
	if d == 0 {
		d = usual
		ar := &accessv1alpha1.AccessRole{}
		if err := h.Get(ctx, client.ObjectKey{Namespace: role.Namespace, Name: role.Name}, ar); err == nil && ar.Spec.MaxDuration.Duration > 0 && ar.Spec.MaxDuration.Duration < d {
			d = ar.Spec.MaxDuration.Duration
		}
	}
	// The session records the requester as the API server sees them; admission refuses anything else.
	s := &accessv1alpha1.AccessSession{ObjectMeta: metav1.ObjectMeta{Namespace: role.Namespace, GenerateName: role.Name + "-", Annotations: sessions.Requester(h.Who)},
		Spec: accessv1alpha1.AccessSessionSpec{Role: role.Name, Duration: metav1.Duration{Duration: d}, Reason: ask.Reason, Exemption: ask.Exemption, PublicKey: pub}}
	if err := h.Create(ctx, s); err != nil {
		if apierrors.IsForbidden(err) || apierrors.IsInvalid(err) {
			return nil, fmt.Errorf("the hub refused the session: %w", err)
		}
		return nil, err
	}
	return h.settle(ctx, s, pub, priv, ask.Wait)
}

// settle waits for a session to open and keeps its token; one still waiting for approval is kept with its key.
func (h *Hub) settle(ctx context.Context, s *accessv1alpha1.AccessSession, pub string, priv *[32]byte, wait time.Duration) (*Saved, error) {
	if wait == 0 {
		wait = 30 * time.Second
	}
	deadline := time.Now().Add(wait)
	keep := func() error {
		return h.Kept.Put(&Saved{Namespace: s.Namespace, Role: s.Spec.Role, Session: s.Name, PublicKey: pub, Private: priv[:]})
	}
	for s.Status.Phase == "" || s.Status.Phase == accessv1alpha1.SessionPending && time.Now().Before(deadline) {
		if s.Status.Phase == "" && time.Now().After(deadline) {
			return nil, fmt.Errorf("session %s/%s did not open within %s", s.Namespace, s.Name, wait)
		}
		select {
		case <-ctx.Done():
			// Its key is kept, so that asking again picks the session up.
			return nil, errors.Join(ctx.Err(), keep())
		case <-time.After(500 * time.Millisecond):
		}
		if err := h.Get(ctx, client.ObjectKeyFromObject(s), s); err != nil {
			return nil, err
		}
	}
	switch s.Status.Phase {
	case accessv1alpha1.SessionPending:
		if err := keep(); err != nil {
			return nil, err
		}
		return nil, &Pending{Role: Role{s.Namespace, s.Spec.Role}, Session: s.Name, Message: s.Status.Message}
	case accessv1alpha1.SessionOpen:
	default:
		_ = h.Kept.Drop(s.Namespace, s.Spec.Role)
		msg := fmt.Sprintf("session %s/%s is %s: %s", s.Namespace, s.Name, s.Status.Phase, s.Status.Message)
		if strings.HasSuffix(s.Status.Message, "the limit") {
			msg += "; ask for an exemption with vela access assume --exemption --reason"
		}
		return nil, errors.New(msg)
	}
	tok, err := sessions.Open(pub, priv, s.Status.SealedToken)
	if err != nil {
		return nil, err
	}
	kept := &Saved{Namespace: s.Namespace, Role: s.Spec.Role, Session: s.Name, Token: tok, ExpiresAt: s.Status.ExpiresAt.Time}
	return kept, h.Kept.Put(kept)
}

// Candidates are the roles the person may assume that allow all of needs, the nearest first. The hub says which; one that
// does not serve that is read here, and the roles are then only likely.
func (h *Hub) Candidates(ctx context.Context, needs []Need) ([]Candidate, error) {
	ns := ""
	for _, n := range needs {
		if n.Namespace != "" && ns != "" && n.Namespace != ns {
			return nil, nil // a role is asked about in one namespace
		}
		if n.Namespace != "" {
			ns = n.Namespace
		}
	}
	// A Tenant is cluster-scoped, and the roles that reach it are in its namespace.
	for _, n := range needs {
		if ns == "" && n.Resource == "tenants" && n.Name != "" {
			ns = tenancy.TenantNamespace(n.Name)
		}
	}
	if ns == "" {
		ns = oam.SystemDefinitionNamespace
	}
	in := &views.RoleOptions{}
	for _, n := range needs {
		in.Spec.Needs = append(in.Spec.Needs, views.RoleNeed{Verb: n.Verb, Group: n.Group, Resource: n.Resource, Subresource: n.Subresource, Name: n.Name, ClusterScoped: n.Namespace == ""})
	}
	spec, err := runtime.DefaultUnstructuredConverter.ToUnstructured(&in.Spec)
	if err != nil {
		return nil, err
	}
	u := &unstructured.Unstructured{Object: map[string]interface{}{"spec": spec}}
	u.SetGroupVersionKind(views.SchemeGroupVersion.WithKind("RoleOptions"))
	u.SetNamespace(ns)
	err = h.Create(ctx, u)
	switch {
	case err == nil:
		got := &views.RoleOptions{}
		if err := runtime.DefaultUnstructuredConverter.FromUnstructured(u.Object, got); err != nil {
			return nil, err
		}
		var out []Candidate
		for _, r := range got.Status.Roles {
			out = append(out, Candidate{Role: Role{r.Namespace, r.Name}, MaxDuration: r.MaxDuration.Duration, RequireReason: r.RequireReason, RequireApproval: r.RequireApproval})
		}
		return out, nil
	case meta.IsNoMatchError(err), apierrors.IsNotFound(err), apierrors.IsServiceUnavailable(err), apierrors.IsForbidden(err):
		return h.likely(ctx, ns, needs)
	}
	return nil, fmt.Errorf("asking which roles would let you: %w", err)
}

// likely goes by the roles KubeVela ships, as they were when this was built, for the roles in ns and the hub's own.
func (h *Hub) likely(ctx context.Context, ns string, needs []Need) ([]Candidate, error) {
	shipped := map[string][]rbacv1.PolicyRule{}
	for _, r := range tenancy.ShippedRoles() {
		shipped[r.Name] = r.Rules
	}
	allows := func(role *accessv1alpha1.AccessRole) bool {
		names := role.Spec.Grants
		if role.Spec.Role != "" {
			names = []string{tenancy.ProjectRoleName(v1alpha1.ProjectRole(role.Spec.Role))}
		}
		for _, n := range needs {
			if role.Spec.GrantScope == accessv1alpha1.GrantScopeNamespace && n.Namespace != role.Namespace {
				return false
			}
			req, ok := access.Request{Verb: n.Verb, Group: n.Group, Resource: n.Resource, Name: n.Name}, false
			if n.Subresource != "" {
				req.Resource += "/" + n.Subresource
			}
			for _, name := range names {
				for _, rule := range shipped[name] {
					ok = ok || access.RuleAllows(rule, req)
				}
			}
			if !ok {
				return false
			}
		}
		return true
	}
	homes := []string{ns}
	if ns != oam.SystemDefinitionNamespace {
		homes = append(homes, oam.SystemDefinitionNamespace)
	}
	var out []Candidate
	for _, home := range homes {
		var list accessv1alpha1.AccessRoleList
		if err := h.List(ctx, &list, client.InNamespace(home)); err != nil {
			if meta.IsNoMatchError(err) || apierrors.IsForbidden(err) || apierrors.IsNotFound(err) {
				return nil, nil // a hub with no roles to assume
			}
			return nil, err
		}
		for i := range list.Items {
			r := &list.Items[i]
			if !allows(r) {
				continue
			}
			ok, err := h.mayAssume(ctx, r)
			if err != nil {
				return nil, err
			}
			if ok {
				c := candidate(r)
				c.Likely = true
				out = append(out, c)
			}
		}
	}
	return out, nil
}

func (h *Hub) mayAssume(ctx context.Context, r *accessv1alpha1.AccessRole) (bool, error) {
	may := &authzv1.SelfSubjectAccessReview{Spec: authzv1.SelfSubjectAccessReviewSpec{ResourceAttributes: &authzv1.ResourceAttributes{
		Namespace: r.Namespace, Verb: access.VerbAssume, Group: accessv1alpha1.Group, Resource: "roles", Name: r.Name}}}
	err := h.Create(ctx, may)
	return may.Status.Allowed, err
}

func candidate(r *accessv1alpha1.AccessRole) Candidate {
	return Candidate{Role: Role{r.Namespace, r.Name}, MaxDuration: r.Spec.MaxDuration.Duration, RequireReason: r.Spec.RequireReason, RequireApproval: r.Spec.RequireApproval != nil}
}

// Assumable are the roles given to the person to assume, in one namespace or, with none, across the hub, by namespace.
func (h *Hub) Assumable(ctx context.Context, namespace string) ([]Candidate, error) {
	var list accessv1alpha1.AccessRoleList
	if err := h.List(ctx, &list, client.InNamespace(namespace)); err != nil {
		if meta.IsNoMatchError(err) {
			return nil, nil // a hub with no roles to assume
		}
		return nil, err
	}
	var out []Candidate
	for i := range list.Items {
		r := &list.Items[i]
		if !slices.ContainsFunc(r.Spec.AssumableBy, h.is) {
			continue
		}
		ok, err := h.mayAssume(ctx, r)
		if err != nil {
			return nil, err
		}
		if ok {
			out = append(out, candidate(r))
		}
	}
	slices.SortFunc(out, func(a, b Candidate) int { return strings.Compare(a.String(), b.String()) })
	return out, nil
}

// is tells whether s names the person.
func (h *Hub) is(s rbacv1.Subject) bool {
	switch s.Kind {
	case rbacv1.GroupKind:
		return slices.Contains(h.Who.Groups, s.Name)
	case rbacv1.ServiceAccountKind:
		return h.Who.Username == serviceaccount.MakeUsername(s.Namespace, s.Name)
	}
	return h.Who.Username == s.Name
}
