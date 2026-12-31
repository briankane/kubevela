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

package people

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	authnv1 "k8s.io/api/authentication/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	accessv1alpha1 "github.com/oam-dev/kubevela/apis/access.oam.dev/v1alpha1"
	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access/sessions"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

func session(ns, name, role, user, askedWith, credential string) client.Object {
	return &accessv1alpha1.AccessSession{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name,
		Annotations: map[string]string{sessions.AnnotationUser: user, sessions.AnnotationCredential: askedWith}},
		Spec: accessv1alpha1.AccessSessionSpec{Role: role}, Status: accessv1alpha1.AccessSessionStatus{CredentialID: credential}}
}

func TestUsername(t *testing.T) {
	const developer = "system:serviceaccount:web:vela-role-developer"
	c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(
		session("web", "one", "developer", "ann", "", "JTI=1"),
		session("ops", "two", "admin", developer, "JTI=1", "JTI=2"),
		session("web", "loop", "developer", developer, "JTI=3", "JTI=3"),
		session("web", "unopened", "developer", "bob", "", ""),
	).Build()
	for name, tc := range map[string]struct{ user, credential, want string }{
		"a person":                         {"ann", "", "ann"},
		"a machine":                        {"system:serviceaccount:web:ci", "JTI=9", "system:serviceaccount:web:ci"},
		"a role":                           {developer, "JTI=1", "ann"},
		"a role taken from another":        {"system:serviceaccount:ops:vela-role-admin", "JTI=2", "ann"},
		"a role with no credential":        {developer, "", ""},
		"a role whose session has gone":    {developer, "JTI=9", ""},
		"the credential of another role":   {"system:serviceaccount:web:vela-role-admin", "JTI=1", ""},
		"another namespace's credential":   {"system:serviceaccount:ops:vela-role-developer", "JTI=1", ""},
		"a session that names itself only": {developer, "JTI=3", ""},
	} {
		got, err := Username(context.Background(), c, tc.user, tc.credential)
		require.Equal(t, tc.want, got, name)
		if tc.want == "" {
			require.ErrorIs(t, err, ErrUnnamed, name)
		} else {
			require.NoError(t, err, name)
		}
	}
}

func TestLinks(t *testing.T) {
	load := func(properties string) (Links, error) {
		b := fake.NewClientBuilder().WithScheme(common.Scheme)
		if properties != "" {
			b = b.WithObjects(&configv1alpha1.Config{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: LinksConfig},
				Spec: configv1alpha1.ConfigSpec{Properties: &runtime.RawExtension{Raw: []byte(properties)}}})
		}
		return LoadLinks(context.Background(), b.Build())
	}
	l, err := load("")
	require.NoError(t, err)
	require.Equal(t, "ann", l.Person("ann"))

	l, err = load(`{"people":[{"names":["oidc:ann","ann","arn:ann"]},{"names":["bob"]}]}`)
	require.NoError(t, err)
	require.Equal(t, l.Person("ann"), l.Person("arn:ann"))
	require.NotEqual(t, l.Person("ann"), l.Person("bob"))
	require.NotEqual(t, l.Person("cal"), l.Person("dee"))

	_, err = load(`{"people":[{"names":["ann","bob"]},{"names":["bob"]}]}`)
	require.ErrorContains(t, err, "bob is listed more than once")
	_, err = load(`{"people":"ann"}`)
	require.ErrorContains(t, err, LinksConfig)
}

func TestWhoIsRecordedBesideARequest(t *testing.T) {
	const developer = "system:serviceaccount:web:vela-role-developer"
	c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(session("web", "one", "developer", "ann", "", "JTI=1")).Build()
	in := func(user, credential string) authnv1.UserInfo {
		return authnv1.UserInfo{Username: user, Extra: map[string]authnv1.ExtraValue{"authentication.kubernetes.io/credential-id": {credential}}}
	}
	for _, tc := range []struct{ user, credential, behind, recorded string }{
		{"ann", "X509SHA256=1", "", "ann"},
		{developer, "JTI=1", "ann", "ann"},
		{developer, "JTI=9", "", ""},
	} {
		behind, err := Behind(context.Background(), c, in(tc.user, tc.credential))
		require.NoError(t, err)
		require.Equal(t, tc.behind, behind)
		require.Equal(t, tc.recorded, Recorded(tc.user, behind))
	}
}

func TestSessionOpen(t *testing.T) {
	ctx, now := context.Background(), time.Now()
	const role = "system:serviceaccount:vela-system:vela-role-clusters-full"
	held := func(name, credential string, phase accessv1alpha1.SessionPhase, expires time.Time) *accessv1alpha1.AccessSession {
		return &accessv1alpha1.AccessSession{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: name}, Spec: accessv1alpha1.AccessSessionSpec{Role: "clusters-full"},
			Status: accessv1alpha1.AccessSessionStatus{Phase: phase, CredentialID: credential, ExpiresAt: &metav1.Time{Time: expires}}}
	}
	c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(
		held("open", "JTI=open", accessv1alpha1.SessionOpen, now.Add(time.Hour)), held("ended", "JTI=ended", accessv1alpha1.SessionEnded, now.Add(time.Hour)),
		held("late", "JTI=late", accessv1alpha1.SessionOpen, now.Add(-time.Second))).Build()
	for _, tc := range []struct {
		user, credential string
		want             bool
	}{
		{user: "sam", want: true}, {user: "system:serviceaccount:ci:deployer", credential: "JTI=x", want: true},
		{user: role, credential: "JTI=open", want: true}, {user: role, credential: "JTI=ended"}, {user: role, credential: "JTI=late"},
		{user: role, credential: "JTI=forgotten"}, {user: role},
	} {
		got, err := SessionOpen(ctx, c, tc.user, tc.credential, now)
		require.NoError(t, err)
		require.Equal(t, tc.want, got, "%s %s", tc.user, tc.credential)
	}
}
