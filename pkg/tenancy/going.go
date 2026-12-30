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

package tenancy

import (
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/features"
)

// ConditionRemovalHeld is on a Tenant, a Project or an addon's Application that is being deleted: True while it waits for
// an Operation, and False once it goes. The controller that removes it writes it.
const ConditionRemovalHeld = "RemovalHeld"

// ConditionComponentRemovalHeld is on an Application a component of which waits for an Operation before it leaves a cluster:
// True while one does, and False once none does. status.leaving has each, and the reasons are those of ConditionRemovalHeld.
const ConditionComponentRemovalHeld = "ComponentRemovalHeld"

// ConditionUpgradeHeld is on an addon's Application or a Tenant: True while a new version waits for an Operation, with the
// reasons of ConditionRemovalHeld.
const ConditionUpgradeHeld = "UpgradeHeld"

// The reasons of ConditionRemovalHeld.
const (
	// RemovalWaitingForOthers is that something of the target's is being removed by itself, which comes first.
	RemovalWaitingForOthers = "WaitingForOthers"
	// RemovalWaitingForOperation is that its Operation has yet to let it go.
	RemovalWaitingForOperation = "WaitingForOperation"
	// RemovalOperationFailed is that its Operation is over, and somebody has to restart or skip it.
	RemovalOperationFailed = "OperationFailed"
	// RemovalRestartRefused is that its Operation is over, and could not be run again for whoever asked last.
	RemovalRestartRefused = "RestartRefused"
	// RemovalOperationRefused is that its Operation could not be created.
	RemovalOperationRefused = "OperationRefused"
	// RemovalReleased is that nothing holds it any more.
	RemovalReleased = "Released"
)

// Going reports whether a Tenant or a Project is on its way out, so that what was made for it is to go. One that is
// deleted and waits for an Operation is not: all of it stays as it is. Nor is one the Tenant controller has not looked at
// since it was deleted.
func Going(o client.Object) bool {
	if o.GetDeletionTimestamp() == nil {
		return false
	}
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableOperations) {
		return true
	}
	conditions := RemovalConditions(o)
	return conditions == nil || meta.IsStatusConditionFalse(*conditions, ConditionRemovalHeld)
}

// RemovalConditions are the conditions of a Tenant or a Project, or nil for anything else.
func RemovalConditions(o client.Object) *[]metav1.Condition {
	switch o := o.(type) {
	case *v1alpha1.Tenant:
		return &o.Status.Conditions
	case *v1alpha1.Project:
		return &o.Status.Conditions
	}
	return nil
}
