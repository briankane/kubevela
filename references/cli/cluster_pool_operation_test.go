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
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
)

// runsBackup has the pool run backup before a cluster goes, and gpus-b wait for one that failed.
func runsBackup() *rolloutHub {
	h := poolHub(func(p *v1beta1.ClusterPool) {
		p.Spec.Operations = []v1beta1.ClusterPoolOperation{{When: v1beta1.PoolBeforeRemove, Template: "backup", ServiceAccountName: "ops",
			Parameters: rawJSON(`{"token":"` + hidden + `"}`), Timeout: &metav1.Duration{Duration: 30 * time.Minute}}}
	}, aTemplate(), &corev1.ServiceAccount{ObjectMeta: inPlatform("ops")})
	return h
}

func TestWhatAPoolRunsIsShown(t *testing.T) {
	h := runsBackup()
	out, _, err := onPool(t, h, "operation", "ls", "gpus")
	require.NoError(t, err)
	require.Equal(t, "WHEN|TEMPLATE|SERVICE ACCOUNT|TIMEOUT|SETS\nbeforeRemove|backup|ops|30m|token\n", squeeze(out))
	out, _, err = onPool(t, h, "op", "ls", "gpus", "-o", "json")
	require.NoError(t, err)
	require.Contains(t, out, `"token"`)

	sc := h.spoke(t, "gpus-b")
	metav1.SetMetaDataAnnotation(&sc.ObjectMeta, v1beta1.AnnotationPoolMemberPlaced, "1")
	metav1.SetMetaDataAnnotation(&sc.ObjectMeta, v1beta1.AnnotationPoolMemberGoing, "2")
	sc.Status.PoolOperations = []v1beta1.SpokeClusterPoolOperation{
		{Operation: "gpus-b-join-1", When: v1beta1.PoolJoin, For: "join", Template: "smoke", Result: v1beta1.PoolOperationSucceeded},
		{Operation: "gpus-b-remove-1", When: v1beta1.PoolBeforeRemove, For: "2", Template: "backup", Result: v1beta1.PoolOperationFailed, Message: "no space"}}
	require.NoError(t, h.Client.Update(context.Background(), sc))
	out, says, err := onPool(t, h, "show", "gpus")
	require.NoError(t, err)
	require.Contains(t, squeeze(out), "beforeRemove|backup|ops|30m|token\n")
	require.Contains(t, squeeze(out), "gpus-b|join|gpus-b-join-1|Succeeded|-\ngpus-b|beforeRemove|gpus-b-remove-1|Failed|no space\n")
	require.Contains(t, says, "vela operation restart gpus-b-remove-1 -n vela-system")
	require.Contains(t, says, "vela operation skip gpus-b-remove-1 -n vela-system")
	require.NotContains(t, says, "gpus-b-join-1")

	out, says, err = onCluster(t, h, "show", "gpus-b")
	require.NoError(t, err)
	require.Contains(t, squeeze(out), "WHEN|OPERATION|RESULT|MESSAGE\njoin|gpus-b-join-1|Succeeded|-\n")
	require.Contains(t, says, "vela operation skip gpus-b-remove-1 -n vela-system")

	sc = h.spoke(t, "gpus-b")
	delete(sc.Annotations, v1beta1.AnnotationPoolMemberGoing)
	require.NoError(t, h.Client.Update(context.Background(), sc))
	_, says, err = onPool(t, h, "show", "gpus")
	require.NoError(t, err)
	require.NotContains(t, says, "skip", "nothing waits once it is to stay")
}

func TestAPoolIsHadToRunAnOperation(t *testing.T) {
	setGlobal(t, &assumeYes, true)
	h := runsBackup()
	args := []string{"operation", "create", "gpus", "--when", "join", "--template", "restore", "--service-account", "ops"}
	_, _, err := onPool(t, h, args...)
	exits(t, ui.CodeUsage, err, "missing cluster")
	_, says, err := onPool(t, h, append(args, "--set", "cluster=$(context.cluster.name)", "--timeout", "10m")...)
	require.NoError(t, err)
	require.Contains(t, squeeze(says), "operations|join/restore|added")
	all := h.pool(t, "gpus").Spec.Operations
	require.Len(t, all, 2)
	require.Equal(t, v1beta1.PoolJoin, all[1].When)
	require.Equal(t, "10m0s", all[1].Timeout.Duration.String())
	require.JSONEq(t, `{"cluster":"$(context.cluster.name)"}`, string(all[1].Parameters.Raw))
	require.Contains(t, string(all[0].Parameters.Raw), hidden)

	_, _, err = onPool(t, h, append(args, "--set", "cluster=x")...)
	exits(t, ui.CodeFailed, err, "runs join/restore already")
	_, _, err = onPool(t, h, "operation", "create", "gpus", "--when", "later", "--template", "restore", "--service-account", "ops")
	exits(t, ui.CodeUsage, err, "join, beforeUpdate, afterUpdate, beforeRemove")
	_, _, err = onPool(t, h, "operation", "create", "gpus", "--template", "restore")
	exits(t, ui.CodeUsage, err, "missing --when, --service-account")

	_, _, err = onPool(t, h, "operation", "edit", "gpus", "beforeRemove/backup", "--timeout", "0")
	require.NoError(t, err)
	edited := h.pool(t, "gpus").Spec.Operations[0]
	require.Nil(t, edited.Timeout)
	require.Contains(t, string(edited.Parameters.Raw), hidden, "what is not named stays")
	_, _, err = onPool(t, h, "operation", "edit", "gpus", "beforeRemove/backup")
	exits(t, ui.CodeUsage, err, "nothing to change")
	_, _, err = onPool(t, h, "operation", "edit", "gpus", "join/restore", "--when", "beforeRemove", "--template", "backup")
	require.Error(t, err)

	_, says, err = onPool(t, h, "operation", "delete", "gpus", "beforeRemove/backup")
	require.NoError(t, err)
	require.Contains(t, squeeze(says), "operations|beforeRemove/backup|removed")
	require.Len(t, h.pool(t, "gpus").Spec.Operations, 1)
	_, _, err = onPool(t, h, "operation", "delete", "gpus", "beforeRemove/backup")
	exits(t, ui.CodeFailed, err, "it runs join/restore")
}

func TestAPoolIsCreatedWithOperations(t *testing.T) {
	setGlobal(t, &assumeYes, true)
	h := infraHub(theMaker()...)
	args := []string{"create", "gpus", "--replicas", "2", "--blueprint", "maker", "--set", "eks.region=eu-west-1", "--provider", "aws", "--config", "clusterName=$(context.planes.eks.clusterName)", "--shared", "vpc=vpc-eu"}
	_, _, err := onPool(t, h, append(args, "--operation", "when=join,template=smoke")...)
	exits(t, ui.CodeUsage, err, "is missing service-account")
	_, _, err = onPool(t, h, append(args, "--operation", "when=join,template=smoke,service-account=ops,as=me")...)
	exits(t, ui.CodeUsage, err, `not "as=me"`)
	_, _, err = onPool(t, h, append(args, "--operation", "when=join,template=smoke,service-account=ops,timeout=10m", "--operation", "when=beforeRemove,template=backup,service-account=ops")...)
	require.NoError(t, err)
	all := h.pool(t, "gpus").Spec.Operations
	require.Len(t, all, 2)
	require.Equal(t, "smoke", all[0].Template)
	require.Equal(t, 10*time.Minute, all[0].Timeout.Duration)
	require.Equal(t, v1beta1.PoolBeforeRemove, all[1].When)
}

func TestWhatAPoolRunsIsAskedFor(t *testing.T) {
	h := runsBackup()
	// When, template, service account, timeout, the template's cluster and keep, and yes.
	_, screen, err := asPerson(t, h, newPoolCommand, []string{"1", "1", "ops", "10m", "eu", "", "y"}, "operation", "create", "gpus")
	require.NoError(t, err, screen)
	require.NotContains(t, screen, hidden)
	require.JSONEq(t, `{"cluster":"eu"}`, string(h.pool(t, "gpus").Spec.Operations[1].Parameters.Raw))
	require.Contains(t, screen, "vela cluster pool operation create gpus --when join --template restore --service-account ops --timeout 10m --set cluster=eu --yes")
}
