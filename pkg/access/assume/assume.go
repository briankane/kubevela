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
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	authnv1 "k8s.io/api/authentication/v1"
	authzv1 "k8s.io/api/authorization/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"

	accessv1alpha1 "github.com/oam-dev/kubevela/apis/access.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// Need is one thing a command is about to do. Namespace is empty for a cluster-scoped object.
type Need struct {
	Verb, Group, Resource, Subresource, Name, Namespace string
}

func (n Need) String() string {
	s := n.Verb + " " + n.Resource
	if n.Subresource != "" {
		s += "/" + n.Subresource
	}
	if n.Name != "" {
		s += " " + n.Name
	}
	if n.Namespace != "" {
		s += " in " + n.Namespace
	}
	return s
}

// Role is an AccessRole: a project's, a Tenant's or the hub's, by the namespace it is in.
type Role struct{ Namespace, Name string }

func (r Role) String() string { return r.Namespace + "/" + r.Name }

// Candidate is a role the person may assume that would allow what they need.
type Candidate struct {
	Role
	MaxDuration                    time.Duration
	RequireReason, RequireApproval bool
	// Likely is set where the hub could not be asked, and the role is one that usually allows it.
	Likely bool
}

// Ask is how a session is asked for. Zero For is the usual length, or the role's longest if that is shorter.
type Ask struct {
	Reason    string
	For       time.Duration
	Exemption bool
	// Wait is how long to wait for the session to open; one waiting for approval is kept, and asking again picks it up.
	Wait time.Duration
}

// Chooser asks the person which role to assume, and how. It is nil where there is nobody to ask, and gives an error to
// stop. It is asked only once an access review has said that they may not do something as themselves.
type Chooser func(ctx context.Context, needs []Need, from []Candidate) (Candidate, Ask, error)

// NotPermitted is a refusal by an access review: the person may not do Needs as themselves or in a session they have open.
type NotPermitted struct {
	Needs []Need
	// Candidates are roles they may assume to do it; none where no role would help.
	Candidates []Candidate
}

// What is what was refused, in a few words. A command names its needs in the order it has them, so the last is what it is
// for: the reads come first.
func What(needs []Need) string {
	n := needs[len(needs)-1]
	if n.Verb == "update" || n.Verb == "patch" {
		n.Verb = "change"
	}
	return n.String()
}

func (e *NotPermitted) Error() string {
	s := "you may not " + What(e.Needs)
	if len(e.Candidates) == 0 {
		return s + ", and there is no role you may assume that would let you"
	}
	return s
}

// RoleNotEnough is a refusal of what a person does in a role that may not do Needs.
type RoleNotEnough struct {
	Role  string
	Needs []Need
}

func (e *RoleNotEnough) Error() string {
	return e.Role + " does not let you " + What(e.Needs)
}

// Pending is a session waiting for approval.
type Pending struct {
	Role
	Session, Message string
}

func (e *Pending) Error() string {
	return fmt.Sprintf("session %s/%s is waiting: %s", e.Namespace, e.Session, e.Message)
}

// Identity is who a command acts as: the person, or a role they assumed.
type Identity struct {
	// Config is for every client the command makes, exec and port-forward included.
	Config *rest.Config
	// Role is nil for the person themselves.
	Role  *Role
	Until time.Time
}

// On is cfg, another of the person's configs for the same hub, as this identity.
func (i *Identity) On(cfg *rest.Config) *rest.Config {
	if i.Role == nil {
		return cfg
	}
	return AsToken(cfg, i.Config.BearerToken)
}

// Layer decides who one command acts as, on one hub.
type Layer struct {
	base *rest.Config
	root string
	// Chooser asks for a role; nil never does.
	Chooser Chooser

	connect func(*rest.Config) (client.Client, error)
	once    sync.Once
	hub     *Hub
	err     error
}

// New is the layer over base, the person's own config, with sessions kept under root.
func New(base *rest.Config, root string) *Layer {
	return &Layer{base: base, root: root, connect: connect}
}

func connect(cfg *rest.Config) (client.Client, error) {
	s := runtime.NewScheme()
	_ = clientgoscheme.AddToScheme(s)
	_ = accessv1alpha1.AddToScheme(s)
	return client.New(cfg, client.Options{Scheme: s})
}

// Hub is the hub as the person, with the sessions they keep here. It asks the hub who they are the first time.
func (l *Layer) Hub(ctx context.Context) (*Hub, error) {
	l.once.Do(func() {
		c, err := l.connect(l.base)
		if err != nil {
			l.err = err
			return
		}
		who := &authnv1.SelfSubjectReview{}
		if err := c.Create(ctx, who); err != nil {
			l.err = fmt.Errorf("asking the API server who you are: %w", err)
			return
		}
		kept, err := NewStore(l.root, l.base, who.Status.UserInfo.Username)
		l.hub, l.err = &Hub{Client: c, Who: who.Status.UserInfo, Kept: kept, Server: l.base.Host}, err
	})
	return l.hub, l.err
}

// AsToken is cfg's hub, reached with a session's token alone. The API server takes a client certificate before a token, so
// the person's own credentials are left out; what routes a call to another cluster is kept.
func AsToken(cfg *rest.Config, token string) *rest.Config {
	out := rest.AnonymousClientConfig(cfg)
	out.WrapTransport = cfg.WrapTransport
	out.BearerToken = token
	return out
}

// Ensure is who to act as to do all of needs, reviewed before anything is written: the person where they may, else a
// session they have open that may, else a role they choose to assume.
func (l *Layer) Ensure(ctx context.Context, needs ...Need) (*Identity, error) {
	self := &Identity{Config: l.base}
	if len(needs) == 0 {
		return self, nil
	}
	c, err := l.connect(l.base)
	if err != nil {
		return nil, err
	}
	refused, err := review(ctx, c, needs)
	if err != nil || len(refused) == 0 {
		return self, err
	}
	h, err := l.Hub(ctx)
	if err != nil {
		return nil, err
	}
	kept, err := h.Kept.List()
	if err != nil {
		return nil, err
	}
	// One in the namespace itself comes before a wider one.
	slices.SortStableFunc(kept, func(a, b *Saved) int {
		return strings.Compare(far(a.Namespace, needs[0].Namespace)+a.Namespace, far(b.Namespace, needs[0].Namespace)+b.Namespace)
	})
	for _, s := range kept {
		if s.Token == "" || time.Until(s.ExpiresAt) < time.Minute {
			continue
		}
		id, _, err := l.in(ctx, s, needs)
		if apierrors.IsUnauthorized(err) {
			// It was ended somewhere else.
			_ = h.Kept.Drop(s.Namespace, s.Role)
			continue
		}
		if err != nil {
			return nil, err
		}
		if id != nil {
			return id, nil
		}
	}
	from, err := h.Candidates(ctx, needs)
	if err != nil {
		return nil, err
	}
	if l.Chooser == nil || len(from) == 0 {
		return nil, &NotPermitted{Needs: refused, Candidates: from}
	}
	picked, ask, err := l.Chooser(ctx, refused, from)
	if err != nil {
		return nil, err
	}
	return l.As(ctx, picked.Role, ask, needs...)
}

func far(namespace, wanted string) string {
	if namespace == wanted {
		return "0"
	}
	return "1"
}

// As assumes role, or picks up a session in it, and is that identity once the hub says it may do needs.
func (l *Layer) As(ctx context.Context, role Role, ask Ask, needs ...Need) (*Identity, error) {
	h, err := l.Hub(ctx)
	if err != nil {
		return nil, err
	}
	s, err := h.Reuse(ctx, role)
	if err == nil && s == nil {
		s, err = h.Assume(ctx, role, ask)
	}
	if err != nil {
		return nil, err
	}
	id, refused, err := l.in(ctx, s, needs)
	if err != nil {
		return nil, err
	}
	if id == nil {
		return nil, &RoleNotEnough{Role: role.String(), Needs: refused}
	}
	return id, nil
}

// in is the identity of a session that may do all of needs, or those it may not.
func (l *Layer) in(ctx context.Context, s *Saved, needs []Need) (*Identity, []Need, error) {
	cfg := AsToken(l.base, s.Token)
	c, err := l.connect(cfg)
	if err != nil {
		return nil, nil, err
	}
	refused, err := review(ctx, c, needs)
	if err != nil || len(refused) > 0 {
		return nil, refused, err
	}
	return &Identity{Config: cfg, Role: &Role{s.Namespace, s.Role}, Until: s.ExpiresAt}, nil, nil
}

// review is which of needs c's user may not do.
func review(ctx context.Context, c client.Client, needs []Need) ([]Need, error) {
	var refused []Need
	for _, n := range needs {
		r := &authzv1.SelfSubjectAccessReview{Spec: authzv1.SelfSubjectAccessReviewSpec{ResourceAttributes: &authzv1.ResourceAttributes{
			Namespace: n.Namespace, Verb: n.Verb, Group: n.Group, Resource: n.Resource, Subresource: n.Subresource, Name: n.Name}}}
		if err := c.Create(ctx, r); err != nil {
			return nil, fmt.Errorf("asking whether you may %s: %w", n, err)
		}
		if !r.Status.Allowed {
			refused = append(refused, n)
		}
	}
	return refused, nil
}

// Resolve reads <project>/<role>, the project by its namespace, or <tenant>/<role> for a Tenant's own.
func (h *Hub) Resolve(ctx context.Context, ref string) (Role, error) {
	ns, name, ok := strings.Cut(ref, "/")
	if !ok || ns == "" || name == "" || strings.Contains(name, "/") {
		return Role{}, fmt.Errorf("a role is <project>/<role>, the project by its namespace, or <tenant>/<role>, not %q", ref)
	}
	for _, in := range []string{ns, tenancy.TenantNamespace(ns)} {
		err := h.Get(ctx, client.ObjectKey{Namespace: in, Name: name}, &accessv1alpha1.AccessRole{})
		if err == nil {
			return Role{in, name}, nil
		}
		if !apierrors.IsNotFound(err) {
			return Role{}, err
		}
	}
	return Role{}, fmt.Errorf("there is no role %s to assume in %s", name, ns)
}
