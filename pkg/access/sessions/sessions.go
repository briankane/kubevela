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

// Package sessions holds what assumed roles share between the minter, admission and the CLI (KEP-2.37, Assumed
// roles): names, the requester annotations and the sealed token.
package sessions

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/nacl/box"
	authnv1 "k8s.io/api/authentication/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	"k8s.io/apiserver/pkg/authentication/serviceaccount"
	"k8s.io/apiserver/pkg/authentication/user"
)

// The names assumed roles use.
const (
	// RolePrefix names a role's ServiceAccount, vela-role-<role>.
	RolePrefix = "vela-role-"
	// SecretPrefix names the Secret a session's token is bound to, vela-session-<session>.
	SecretPrefix = "vela-session-"
	// AnnotationUser and AnnotationGroups record the requester; admission refuses any other value.
	AnnotationUser   = "access.oam.dev/user"
	AnnotationGroups = "access.oam.dev/groups"
	// AnnotationCredential records the credential ID of a requester acting as a role's ServiceAccount, which its
	// holders share: it says whose session that is.
	AnnotationCredential = "access.oam.dev/credential"
	// LabelSession marks a session's Secret, and LabelRole a role's ServiceAccount and bindings.
	LabelSession = "access.oam.dev/session"
	LabelRole    = "access.oam.dev/role"
	// LabelManaged marks what vela-access writes for a role.
	LabelManaged = "access.oam.dev/managed"
)

// Minter is the username of vela-access-sessions, the only identity that mints role tokens.
var Minter = "system:serviceaccount:vela-system:vela-access-sessions"

// MaxDuration is the hub's longest session, --max-session-duration.
var MaxDuration = 12 * time.Hour

// RoleAccount is the ServiceAccount a role's sessions act as.
func RoleAccount(role string) string { return RolePrefix + role }

// RoleOf is the namespace and role of a username that is a role's ServiceAccount.
func RoleOf(user string) (namespace, role string, ok bool) {
	rest, ok := strings.CutPrefix(user, serviceaccount.ServiceAccountUsernamePrefix)
	if !ok {
		return "", "", false
	}
	if namespace, role, ok = strings.Cut(rest, ":"); !ok {
		return "", "", false
	}
	role, ok = strings.CutPrefix(role, RolePrefix)
	return namespace, role, ok
}

// Requester is the annotations that record who asks for a session, or answers one, as the API server sees them.
func Requester(u authnv1.UserInfo) map[string]string {
	a := map[string]string{AnnotationUser: u.Username, AnnotationGroups: JoinGroups(u.Groups)}
	if _, _, ok := RoleOf(u.Username); ok {
		if ids := u.Extra[user.CredentialIDKey]; len(ids) > 0 {
			a[AnnotationCredential] = ids[0]
		}
	}
	return a
}

// SecretName is the Secret a session's token is bound to.
func SecretName(session string) string { return SecretPrefix + session }

// JoinedGroups is JoinGroups in CEL, of the list of strings groups, for admission to hold AnnotationGroups to.
func JoinedGroups(groups string) string {
	return groups + ".map(g, g.replace('%', '%25').replace(',', '%2C')).join(',')"
}

var (
	escapeGroup   = strings.NewReplacer("%", "%25", ",", "%2C")
	unescapeGroup = strings.NewReplacer("%25", "%", "%2C", ",")
)

// JoinGroups is the requester's groups as AnnotationGroups records them: in the order the API server reports, split by
// commas, with a comma in a name written %2C and a percent sign %25.
func JoinGroups(groups []string) string {
	out := make([]string, len(groups))
	for i, g := range groups {
		out[i] = escapeGroup.Replace(g)
	}
	return strings.Join(out, ",")
}

// SplitGroups reads AnnotationGroups back.
func SplitGroups(v string) []string {
	if v == "" {
		return nil
	}
	groups := strings.Split(v, ",")
	for i, g := range groups {
		groups[i] = unescapeGroup.Replace(g)
	}
	return groups
}

// NewKey makes a key pair for one session: the public half goes in spec.publicKey.
func NewKey() (public string, private *[32]byte, err error) {
	pub, priv, err := box.GenerateKey(rand.Reader)
	if err != nil {
		return "", nil, err
	}
	return base64.StdEncoding.EncodeToString(pub[:]), priv, nil
}

func decodeKey(s string) (*[32]byte, error) {
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil || len(b) != 32 {
		return nil, fmt.Errorf("publicKey is not a base64 X25519 key")
	}
	var k [32]byte
	copy(k[:], b)
	return &k, nil
}

// Seal seals a token to a session's public key.
func Seal(publicKey, token string) (string, error) {
	pub, err := decodeKey(publicKey)
	if err != nil {
		return "", err
	}
	sealed, err := box.SealAnonymous(nil, []byte(token), pub, rand.Reader)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(sealed), nil
}

// Open reads a sealed token with the session's private key.
func Open(publicKey string, private *[32]byte, sealed string) (string, error) {
	pub, err := decodeKey(publicKey)
	if err != nil {
		return "", err
	}
	b, err := base64.StdEncoding.DecodeString(sealed)
	if err != nil {
		return "", err
	}
	out, ok := box.OpenAnonymous(nil, b, pub, private)
	if !ok {
		return "", fmt.Errorf("the token is not sealed to this key")
	}
	return string(out), nil
}

// CredentialID is the ID Kubernetes audit records for a token, from its jti claim.
func CredentialID(token string) string {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return ""
	}
	b, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return ""
	}
	var claims struct {
		JTI string `json:"jti"`
	}
	if json.Unmarshal(b, &claims) != nil || claims.JTI == "" {
		return ""
	}
	return "JTI=" + claims.JTI
}

// MinterRules are all vela-access-sessions holds: read roles, sessions and approvals, check assume and approve, write
// a session's status and its binding Secret, remove finished sessions, and mint tokens, which admission holds to role
// ServiceAccounts.
var MinterRules = []rbacv1.PolicyRule{
	{Verbs: []string{"get", "list", "watch"}, APIGroups: []string{"access.oam.dev"}, Resources: []string{"accessroles", "accesssessions", "accessapprovals"}},
	{Verbs: []string{"delete"}, APIGroups: []string{"access.oam.dev"}, Resources: []string{"accesssessions", "accessapprovals"}},
	{Verbs: []string{"update", "patch"}, APIGroups: []string{"access.oam.dev"}, Resources: []string{"accesssessions/status"}},
	{Verbs: []string{"create"}, APIGroups: []string{"authorization.k8s.io"}, Resources: []string{"subjectaccessreviews"}},
	{Verbs: []string{"create", "delete"}, APIGroups: []string{""}, Resources: []string{"secrets"}},
	{Verbs: []string{"create"}, APIGroups: []string{""}, Resources: []string{"serviceaccounts/token"}},
}
