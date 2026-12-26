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

package placeagain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// A run that waits, for an approval say, is not cut short: it is followed by another.
func TestARunThatWaitsIsFollowedByAnother(t *testing.T) {
	at := metav1.Now()
	before, after := metav1.NewTime(at.Add(-time.Minute)), metav1.NewTime(at.Add(time.Minute))
	for name, c := range map[string]struct {
		run                 *common.WorkflowStatus
		planned             *metav1.Time
		again, follows, was bool
	}{
		"about to run":         {},
		"ran":                  {run: &common.WorkflowStatus{Finished: true, StartTime: before}, again: true},
		"ran since":            {run: &common.WorkflowStatus{Finished: true, StartTime: after}, was: true},
		"waits":                {run: &common.WorkflowStatus{StartTime: before}, follows: true, was: true},
		"waits, with one next": {run: &common.WorkflowStatus{StartTime: before}, planned: &after, was: true},
		"ran, with one next":   {run: &common.WorkflowStatus{Finished: true, StartTime: before}, planned: &after, again: true},
	} {
		t.Run(name, func(t *testing.T) {
			app := &v1beta1.Application{}
			app.Status.Workflow, app.Status.WorkflowRestartScheduledAt = c.run, c.planned
			require.Equal(t, c.again || c.follows, runAgain(app, at.Time))
			require.Equal(t, c.was, app.Status.Workflow != nil)
			if c.follows {
				require.NotNil(t, app.Status.WorkflowRestartScheduledAt)
			} else {
				require.Equal(t, c.planned, app.Status.WorkflowRestartScheduledAt)
			}
		})
	}
}
