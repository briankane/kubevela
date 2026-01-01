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

package appfile

import (
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam"
)

// An Application a template deploys would be held from older controllers too, though it is made from none.
func TestTheTemplateMarkIsNotPassedOn(t *testing.T) {
	passed := func(requirement string) map[string]string {
		app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: "a", Annotations: map[string]string{"team": "x"}}}
		oam.SetControllerRequirement(app, requirement)
		return newAppFile(app).AppAnnotations
	}
	require.Equal(t, map[string]string{"team": "x"}, passed(oam.ControllerRequirementTemplates))
	require.Equal(t, map[string]string{"team": "x", oam.AnnotationControllerRequirement: "v1.13.0"}, passed("v1.13.0"), "a version is, as before")
}
