/*

 Copyright 2021 The KubeVela Authors.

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

package auth

import (
	"context"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"
	authv1 "k8s.io/api/authentication/v1"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apiserver/pkg/authentication/user"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"k8s.io/client-go/transport"
	featuregatetesting "k8s.io/component-base/featuregate/testing"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam"
)

type testRoundTripper struct {
	Request  *http.Request
	Response *http.Response
	Err      error
}

func (rt *testRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	rt.Request = req
	return rt.Response, rt.Err
}

func TestImpersonatingRoundTripper(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultFeatureGate, features.AuthenticateApplication, true)
	AuthenticationWithUser = true
	defer func() {
		AuthenticationWithUser = false
	}()
	testSets := map[string]struct {
		ctxFn         func(context.Context) context.Context
		expectedUser  string
		expectedGroup []string
	}{
		"with service account": {
			ctxFn: func(ctx context.Context) context.Context {
				app := &v1beta1.Application{}
				app.SetNamespace("vela-system")
				v1.SetMetaDataAnnotation(&app.ObjectMeta, oam.AnnotationApplicationServiceAccountName, "default")
				return ContextWithUserInfo(ctx, app)
			},
			expectedUser:  "system:serviceaccount:vela-system:default",
			expectedGroup: nil,
		},
		"without service account and app": {
			ctxFn: func(ctx context.Context) context.Context {
				return ContextWithUserInfo(ctx, nil)
			},
			expectedUser:  "",
			expectedGroup: nil,
		},
		"without service account": {
			ctxFn: func(ctx context.Context) context.Context {
				return ContextWithUserInfo(ctx, &v1beta1.Application{})
			},
			expectedUser:  AuthenticationDefaultUser,
			expectedGroup: nil,
		},
		"with user and groups": {
			ctxFn: func(ctx context.Context) context.Context {
				app := &v1beta1.Application{}
				SetUserInfoInAnnotation(&app.ObjectMeta, authv1.UserInfo{
					Username: "username",
					Groups:   []string{"kubevela:group1", "kubevela:group2"},
				})
				return ContextWithUserInfo(ctx, app)
			},
			expectedUser:  "username",
			expectedGroup: []string{"kubevela:group1", "kubevela:group2"},
		},
	}
	for name, ts := range testSets {
		t.Run(name, func(t *testing.T) {
			ctx := ts.ctxFn(context.TODO())
			req, _ := http.NewRequest(http.MethodGet, "/", nil)
			req = req.WithContext(ctx)
			rt := &testRoundTripper{}
			_, err := NewImpersonatingRoundTripper(rt).RoundTrip(req)
			require.NoError(t, err)
			if ts.expectedUser == "" {
				_, ok := rt.Request.Header[transport.ImpersonateUserHeader]
				require.False(t, ok)
				return
			}
			require.Equal(t, ts.expectedUser, rt.Request.Header.Get(transport.ImpersonateUserHeader))
			require.Equal(t, ts.expectedGroup, rt.Request.Header.Values(transport.ImpersonateGroupHeader))
		})
	}
}

func TestStepUserOnAJoinedCluster(t *testing.T) {
	const proxy = "/apis/cluster.core.oam.dev/v1alpha1/clustergateways/"
	who := &user.DefaultInfo{Name: "runner", Groups: []string{"ops"}}
	carried := WithStepUser(context.Background(), who)
	hubOnly := WithHubStepUser(context.Background(), who, nil)
	project := WithHubStepUser(context.Background(), who, &user.DefaultInfo{Name: "project", Groups: []string{"projects"}})
	for name, c := range map[string]struct {
		ctx  context.Context
		path string
		as   string
	}{
		"carried to the hub":                    {carried, "/api/v1/namespaces/a/secrets/b", "runner"},
		"carried to a joined cluster":           {carried, proxy + "spoke/proxy/api/v1/secrets", "runner"},
		"the hub's own objects":                 {hubOnly, "/api/v1/namespaces/a/secrets/b", "runner"},
		"a joined cluster":                      {hubOnly, proxy + "spoke/proxy/api/v1/secrets", ""},
		"the hub, of somebody else away":        {project, "/api/v1/namespaces/a/secrets/b", "runner"},
		"somebody else on a joined cluster":     {project, proxy + "spoke/proxy/api/v1/secrets", "project"},
		"the root of a joined cluster":          {hubOnly, proxy + "spoke/proxy", ""},
		"the gateway object itself":             {hubOnly, proxy + "spoke", "runner"},
		"the list of gateways":                  {hubOnly, proxy, "runner"},
		"another subresource":                   {hubOnly, proxy + "spoke/health", "runner"},
		"an object named proxy":                 {hubOnly, "/api/v1/namespaces/a/secrets/proxy", "runner"},
		"a cluster name that climbs out":        {hubOnly, proxy + "../../../../../api/v1/secrets/proxy/x", "runner"},
		"a path that climbs out of the gateway": {hubOnly, proxy + "spoke/proxy/../../../../../../api/v1/secrets", "runner"},
		"a cluster name that climbs by one":     {hubOnly, proxy + "../proxy/api", "runner"},
		"the hub, named as a cluster":           {hubOnly, proxy + "local/proxy/api/v1/secrets", "runner"},
		"the same words further down the path":  {hubOnly, "/api/v1/x" + proxy + "spoke/proxy/api", "runner"},
	} {
		t.Run(name, func(t *testing.T) {
			req := &http.Request{Method: http.MethodGet, URL: &url.URL{Path: c.path}, Header: http.Header{}}
			rt := &testRoundTripper{}
			_, err := NewImpersonatingRoundTripper(rt).RoundTrip(req.WithContext(ContextAsStepUser(c.ctx)))
			require.NoError(t, err)
			require.Equal(t, c.as, rt.Request.Header.Get(transport.ImpersonateUserHeader))
			require.Equal(t, c.as != "", rt.Request.URL.Query().Has("impersonate"))
		})
	}
}
