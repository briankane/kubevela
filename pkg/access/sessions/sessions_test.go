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

package sessions

import (
	"encoding/base64"
	"slices"
	"testing"
)

func TestSealOpensOnlyWithItsKey(t *testing.T) {
	pub, priv, err := NewKey()
	if err != nil {
		t.Fatal(err)
	}
	sealed, err := Seal(pub, "a.token.here")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := Open(pub, priv, sealed); err != nil || got != "a.token.here" {
		t.Fatalf("Open = %q, %v", got, err)
	}
	other, otherPriv, _ := NewKey()
	if _, err := Open(other, otherPriv, sealed); err == nil {
		t.Error("another key opened the token")
	}
	if _, err := Seal("not-a-key", "x"); err == nil {
		t.Error("a bad public key was accepted")
	}
}

func TestCredentialID(t *testing.T) {
	payload := base64.RawURLEncoding.EncodeToString([]byte(`{"jti":"abc-123","sub":"x"}`))
	if got := CredentialID("h." + payload + ".s"); got != "JTI=abc-123" {
		t.Errorf("CredentialID = %q", got)
	}
	if got := CredentialID("garbage"); got != "" {
		t.Errorf("CredentialID of garbage = %q", got)
	}
}

func TestGroupsAreReadBackAsTheyWere(t *testing.T) {
	for _, groups := range [][]string{nil, {"devs", "system:authenticated"}, {"cn=leads,ou=payments,dc=acme", "devs"}, {"100%", "%2C", "a%2Cb,c", "%252C"}} {
		if got := SplitGroups(JoinGroups(groups)); !slices.Equal(got, groups) {
			t.Errorf("%q came back as %q", groups, got)
		}
	}
	if got := JoinGroups([]string{"devs", "system:authenticated"}); got != "devs,system:authenticated" {
		t.Errorf("groups with no comma are written as %q", got)
	}
}
