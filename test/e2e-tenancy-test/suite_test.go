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

package e2e_tenancy_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"k8s.io/client-go/util/retry"
	"os"
	"strings"
	"testing"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	authzv1 "k8s.io/api/authorization/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	utilyaml "k8s.io/apimachinery/pkg/util/yaml"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/klog/v2/textlogger"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/config"

	"github.com/kubevela/pkg/multicluster"

	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/util"
	"github.com/oam-dev/kubevela/references/cli"
)

// The suite runs against a hub installed with tenancy.enabled and accessMode enforce, with a spoke registered as
// cluster "spoke" and labelled team=payments, region=eu (_playground/tenancy-proto/install.sh). KUBECONFIG is the
// hub's, SPOKE_KUBECONFIG the spoke's.

const spokeName = "spoke"

var (
	ctx       = context.Background()
	hubConfig *rest.Config
	// spokeConfig reaches the spoke directly.
	spokeConfig *rest.Config
	hub         client.Client
	spoke       client.Client
)

func TestTenancy(t *testing.T) {
	ctrl.SetLogger(textlogger.NewLogger(textlogger.NewConfig()))
	RegisterFailHandler(Fail)
	RunSpecs(t, "KubeVela Tenancy Test Suite")
}

var _ = BeforeSuite(func() {
	var err error
	hubConfig = config.GetConfigOrDie()
	cfg := rest.CopyConfig(hubConfig)
	cfg.Wrap(multicluster.NewTransportWrapper())
	hub, err = multicluster.NewClient(cfg, multicluster.ClientOptions{Options: client.Options{Scheme: common.Scheme}})
	Expect(err).Should(Succeed())
	path := os.Getenv("SPOKE_KUBECONFIG")
	Expect(path).ShouldNot(BeEmpty(), "SPOKE_KUBECONFIG names the spoke's kubeconfig")
	spokeConfig, err = clientcmd.BuildConfigFromFlags("", path)
	Expect(err).Should(Succeed())
	spoke, err = client.New(spokeConfig, client.Options{Scheme: common.Scheme})
	Expect(err).Should(Succeed())
})

// as is a hub client impersonating a person.
func as(user string, groups ...string) client.Client {
	cfg := rest.CopyConfig(hubConfig)
	cfg.Impersonate = rest.ImpersonationConfig{UserName: user, Groups: groups}
	c, err := client.New(cfg, client.Options{Scheme: common.Scheme})
	Expect(err).Should(Succeed())
	return c
}

// asThroughGateway is a hub client impersonating a person that reaches other clusters through cluster-gateway.
func asThroughGateway(user string, groups ...string) client.Client {
	cfg := rest.CopyConfig(hubConfig)
	cfg.Impersonate = rest.ImpersonationConfig{UserName: user, Groups: groups}
	cfg.Wrap(multicluster.NewTransportWrapper())
	c, err := multicluster.NewClient(cfg, multicluster.ClientOptions{Options: client.Options{Scheme: common.Scheme}})
	Expect(err).Should(Succeed())
	return c
}

// withToken is a hub client authenticating with a bearer token alone.
func withToken(token string) client.Client {
	cfg := rest.AnonymousClientConfig(hubConfig)
	cfg.BearerToken = token
	c, err := client.New(cfg, client.Options{Scheme: common.Scheme})
	Expect(err).Should(Succeed())
	return c
}

// allowed asks the hub API server, as s, whether it may verb group/resource/name in namespace.
func allowed(s access.Subject, namespace, verb, group, resource, name string) bool {
	res, sub, _ := strings.Cut(resource, "/")
	sar := &authzv1.SubjectAccessReview{Spec: authzv1.SubjectAccessReviewSpec{User: s.User, Groups: s.Groups,
		ResourceAttributes: &authzv1.ResourceAttributes{Namespace: namespace, Verb: verb, Group: group, Resource: res, Subresource: sub, Name: name}}}
	Expect(hub.Create(ctx, sar)).Should(Succeed())
	return sar.Status.Allowed
}

// edit reads obj by key, changes it and writes it back, again on a conflict with the controller's writes.
func edit(obj client.Object, key client.ObjectKey, change func()) {
	Expect(retry.RetryOnConflict(retry.DefaultRetry, func() error {
		if err := hub.Get(ctx, key, obj); err != nil {
			return err
		}
		change()
		return hub.Update(ctx, obj)
	})).Should(Succeed())
}

// applyFile server-side applies every document in a YAML file, waiting for the namespace a Tenant is still being given.
func applyFile(path string) {
	for _, obj := range readFile(path) {
		Eventually(func() error {
			return hub.Patch(ctx, obj.DeepCopy(), client.Apply, client.FieldOwner("e2e-tenancy"), client.ForceOwnership)
		}, time.Minute, time.Second).Should(Succeed(), obj.GetName())
	}
}

func readFile(path string) []*unstructured.Unstructured {
	b, err := os.ReadFile(path)
	Expect(err).Should(Succeed())
	dec := utilyaml.NewYAMLOrJSONDecoder(bytes.NewReader(b), 4096)
	var out []*unstructured.Unstructured
	for {
		obj := &unstructured.Unstructured{}
		if err := dec.Decode(&obj.Object); err != nil {
			if errors.Is(err, io.EOF) {
				return out
			}
			Expect(err).Should(Succeed())
		}
		if len(obj.Object) > 0 {
			out = append(out, obj)
		}
	}
}

// vela runs the CLI in process against the hub.
func vela(args ...string) (string, error) {
	return velaFor(ctx, args...)
}

// velaFor runs vela until ctx is done, for a command that would go on until it is interrupted.
func velaFor(ctx context.Context, args ...string) (string, error) {
	streams, buf := util.NewTestIOStreams()
	cmd := cli.NewCommandWithIOStreams(streams)
	cmd.SetArgs(args)
	cmd.SetOut(buf)
	cmd.SetErr(buf)
	err := cmd.ExecuteContext(ctx)
	return buf.String(), err
}
