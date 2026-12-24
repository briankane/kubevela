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

	"github.com/pkg/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam"
)

// templateCondition says whether an Application made from a template could be rendered from it.
const templateCondition = "TemplateReady"

// keepingRendered runs a write of app's status, whose answer is the Application as stored, and leaves app with what its
// template made.
func keepingRendered(app *v1beta1.Application, write func() error) error {
	if app.Spec.Template == nil {
		return write()
	}
	rendered := *app.Spec.DeepCopy()
	defer func() { app.Spec = rendered }()
	return write()
}

// holdFromOlderControllers marks an Application made from a template, before any of it is deployed, so that a vela-core from
// before templates does not reconcile it after a downgrade. The mark goes once the Application leaves its template. A
// requirement someone else set is left as it is.
func (r *Reconciler) holdFromOlderControllers(ctx context.Context, app *v1beta1.Application) error {
	want := ""
	if app.Spec.Template != nil {
		want = oam.ControllerRequirementTemplates
	}
	if has := oam.GetControllerRequirement(app); has == want || has != "" && has != oam.ControllerRequirementTemplates {
		return nil
	}
	marked := app.DeepCopy()
	oam.SetControllerRequirement(marked, want)
	if err := r.Client.Patch(ctx, marked, client.MergeFrom(app)); err != nil {
		return errors.Wrap(err, "failed to mark the Application as made from a template")
	}
	oam.SetControllerRequirement(app, want)
	app.ResourceVersion = marked.ResourceVersion
	return nil
}
