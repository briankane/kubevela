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
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
	authorizationv1 "k8s.io/api/authorization/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	velaargs "github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

func newPoolCommand(c velaargs.Args, _ string, streams util.IOStreams) *cobra.Command {
	return NewClusterPoolCommand(c, streams)
}

func newSharedCommand(c velaargs.Args, _ string, streams util.IOStreams) *cobra.Command {
	return NewClusterSharedCommand(c, streams)
}

func onPool(t *testing.T, h *rolloutHub, args ...string) (out, errOut string, err error) {
	t.Helper()
	out, errOut, err = asScript(t, h, newPoolCommand, "", args...)
	require.NotContains(t, out+errOut, hidden)
	return out, errOut, err
}

func onShared(t *testing.T, h *rolloutHub, args ...string) (out, errOut string, err error) {
	t.Helper()
	out, errOut, err = asScript(t, h, newSharedCommand, "", args...)
	require.NotContains(t, out+errOut, hidden)
	return out, errOut, err
}

func (h *rolloutHub) pool(t *testing.T, name string) *v1beta1.ClusterPool {
	t.Helper()
	p := &v1beta1.ClusterPool{}
	require.NoError(t, h.Client.Get(context.Background(), client.ObjectKey{Namespace: "vela-system", Name: name}, p))
	return p
}

// poolHub has the pool gpus of 2 clusters that the blueprint maker makes, with web on the first of them.
func poolHub(change func(*v1beta1.ClusterPool), more ...client.Object) *rolloutHub {
	pool := &v1beta1.ClusterPool{ObjectMeta: inPlatform("gpus"), Spec: v1beta1.ClusterPoolSpec{Replicas: ptr.To(int32(2)),
		Template: v1beta1.ClusterPoolTemplate{PlacementLabels: map[string]string{"pool": "gpus"}, Spec: v1beta1.SpokeClusterSpec{Mode: v1beta1.SpokeClusterModeProvision, BlueprintRef: &v1beta1.BlueprintReference{Name: "maker"},
			Properties: rawJSON(`{"eks":{"adminPassword":"` + hidden + `","region":"eu-west-1"}}`), Shared: map[string]v1beta1.SharedInfrastructureReference{"vpc": {Name: "vpc-eu"}}}}},
		Status: v1beta1.ClusterPoolStatus{Replicas: 2, ReadyReplicas: 1, DesiredReplicas: 2}}
	objs := append(append(theMaker(), more...), pool)
	for _, name := range []string{"gpus-a", "gpus-b"} {
		pool.Status.Members = append(pool.Status.Members, v1beta1.ClusterPoolMember{Name: name, Phase: v1beta1.PoolMemberReady})
		objs = append(objs, aSpoke(name, func(sc *v1beta1.SpokeCluster) {
			inPool(sc)
			sc.Spec = *pool.Spec.Template.Spec.DeepCopy()
			sc.Status.DispatchedRevision, sc.Status.AssignedBlueprint = "maker-v1.0.0", &v1beta1.BlueprintReference{Name: "maker", Revision: "maker-v1.0.0"}
		}))
	}
	if change != nil {
		change(pool)
	}
	return infraHub(append(objs, anAppOn("gpus-a")...)...)
}

func byUse(p *v1beta1.ClusterPool) {
	p.Spec.Replicas = nil
	p.Spec.Autoscaling = &v1beta1.ClusterPoolAutoscaling{MinReplicas: 1, MaxReplicas: 4, Metrics: []v1beta1.ClusterPoolMetric{{Type: "Utilization", Resource: "cpu", Target: 70, MemberCapacity: "8"}}}
}

func TestPoolsAreListedAndShown(t *testing.T) {
	h := poolHub(nil)
	out, _, err := onPool(t, h, "ls")
	require.NoError(t, err)
	require.Equal(t, "NAME|SIZE|READY|OUTDATED|BLUEPRINT|AGE|MESSAGE\ngpus|2|1/2|-|maker|5h|-\n", squeeze(out))
	out, _, err = onPool(t, h, "show", "gpus")
	require.NoError(t, err)
	for _, says := range []string{"Size:|2 clusters\n", "Ready:|1 of 2\n", "Blueprint:|maker, new clusters start on 1.0.0\n", "gpus-a|Ready|1.0.0|current|", "eks|adminPassword, region", "vpc|vpc-eu|", "Placement labels:|pool=gpus"} {
		require.Contains(t, squeeze(out), says)
	}
	out, _, err = onPool(t, h, "show", "gpus", "-o", "json")
	require.NoError(t, err)
	require.Contains(t, out, `"adminPassword"`)
	_, _, err = onPool(t, h, "show", "none")
	exits(t, ui.CodeFailed, err, "there is no pool none in namespace vela-system")
	_, _, err = onPool(t, h, "show")
	exits(t, ui.CodeUsage, err, "a pool is required")

	out, _, err = onPool(t, poolHub(byUse), "show", "gpus")
	require.NoError(t, err)
	require.Contains(t, squeeze(out), "Size:|2 clusters, from 1 to 4\n")
	require.Contains(t, squeeze(out), "Kept in use:|cpu at 70%\n")
}

func TestAPoolIsCreated(t *testing.T) {
	setGlobal(t, &assumeYes, true)
	h := infraHub(theMaker()...)
	args := []string{"create", "gpus", "--blueprint", "maker", "--set", "eks.region=eu-west-1", "--provider", "aws", "--config", "clusterName=$(context.planes.eks.clusterName)", "--shared", "vpc=vpc-eu"}
	_, _, err := onPool(t, h, args...)
	exits(t, ui.CodeUsage, err, "--replicas, or --min and --max")
	out, _, err := onPool(t, h, append(args, "--replicas", "3", "--placement-label", "pool=gpus", "--label", "of=$(context.cluster.name)", "--max-surge", "50%", "--drain-timeout", "10m")...)
	require.NoError(t, err)
	require.Equal(t, "Pool gpus created.\n", out)
	made := h.pool(t, "gpus").Spec
	require.Equal(t, int32(3), *made.Replicas)
	require.Equal(t, "50%", made.UpdateStrategy.MaxSurge.String())
	require.Equal(t, "10m0s", made.DrainTimeout.Duration.String())
	require.Equal(t, map[string]string{"of": "$(context.cluster.name)"}, made.Template.Labels)
	require.Equal(t, map[string]string{"pool": "gpus"}, made.Template.PlacementLabels)
	require.Equal(t, v1beta1.SpokeClusterModeProvision, made.Template.Spec.Mode)
	require.Equal(t, "maker", made.Template.Spec.BlueprintRef.Name)
	require.JSONEq(t, `{"eks":{"region":"eu-west-1"}}`, string(made.Template.Spec.Properties.Raw))
	require.Equal(t, "vpc-eu", made.Template.Spec.Shared["vpc"].Name)

	_, _, err = onPool(t, h, append(args, "--replicas", "3")...)
	exits(t, ui.CodeFailed, err, "vela cluster pool edit gpus")
	args[1] = "web"
	_, _, err = onPool(t, h, append(args, "--min", "2", "--max", "6", "--cpu", "70", "--cpu-capacity", "8", "--scale-up-after", "2m", "--scale-down-after", "5m")...)
	require.NoError(t, err)
	a := h.pool(t, "web").Spec.Autoscaling
	require.Nil(t, h.pool(t, "web").Spec.Replicas)
	require.Equal(t, []v1beta1.ClusterPoolMetric{{Type: "Utilization", Resource: "cpu", Target: 70, MemberCapacity: "8"}}, a.Metrics)
	require.Equal(t, []int32{2, 6}, []int32{a.MinReplicas, a.MaxReplicas})
	require.Equal(t, []time.Duration{2 * time.Minute, 5 * time.Minute}, []time.Duration{a.ScaleUpAfter.Duration, a.ScaleDownAfter.Duration})
}

func TestWhatAPoolIsMadeOfHasToGoTogether(t *testing.T) {
	h := infraHub(theMaker()...)
	for args, says := range map[string]string{
		"--replicas 2 --max 3":                         "--replicas is for a pool of a fixed size",
		"--replicas -1":                                "must not be less than 0",
		"--max 3":                                      "needs --cpu or --memory",
		"--min 2 --cpu 70":                             "needs --max",
		"--min 4 --max 3 --cpu 70":                     "is more than the most",
		"--min 0 --max 3 --cpu 70":                     "at least 1 cluster",
		"--max 3 --cpu 170":                            "from 1 to 100",
		"--max 3 --cpu 70 --memory-capacity 4Gi":       "--memory-capacity needs --memory",
		"--max 3 --cpu 70 --cpu-capacity lots":         "is a quantity",
		"--max 3 --cpu 70 --scale-down-after soon":     "is a length of time",
		"--max 3 --cpu 70 --scale-up-after soon":       "is a length of time",
		"--replicas 2 --update-strategy Now":           "RollingUpdate or OnDelete",
		"--replicas 2 --max-surge some":                "--max-surge is a number",
		"--replicas 2 --label nothing":                 "--label takes key=value",
		"--replicas 2":                                 "--blueprint is required",
		"--replicas 2 --blueprint maker":               "how to sign in",
		"--replicas 2 -f x.yaml":                       "leave out --replicas",
		"--replicas 2 --blueprint maker --config a=b ": "need --provider",
	} {
		_, _, err := onPool(t, h, append([]string{"create", "gpus"}, strings.Fields(args)...)...)
		exits(t, ui.CodeUsage, err, says)
	}
}

func TestAPoolIsCreatedInATerminal(t *testing.T) {
	h := infraHub(theMaker()...)
	// The name, by use, 2 to 5, CPU at 60, no memory, not the rest, the blueprint, to follow it, the region, no password, not the
	// rest, a provider, which, its cluster name, no region, the VPC, and yes.
	_, screen, err := asPerson(t, h, newPoolCommand, []string{"gpus", "2", "2", "5", "60", "", "n", "1", "1", "eu-west-1", "", "n", "1", "1", "$(context.planes.eks.clusterName)", "", "1", "y"}, "create")
	require.NoError(t, err, screen)
	a := h.pool(t, "gpus").Spec.Autoscaling
	require.Equal(t, []int32{2, 5}, []int32{a.MinReplicas, a.MaxReplicas})
	require.Equal(t, []v1beta1.ClusterPoolMetric{{Type: "Utilization", Resource: "cpu", Target: 60}}, a.Metrics)
	require.Contains(t, screen, "Create pool gpus of 2 to 5 clusters with blueprint maker?")
	require.Contains(t, screen, "vela cluster pool create gpus --min 2 --max 5 --cpu 60 --blueprint maker --set eks.region=eu-west-1 --provider aws")
}

func TestAPoolIsScaled(t *testing.T) {
	setGlobal(t, &assumeYes, true)
	h := poolHub(nil)
	_, errOut, err := onPool(t, h, "scale", "gpus", "--replicas", "3")
	require.NoError(t, err)
	require.NotContains(t, errOut, "deleted")
	require.Equal(t, int32(3), *h.pool(t, "gpus").Spec.Replicas)
	_, errOut, err = onPool(t, h, "scale", "gpus", "--replicas", "3")
	require.NoError(t, err)
	require.Contains(t, errOut, "Nothing to change.")
	_, errOut, err = onPool(t, h, "scale", "gpus", "--replicas", "1")
	require.NoError(t, err)
	require.Contains(t, errOut, "1 cluster will be deleted.\nThose with data on them stay.")
	_, _, err = onPool(t, h, "scale", "gpus", "--max", "3")
	exits(t, ui.CodeUsage, err, "vela cluster pool edit gpus --min 1 --max 3 --cpu <percentage>")
	_, _, err = onPool(t, h, "scale", "gpus")
	exits(t, ui.CodeUsage, err, "--replicas, or --min and --max")

	h = poolHub(byUse)
	_, _, err = onPool(t, h, "scale", "gpus", "--replicas", "3")
	exits(t, ui.CodeUsage, err, "vela cluster pool edit gpus --replicas 3")
	_, errOut, err = onPool(t, h, "scale", "gpus", "--max", "3")
	require.NoError(t, err)
	require.Contains(t, errOut, "can then be deleted")
	require.Equal(t, "8", h.pool(t, "gpus").Spec.Autoscaling.Metrics[0].MemberCapacity, "what is not named stays")

	setGlobal(t, &assumeYes, false)
	_, screen, err := asPerson(t, h, newPoolCommand, []string{"1", "1", "2", "5", "", "", "n", "y"}, "scale")
	require.NoError(t, err, screen)
	require.Contains(t, screen, "Scale pool gpus from 1-3 to 2-5?")
	require.Contains(t, screen, "vela cluster pool scale gpus --min 2 --max 5 --yes")
}

func TestReplacingClustersIsAgreedToByName(t *testing.T) {
	setGlobal(t, &assumeYes, true)
	h := poolHub(nil)
	file := func(region string) string {
		at := filepath.Join(t.TempDir(), "pool.yaml")
		require.NoError(t, os.WriteFile(at, []byte(`apiVersion: core.oam.dev/v1beta1
kind: ClusterPool
metadata: {name: gpus}
spec:
  replicas: 2
  template:
    placementLabels: {pool: gpus}
    spec:
      mode: provision
      blueprintRef: {name: maker}
      properties: {eks: {region: `+region+`, adminPassword: `+hidden+`}}
      shared: {vpc: {name: vpc-eu}}
`), 0o600))
		return at
	}
	_, errOut, err := onPool(t, h, "edit", "-f", file("eu-west-1"))
	require.NoError(t, err)
	require.Contains(t, errOut, "Nothing to change.")
	_, errOut, err = onPool(t, h, "edit", "-f", file("us-east-1"))
	exits(t, ui.CodeUsage, err, "--replace-clusters")
	require.Contains(t, errOut, "2 clusters will be replaced, and everything on them deleted: gpus-a, gpus-b")
	require.Contains(t, string(h.pool(t, "gpus").Spec.Template.Spec.Properties.Raw), "eu-west-1")
	_, _, err = onPool(t, h, "edit", "-f", file("us-east-1"), "--replace-clusters")
	require.NoError(t, err)
	require.Contains(t, string(h.pool(t, "gpus").Spec.Template.Spec.Properties.Raw), "us-east-1")

	_, _, err = onPool(t, h, "edit", "gpus", "--blueprint", "maker@1.0.0", "--update-strategy", "OnDelete")
	require.NoError(t, err, "they stay as they are")
	require.Equal(t, "maker-v1.0.0", h.pool(t, "gpus").Spec.Template.Spec.BlueprintRef.Revision)
	_, _, err = onPool(t, h, "edit", "gpus")
	exits(t, ui.CodeUsage, err, "nothing to change")
}

func TestAPoolIsEditedInATerminal(t *testing.T) {
	h := poolHub(nil)
	// How they are replaced: leave them, wait 10 minutes, applications hold 3, and they go with their data.
	_, screen, err := asPerson(t, h, newPoolCommand, []string{"2", "2", "10m", "3", "1", "y"}, "edit", "gpus")
	require.NoError(t, err, screen)
	require.Equal(t, v1beta1.PoolOnDelete, h.pool(t, "gpus").Spec.UpdateStrategy.Type)
	require.Equal(t, "10m0s", h.pool(t, "gpus").Spec.DrainTimeout.Duration.String())
	require.Equal(t, int32(3), *h.pool(t, "gpus").Spec.MaxHeldReplicas)
	require.Contains(t, screen, "vela cluster pool edit gpus --update-strategy OnDelete --drain-timeout 10m --max-held 3 --delete-data --yes")
	editsWith(t, `sed 's/replicas: 2/replicas: 4/' "$1" > "$1.n" && mv "$1.n" "$1"`)
	_, screen, err = asPerson(t, h, newPoolCommand, []string{"4", "y"}, "edit", "gpus")
	require.NoError(t, err, screen)
	require.Equal(t, int32(4), *h.pool(t, "gpus").Spec.Replicas)
}

func TestAPoolIsDeletedWithItsClusters(t *testing.T) {
	h := poolHub(nil)
	_, errOut, err := onPool(t, h, "delete", "gpus")
	exits(t, ui.CodeUsage, err, "--yes")
	require.Contains(t, errOut, "Its clusters and everything on them will be deleted: gpus-a, gpus-b")
	require.Contains(t, errOut, "Applications are still on them: shop/web")
	setGlobal(t, &assumeYes, true)
	out, _, err := onPool(t, h, "delete", "gpus")
	require.NoError(t, err)
	require.Equal(t, "Pool gpus is being deleted.\n", out)
	require.False(t, h.has(&v1beta1.ClusterPool{}, "gpus"))
}

// holdingData has cluster open to Applications, and with a volume claim on the one that is asked.
func holdingData(t *testing.T, h *rolloutHub, cluster string) {
	t.Helper()
	ctx := context.Background()
	sc := h.spoke(t, cluster)
	metav1.SetMetaDataAnnotation(&sc.ObjectMeta, v1beta1.AnnotationPoolMemberPlaced, "2026-12-28T00:00:00Z")
	sc.Status.ClusterInfo = &v1beta1.SpokeClusterInfo{}
	require.NoError(t, h.Update(ctx, sc))
	claim := &corev1.PersistentVolumeClaim{ObjectMeta: metav1.ObjectMeta{Namespace: "shop", Name: "pg-1"}, Status: corev1.PersistentVolumeClaimStatus{Phase: corev1.ClaimBound}}
	require.NoError(t, h.Client.Create(ctx, claim))
}

func TestAPoolWithDataIsNotDeletedUnasked(t *testing.T) {
	h := poolHub(nil)
	holdingData(t, h, "gpus-a")
	setGlobal(t, &assumeYes, true)
	_, _, err := onPool(t, h, "delete", "gpus")
	exits(t, ui.CodeUsage, err, "data would be lost with pool gpus: gpus-a (shop/pg-1). To go ahead all the same, add --delete-data")
	require.True(t, h.has(&v1beta1.ClusterPool{}, "gpus"))
	_, errOut, err := onPool(t, h, "delete", "gpus", "--delete-data")
	require.NoError(t, err)
	require.Contains(t, errOut, "Data will be lost: gpus-a (shop/pg-1)")
	require.False(t, h.has(&v1beta1.ClusterPool{}, "gpus"))

	setGlobal(t, &assumeYes, false)
	h = poolHub(nil)
	holdingData(t, h, "gpus-a")
	_, screen, err := asPerson(t, h, newPoolCommand, []string{"y"}, "delete", "gpus")
	require.NoError(t, err, screen)
	require.Contains(t, screen, "vela cluster pool delete gpus --delete-data --yes")
}

func TestWhetherAPoolDeletesData(t *testing.T) {
	setGlobal(t, &assumeYes, true)
	h := poolHub(nil)
	out, _, err := onPool(t, h, "show", "gpus")
	require.NoError(t, err)
	require.Contains(t, squeeze(out), "Clusters with data:|stay\n")
	_, errOut, err := onPool(t, h, "edit", "gpus", "--delete-data", "--replicas", "1")
	require.NoError(t, err)
	require.Contains(t, errOut, "1 cluster will be deleted.\nThose that are deleted go with the data on them.")
	require.True(t, h.pool(t, "gpus").Spec.DeleteData)
	out, _, err = onPool(t, h, "show", "gpus")
	require.NoError(t, err)
	require.Contains(t, squeeze(out), "Clusters with data:|are deleted with it\n")
	_, _, err = onPool(t, h, "edit", "gpus", "--delete-data=false")
	require.NoError(t, err)
	require.False(t, h.pool(t, "gpus").Spec.DeleteData)
}

func TestDeletingAPoolSaysWhichComponentsNeedItsClusters(t *testing.T) {
	h := poolHub(nil)
	ctx := context.Background()
	for _, name := range []string{"gpus-a", "gpus-b"} {
		sc := &v1beta1.SpokeCluster{}
		require.NoError(t, h.Get(ctx, client.ObjectKeyFromObject(&v1beta1.SpokeCluster{ObjectMeta: inPlatform(name)}), sc))
		sc.Status.Connection, sc.Status.Health = v1beta1.ConnectionStateConnected, &v1beta1.SpokeClusterHealth{Status: v1beta1.SpokeHealthy}
		require.NoError(t, h.Update(ctx, sc))
	}
	app := &v1beta1.Application{}
	require.NoError(t, h.Get(ctx, client.ObjectKey{Namespace: "shop", Name: "web"}, app))
	app.Status.Placements = []common.ComponentPlacement{{Component: "ui", Clusters: []string{"gpus-a", "gpus-b"}, MinClusters: 2}}
	require.NoError(t, h.Status().Update(ctx, app))
	_, errOut, err := onPool(t, h, "delete", "gpus")
	exits(t, ui.CodeUsage, err, "--yes")
	require.Contains(t, errOut, "That leaves too few clusters: component ui of shop/web needs 2 clusters\n")
}

func TestHowManyClustersApplicationsCanHold(t *testing.T) {
	setGlobal(t, &assumeYes, true)
	h := poolHub(nil)
	_, _, err := onPool(t, h, "edit", "gpus", "--max-held", "3")
	require.NoError(t, err)
	require.Equal(t, int32(3), *h.pool(t, "gpus").Spec.MaxHeldReplicas)
	out, _, err := onPool(t, h, "show", "gpus")
	require.NoError(t, err)
	require.Contains(t, squeeze(out), "Held by applications:|at most 3 clusters\n")
	_, _, err = onPool(t, h, "edit", "gpus", "--max-held", "none")
	require.NoError(t, err)
	require.Nil(t, h.pool(t, "gpus").Spec.MaxHeldReplicas)
	for _, wrong := range []string{"-1", "lots"} {
		_, _, err = onPool(t, h, "edit", "gpus", "--max-held", wrong)
		exits(t, ui.CodeUsage, err, "--max-held is a number from 0, or none")
	}
}

func TestPoolsAndSharedInfrastructureNameTheRoleTheyNeed(t *testing.T) {
	setGlobal(t, &assumeYes, true)
	for _, c := range []struct {
		make newCommand
		args string
		may  string
	}{
		{newPoolCommand, "scale gpus --replicas 3", "change clusterpools gpus in vela-system"},
		{newPoolCommand, "delete gpus", "delete clusterpools gpus in vela-system"},
		{newPoolCommand, "create more --replicas 1 --blueprint maker --set eks.region=a --secret s --shared vpc=vpc-eu", "create clusterpools in vela-system"},
		{newSharedCommand, "edit vpc-eu --deletion-policy orphan", "change sharedinfrastructures vpc-eu in vela-system"},
		{newSharedCommand, "delete spare", "delete sharedinfrastructures spare in vela-system"},
	} {
		t.Run(c.args, func(t *testing.T) {
			h := poolHub(nil)
			require.NoError(t, h.Client.Create(context.Background(), &v1beta1.SharedInfrastructure{ObjectMeta: inPlatform("spare")}))
			s := lends(t, h, allWrites, clusterAdmin)
			_, _, err := asScript(t, h, c.make, "", strings.Fields(c.args)...)
			exits(t, ui.CodeNotPermitted, err, "you may not "+c.may)
			require.Contains(t, err.Error(), "--as-role vela-system/cluster-admin --reason ...")
			_, errOut, err := asScript(t, h, c.make, "", append(strings.Fields(c.args), "--as-role", "vela-system/cluster-admin", "--reason", "INC-1")...)
			require.NoError(t, err, errOut)
			require.Equal(t, 1, strings.Count(errOut, "Using cluster-admin"), errOut)
			require.Len(t, s.sessions, 1)
		})
	}
}

// It is said before the hub refuses the change, and where the hub refuses to try it.
func TestShrinkingAPoolTakesLeaveToDeleteClusters(t *testing.T) {
	setGlobal(t, &assumeYes, true)
	inRole := []string{"--as-role", "vela-system/cluster-admin", "--reason", "INC-1"}
	h := poolHub(nil)
	lends(t, h, allWrites, clusterAdmin)
	h.mayNot = func(a *authorizationv1.ResourceAttributes) bool {
		return a.Verb == "delete" && a.Resource == "spokeclusters"
	}
	_, _, err := asScript(t, h, newPoolCommand, "", append([]string{"scale", "gpus", "--replicas", "1"}, inRole...)...)
	exits(t, ui.CodeNotPermitted, err, "this deletes clusters")
	require.Equal(t, int32(2), *h.pool(t, "gpus").Spec.Replicas)
	_, _, err = asScript(t, h, newPoolCommand, "", append([]string{"scale", "gpus", "--replicas", "3"}, inRole...)...)
	require.NoError(t, err, "more takes no such leave")

	h = poolHub(nil)
	lends(t, h, allWrites, clusterAdmin)
	h.mayNot = func(a *authorizationv1.ResourceAttributes) bool {
		return a.Verb == "delete" && a.Resource == "spokeclusters"
	}
	h.fail = func(verb string, _ any) error {
		if verb == "update" {
			return apierrors.NewForbidden(schema.GroupResource{Group: "core.oam.dev", Resource: "clusterpools"}, "gpus", nil)
		}
		return nil
	}
	_, _, err = asScript(t, h, newPoolCommand, "", append([]string{"scale", "gpus", "--replicas", "1"}, inRole...)...)
	exits(t, ui.CodeNotPermitted, err, "this deletes clusters")
}

func TestSharedInfrastructureIsListedAndShown(t *testing.T) {
	h := poolHub(nil)
	out, _, err := onShared(t, h, "ls")
	require.NoError(t, err)
	require.Contains(t, squeeze(out), "NAME|STATUS|USED BY|AGE|MESSAGE\nvpc-eu|")
	require.Contains(t, out, "pool gpus")
	out, _, err = onShared(t, h, "show", "vpc-eu")
	require.NoError(t, err)
	require.Contains(t, squeeze(out), "When deleted:|its resources are deleted")
	out, _, err = onShared(t, h, "show", "vpc-eu", "-o", "json")
	require.NoError(t, err)
	require.Contains(t, out, `"usedBy"`)
	_, errOut, err := onShared(t, h, "show", "vpc-eu", "--resources", "--tree")
	require.NoError(t, err)
	require.Contains(t, errOut, "It has made nothing.")
	_, _, err = onShared(t, h, "show", "none")
	exits(t, ui.CodeFailed, err, "there is no shared infrastructure none in namespace vela-system")
	_, _, err = onShared(t, h, "show")
	exits(t, ui.CodeUsage, err, "required")
}

func TestSharedInfrastructureIsMadeChangedAndDeleted(t *testing.T) {
	h := poolHub(nil)
	file := func(name, id string) string {
		at := filepath.Join(t.TempDir(), "shared.yaml")
		require.NoError(t, os.WriteFile(at, []byte("apiVersion: core.oam.dev/v1beta1\nkind: SharedInfrastructure\nmetadata: {name: "+name+"}\nspec:\n  plane:\n    components: [{name: vpc, type: vpc, properties: {password: "+hidden+", cidr: "+id+"}}]\n    outputs: [{name: id, valueFrom: {component: vpc, fieldPath: status.id}}]\n"), 0o600))
		return at
	}
	_, _, err := onShared(t, h, "create", "-f", file("dns", "a"))
	exits(t, ui.CodeUsage, err, "--yes")
	setGlobal(t, &assumeYes, true)
	out, _, err := onShared(t, h, "create", "-f", file("dns", "a"))
	require.NoError(t, err)
	require.Equal(t, "Shared infrastructure dns created.\n", out)
	require.True(t, h.has(&v1beta1.SharedInfrastructure{}, "dns"))

	out, errOut, err := onShared(t, h, "edit", "-f", file("vpc-eu", "b"))
	require.NoError(t, err)
	require.Equal(t, "Shared infrastructure vpc-eu changed.\n", out)
	require.Contains(t, errOut, "It is used by ")
	require.Contains(t, errOut, "replaces their clusters: gpus (id)")
	_, _, err = onShared(t, h, "edit", "dns", "--deletion-policy", "keep")
	exits(t, ui.CodeUsage, err, "delete or orphan")
	_, errOut, err = onShared(t, h, "edit", "vpc-eu", "--deletion-policy", "orphan")
	require.NoError(t, err)
	require.NotContains(t, errOut, "replaces their clusters", "no output changes")
	_, _, err = onShared(t, h, "edit", "dns", "--deletion-policy", "orphan")
	require.NoError(t, err)

	_, _, err = onShared(t, h, "delete", "vpc-eu")
	exits(t, ui.CodeFailed, err, "pool gpus")
	_, errOut, err = onShared(t, h, "delete", "dns")
	require.NoError(t, err)
	require.Contains(t, errOut, "Its resources will be kept.")
	require.False(t, h.has(&v1beta1.SharedInfrastructure{}, "dns"))
}

func TestTheTriggersOfSharedInfrastructure(t *testing.T) {
	setGlobal(t, &assumeYes, true)
	h := infraHub(append(theMaker(), aTemplate())...)
	out, _, err := onShared(t, h, "trigger", "create", "vpc-eu", "nightly", "--source", "cronjob", "--source-param", "schedule=@daily", "--template", "restore", "--service-account", "ops", "--set", "cluster=a")
	require.NoError(t, err)
	require.Equal(t, "Trigger nightly added to shared infrastructure vpc-eu.\n", out)
	out, _, err = onShared(t, h, "trigger", "ls", "vpc-eu")
	require.NoError(t, err)
	require.Contains(t, squeeze(out), "nightly|cronjob @daily|restore|ops|-")
	_, _, err = onShared(t, h, "trigger", "ls")
	exits(t, ui.CodeUsage, err, "required")
	out, _, err = onShared(t, h, "trigger", "delete", "vpc-eu", "nightly")
	require.NoError(t, err)
	require.Equal(t, "Trigger nightly removed from shared infrastructure vpc-eu.\n", out)
}
