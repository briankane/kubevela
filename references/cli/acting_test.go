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
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"k8s.io/client-go/tools/clientcmd"

	accessv1alpha1 "github.com/oam-dev/kubevela/apis/access.oam.dev/v1alpha1"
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
