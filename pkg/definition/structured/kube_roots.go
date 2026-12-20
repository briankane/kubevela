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

package structured

import (
	"reflect"
	"sync"

	appsv1 "k8s.io/api/apps/v1"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
)

// KubeRoots are the Kubernetes kinds the SDKs type, with every API type they
// reach. KubeVela's Application is not one: its Condition and Kubernetes'
// share a name, and the mirrors are named by type name alone.
var KubeRoots = []any{
	corev1.ConfigMap{},
	corev1.Endpoints{},
	corev1.Pod{},
	corev1.Secret{},
	corev1.Service{},
	corev1.ServiceAccount{},
	appsv1.Deployment{},
	batchv1.Job{},
}

var kubeModel = sync.OnceValues(func() (map[string][]mirrorField, error) {
	types, _, err := kubeMirrors(KubeRoots...)
	return types, err
})

// typedKind is whether kind is one of KubeRoots, which the SDKs read typed.
func typedKind(kind string) bool {
	for _, r := range KubeRoots {
		if reflect.TypeOf(r).Name() == kind {
			return true
		}
	}
	return false
}
