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
	"strings"

	"github.com/crossplane/crossplane-runtime/v2/pkg/event"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/klog/v2"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/condition"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/monitor/metrics"
)

// accessWithdrawnCondition is True while an Application uses something its project may no longer.
const accessWithdrawnCondition condition.ConditionType = "AccessWithdrawn"

// maxWithdrawnListed bounds what the condition and the event name; the log has them all.
const maxWithdrawnListed = 20

// recordWithdrawnAccess reports what app uses that its project may no longer, as a condition and a metric, and, when it
// changes, an event and a log line. What could not be read, err, leaves the last answer standing.
func (r *Reconciler) recordWithdrawnAccess(app *v1beta1.Application, lost []string, err error) {
	if err != nil {
		klog.ErrorS(err, "access could not be checked", "app", klog.KObj(app))
		return
	}
	previous := app.Status.GetCondition(accessWithdrawnCondition)
	if len(lost) == 0 {
		metrics.ApplicationAccessWithdrawn.DeleteLabelValues(app.Name, app.Namespace)
		if previous.Status == corev1.ConditionTrue {
			app.Status.SetConditions(condition.Condition{Type: accessWithdrawnCondition, Status: corev1.ConditionFalse,
				Reason: "AccessHeld", LastTransitionTime: metav1.Now()})
			klog.InfoS("access given back to an Application", "app", klog.KObj(app))
			r.Recorder.Event(app, event.Normal("AccessRestored", "Its project may use everything it uses"))
		}
		return
	}
	metrics.ApplicationAccessWithdrawn.WithLabelValues(app.Name, app.Namespace).Set(float64(len(lost)))
	listed, more := lost, ""
	if len(lost) > maxWithdrawnListed {
		listed, more = lost[:maxWithdrawnListed], fmt.Sprintf("; and %d more", len(lost)-maxWithdrawnListed)
	}
	message := "Its project may no longer use: " + strings.Join(listed, "; ") + more
	if previous.Status == corev1.ConditionTrue && previous.Message == message {
		return
	}
	app.Status.SetConditions(condition.Condition{Type: accessWithdrawnCondition, Status: corev1.ConditionTrue,
		Reason: "NoLongerAllowed", Message: message, LastTransitionTime: metav1.Now()})
	klog.InfoS("an Application uses what its project may no longer", "app", klog.KObj(app), "uses", lost)
	r.Recorder.Event(app, event.Warning("AccessWithdrawn", errors.New(message)))
}
