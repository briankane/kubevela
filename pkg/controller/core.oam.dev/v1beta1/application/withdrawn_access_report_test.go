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
	"errors"
	"fmt"
	"testing"

	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/monitor/metrics"
)

func TestWithdrawnAccessIsReportedWhenItChanges(t *testing.T) {
	rec := &recordingRecorder{}
	r := &Reconciler{Recorder: rec}
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: "a", Namespace: "payments-api"}}
	cond := func() corev1.ConditionStatus { return app.Status.GetCondition(accessWithdrawnCondition).Status }
	gauge := func() int { return testutil.CollectAndCount(metrics.ApplicationAccessWithdrawn) }
	series := gauge()

	r.recordWithdrawnAccess(app, nil, nil)
	require.Empty(t, app.Status.Conditions, "an Application that never lost any gets no condition")

	r.recordWithdrawnAccess(app, []string{"component type aws-rds"}, nil)
	r.recordWithdrawnAccess(app, []string{"component type aws-rds"}, nil)
	require.Equal(t, corev1.ConditionTrue, cond())
	require.Contains(t, app.Status.GetCondition(accessWithdrawnCondition).Message, "component type aws-rds")
	require.Len(t, rec.events, 1, "once, however many reconciles see it")
	require.Equal(t, series+1, gauge())

	r.recordWithdrawnAccess(app, nil, errors.New("the API server is away"))
	require.Equal(t, corev1.ConditionTrue, cond(), "an answer that could not be read changes nothing")

	many := make([]string, 30)
	for i := range many {
		many[i] = fmt.Sprintf("StorageClass c%d on cluster local", i)
	}
	r.recordWithdrawnAccess(app, many, nil)
	require.Len(t, rec.events, 2, "again when what is lost changes")
	require.Contains(t, app.Status.GetCondition(accessWithdrawnCondition).Message, "and 10 more")
	require.NotContains(t, app.Status.GetCondition(accessWithdrawnCondition).Message, "c20 ")

	r.recordWithdrawnAccess(app, nil, nil)
	require.Equal(t, corev1.ConditionFalse, cond())
	r.recordWithdrawnAccess(app, nil, nil)
	require.Len(t, rec.events, 3, "once when it is given back")
	require.Equal(t, series, gauge())
}
