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
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/fleet"
	"github.com/oam-dev/kubevela/pkg/spokecluster/credential"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	velaargs "github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

func newClusterCommand(c velaargs.Args, _ string, streams util.IOStreams) *cobra.Command {
	cmd := &cobra.Command{Use: "cluster"}
	cmd.AddCommand(NewManagedClusterCommands(c, streams)...)
	return cmd
}

// onCluster runs `vela cluster` as a script does.
func onCluster(t *testing.T, h *rolloutHub, args ...string) (out, errOut string, err error) {
	t.Helper()
	out, errOut, err = asScript(t, h, newClusterCommand, "", args...)
	require.NotContains(t, out+errOut, hidden)
	if err != nil {
		require.NotContains(t, err.Error(), hidden)
	}
	return out, errOut, err
}

func typeIntoCluster(t *testing.T, h *rolloutHub, answers []string, args ...string) (out, screen string, err error) {
	t.Helper()
	return asPerson(t, h, newClusterCommand, answers, args...)
}

func (h *rolloutHub) spoke(t *testing.T, name string) *v1beta1.SpokeCluster {
	t.Helper()
	sc := &v1beta1.SpokeCluster{}
	require.NoError(t, h.Client.Get(context.Background(), client.ObjectKey{Namespace: "vela-system", Name: name}, sc))
	return sc
}

func (h *rolloutHub) has(o client.Object, name string) bool {
	return h.Client.Get(context.Background(), client.ObjectKey{Namespace: "vela-system", Name: name}, o) == nil
}

func aKubeconfig(t *testing.T, token string) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), "kubeconfig")
	require.NoError(t, os.WriteFile(file, []byte(`apiVersion: v1
kind: Config
current-context: it
contexts: [{name: it, context: {cluster: it, user: me}}]
clusters: [{name: it, cluster: {server: "https://it.example"}}]
users: [{name: me, user: {`+token+`}}]
`), 0o600))
	return file
}

// theMaker is the blueprint maker, whose plane eks makes a cluster in a VPC that is shared, and the provider that signs in to it.
func theMaker() []client.Object {
	plane := v1beta1.ClusterPlaneSpec{Stage: v1beta1.ClusterPlaneProvision, Parameter: "region: string\nadminPassword?: string\nnodes: *3 | int\n",
		Components: []common.ApplicationComponent{{Name: "eks", Type: "eks", Properties: rawJSON(`{"vpc":"$(context.shared.vpc.id)"}`)}},
		Outputs:    []v1beta1.ClusterPlaneOutput{{Name: "clusterName"}}}
	blueprint := v1beta1.ClusterBlueprintSpec{Planes: []v1beta1.ClusterBlueprintPlane{{Name: "eks", Ref: v1beta1.BlueprintReference{Name: "eks", Revision: "eks-v1.0.0"}, Properties: rawJSON(`{"nodes":5}`)}}}
	return []client.Object{
		&v1beta1.ClusterPlaneRevision{ObjectMeta: inPlatform("eks-v1.0.0"), Spec: v1beta1.ClusterPlaneRevisionSpec{Version: "1.0.0", Plane: plane}},
		&v1beta1.ClusterBlueprint{ObjectMeta: inPlatform("maker"), Spec: blueprint},
		&v1beta1.ClusterBlueprintRevision{ObjectMeta: inPlatform("maker-v1.0.0"), Spec: v1beta1.ClusterBlueprintRevisionSpec{Version: "1.0.0", Blueprint: blueprint}},
		&v1beta1.SharedInfrastructure{ObjectMeta: inPlatform("vpc-eu")},
		&corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "cluster-credential-provider-aws", Labels: map[string]string{credential.LabelKeyProviderRegistration: "aws"}},
			Data: map[string][]byte{credential.RegistrationKeySchema: []byte(`{"type":"object","required":["clusterName"],"properties":{"clusterName":{"type":"string"},"region":{"type":"string"}}}`)}},
	}
}

// aSpoke is a cluster on net 1.0.0 of the blueprint edge, with hidden wherever it could hold a password.
func aSpoke(name string, change func(*v1beta1.SpokeCluster)) *v1beta1.SpokeCluster {
	sc := &v1beta1.SpokeCluster{ObjectMeta: inPlatform(name)}
	sc.UID = types.UID(name)
	sc.Annotations = map[string]string{"kubectl.kubernetes.io/last-applied-configuration": hidden}
	sc.Spec = v1beta1.SpokeClusterSpec{Mode: v1beta1.SpokeClusterModeConnect, BlueprintRef: &v1beta1.BlueprintReference{Name: "edge"},
		Credential: v1beta1.CredentialSpec{Type: v1beta1.CredentialTypeCredentialProvider, CredentialProvider: &v1beta1.CredentialProviderCredential{Name: "aws", Config: rawJSON(`{"token":"` + hidden + `"}`)}},
		Properties: rawJSON(`{"net":{"domain":"` + hidden + `"}}`)}
	sc.Status = v1beta1.SpokeClusterStatus{Connection: v1beta1.ConnectionStateConnected, AssignedBlueprint: &v1beta1.BlueprintReference{Name: "edge", Revision: "edge-v1.0.0"}, DispatchedRevision: "edge-v1.0.0",
		Health:      &v1beta1.SpokeClusterHealth{Status: "Healthy"},
		ClusterInfo: &v1beta1.SpokeClusterInfo{KubernetesVersion: "v1.34.2", APIServerEndpoint: "https://" + hidden, Nodes: &v1beta1.SpokeNodesInfo{Ready: 2, Total: 3}},
		Conditions:  []metav1.Condition{{Type: "InfoSynced", Status: "False", Reason: "Slow", Message: "no metrics"}, {Type: "Connected", Status: "True"}},
		Planes: []v1beta1.SpokeClusterPlane{{Name: "net", Stage: v1beta1.ClusterPlaneDeploy, Revision: "net-v1.0.0", Phase: v1beta1.SpokePlaneHealthy, Given: rawJSON(`{"domain":"` + hidden + `"}`),
			Outputs: map[string]string{"host": hidden}, Components: []v1beta1.SpokeClusterPlaneComponent{{Name: "gw", Phase: v1beta1.SpokePlaneHealthy, Message: "Ready 1/1"}}}}}
	if change != nil {
		change(sc)
	}
	return sc
}

func provisioned(policy v1beta1.ProvisionDeletionPolicy) func(*v1beta1.SpokeCluster) {
	return func(sc *v1beta1.SpokeCluster) {
		sc.Spec.Mode = v1beta1.SpokeClusterModeProvision
		sc.Spec.Provision = &v1beta1.SpokeClusterProvision{DeletionPolicy: policy}
	}
}

func inPool(sc *v1beta1.SpokeCluster) {
	sc.OwnerReferences = []metav1.OwnerReference{{APIVersion: v1beta1.SchemeGroupVersion.String(), Kind: fleet.PoolKind, Name: "gpus", UID: "gpus", Controller: ptr.To(true)}}
}

// anAppOn is an Application with something on cluster.
func anAppOn(cluster string) []client.Object {
	at := metav1.ObjectMeta{Namespace: "shop", Name: "web"}
	app := &v1beta1.Application{ObjectMeta: at}
	app.Status.Phase = common.ApplicationRunning
	app.Status.LatestRevision = &common.Revision{Name: "web-v1"}
	app.Status.Services = []common.ApplicationComponentStatus{{Name: "ui", Cluster: cluster, Healthy: true}}
	rt := &v1beta1.ResourceTracker{ObjectMeta: metav1.ObjectMeta{Name: "shop-web", Labels: map[string]string{oam.LabelAppNamespace: "shop", oam.LabelAppName: "web", oam.LabelAppUID: "web"}}}
	rt.Spec.ManagedResources = []v1beta1.ManagedResource{{ClusterObjectReference: common.ClusterObjectReference{Cluster: cluster}}}
	return []client.Object{app, rt, &v1beta1.ApplicationRevision{ObjectMeta: metav1.ObjectMeta{Namespace: "shop", Name: "web-v1"}}}
}

func joinedSecret(name string) *corev1.Secret {
	return &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: name, Labels: map[string]string{"cluster.core.oam.dev/cluster-credential-type": "ServiceAccountToken"},
		Annotations: map[string]string{"cluster.core.oam.dev/cluster-alias": "The old one"}},
		Data: map[string][]byte{"endpoint": []byte("https://old.example"), "token": []byte(hidden), "ca.crt": []byte("x")}}
}

func TestAClusterIsShown(t *testing.T) {
	h := infraHub(append(anAppOn("data-eu"), aSpoke("data-eu", nil), aRollout("edge-1", nil))...)
	out, _, err := onCluster(t, h, "show", "data-eu")
	require.NoError(t, err)
	for _, says := range []string{"Connection:|Connected", "Health:|Healthy", "Blueprint:|edge 1.0.0\n", "Nodes:|2 of 3 ready", "When deleted:|the cluster keeps running, and leaves the hub",
		"PLANE|STAGE|VERSION|STATUS|SETS|MESSAGE\nnet|deploy|1.0.0|Healthy|domain|-", "InfoSynced|Slow|no metrics"} {
		require.Contains(t, squeeze(out), says)
	}

	out, errOut, err := onCluster(t, h, "show", "data-eu", "--planes", "--apps", "--history", "--resources")
	require.NoError(t, err)
	require.NotContains(t, out, "Connection:", "the flags choose what is shown")
	require.Contains(t, squeeze(out), "net|gw|-|Healthy|Ready 1/1")
	require.Contains(t, squeeze(out), "shop|web|Healthy|ui|")
	require.Contains(t, errOut, "No rollout has had it.")
	require.Contains(t, errOut, "Its planes have made nothing.")

	for _, format := range []string{"json", "yaml"} {
		out, _, err = onCluster(t, h, "show", "data-eu", "--apps", "--tree", "-o", format)
		require.NoError(t, err)
		require.Contains(t, out, "host", "what an output is called is shown")
		require.Contains(t, out, "(hidden)")
	}
	out, _, err = onCluster(t, h, "show", "data-eu", "--history", "-o", "json")
	require.NoError(t, err)
	var got map[string]any
	require.NoError(t, json.Unmarshal([]byte(out), &got))
	require.Equal(t, []any{}, got["history"])
	require.NotContains(t, got, "applications")

	_, _, err = onCluster(t, h, "show", "none")
	require.EqualError(t, err, "there is no cluster none in namespace vela-system")
	_, _, err = onCluster(t, h, "show")
	exits(t, ui.CodeUsage, err, "cluster is required")
}

func TestAClusterElsewhereIsPointedTo(t *testing.T) {
	h := infraHub(aSpoke("far", func(sc *v1beta1.SpokeCluster) { sc.Namespace = "edge" }), joinedSecret("far"))
	for _, verb := range []string{"show", "delete"} {
		_, _, err := onCluster(t, h, verb, "far")
		require.EqualError(t, err, "cluster far is in the namespace edge: add -n edge")
	}
	_, _, err := onCluster(t, h, "show", "far", "-n", "edge")
	require.NoError(t, err)
}

func TestAClusterThatIsOnlyJoinedIsShown(t *testing.T) {
	h := infraHub(append(anAppOn("old"), joinedSecret("old"))...)
	out, errOut, err := onCluster(t, h, "show", "old")
	require.NoError(t, err)
	require.Contains(t, squeeze(out), "Alias:|The old one")
	require.Contains(t, errOut, "only joined")
	out, _, err = onCluster(t, h, "show", "old", "--apps")
	require.NoError(t, err)
	require.Contains(t, squeeze(out), "shop|web|")
	out, _, err = onCluster(t, h, "show", "old", "-o", "json")
	require.NoError(t, err)
	require.Contains(t, out, `"unmanaged": true`)

	_, _, err = onCluster(t, h, "delete", "old")
	exits(t, ui.CodeFailed, err, "vela cluster detach old")
	_, _, err = onCluster(t, h, "edit", "old", "--blueprint", "edge")
	exits(t, ui.CodeFailed, err, "only joined")

	_, screen, err := typeIntoCluster(t, h, []string{"2"}, "show")
	require.NoError(t, err)
	require.Contains(t, screen, "The old one")
}

func TestWhatPlanesReadIsShownAsATree(t *testing.T) {
	c := clusterShown{Cluster: &fleet.Cluster{Metadata: fleet.Meta{Name: "eu"}}, Reads: []fleet.PlaneFlow{
		{From: fleet.PlaneFlowEnd{Of: "eu", Plane: "net"}, To: fleet.PlaneFlowEnd{Of: "eu", Plane: "db"}, Items: []fleet.PlaneFlowItem{{Read: "context.planes.net.host"}, {Read: "context.planes.net.port"}, {Read: "context.planes.net.host"}}},
		{From: fleet.PlaneFlowEnd{Of: "eu", Plane: "db"}, To: fleet.PlaneFlowEnd{Of: "app", Plane: "web"}, Items: []fleet.PlaneFlowItem{{Read: "context.requires.data.db.url"}}}}}
	c.Status.Planes = []v1beta1.SpokeClusterPlane{{Name: "net", Phase: "Healthy"}, {Name: "db", Phase: "Waiting"}}
	require.Equal(t, `eu
├─ net  Healthy
└─ db  Waiting
   └─ reads net: host, port

Used by
└─ app web reads db: url
`, clusterTree(c))
}

func TestTheValuesThatPlanesReadAreNotShown(t *testing.T) {
	reader := v1beta1.ClusterPlaneSpec{Components: []common.ApplicationComponent{{Name: "web", Type: "webservice", Properties: rawJSON(`{"host":"$(context.planes.net.host)"}`)}}}
	pair := v1beta1.ClusterBlueprintSpec{Planes: []v1beta1.ClusterBlueprintPlane{{Name: "net", Ref: v1beta1.BlueprintReference{Name: "net", Revision: "net-v1.0.0"}}, {Name: "web", Ref: v1beta1.BlueprintReference{Name: "web", Revision: "web-v1.0.0"}}}}
	h := infraHub(&v1beta1.ClusterPlaneRevision{ObjectMeta: inPlatform("web-v1.0.0"), Spec: v1beta1.ClusterPlaneRevisionSpec{Version: "1.0.0", Plane: reader}},
		&v1beta1.ClusterBlueprintRevision{ObjectMeta: inPlatform("pair-v1.0.0"), Spec: v1beta1.ClusterBlueprintRevisionSpec{Version: "1.0.0", Blueprint: pair}},
		aSpoke("ie", func(sc *v1beta1.SpokeCluster) {
			sc.Spec.BlueprintRef.Name, sc.Status.DispatchedRevision = "pair", "pair-v1.0.0"
			sc.Status.Planes = append(sc.Status.Planes, v1beta1.SpokeClusterPlane{Name: "web", Phase: v1beta1.SpokePlaneHealthy})
		}))
	out, _, err := onCluster(t, h, "show", "ie", "--tree")
	require.NoError(t, err)
	require.Contains(t, out, "reads net: host")
	out, _, err = onCluster(t, h, "show", "ie", "--tree", "-o", "json")
	require.NoError(t, err)
	require.Contains(t, out, `"read": "context.planes.net.host"`)
}

func TestAClusterIsConnected(t *testing.T) {
	setGlobal(t, &assumeYes, true)
	file := aKubeconfig(t, `token: "`+hidden+`"`)
	h := infraHub()
	out, errOut, err := onCluster(t, h, "create", "data-eu", "--mode", "connect", "--kubeconfig", file, "--blueprint", "edge@1.0.0", "--set", "net.replicas=4")
	require.NoError(t, err)
	require.Equal(t, "Cluster data-eu is to be connected.\n", out)
	require.Contains(t, errOut, "Created Secret vela-system/data-eu-kubeconfig")
	sc := h.spoke(t, "data-eu")
	require.Equal(t, "edge-v1.0.0", sc.Spec.BlueprintRef.Revision)
	require.JSONEq(t, `{"net":{"replicas":4}}`, string(sc.Spec.Properties.Raw))
	require.Equal(t, "data-eu-kubeconfig", sc.Spec.Credential.Kubeconfig.SecretRef.Name)
	require.Equal(t, 1, h.dryRuns)

	_, _, err = onCluster(t, h, "create", "data-eu", "--mode", "connect", "--kubeconfig", file)
	exits(t, ui.CodeFailed, err, "there is a cluster data-eu in vela-system already")

	_, _, err = onCluster(t, h, "create", "plain", "--mode", "connect", "--provider", "aws", "--config", "token="+hidden, "--deletion-policy", "orphan")
	require.NoError(t, err)
	require.Nil(t, h.spoke(t, "plain").Spec.BlueprintRef)
	require.Equal(t, v1beta1.SpokeDeletionPolicyOrphan, h.spoke(t, "plain").Spec.DeletionPolicy)
}

func TestARefusedClusterLeavesNoSecret(t *testing.T) {
	setGlobal(t, &assumeYes, true)
	file := aKubeconfig(t, `token: "`+hidden+`"`)
	h := infraHub()
	h.fail = func(verb string, o any) error {
		if _, is := o.(*v1beta1.SpokeCluster); is && verb == "create" {
			return refusedByWebhook("the name is taken")
		}
		return nil
	}
	_, _, err := onCluster(t, h, "create", "data-eu", "--mode", "connect", "--kubeconfig", file)
	require.EqualError(t, err, "the name is taken")
	require.False(t, h.has(&corev1.Secret{}, "data-eu-kubeconfig"), "it was only tried")

	tries := 0
	refuse := h.fail
	h.fail = func(verb string, o any) error {
		if _, is := o.(*v1beta1.SpokeCluster); is && verb == "create" {
			if tries++; tries == 1 {
				return nil
			}
		}
		return refuse(verb, o)
	}
	_, errOut, err := onCluster(t, h, "create", "data-eu", "--mode", "connect", "--kubeconfig", file)
	require.EqualError(t, err, "the name is taken")
	require.Contains(t, errOut, "Created Secret")
	require.False(t, h.has(&corev1.Secret{}, "data-eu-kubeconfig"))
}

func TestAClusterIsProvisioned(t *testing.T) {
	setGlobal(t, &assumeYes, true)
	h := infraHub(theMaker()...)
	args := []string{"create", "gpu-eu", "--mode", "provision", "--blueprint", "maker", "--provider", "aws", "--config", "clusterName=$(context.planes.eks.clusterName)", "--deletion-policy", "delete"}
	_, _, err := onCluster(t, h, args...)
	exits(t, ui.CodeUsage, err, "missing eks.region: set with --set")
	args = append(args, "--set", "eks.region=eu-west-1")
	_, _, err = onCluster(t, h, args...)
	exits(t, ui.CodeUsage, err, "--shared vpc=<name>")
	out, _, err := onCluster(t, h, append(args, "--shared", "vpc=vpc-eu")...)
	require.NoError(t, err)
	require.Equal(t, "Cluster gpu-eu is to be provisioned.\n", out)
	sc := h.spoke(t, "gpu-eu")
	require.Equal(t, v1beta1.SpokeClusterModeProvision, sc.Spec.Mode)
	require.Equal(t, v1beta1.ProvisionDeletionPolicyDelete, sc.Spec.Provision.DeletionPolicy)
	require.Empty(t, sc.Spec.BlueprintRef.Revision)
	require.Equal(t, "vpc-eu", sc.Spec.Shared["vpc"].Name)
	require.JSONEq(t, `{"eks":{"region":"eu-west-1"}}`, string(sc.Spec.Properties.Raw))
}

func TestAClusterIsProvisionedFromATerminal(t *testing.T) {
	h := infraHub(theMaker()...)
	// The name, provision, the blueprint, to follow rollouts, the region, no password, not the rest, a provider, which, its cluster
	// name, no region, the VPC, to destroy it, and yes.
	_, screen, err := typeIntoCluster(t, h, []string{"gpu-eu", "2", "1", "1", "eu-west-1", hidden, "n", "1", "1", "$(context.planes.eks.clusterName)", "", "1", "2", "y"}, "create")
	require.NoError(t, err, screen)
	sc := h.spoke(t, "gpu-eu")
	require.Equal(t, v1beta1.ProvisionDeletionPolicyDelete, sc.Spec.Provision.DeletionPolicy)
	require.JSONEq(t, `{"clusterName":"$(context.planes.eks.clusterName)"}`, string(sc.Spec.Credential.CredentialProvider.Config.Raw))
	require.Equal(t, "vpc-eu", sc.Spec.Shared["vpc"].Name)
	require.Contains(t, screen, "A setting can read what the planes give: $(context.planes.eks.clusterName)")
	require.Contains(t, screen, "vela cluster create gpu-eu --mode provision --blueprint maker --set ")
	_, again, _ := strings.Cut(screen, "To do this again:")
	require.NotContains(t, again, hidden)
	require.NotContains(t, screen, "AdminPassword: "+hidden, "what is called a password is taken for one")
	require.Contains(t, screen, "--provider aws --config-file ... --shared vpc=vpc-eu --deletion-policy delete --yes")
}

func TestWhatAClusterIsMadeOfHasToGoTogether(t *testing.T) {
	h := infraHub(theMaker()...)
	setGlobal(t, &assumeYes, true)
	file := aKubeconfig(t, `token: "`+hidden+`"`)
	junk := filepath.Join(t.TempDir(), "junk")
	require.NoError(t, os.WriteFile(junk, []byte(hidden), 0o600))
	for says, args := range map[string][]string{
		"a name is required":             {"--mode", "connect"},
		"--mode is required":             {"x"},
		"--mode is connect or provision": {"x", "--mode", "adopt"},
		"--blueprint is required":        {"x", "--mode", "provision", "--provider", "aws", "--deletion-policy", "delete"},
		"--deletion-policy is required":  {"x", "--mode", "provision", "--provider", "aws", "--blueprint", "maker"},
		"--deletion-policy is detach":    {"x", "--mode", "connect", "--secret", "s", "--deletion-policy", "delete"},
		"how to sign in":                 {"x", "--mode", "connect"},
		"not made yet":                   {"x", "--mode", "provision", "--blueprint", "maker", "--kubeconfig", file},
		"can't be used with":             {"x", "--mode", "connect", "--provider", "aws", "--secret", "s"},
		"need --provider":                {"x", "--mode", "connect", "--secret", "s", "--config", "a=b"},
		"takes key=value":                {"x", "--mode", "connect", "--provider", "aws", "--config", hidden},
		"is not a kubeconfig":            {"x", "--mode", "connect", "--kubeconfig", junk},
		"no embedded token":              {"x", "--mode", "connect", "--kubeconfig", aKubeconfig(t, "username: me")},
		"leave out --mode":               {"-f", "x.yaml", "--mode", "connect"},
		"leave out --set":                {"-f", "x.yaml", "--set", "a.b=c"},
		"add --blueprint":                {"x", "--mode", "connect", "--secret", "s", "--set", "a.b=c"},
		"is not one of the planes":       {"x", "--mode", "connect", "--secret", "s", "--blueprint", "edge", "--set", "dns.b=c"},
	} {
		_, _, err := onCluster(t, h, append([]string{"create"}, args...)...)
		exits(t, ui.CodeUsage, err, says)
	}
	for says, args := range map[string][]string{
		"has Provision planes":     {"x", "--mode", "connect", "--kubeconfig", file, "--blueprint", "maker"},
		"has no Provision plane":   {"x", "--mode", "provision", "--provider", "aws", "--blueprint", "edge", "--deletion-policy", "orphan"},
		"Secret vela-system/s not": {"x", "--mode", "connect", "--secret", "s"},
		"no published version":     {"x", "--mode", "connect", "--kubeconfig", file, "--blueprint", "draft"},
	} {
		_, _, err := onCluster(t, h, append([]string{"create"}, args...)...)
		exits(t, ui.CodeFailed, err, says)
	}
	require.False(t, h.has(&v1beta1.SpokeCluster{}, "x"))
	require.False(t, h.has(&corev1.Secret{}, "x-kubeconfig"))
}

func TestAClusterIsCreatedFromAFile(t *testing.T) {
	h := infraHub()
	manifest := `apiVersion: core.oam.dev/v1beta1
kind: SpokeCluster
metadata: {name: data-eu, labels: {region: eu}}
spec:
  mode: connect
  credential: {type: credentialProvider, credentialProvider: {name: aws, config: {token: ` + hidden + `}}}
`
	_, _, err := asScript(t, h, newClusterCommand, manifest, "create", "-f", "-")
	exits(t, ui.CodeUsage, err, "--yes")
	require.False(t, h.has(&v1beta1.SpokeCluster{}, "data-eu"))
	setGlobal(t, &assumeYes, true)
	out, errOut, err := asScript(t, h, newClusterCommand, manifest, "create", "-f", "-")
	require.NoError(t, err)
	require.NotContains(t, out+errOut, hidden)
	require.Equal(t, map[string]string{"region": "eu"}, h.spoke(t, "data-eu").Labels)
	_, _, err = asScript(t, h, newClusterCommand, manifest+"  passwrd: "+hidden+"\n", "create", "-f", "-")
	exits(t, ui.CodeUsage, err, "passwrd")
	require.NotContains(t, err.Error(), hidden)
}

func TestTheBlueprintOfAClusterIsChanged(t *testing.T) {
	h := infraHub(append(theMaker(), aSpoke("data-eu", nil), aSpoke("member", inPool), aSpoke("made", provisioned(v1beta1.ProvisionDeletionPolicyDelete)))...)
	_, errOut, err := onCluster(t, h, "edit", "data-eu", "--blueprint", "gpu")
	exits(t, ui.CodeUsage, err, "--yes: Have data-eu follow the rollouts of gpu, from 2.0.0?")
	require.Contains(t, squeeze(errOut), "net|removed")
	require.Contains(t, errOut, "Anything that only edge installed is removed. It applies immediately, without automatic rollback.")
	require.Equal(t, "edge", h.spoke(t, "data-eu").Spec.BlueprintRef.Name)

	setGlobal(t, &assumeYes, true)
	out, _, err := onCluster(t, h, "edit", "data-eu", "--blueprint", "edge@1.0.0")
	require.NoError(t, err)
	require.Equal(t, "Cluster data-eu is pinned to edge 1.0.0.\n", out)
	require.Equal(t, "edge-v1.0.0", h.spoke(t, "data-eu").Spec.BlueprintRef.Revision)
	_, errOut, err = onCluster(t, h, "edit", "data-eu", "--blueprint", "edge@1.0.0")
	require.NoError(t, err)
	require.Contains(t, errOut, "Nothing to change.")
	out, _, err = onCluster(t, h, "edit", "data-eu", "--follow-rollouts")
	require.NoError(t, err)
	require.Equal(t, "Cluster data-eu follows the rollouts of edge.\n", out)
	require.Equal(t, v1beta1.BlueprintReference{Name: "edge"}, *h.spoke(t, "data-eu").Spec.BlueprintRef)
	_, errOut, err = onCluster(t, h, "edit", "data-eu", "--no-blueprint")
	require.NoError(t, err)
	require.Contains(t, errOut, "This deletes everything installed by edge. The cluster stays joined.")
	require.Nil(t, h.spoke(t, "data-eu").Spec.BlueprintRef)

	for says, args := range map[string][]string{
		"belongs to the pool gpus":   {"member", "--no-blueprint"},
		"has no version 9.0.0":       {"made", "--blueprint", "maker@9.0.0"},
		"has no Provision plane":     {"made", "--blueprint", "gpu"},
		"has Provision planes":       {"data-eu", "--blueprint", "maker"},
		"there is no cluster nosuch": {"nosuch", "--no-blueprint"},
	} {
		_, _, err := onCluster(t, h, append([]string{"edit"}, args...)...)
		exits(t, ui.CodeFailed, err, says)
	}
	for says, args := range map[string][]string{
		"can't go without one":    {"made", "--no-blueprint"},
		"follows no blueprint":    {"data-eu", "--follow-rollouts"},
		"can't be used together":  {"made", "--no-blueprint", "--follow-rollouts"},
		"nothing to change: add ": {"made"},
		"with its version as in":  {"made", "--blueprint", "gpu@"},
	} {
		_, _, err := onCluster(t, h, append([]string{"edit"}, args...)...)
		exits(t, ui.CodeUsage, err, says)
	}
	require.NotNil(t, h.spoke(t, "member").Spec.BlueprintRef)
}

func TestTheBlueprintOfAClusterIsChosenInATerminal(t *testing.T) {
	h := infraHub(aSpoke("data-eu", nil))
	// The blueprint edge, pinned to its one version, and yes.
	_, screen, err := typeIntoCluster(t, h, []string{"1", "2", "y"}, "edit", "data-eu")
	require.NoError(t, err, screen)
	require.Contains(t, screen, "It follows edge 1.0.0.")
	require.Contains(t, screen, "vela cluster edit data-eu --blueprint edge@1.0.0 --yes")
	require.Equal(t, "edge-v1.0.0", h.spoke(t, "data-eu").Spec.BlueprintRef.Revision)
}

func TestAClusterSaysWhatHoldsIt(t *testing.T) {
	export := &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "export"}}
	export.Spec.Attach = v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeCluster, Hook: &v2alpha1.OperationHook{Remove: &v2alpha1.OperationRemoval{}}}
	h := infraHub(export, aSpoke("data-eu", func(sc *v1beta1.SpokeCluster) {
		sc.Finalizers = append(sc.Finalizers, v1beta1.SpokeClusterRemovalFinalizer)
		sc.Status.Conditions = append(sc.Status.Conditions,
			metav1.Condition{Type: tenancy.ConditionUpgradeHeld, Status: metav1.ConditionTrue, Reason: tenancy.RemovalWaitingForOperation, Message: "waits for Operation vela-system/drain"},
			metav1.Condition{Type: tenancy.ConditionRemovalHeld, Status: metav1.ConditionFalse, Reason: tenancy.RemovalReleased})
	}), aSpoke("other", nil))
	out, _, err := onCluster(t, h, "show", "data-eu")
	require.NoError(t, err)
	require.Contains(t, squeeze(out), "Upgrade:|waits for Operation vela-system/drain")
	require.NotContains(t, out, tenancy.ConditionRemovalHeld)

	now := metav1.Now()
	going := func(name string, held metav1.ConditionStatus) *v1beta1.SpokeCluster {
		return aSpoke(name, func(sc *v1beta1.SpokeCluster) {
			sc.DeletionTimestamp, sc.Finalizers = &now, append(sc.Finalizers, v1beta1.SpokeClusterRemovalFinalizer)
			sc.Status.Conditions = append(sc.Status.Conditions, metav1.Condition{Type: tenancy.ConditionRemovalHeld, Status: held, Message: "waits for Operation vela-system/export-1"})
		})
	}
	gone := infraHub(going("held", metav1.ConditionTrue), going("released", metav1.ConditionFalse))
	for name, says := range map[string]string{"held": "Deleting:|waits for Operation vela-system/export-1", "released": "Deleting:|it is being deleted"} {
		out, _, err := onCluster(t, gone, "show", name)
		require.NoError(t, err)
		require.Contains(t, squeeze(out), says)
	}

	setGlobal(t, &assumeYes, true)
	_, errOut, err := onCluster(t, h, "delete", "data-eu")
	require.NoError(t, err)
	require.Contains(t, errOut, "KubeVela runs export first, and the cluster stays until that lets it go.")
	_, errOut, err = onCluster(t, h, "delete", "other")
	require.NoError(t, err)
	require.NotContains(t, errOut, "export")
}

func TestAnEditThatBreaksAnotherClusterIsRefused(t *testing.T) {
	h := infraHub(aSpoke("data-eu", nil))
	setGlobal(t, &assumeYes, true)
	h.fail = func(verb string, _ any) error {
		if verb == "patch" || verb == "delete" {
			return refusedByWebhook("updating SpokeCluster data-eu breaks what requires it: app-eu")
		}
		return nil
	}
	_, errOut, err := onCluster(t, h, "edit", "data-eu", "--blueprint", "gpu")
	require.EqualError(t, err, "updating SpokeCluster data-eu breaks what requires it: app-eu")
	require.NotContains(t, errOut, "It changes", "it is refused before it is asked about")
	_, errOut, err = onCluster(t, h, "delete", "data-eu")
	exits(t, ui.CodeFailed, err, "app-eu")
	require.NotContains(t, errOut, "keep running", "it is refused before it is asked about")
	require.Equal(t, "edge", h.spoke(t, "data-eu").Spec.BlueprintRef.Name)

	h.fail = func(verb string, o any) error {
		if verb == "patch" {
			return refusedByRBAC(o)
		}
		return nil
	}
	_, _, err = onCluster(t, h, "edit", "data-eu", "--blueprint", "gpu")
	exits(t, ui.CodeNotPermitted, err, "aoife")
}

func TestWhatDeletingAClusterDoesIsSaidFirst(t *testing.T) {
	for _, c := range []struct {
		name, says, asks string
		change           func(*v1beta1.SpokeCluster)
	}{
		{"destroyed", "The cluster and everything on it will be destroyed.", "Destroy cluster destroyed?", provisioned(v1beta1.ProvisionDeletionPolicyDelete)},
		{"kept", "The cluster will keep running, with what is on it. KubeVela will no longer manage it.", "Delete cluster kept?", provisioned(v1beta1.ProvisionDeletionPolicyOrphan)},
		{"detached", "KubeVela will no longer manage it, or be able to reach it.", "Delete cluster detached?", nil},
		{"joined", "KubeVela will no longer manage it, and it stays joined to the hub.", "Delete cluster joined?", func(sc *v1beta1.SpokeCluster) { sc.Spec.DeletionPolicy = v1beta1.SpokeDeletionPolicyOrphan }},
	} {
		t.Run(c.name, func(t *testing.T) {
			h := infraHub(aSpoke(c.name, c.change))
			_, errOut, err := onCluster(t, h, "delete", c.name)
			exits(t, ui.CodeUsage, err, "--yes: "+c.asks)
			require.Contains(t, errOut, c.says)
			require.True(t, h.has(&v1beta1.SpokeCluster{}, c.name))
			setGlobal(t, &assumeYes, true)
			out, _, err := onCluster(t, h, "delete", c.name)
			require.NoError(t, err)
			require.Contains(t, out, "Cluster "+c.name+" is being ")
			require.False(t, h.has(&v1beta1.SpokeCluster{}, c.name))
		})
	}
}

func TestWhatDeletingAClusterLeavesIsSaid(t *testing.T) {
	setGlobal(t, &assumeYes, true)
	h := newRolloutHub(aSpoke("half", func(sc *v1beta1.SpokeCluster) {
		sc.Spec.BlueprintRef = nil
		sc.Spec.Credential = v1beta1.CredentialSpec{Type: v1beta1.CredentialTypeKubeconfig, Kubeconfig: &v1beta1.KubeconfigCredential{SecretRef: v1beta1.SecretKeyRef{Name: "half-kubeconfig"}}}
		sc.Status.AssignedBlueprint = &v1beta1.BlueprintReference{Name: "edge", Revision: "edge-v1.0.0"}
		sc.Status.Planes = []v1beta1.SpokeClusterPlane{{Name: "net"}}
	}))
	out, _, err := onCluster(t, h, "show", "half")
	require.NoError(t, err)
	require.Contains(t, squeeze(out), "Blueprint:|none, while what edge 1.0.0 installed is being removed\n")
	_, says, err := onCluster(t, h, "delete", "half")
	require.NoError(t, err)
	require.Contains(t, says, "What edge 1.0.0 installed is still being removed, and what is left of it will stay.")
	require.Contains(t, says, "Its kubeconfig stays in the Secret vela-system/half-kubeconfig.")
}

func TestAClusterInUseIsNotDestroyed(t *testing.T) {
	setGlobal(t, &assumeYes, true)
	h := infraHub(append(anAppOn("made"), aSpoke("made", provisioned(v1beta1.ProvisionDeletionPolicyDelete)), aSpoke("member", inPool))...)
	_, _, err := onCluster(t, h, "delete", "made")
	require.EqualError(t, err, "applications are still on cluster made: shop/web. Remove them first")
	_, _, err = onCluster(t, h, "delete", "member")
	exits(t, ui.CodeFailed, err, "belongs to the pool gpus")
	require.True(t, h.has(&v1beta1.SpokeCluster{}, "made"))
	require.True(t, h.has(&v1beta1.SpokeCluster{}, "member"))

	h = infraHub(append(anAppOn("eu-2"), aSpoke("eu-2", nil))...)
	_, errOut, err := onCluster(t, h, "delete", "eu-2")
	require.NoError(t, err)
	require.Contains(t, errOut, "Applications are still on it: shop/web")
}

func TestAClusterWithDataIsNotDestroyedUnasked(t *testing.T) {
	setGlobal(t, &assumeYes, true)
	made := provisioned(v1beta1.ProvisionDeletionPolicyDelete)
	h := infraHub(aSpoke("made", made))
	holdingData(t, h, "made")
	_, _, err := onCluster(t, h, "delete", "made")
	exits(t, ui.CodeUsage, err, "data would be lost with cluster made: shop/pg-1. To go ahead all the same, add --delete-data")
	require.Empty(t, h.spoke(t, "made").Annotations[v1beta1.AnnotationDeleteData])
	_, errOut, err := onCluster(t, h, "delete", "made", "--delete-data")
	require.NoError(t, err)
	require.Contains(t, errOut, "Data will be lost: shop/pg-1")
	require.False(t, h.has(&v1beta1.SpokeCluster{}, "made"))

	setGlobal(t, &assumeYes, false)
	h = infraHub(aSpoke("made", made))
	holdingData(t, h, "made")
	_, screen, err := typeIntoCluster(t, h, []string{"n"}, "delete", "made")
	require.Error(t, err)
	require.Contains(t, screen, "Destroy cluster made, with its data?")
	require.Empty(t, h.spoke(t, "made").Annotations[v1beta1.AnnotationDeleteData], "nobody agreed to it")
	_, screen, err = typeIntoCluster(t, h, []string{"y"}, "delete", "made")
	require.NoError(t, err, screen)
	require.Contains(t, screen, "vela cluster delete made --delete-data --yes")

	kept := infraHub(aSpoke("made", provisioned(v1beta1.ProvisionDeletionPolicyOrphan)))
	holdingData(t, kept, "made")
	setGlobal(t, &assumeYes, true)
	_, _, err = onCluster(t, kept, "delete", "made")
	require.NoError(t, err, "it is left running, with its data")
}

func TestTheyDoWithoutAClusterGateway(t *testing.T) {
	h := infraHub(aSpoke("data-eu", nil))
	h.fail = func(verb string, o any) error {
		if _, is := o.(*corev1.Secret); is {
			return refusedByRBAC(o)
		}
		if verb == "get" {
			if _, is := o.(*corev1.Service); is {
				return apierrors.NewNotFound(corev1.Resource("services"), "gateway")
			}
		}
		return nil
	}
	_, _, err := onCluster(t, h, "show", "data-eu")
	require.NoError(t, err)
}
