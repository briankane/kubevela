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
	"fmt"
	"strings"

	"github.com/pkg/errors"
	"github.com/spf13/cobra"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/access/assume"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/oam/clusterpool"
	"github.com/oam-dev/kubevela/pkg/oam/fleet"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
)

// clusterEdit is what the flags of `vela cluster edit` say.
type clusterEdit struct {
	blueprint    string
	follow, none bool
}

func (c managedClusterCommands) edit() *cobra.Command {
	c.writing("patch", "spokeclusters")
	cmd := &cobra.Command{
		Use: "edit [cluster]", Short: "Change the blueprint that a cluster follows, or the version it is pinned to.",
		Long: "Have a cluster follow another blueprint, stay at one version of it, or follow rollouts again. A change applies at once, and is not rolled back if it fails. " +
			"One that would break what another cluster or an application needs is refused.",
		Example: "vela cluster edit data-eu\nvela cluster edit data-eu --blueprint data@1.4.0 --yes\nvela cluster edit data-eu --follow-rollouts --yes",
	}
	e := &clusterEdit{}
	cmd.Flags().StringVar(&e.blueprint, "blueprint", "", "the blueprint to follow; with a version, as in data@1.4.0, it is pinned to that")
	cmd.Flags().BoolVar(&e.follow, "follow-rollouts", false, "take the pin away: it stays at its version until a rollout moves it")
	cmd.Flags().BoolVar(&e.none, "no-blueprint", false, "follow no blueprint, which removes everything its blueprint installed")
	return c.ready(cmd, func(ctx context.Context, r *fleetRun, args []string) error {
		f, err := fleet.Load(ctx, r.hub, r.ns)
		if err != nil {
			return err
		}
		sc, err := r.managed(ctx, f, args, "edit")
		if err != nil {
			return err
		}
		return r.editCluster(ctx, f, sc, *e)
	}, notEmpty(cmd, "blueprint"), c.needs("cluster", usageOf(fleet.KindCluster, "edit")), func([]string) error {
		given := 0
		for _, is := range []bool{e.blueprint != "", e.follow, e.none} {
			if is {
				given++
			}
		}
		if given > 1 {
			return ui.Usagef("--blueprint, --follow-rollouts and --no-blueprint can't be used together")
		}
		if given == 0 && !NewUI(c.streams).Interactive() {
			return ui.Usagef("nothing to change: add --blueprint <name>[@<version>], --follow-rollouts or --no-blueprint")
		}
		if e.blueprint == "" {
			return nil
		}
		_, _, err := atVersion(fleet.KindBlueprint, e.blueprint)
		return err
	})
}

// managed is the cluster that args name, or that is picked, of those that may be changed one at a time.
func (r *fleetRun) managed(ctx context.Context, f *fleet.Fleet, args []string, verb string) (*v1beta1.SpokeCluster, error) {
	var of []*fleet.Cluster
	for _, c := range f.Clusters(nil) {
		if c.Pool == nil {
			of = append(of, c)
		}
	}
	name, err := r.pickCluster(ctx, args, verb, of)
	if err != nil {
		return nil, err
	}
	sc, err := r.clusterOf(ctx, f, name)
	var gone *fleet.NotFoundError
	if errors.As(err, &gone) && r.joinedOnly(ctx, name) != nil {
		if verb == "delete" {
			return nil, errors.Errorf("cluster %s is only joined, so there is nothing of it to delete here: to take it off the hub, vela cluster detach %s", name, name)
		}
		return nil, errors.Errorf("cluster %s is only joined, so it can't follow a blueprint", name)
	}
	if err != nil {
		return nil, err
	}
	if by := metav1.GetControllerOf(sc); by != nil {
		return nil, errors.Errorf("cluster %s belongs to the pool %s, which decides what it follows and when it goes", name, by.Name)
	}
	if sc.DeletionTimestamp != nil {
		return nil, errors.Errorf("cluster %s is being deleted already", name)
	}
	return sc, nil
}

func (r *fleetRun) editCluster(ctx context.Context, f *fleet.Fleet, sc *v1beta1.SpokeCluster, e clusterEdit) error {
	was := sc.Spec.BlueprintRef
	if e == (clusterEdit{}) {
		var more []ui.Option
		if was != nil && sc.Spec.Mode != v1beta1.SpokeClusterModeProvision {
			more = append(more, ui.Option{Value: noBlueprint, Label: "No blueprint"})
		}
		r.Notef("It follows %s.", standsOn(f.ShowCluster(sc, "")))
		at, err := r.askBlueprint(ctx, sc, more)
		if err != nil {
			return err
		}
		e.blueprint, e.none = at, at == ""
	}
	var to *v1beta1.BlueprintReference
	next := &v1beta1.ClusterBlueprintRevision{}
	var again ui.Arg
	switch {
	case e.none:
		if sc.Spec.Mode == v1beta1.SpokeClusterModeProvision {
			return ui.Usagef("the blueprint makes cluster %s, so it can't go without one: vela cluster delete %s", sc.Name, sc.Name)
		}
		again = ui.Arg{Flag: "--no-blueprint"}
	case e.follow && was == nil:
		return ui.Usagef("cluster %s follows no blueprint: add --blueprint <name>", sc.Name)
	default:
		if e.follow {
			e.blueprint, again = was.Name, ui.Arg{Flag: "--follow-rollouts"}
		}
		var err error
		if to, next, err = r.blueprintAt(ctx, f, sc, e.blueprint); err != nil {
			return err
		}
		if !e.follow {
			again = ui.Arg{Flag: "--blueprint", Value: e.blueprint}
		}
	}
	if was == nil && to == nil || was != nil && to != nil && *was == *to {
		r.Notef("Nothing to change.")
		return nil
	}
	if err := r.may(fleetNeed("patch", "spokeclusters", sc.Namespace, sc.Name)); err != nil {
		return err
	}
	// The hub refuses here what would break another cluster or an application, before anybody is asked.
	if err := fleet.SetBlueprint(ctx, r.hub, sc.DeepCopy(), to, client.DryRunAll); err != nil {
		return err
	}
	on := f.RevisionOf(sc)
	if on == nil {
		on = &v1beta1.ClusterBlueprintRevision{}
	}
	if err := r.showChanges("It changes", fleet.SpecChanges(on.Spec.Blueprint, next.Spec.Blueprint, false)); err != nil {
		return err
	}
	question, detail := asksToFollow(sc, to, next.Name)
	if detail != "" {
		r.Notef("%s", detail)
	}
	if err := r.Confirm(ctx, question, ""); err != nil {
		return err
	}
	if err := fleet.SetBlueprint(ctx, r.hub, sc, to); err != nil {
		return err
	}
	_, _ = fmt.Fprintf(r.Out, "Cluster %s %s.\n", sc.Name, nowFollows(to))
	r.Notef("To see how it stands: vela cluster show %s%s", sc.Name, r.inNamespace())
	r.repeat(fleet.KindCluster, "edit", ui.Arg{Value: sc.Name}, again)
	return nil
}

func nowFollows(to *v1beta1.BlueprintReference) string {
	switch {
	case to == nil:
		return "follows no blueprint"
	case to.Revision != "":
		return "is pinned to " + to.Name + " " + versionOf(to.Name, to.Revision)
	}
	return "follows the rollouts of " + to.Name
}

// asksToFollow is the question before sc follows to, which puts it on revision, and what to know first.
func asksToFollow(sc *v1beta1.SpokeCluster, to *v1beta1.BlueprintReference, revision string) (question, detail string) {
	was := sc.Spec.BlueprintRef
	if to == nil {
		return fmt.Sprintf("Take %s off blueprint %s?", sc.Name, was.Name), fmt.Sprintf("This deletes everything installed by %s. The cluster stays joined.", was.Name)
	}
	at := to.Name + " " + versionOf(to.Name, revision)
	question = fmt.Sprintf("Have %s follow the rollouts of %s, from %s?", sc.Name, to.Name, versionOf(to.Name, revision))
	if to.Revision != "" {
		question = fmt.Sprintf("Pin %s to %s?", sc.Name, at)
	}
	var says []string
	if was != nil && was.Name != to.Name {
		says = append(says, fmt.Sprintf("Anything that only %s installed is removed.", was.Name))
	}
	if revision != fleet.On(sc) {
		says = append(says, "It applies immediately, without automatic rollback.")
	}
	return question, strings.Join(says, " ")
}

func (c managedClusterCommands) remove() *cobra.Command {
	c.writing("delete", "spokeclusters")
	cmd := &cobra.Command{
		Use: "delete [cluster]", Short: "Delete a cluster, or stop managing it.",
		Long: "Delete a cluster. One that KubeVela made is destroyed with everything on it where its deletion policy is delete, and left running where that is orphan. " +
			"One that was connected is always left running. Which it is is said first. A cluster with data on it is not destroyed: --yes does not agree to that, and takes --delete-data.",
		Example: "vela cluster delete data-eu\nvela cluster delete data-eu --yes\nvela cluster delete data-eu --delete-data --yes",
	}
	withData := cmd.Flags().Bool("delete-data", false, "destroy the cluster though there is data on it")
	return c.ready(cmd, func(ctx context.Context, r *fleetRun, args []string) error {
		f, err := fleet.Load(ctx, r.hub, r.ns)
		if err != nil {
			return err
		}
		sc, err := r.managed(ctx, f, args, "delete")
		if err != nil {
			return err
		}
		return r.deleteCluster(ctx, sc, *withData)
	}, c.needs("cluster", usageOf(fleet.KindCluster, "delete")))
}

// loses says what data would be lost with what. It is an error unless withData agrees to that, or somebody is there to be asked.
func (r *fleetRun) loses(data string, withData bool, what string) error {
	if data == "" {
		return nil
	}
	if !withData && (assumeYes || !r.Interactive()) {
		return ui.Usagef("data would be lost with %s: %s. To go ahead all the same, add --delete-data", what, data)
	}
	r.Notef("Data will be lost: %s", data)
	return nil
}

func (r *fleetRun) deleteCluster(ctx context.Context, sc *v1beta1.SpokeCluster, withData bool) error {
	needs := []assume.Need{fleetNeed("delete", "spokeclusters", sc.Namespace, sc.Name)}
	if withData {
		needs = append(needs, fleetNeed("patch", "spokeclusters", sc.Namespace, sc.Name))
	}
	if err := r.may(needs...); err != nil {
		return err
	}
	err := fleet.DeleteCluster(ctx, r.hub, sc.DeepCopy(), client.DryRunAll)
	var holds *fleet.DataError
	if errors.As(err, &holds) {
		if err := r.loses(holds.Data.What(), withData, "cluster "+sc.Name); err != nil {
			return err
		}
		withData = true
		agreed := sc.DeepCopy()
		metav1.SetMetaDataAnnotation(&agreed.ObjectMeta, v1beta1.AnnotationDeleteData, "true")
		err = fleet.DeleteCluster(ctx, r.hub, agreed, client.DryRunAll)
	}
	if err != nil {
		return err
	}
	withData = withData && sc.TakesDown()
	question, says := "Delete cluster "+sc.Name+"?", "Cluster %s is being deleted.\n"
	if sc.TakesDown() {
		r.Notef("The cluster and everything on it will be destroyed.")
		question = "Destroy cluster " + sc.Name + "?"
		if holds != nil {
			question = "Destroy cluster " + sc.Name + ", with its data?"
		}
		says = "Cluster %s is being destroyed.\n"
	} else {
		r.Notef("%s", staysBehind(sc))
		if was := sc.Status.AssignedBlueprint; sc.Spec.BlueprintRef == nil && was != nil {
			r.Notef("What %s installed is still being removed, and what is left of it will stay.", stringOf(was))
		}
		if at := sc.Spec.Credential.Kubeconfig; sc.Spec.Credential.Type == v1beta1.CredentialTypeKubeconfig && at != nil {
			r.Notef("Its kubeconfig stays in the Secret %s/%s.", sc.Namespace, at.SecretRef.Name)
		}
		if on, err := fleet.ApplicationsOn(ctx, r.hub, sc.Name); err == nil && len(on) > 0 {
			names := make([]string, len(on))
			for i, a := range on {
				names[i] = a.Namespace + "/" + a.Name
			}
			r.Notef("Applications are still on it: %s", strings.Join(names, ", "))
		}
	}
	if controllerutil.ContainsFinalizer(sc, v1beta1.SpokeClusterRemovalFinalizer) {
		runs := "an Operation"
		if tmpl, err := operation.FindClusterRemoval(ctx, r.hub, sc); err == nil && tmpl != nil {
			runs = tmpl.Name
		}
		r.Notef("KubeVela runs %s first, and the cluster stays until that lets it go.", runs)
	}
	if err := r.Confirm(ctx, question, ""); err != nil {
		return err
	}
	again := []ui.Arg{{Value: sc.Name}}
	if withData {
		if err := clusterpool.Annotate(ctx, r.hub, sc, v1beta1.AnnotationDeleteData, "true"); err != nil {
			return err
		}
		again = append(again, ui.Arg{Flag: "--delete-data"})
	}
	if err := fleet.DeleteCluster(ctx, r.hub, sc); err != nil {
		return err
	}
	_, _ = fmt.Fprintf(r.Out, says, sc.Name)
	r.repeat(fleet.KindCluster, "delete", again...)
	return nil
}

// staysBehind is what is kept once sc, whose cluster stays, is deleted.
func staysBehind(sc *v1beta1.SpokeCluster) string {
	says := "The cluster will keep running, with what is on it. KubeVela will no longer manage it"
	switch {
	case sc.Spec.Mode == v1beta1.SpokeClusterModeProvision:
	case sc.Spec.DeletionPolicy == v1beta1.SpokeDeletionPolicyOrphan:
		return says + ", and it stays joined to the hub."
	default:
		says += ", or be able to reach it"
	}
	return says + "."
}
