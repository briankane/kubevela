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

package operation

import (
	"errors"
	"strings"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/validation/field"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
)

// The types of cause that a refusal gives in status.details.causes, so that a client can say them its own way.
const (
	// CauseSucceeded is a cluster the run has Succeeded in, which is restarted only by force.
	CauseSucceeded metav1.CauseType = "OperationSucceeded"
	// CauseNotRepeatable is a step that would run again, by force only: nothing says it is safe to.
	CauseNotRepeatable metav1.CauseType = "OperationStepNotRepeatable"
	// CauseNotAlone is a step that keeps another from running alone, by force or not.
	CauseNotAlone metav1.CauseType = "OperationStepNotAlone"
	// CauseLacksAccess is something the template requires that whoever its steps run as may not do. Its message is that
	// alone, as "<verb> <resource>".
	CauseLacksAccess metav1.CauseType = "OperationLacksAccess"
)

// Refusal is an error made up of causes.
type Refusal struct {
	Message string
	Causes  []metav1.StatusCause
}

func (r *Refusal) Error() string { return r.Message }

// Causes are those of the Refusal in err, if there is one.
func Causes(err error) []metav1.StatusCause {
	var r *Refusal
	if errors.As(err, &r) {
		return r.Causes
	}
	return nil
}

var workflows = field.NewPath("status", "workflows")

// StepCause is a cause of type typ that is about step.
func StepCause(typ metav1.CauseType, step v2alpha1.OperationStepRef, message string) metav1.StatusCause {
	return metav1.StatusCause{Type: typ, Message: message, Field: workflows.Key(step.Cluster).Child("steps").Key(step.Step).String()}
}

// ClusterCause is a cause of type typ that is about the run in cluster.
func ClusterCause(typ metav1.CauseType, cluster, message string) metav1.StatusCause {
	return metav1.StatusCause{Type: typ, Message: message, Field: workflows.Key(cluster).String()}
}

// StepOf is the step that cause is about, if it is about one.
func StepOf(cause metav1.StatusCause) (v2alpha1.OperationStepRef, bool) {
	rest, ok := strings.CutPrefix(cause.Field, workflows.String()+"[")
	if !ok {
		return v2alpha1.OperationStepRef{}, false
	}
	cluster, step, ok := strings.Cut(rest, "].steps[")
	if !ok || !strings.HasSuffix(step, "]") {
		return v2alpha1.OperationStepRef{}, false
	}
	return v2alpha1.OperationStepRef{Cluster: cluster, Step: strings.TrimSuffix(step, "]")}, true
}

// ClusterOf is the cluster whose run cause is about, if it is about one as a whole.
func ClusterOf(cause metav1.StatusCause) (string, bool) {
	cluster, ok := strings.CutPrefix(cause.Field, workflows.String()+"[")
	if !ok || !strings.HasSuffix(cluster, "]") || strings.Contains(cluster, "].") {
		return "", false
	}
	return strings.TrimSuffix(cluster, "]"), true
}
