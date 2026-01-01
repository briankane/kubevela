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
package cli

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/tools/clientcmd"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	accessv1alpha1 "github.com/oam-dev/kubevela/apis/access.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	velacmd "github.com/oam-dev/kubevela/pkg/cmd"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

const webApp = `apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: web, namespace: payments-api}
spec: {components: []}
`

// up runs vela up of web on hub as ann with args, and gives what it printed to each stream.
func up(t *testing.T, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	file := filepath.Join(t.TempDir(), "web app.yaml")
	require.NoError(t, os.WriteFile(file, []byte(webApp), 0o600))
	cfg, err := clientcmd.BuildConfigFromFlags("", os.Getenv("KUBECONFIG"))
	require.NoError(t, err)
	c := common.Args{Schema: common.Scheme}
	require.NoError(t, c.SetConfig(cfg))
	out, errOut := &bytes.Buffer{}, &bytes.Buffer{}
	cmd := NewUpCommand(velacmd.NewDefaultFactory(cfg), "", c, util.IOStreams{In: &bytes.Buffer{}, Out: out, ErrOut: errOut})
	cmd.SilenceErrors, cmd.SilenceUsage = true, true
	cmd.SetIn(&bytes.Buffer{})
	cmd.SetOut(out)
	cmd.SetErr(errOut)
	cmd.SetArgs(append([]string{"-f", file}, args...))
	err = cmd.ExecuteContext(t.Context())
	return out.String(), errOut.String(), err
}

func withAnn(t *testing.T, phase accessv1alpha1.SessionPhase, roles ...map[string]interface{}) *sessionHub {
	h := newSessionHub(t, "hub", phase)
	h.roles = roles
	withHubs(t, []string{"ann"}, h)
	cfg, err := clientcmd.LoadFromFile(os.Getenv("KUBECONFIG"))
	require.NoError(t, err)
	cfg.CurrentContext = "hub-ann"
	require.NoError(t, clientcmd.WriteToFile(*cfg, os.Getenv("KUBECONFIG")))
	return h
}

var developer = map[string]interface{}{"namespace": "payments-api", "name": "developer", "maxDuration": "1h0m0s", "requireReason": true}

func TestAScriptIsToldTheCommandThatWouldWork(t *testing.T) {
	h := withAnn(t, accessv1alpha1.SessionOpen, developer)
	stdout, _, err := up(t)
	require.Equal(t, ui.CodeNotPermitted, ui.ExitCode(err))
	require.ErrorContains(t, err, "you may not change applications web in payments-api. This would work:\n")
	require.Regexp(t, `up --file '.*/web app\.yaml' --as-role payments-api/developer --reason \.\.\.$`, err.Error())
	require.Empty(t, stdout)
	require.Empty(t, h.sessions, "it assumes nothing it was not told to")
	require.Empty(t, h.deployed)
}

func TestACommandActsInTheRoleItIsGiven(t *testing.T) {
	h := withAnn(t, accessv1alpha1.SessionOpen, developer)
	_, stderr, err := up(t, "--as-role", payments, "--reason", "INC-1", "--for", "20m")
	require.NoError(t, err)
	require.Contains(t, stderr, "Using developer in payments-api until ")
	require.Equal(t, map[string]string{"web": "token-of-developer-hub-1"}, h.deployed)
	require.Equal(t, "INC-1", h.sessions["developer-hub-1"].Spec.Reason)
	require.Equal(t, "20m0s", h.sessions["developer-hub-1"].Spec.Duration.Duration.String())

	h.deployed = map[string]string{}
	_, stderr, err = up(t)
	require.NoError(t, err, "the session is still open")
	require.Contains(t, stderr, "Using developer in payments-api")
	require.Equal(t, map[string]string{"web": "token-of-developer-hub-1"}, h.deployed)
	require.Len(t, h.sessions, 1)
}

func TestARoleWaitingForApprovalExitsFour(t *testing.T) {
	was := approvalWait
	approvalWait = time.Millisecond
	t.Cleanup(func() { approvalWait = was })
	h := withAnn(t, accessv1alpha1.SessionPending, developer)
	_, _, err := up(t, "--as-role", payments, "--reason", "INC-1")
	require.Equal(t, ui.CodeAwaitingApproval, ui.ExitCode(err))
	require.ErrorContains(t, err, "Run this again once it is approved")
	require.Empty(t, h.deployed)
}

func TestWithNoRoleToOfferItIsRefused(t *testing.T) {
	withAnn(t, accessv1alpha1.SessionOpen)
	_, _, err := up(t)
	require.Equal(t, ui.CodeNotPermitted, ui.ExitCode(err))
	require.ErrorContains(t, err, "there is no role you may assume that would let you")
	_, _, err = up(t, "--as-role", "payments-api")
	require.Equal(t, ui.CodeUsage, ui.ExitCode(err))
}

func TestTheCommandToRepeatIsRunnableAndKeepsSecretsOut(t *testing.T) {
	again := func(who *acting, set func(*cobra.Command), args ...string) string {
		cmd := &cobra.Command{Use: "x"}
		who.addFlags(cmd)
		cmd.Flags().StringArray("set", nil, "")
		cmd.Flags().StringSlice("clusters", nil, "")
		cmd.Flags().StringToString("labels", nil, "")
		cmd.Flags().String("registry-password", "", "")
		cmd.Flags().String("version", "", "")
		cmd.Flags().Bool("force", false, "")
		cmd.Flags().Bool("wait", true, "")
		require.NoError(t, cmd.ParseFlags(args))
		if set != nil {
			set(cmd)
		}
		return ui.Command("vela x", who.again(cmd, cmd.Flags().Args(), "p/r")...)
	}
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"web", "--clusters", "eu,us", "--version", "1.2.0"}, "vela x web --clusters eu --clusters us --version 1.2.0 --as-role p/r"},
		{[]string{"--set", "password=hunter2", "--set", "a=b c"}, "vela x --set password=... --set a=... --as-role p/r"},
		{[]string{"web", "token=hunter2"}, "vela x web token=... --as-role p/r"},
		{[]string{"--registry-password", "hunter2"}, "vela x --registry-password ... --as-role p/r"},
		{[]string{"--labels", "team=pay"}, "vela x --labels team=pay --as-role p/r"},
		{[]string{"--version", "https://ann:hunter2@acme.com/app.yaml"}, "vela x --version https://ann:xxxxx@acme.com/app.yaml --as-role p/r"},
		{[]string{"--force", "--wait=false"}, "vela x --force --wait=false --as-role p/r"},
	} {
		require.Equal(t, c.want, again(&acting{}, nil, c.args...))
	}
	own := &acting{repeat: func() []ui.Arg {
		return []ui.Arg{{Flag: "--set", Value: "size=3"}, {Flag: "--set", Value: "password", Secret: true}}
	}}
	require.Equal(t, "vela x --set size=3 --set password=... --as-role p/r --reason why", again(own, func(*cobra.Command) { own.reason = "why" }, "--set", "size=3", "--set", "password=hunter2"),
		"a command that knows which are secret says the rest")
}

func TestWhatADeleteTakes(t *testing.T) {
	needs := func(o DeleteOptions, names ...string) string {
		var out []string
		for _, n := range o.needs("ns", names) {
			out = append(out, n.String())
		}
		return strings.Join(out, ", ")
	}
	require.Equal(t, "get applications a in ns, delete applications a in ns, get applications b in ns, delete applications b in ns", needs(DeleteOptions{}, "a", "b"))
	require.Equal(t, "list applications in ns, delete applications in ns", needs(DeleteOptions{All: true}))
	require.Equal(t, "get applications a in ns, update applications a in ns, delete applications a in ns", needs(DeleteOptions{Orphan: true}, "a"))
	require.Equal(t, "update resourcetrackers, get applications a in ns, delete applications a in ns", needs(DeleteOptions{Force: true}, "a"))
}

func TestWhatWritingTakes(t *testing.T) {
	ctx := context.Background()
	at := metav1.ObjectMeta{Namespace: "ns", Name: "web"}
	verbs := func(c client.Client) (out []string) {
		needs, err := writing(ctx, c, applications, &v1beta1.Application{ObjectMeta: at}, "patch")
		require.NoError(t, err)
		for _, n := range needs {
			require.Equal(t, n.Verb == "create", n.Name == "", "a create is asked about without a name")
			out = append(out, n.Verb)
		}
		return out
	}
	fails := func(err error) client.Client {
		return fake.NewClientBuilder().WithScheme(common.Scheme).WithInterceptorFuncs(interceptor.Funcs{Get: func(context.Context, client.WithWatch, client.ObjectKey, client.Object, ...client.GetOption) error {
			return err
		}}).Build()
	}
	require.Equal(t, []string{"get", "create"}, verbs(fake.NewClientBuilder().WithScheme(common.Scheme).Build()))
	require.Equal(t, []string{"patch"}, verbs(fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(&v1beta1.Application{ObjectMeta: at}).Build()))
	require.Equal(t, []string{"get", "create", "patch"}, verbs(fails(apierrors.NewForbidden(schema.GroupResource{}, "web", nil))))
	require.Empty(t, verbs(fails(&meta.NoKindMatchError{})), "a hub that does not serve it")
	_, err := writing(ctx, fails(errors.New("no answer")), applications, &v1beta1.Application{ObjectMeta: at}, "patch")
	require.ErrorContains(t, err, "no answer")
}
