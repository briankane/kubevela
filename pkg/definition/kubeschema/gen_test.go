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

package kubeschema_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	autoscalingv2 "k8s.io/api/autoscaling/v2"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"

	"github.com/oam-dev/kubevela/pkg/definition/kubeschema"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
)

// k8s.cue is what the Kubernetes API types generate; UPDATE=1 regenerates it.
func TestGenerated(t *testing.T) {
	want, err := structured.GenerateCUEKube("k8s",
		appsv1.Deployment{}, appsv1.StatefulSet{}, appsv1.DaemonSet{},
		batchv1.Job{}, batchv1.CronJob{},
		corev1.Service{}, corev1.ConfigMap{}, corev1.Secret{}, corev1.PersistentVolumeClaim{}, corev1.Pod{},
		networkingv1.Ingress{}, autoscalingv2.HorizontalPodAutoscaler{},
	)
	require.NoError(t, err)
	if os.Getenv("UPDATE") != "" {
		require.NoError(t, os.WriteFile("k8s.cue", []byte(want), 0o644))
	}
	require.Equal(t, want, kubeschema.Source, "k8s.cue is stale: run with UPDATE=1")
}
