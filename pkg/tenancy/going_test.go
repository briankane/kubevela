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

package tenancy

import (
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/features"
)

func TestGoing(t *testing.T) {
	now := metav1.Now()
	for name, tc := range map[string]struct {
		deleted   bool
		held      metav1.ConditionStatus
		on, going bool
	}{
		"live":                          {on: true},
		"live, let go once":             {on: true, held: metav1.ConditionFalse},
		"deleted, nothing decided":      {on: true, deleted: true},
		"deleted and held":              {on: true, deleted: true, held: metav1.ConditionTrue},
		"deleted and let go":            {on: true, deleted: true, held: metav1.ConditionFalse, going: true},
		"deleted, Operations off":       {deleted: true, going: true},
		"deleted, held before, now off": {deleted: true, held: metav1.ConditionTrue, going: true},
	} {
		t.Run(name, func(t *testing.T) {
			featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableOperations, tc.on)
			tenant, project := &v1alpha1.Tenant{}, &v1alpha1.Project{}
			if tc.deleted {
				tenant.DeletionTimestamp, project.DeletionTimestamp = &now, &now
			}
			if tc.held != "" {
				held := []metav1.Condition{{Type: ConditionRemovalHeld, Status: tc.held}}
				tenant.Status.Conditions, project.Status.Conditions = held, held
			}
			require.Equal(t, tc.going, Going(tenant))
			require.Equal(t, tc.going, Going(project))
		})
	}
}
