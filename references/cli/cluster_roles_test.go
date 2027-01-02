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
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"sigs.k8s.io/controller-runtime/pkg/client"

	accessv1alpha1 "github.com/oam-dev/kubevela/apis/access.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
)

var clusterAdmin = map[string]interface{}{"namespace": "vela-system", "name": "cluster-admin", "maxDuration": "1h0m0s", "requireReason": true}

// lends has h refuse ann what verbs names, and lend her cluster-admin, in which she may do anything.
func lends(t *testing.T, h *rolloutHub, verbs string, roles ...map[string]interface{}) *sessionHub {
	t.Helper()
	s := withAnn(t, accessv1alpha1.SessionOpen, roles...)
	cfg, err := clientcmd.BuildConfigFromFlags("", os.Getenv("KUBECONFIG"))
	require.NoError(t, err)
	h.as = cfg
	inRole := h.Client

	h.fail = func(verb string, o any) error {
		if h.role || !strings.Contains(verbs, verb) {
			return nil
		}
		return apierrors.NewForbidden(schema.GroupResource{Group: "core.oam.dev", Resource: "it"}, "", nil)
	}
	was := roleClient
	roleClient = func(cfg *rest.Config) (client.Client, error) {
		require.True(t, strings.HasPrefix(cfg.BearerToken, "token-of-cluster-admin"), "the role's token is what reaches the hub")
		h.role = true
		return inRole, nil
	}
	t.Cleanup(func() { roleClient = was })
	return s
}

const allWrites = "create update patch delete"

const euKubeconfig = "apiVersion: v1\nkind: Config\ncurrent-context: it\ncontexts: [{name: it, context: {cluster: it, user: it}}]\nclusters: [{name: it, cluster: {server: 'https://it'}}]\nusers: [{name: it, user: {token: t}}]\n"

func TestAFleetCommandThatWritesNamesTheRoleItNeeds(t *testing.T) {
	setGlobal(t, &assumeYes, true)
	kubeconfig := filepath.Join(t.TempDir(), "eu.yaml")
	require.NoError(t, os.WriteFile(kubeconfig, []byte(euKubeconfig), 0o600))
	for _, c := range []struct {
		make newCommand
		args string
		may  string
	}{
		{NewRolloutCommand, "start gpu --to 2.0.0", "create clusterrollouts in vela-system"},
		{NewRolloutCommand, "pause going", "change clusterrollouts going in vela-system"},
		{NewRolloutCommand, "approve waits", "change clusterrollouts/status waits in vela-system"},
		{NewRolloutCommand, "terminate going", "change clusterrollouts/status going in vela-system"},
		{NewPlaneCommand, "publish net --version 1.2.0", "change clusterplanes net in vela-system"},
		{NewPlaneCommand, "trigger delete net nightly", "change clusterplanes net in vela-system"},
		{NewBlueprintCommand, "delete edge", "delete clusterblueprints edge in vela-system"},
		{NewBlueprintCommand, "create more --plane net@1.1.0 --set net.domain=x", "create clusterblueprints in vela-system"},
		{newClusterCommand, "edit eu --no-blueprint", "change spokeclusters eu in vela-system"},
		{newClusterCommand, "delete eu", "delete spokeclusters eu in vela-system"},
		{newClusterCommand, "create new --mode connect --kubeconfig " + kubeconfig, "create spokeclusters in vela-system"},
	} {
		t.Run(c.args, func(t *testing.T) {
			h := infraHub(aRollout("going", nil), aRollout("waits", waitingAt("check")))
			s := lends(t, h, allWrites, clusterAdmin)
			_, errOut, err := asScript(t, h, c.make, "", strings.Fields(c.args)...)
			exits(t, ui.CodeNotPermitted, err, "you may not "+c.may+". This would work:\n")
			require.Contains(t, err.Error(), "--as-role vela-system/cluster-admin --reason ...")
			require.NotContains(t, errOut, "Using ")
			require.Empty(t, s.sessions)

			_, errOut, err = asScript(t, h, c.make, "", append(strings.Fields(c.args), "--as-role", "vela-system/cluster-admin", "--reason", "INC-1")...)
			require.NoError(t, err)
			require.Equal(t, 1, strings.Count(errOut, "Using cluster-admin in vela-system until "), errOut)
			require.True(t, h.role)
			require.Len(t, s.sessions, 1)
		})
	}
}

// Whoever may not even read clusters can still be lent a role that may do both, and is asked for it once.
func TestAFleetCommandReadsInTheRoleToo(t *testing.T) {
	h := infraHub(aRollout("going", nil))
	s := lends(t, h, "list get "+allWrites, clusterAdmin)
	_, _, err := asScript(t, h, NewRolloutCommand, "", "pause", "going")
	exits(t, ui.CodeNotPermitted, err, "you may not change clusterrollouts in vela-system. This would work:\n")

	_, errOut, err := asScript(t, h, NewRolloutCommand, "", "pause", "going", "--as-role", "vela-system/cluster-admin", "--reason", "INC-1")
	require.NoError(t, err)
	require.Equal(t, 1, strings.Count(errOut, "Using "), errOut)
	require.True(t, h.rollout(t, "going").Spec.Paused)
	require.Len(t, s.sessions, 1)
}

// A kubeconfig is kept in a Secret, which those who may make clusters may not be let write.
func TestMakingAClusterSaysWhereASecretIsWhatStopsIt(t *testing.T) {
	setGlobal(t, &assumeYes, true)
	kubeconfig := filepath.Join(t.TempDir(), "eu.yaml")
	require.NoError(t, os.WriteFile(kubeconfig, []byte(euKubeconfig), 0o600))
	h := infraHub()
	lends(t, h, allWrites)
	_, _, err := asScript(t, h, newClusterCommand, "", "create", "new", "--mode", "connect", "--kubeconfig", kubeconfig)
	exits(t, ui.CodeNotPermitted, err, "there is no role you may assume that would let you. --kubeconfig also needs you to read and create Secrets in vela-system: if one has the kubeconfig already, name it with --secret instead")
	_, _, err = asScript(t, h, newClusterCommand, "", "create", "new", "--mode", "connect", "--secret", "at")
	require.NotContains(t, err.Error(), "--kubeconfig")
}

func TestAPersonIsOfferedTheRoleAndToldHowToDoItAgain(t *testing.T) {
	h := infraHub()
	lends(t, h, allWrites, clusterAdmin)
	_, screen, err := asPerson(t, h, NewPlaneCommand, []string{"y", "INC-1", "", "y"}, "publish", "net", "--version", "1.2.0")
	require.NoError(t, err, screen)
	require.Contains(t, screen, "You may not change clusterplanes net in vela-system.")
	require.Contains(t, strings.Join(strings.Fields(screen), " "), "vela plane publish net --version 1.2.0 --yes --as-role vela-system/cluster-admin --reason INC-1")
	require.Equal(t, 1, strings.Count(screen, "To do this again"))
}

func TestWhoeverMayWriteIsLentNothing(t *testing.T) {
	h := infraHub(aRollout("going", nil))
	_, errOut, err := asScript(t, h, NewRolloutCommand, "", "pause", "going")
	require.NoError(t, err)
	require.NotContains(t, errOut, "Using")
	require.True(t, h.rollout(t, "going").Spec.Paused)
}

// Only a command that writes takes a role.
func TestACommandThatReadsTakesNoRole(t *testing.T) {
	_, _, err := asScript(t, infraHub(), NewRolloutCommand, "", "list", "--as-role", "vela-system/cluster-admin")
	require.ErrorContains(t, err, "unknown flag: --as-role")
}

// Making a cluster takes no right to read the Secret that has its kubeconfig.
func TestAClusterIsMadeWithoutReadingItsSecret(t *testing.T) {
	setGlobal(t, &assumeYes, true)
	h := infraHub()
	h.fail = func(verb string, o any) error {
		if _, ok := o.(*corev1.Secret); ok {
			return apierrors.NewForbidden(schema.GroupResource{Resource: "secrets"}, "at", nil)
		}
		return nil
	}
	_, _, err := asScript(t, h, newClusterCommand, "", "create", "new", "--mode", "connect", "--secret", "at")
	require.NoError(t, err)
	require.NoError(t, h.Client.Get(t.Context(), client.ObjectKey{Namespace: "vela-system", Name: "new"}, &v1beta1.SpokeCluster{}))
}
