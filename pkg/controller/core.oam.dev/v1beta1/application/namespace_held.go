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

package application

import (
	"context"
	"fmt"

	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/condition"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// namespaceHeldCondition is False while no project answers for the
// Application in a namespace that is, or was, a project's, and True once one does.
const namespaceHeldCondition = "NamespaceHeld"

// The reasons namespaceHeldCondition is False.
const (
	reasonNamespaceRetired condition.ConditionReason = "NamespaceRetired"
	reasonProjectNotReady  condition.ConditionReason = "ProjectNotReady"
)

// namespaceNotHeld gives the reason app is not reconciled where no project
// answers for it, or an error alone when that cannot be read. With no project
// it would be applied as KubeVela, wherever it says: a namespace nobody owns
// any more is refused in every mode, as admission refuses it, and one its
// project does not hold where Applications act as their project.
func namespaceNotHeld(ctx context.Context, c client.Reader, app *v1beta1.Application) (condition.ConditionReason, error) {
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableTenants) {
		return "", nil
	}
	m, err := tenancy.LookupOnHub(ctx, c, app.Namespace)
	switch {
	case err != nil:
		return "", fmt.Errorf("reading the namespace's project: %w", err)
	case m.Retired:
		return reasonNamespaceRetired, fmt.Errorf("namespace %s is retired: its project was removed; nothing is applied from it until a hub admin adopts it into a project, and what it deployed keeps running", app.Namespace)
	case m.Unheld && access.AccessMode == access.ModeEnforce:
		return reasonProjectNotReady, fmt.Errorf("namespace %s is a project's that does not hold it; nothing is applied from it until its Project is Ready, and what it deployed keeps running", app.Namespace)
	}
	return "", nil
}
