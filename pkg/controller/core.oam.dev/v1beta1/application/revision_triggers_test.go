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
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam"
)

func revisionWithTriggers(triggers ...v1beta1.ApplicationTrigger) *v1beta1.ApplicationRevision {
	rev := revisionWith(nil)
	rev.Spec.Application.Spec = v1beta1.ApplicationSpec{
		Components: []common.ApplicationComponent{{Name: "web", Type: "webservice"}},
		Triggers:   triggers,
	}
	return rev
}

func nightlyTrigger(suspend bool) v1beta1.ApplicationTrigger {
	return v1beta1.ApplicationTrigger{
		Name:    "nightly",
		Source:  v1beta1.ApplicationTriggerSource{Type: "cronjob"},
		Action:  v1beta1.ApplicationTriggerAction{Type: "restart-workflow"},
		Suspend: suspend,
	}
}

// Triggers are not part of a revision: adding, editing or suspending one changes what fires, not what is deployed, so
// it neither changes the hash nor makes the revision differ.
func TestATriggerChangeIsNotANewRevision(t *testing.T) {
	none := revisionWithTriggers()
	running := revisionWithTriggers(nightlyTrigger(false))
	suspended := revisionWithTriggers(nightlyTrigger(true))

	h0, err := ComputeAppRevisionHash(none)
	require.NoError(t, err)
	for name, rev := range map[string]*v1beta1.ApplicationRevision{"added": running, "suspended": suspended} {
		h, err := ComputeAppRevisionHash(rev)
		require.NoError(t, err)
		require.Equal(t, h0, h, name)
		require.True(t, DeepEqualRevision(none, rev), name)
	}

	changed := revisionWithTriggers(nightlyTrigger(false))
	changed.Spec.Application.Spec.Components[0].Type = "worker"
	h, err := ComputeAppRevisionHash(changed)
	require.NoError(t, err)
	require.NotEqual(t, h0, h, "the rest of the spec still makes a revision")
	require.False(t, DeepEqualRevision(running, changed))
}

// The policy render's early view agrees: an edit to the triggers alone, which bumps the generation, is not a new revision.
func TestATriggerEditDoesNotLookLikeANewRevision(t *testing.T) {
	rev := revisionWithTriggers(nightlyTrigger(false))
	rev.Annotations = map[string]string{oam.AnnotationAppGeneration: "1"}
	app := rev.Spec.Application.DeepCopy()
	app.Generation = 2
	app.Spec.Triggers = []v1beta1.ApplicationTrigger{nightlyTrigger(true)}
	require.False(t, revisionLooksNew(app, rev))

	app.Spec.Components[0].Type = "worker"
	require.True(t, revisionLooksNew(app, rev))
}
