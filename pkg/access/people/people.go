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

// Package people says whether two requests came from one person, whatever username each was made under (KEP-2.37,
// One person, however they sign in).
package people

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	authnv1 "k8s.io/api/authentication/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	accessv1alpha1 "github.com/oam-dev/kubevela/apis/access.oam.dev/v1alpha1"
	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access/sessions"
	"github.com/oam-dev/kubevela/pkg/oam"
)

// LinksConfig is the Config in the system namespace that lists the usernames one person has.
const LinksConfig = "identity-links"

// ErrUnnamed is a role's ServiceAccount with no session to say who was behind it.
var ErrUnnamed = errors.New("nobody can be named")

// maxRoles bounds how many roles deep a person may be: a session asked for from inside another.
const maxRoles = 5

// Username is the username behind a request: a role's ServiceAccount is whoever opened the session its credential
// belongs to, and any other user is themselves.
func Username(ctx context.Context, c client.Reader, user, credential string) (string, error) {
	for range maxRoles {
		ns, role, ok := sessions.RoleOf(user)
		if !ok {
			return user, nil
		}
		if credential == "" {
			break
		}
		var list accessv1alpha1.AccessSessionList
		if err := c.List(ctx, &list, client.InNamespace(ns)); err != nil {
			return "", err
		}
		found := false
		for _, s := range list.Items {
			if s.Status.CredentialID == credential && s.Spec.Role == role {
				user, credential, found = s.Annotations[sessions.AnnotationUser], s.Annotations[sessions.AnnotationCredential], true
				break
			}
		}
		if !found || user == "" {
			break
		}
	}
	return "", ErrUnnamed
}

// SessionOpen reports whether whoever made a request as user, with credential, may still act so: a role is held only while
// the session the credential belongs to is open, and any other user is not in one.
func SessionOpen(ctx context.Context, c client.Reader, user, credential string, now time.Time) (bool, error) {
	ns, role, ok := sessions.RoleOf(user)
	if !ok {
		return true, nil
	}
	if credential == "" {
		return false, nil
	}
	var list accessv1alpha1.AccessSessionList
	if err := c.List(ctx, &list, client.InNamespace(ns)); err != nil {
		return false, err
	}
	for _, s := range list.Items {
		if s.Status.CredentialID == credential && s.Spec.Role == role {
			return s.Status.Phase == accessv1alpha1.SessionOpen && s.Status.ExpiresAt != nil && now.Before(s.Status.ExpiresAt.Time), nil
		}
	}
	return false, nil
}

// Behind is the username to record beside a request made in a role, which outlives the role's session: whoever opened
// it, or "" where the request is a person's own or nobody can be named.
func Behind(ctx context.Context, c client.Reader, who authnv1.UserInfo) (string, error) {
	asked := sessions.Requester(who)
	if _, _, ok := sessions.RoleOf(who.Username); !ok {
		return "", nil
	}
	user, err := Username(ctx, c, who.Username, asked[sessions.AnnotationCredential])
	if errors.Is(err, ErrUnnamed) {
		return "", nil
	}
	return user, err
}

// Recorded is the username behind a request recorded as made by user, with behind what Behind gave; "" where nobody can
// be named.
func Recorded(user, behind string) string {
	if behind != "" {
		return behind
	}
	if _, _, ok := sessions.RoleOf(user); ok {
		return ""
	}
	return user
}

// Links are the usernames that belong to one person.
type Links struct{ first map[string]string }

// LoadLinks reads the identity-links Config; a hub without one links nobody.
func LoadLinks(ctx context.Context, c client.Reader) (Links, error) {
	l := Links{first: map[string]string{}}
	cfg := &configv1alpha1.Config{}
	if err := c.Get(ctx, client.ObjectKey{Namespace: oam.SystemDefinitionNamespace, Name: LinksConfig}, cfg); err != nil {
		return l, client.IgnoreNotFound(err)
	}
	if cfg.Spec.Properties == nil {
		return l, nil
	}
	var props struct {
		People []struct {
			Names []string `json:"names"`
		} `json:"people"`
	}
	if err := json.Unmarshal(cfg.Spec.Properties.Raw, &props); err != nil {
		return l, fmt.Errorf("the %s Config: %w", LinksConfig, err)
	}
	for _, p := range props.People {
		for _, n := range p.Names {
			if n = strings.TrimSpace(n); l.first[n] != "" {
				return l, fmt.Errorf("the %s Config: %s is listed more than once", LinksConfig, n)
			}
			l.first[n] = strings.TrimSpace(p.Names[0])
		}
	}
	return l, nil
}

// Person is one name for whoever has this username, the same for all of theirs.
func (l Links) Person(username string) string {
	if p := l.first[username]; p != "" {
		return p
	}
	return username
}
