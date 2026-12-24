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
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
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
