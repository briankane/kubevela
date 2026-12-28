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
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"github.com/kubevela/pkg/util/net"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	utilnet "k8s.io/apimachinery/pkg/util/net"
	"k8s.io/client-go/transport"
	"k8s.io/klog/v2"
)

const (
	impersonateKey = "impersonate"
)

var _ utilnet.RoundTripperWrapper = &impersonatingRoundTripper{}

type impersonatingRoundTripper struct {
	rt http.RoundTripper
}

// NewImpersonatingRoundTripper will add an ImpersonateUser header to a request
// if the context has a specific user whom to act-as, there (WithHubStepUser), and
// refuse one to a cluster its step may not reach (WithClusterCheck).
func NewImpersonatingRoundTripper(rt http.RoundTripper) http.RoundTripper {
	return &impersonatingRoundTripper{
		rt: rt,
	}
}

func (rt *impersonatingRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	ctx := req.Context()
	if refused, err := refusedAt(ctx, req.URL.Path); err != nil || refused != nil {
		if req.Body != nil {
			_ = req.Body.Close()
		}
		if err != nil {
			return nil, err
		}
		return answer(req, refused)
	}
	req = req.Clone(ctx)
	userInfo, named := userFor(ctx, req.URL.Path)
	klog.V(7).Infof("impersonation request log. path: %s method: %s user info: %+v", req.URL.String(), req.Method, userInfo)
	if named {
		req.Header.Set(transport.ImpersonateUserHeader, userInfo.GetName())
		for _, group := range userInfo.GetGroups() {
			req.Header.Add(transport.ImpersonateGroupHeader, group)
		}
		q := req.URL.Query()
		q.Add(impersonateKey, "true")
		req.URL.RawQuery = q.Encode()
	}
	resp, err := rt.rt.RoundTrip(req)
	if err != nil || resp == nil || resp.StatusCode != http.StatusForbidden || !named {
		return resp, err
	}
	if why := stepRefusal(ctx, req.URL.Path); why != "" {
		return explain(resp, why)
	}
	return resp, nil
}

// maxRefusal is the longest refusal that is read to be explained: the API server's are a few lines.
const maxRefusal = 1 << 20

// explain has the message of the refusal that resp is start with why. One that is not a Status in JSON stays as it is.
func explain(resp *http.Response, why string) (*http.Response, error) {
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxRefusal))
	if err != nil {
		_ = resp.Body.Close()
		return nil, err
	}
	rest, status := resp.Body, metav1.Status{}
	if json.Unmarshal(body, &status) != nil || status.Message == "" {
		resp.Body = struct {
			io.Reader
			io.Closer
		}{io.MultiReader(bytes.NewReader(body), rest), rest}
		return resp, nil
	}
	_ = rest.Close()
	status.Message = why + " (" + status.Message + ")"
	if body, err = json.Marshal(status); err != nil {
		return nil, err
	}
	resp.Body, resp.ContentLength = io.NopCloser(bytes.NewReader(body)), int64(len(body))
	resp.Header.Set("Content-Length", strconv.Itoa(len(body)))
	return resp, nil
}

// answer is the response the API server would give req with refused, so that clients read it as one of its refusals.
func answer(req *http.Request, refused *kerrors.StatusError) (*http.Response, error) {
	status := refused.Status()
	status.TypeMeta = metav1.TypeMeta{Kind: "Status", APIVersion: "v1"}
	body, err := json.Marshal(status)
	if err != nil {
		return nil, err
	}
	return &http.Response{
		Status: http.StatusText(int(status.Code)), StatusCode: int(status.Code),
		Proto: "HTTP/1.1", ProtoMajor: 1, ProtoMinor: 1,
		Header: http.Header{"Content-Type": []string{"application/json"}},
		Body:   io.NopCloser(bytes.NewReader(body)), ContentLength: int64(len(body)), Request: req,
	}, nil
}

func (rt *impersonatingRoundTripper) CancelRequest(req *http.Request) {
	net.TryCancelRequest(rt.WrappedRoundTripper(), req)
}

func (rt *impersonatingRoundTripper) WrappedRoundTripper() http.RoundTripper {
	return rt.rt
}
