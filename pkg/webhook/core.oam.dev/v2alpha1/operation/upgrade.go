/*
 Copyright 2026. The KubeVela Authors.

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

package operation

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/util/validation/field"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/kubevela/pkg/multicluster"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/fleet"
	oamoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
)

// upgrade admits an Operation that upgrades an addon, or the blueprint of a Tenant or a cluster. Only KubeVela creates one, once
// somebody has moved it to another version, so whether they may was asked of them then.
func (v *Validator) upgrade(ctx context.Context, req admission.Request, op *v2alpha1.Operation) admission.Response {
	at, target, up := field.NewPath("spec", "upgrade"), op.Spec.Target, op.Spec.Upgrade
	refuse := func(err *field.Error) admission.Response { return admission.Denied(err.Error()) }
	if self, err := v.Self.Is(ctx, req.UserInfo); err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	} else if !self {
		return refuse(field.Forbidden(at, "only KubeVela writes it, when an addon, or the blueprint of a Tenant or a cluster, moves to a later version"))
	}
	if resp := checkInvoker(ctx, v.Live, op, req.UserInfo); !resp.Allowed {
		return resp
	}
	ofTenant := target != nil && target.Kind == v2alpha1.OperationTargetTenant
	ofCluster := target != nil && target.Kind == v2alpha1.OperationTargetCluster
	if target == nil || target.Kind != v2alpha1.OperationTargetAddon && !ofTenant && !ofCluster || op.Spec.Migration != nil || op.Spec.Removal != nil || oamoperation.IsChild(op) {
		return refuse(field.Forbidden(at, "it is of an addon, a Tenant or a cluster, and nothing else happens to it"))
	}
	if (up.Tenant != nil) != ofTenant {
		return refuse(field.Forbidden(at.Child("tenant"), "it goes with a target of kind Tenant"))
	}
	if (up.Cluster != nil) != ofCluster {
		return refuse(field.Forbidden(at.Child("cluster"), "it goes with a target of kind Cluster"))
	}
	switch {
	case ofCluster && req.Namespace != up.Namespace:
		return refuse(field.Forbidden(at.Child("namespace"), "it runs in the SpokeCluster's own namespace"))
	case ofCluster && !slices.Equal(op.Spec.Clusters, []string{target.Name}):
		return refuse(field.Forbidden(field.NewPath("spec", "clusters"), "a cluster's upgrade runs in that cluster"))
	case !ofCluster && req.Namespace != oam.SystemDefinitionNamespace:
		return refuse(field.Forbidden(at, "it runs in "+oam.SystemDefinitionNamespace+", where the platform's own are"))
	case !ofCluster && !slices.Equal(op.Spec.Clusters, []string{multicluster.Local}):
		return refuse(field.Forbidden(field.NewPath("spec", "clusters"), "an upgrade runs in the hub"))
	}
	live, err := oamoperation.ReadTarget(ctx, v.Live, req.Namespace, target, up.UID)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	of := oamoperation.UpgradableOf(target, up)
	moves := live != nil && live.DeletionTimestamp == nil
	switch {
	case !moves || ofTenant:
	case ofCluster:
		if moves, err = v.clusterMoves(ctx, req.Namespace, target.Name, up); err != nil {
			return admission.Errored(http.StatusInternalServerError, err)
		}
	default:
		moves = live.Labels[oam.LabelAddonVersion] == up.To
	}
	if !moves {
		return refuse(field.Forbidden(field.NewPath("spec", "target"), fmt.Sprintf("%s is not moving to version %s", of, up.To)))
	}
	tmpl, err := oamoperation.TemplateOf(ctx, v.Client, req.Namespace, op)
	if apierrors.IsNotFound(err) {
		return admission.Denied(noTemplate(req.Namespace, op).Error())
	}
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	if ok, err := oamoperation.Upgrades(&tmpl.Spec.Attach, of, up.From, up.To); err != nil || !ok {
		return refuse(field.Forbidden(field.NewPath("spec", "template"), fmt.Sprintf("OperationTemplate %s is not for the upgrade of %s from %s to %s", tmpl.Name, of, up.From, up.To)))
	}
	if ok, err := v.forCluster(ctx, op, tmpl); err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	} else if !ok {
		return refuse(field.Forbidden(field.NewPath("spec", "template"), fmt.Sprintf("OperationTemplate %s is not for cluster %s", tmpl.Name, target.Name)))
	}
	refusals, causes, err := v.identity(ctx, up.Namespace, op, tmpl)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	if len(refusals) > 0 {
		return denied(refusals, causes)
	}
	return admission.Allowed("")
}

// clusterMoves is whether the cluster name is on the version that up says it is on, and is to go to the one it moves to.
func (v *Validator) clusterMoves(ctx context.Context, namespace, name string, up *v2alpha1.OperationUpgraded) (bool, error) {
	sc, err := oamoperation.TargetCluster(ctx, v.Live, namespace, name)
	if errors.Is(err, oamoperation.ErrNoTarget) {
		return false, nil
	}
	return err == nil && sc.Status.DispatchedRevision == up.Revision && fleet.GoesTo(sc, fleet.RevisionOf(up)), err
}

// forCluster is whether tmpl's clusterSelector selects the target of op, where that is a cluster.
func (v *Validator) forCluster(ctx context.Context, op *v2alpha1.Operation, tmpl *v2alpha1.OperationTemplate) (bool, error) {
	if op.Spec.Target.Kind != v2alpha1.OperationTargetCluster {
		return true, nil
	}
	sc, err := oamoperation.TargetCluster(ctx, v.Live, op.Namespace, op.Spec.Target.Name)
	if err != nil {
		return false, err
	}
	return oamoperation.MatchesCluster(sc, &tmpl.Spec.Attach)
}
