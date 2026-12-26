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

package utils

import (
	"testing"

	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// An upgrade must not change the hash of an Application that has not changed: it is part of its revision's.
func TestApplicationSpecHashIsKept(t *testing.T) {
	spec := v1beta1.ApplicationSpec{
		Components: []common.ApplicationComponent{{Name: "web", Type: "webservice", Properties: &runtime.RawExtension{Raw: []byte(`{"image":"nginx"}`)}}},
		Policies:   []v1beta1.AppPolicy{{Name: "p", Type: "topology"}},
	}
	got, err := ComputeSpecHash(spec)
	require.NoError(t, err)
	require.Equal(t, "61fdf604ee09eff9", got)
	got, err = ComputeSpecHash(v1beta1.ApplicationSpec{Components: []common.ApplicationComponent{}})
	require.NoError(t, err)
	require.Equal(t, "6e158f4ee503d5cd", got)
	got, err = ComputeSpecHash(v1beta1.ApplicationSpec{})
	require.NoError(t, err)
	require.Equal(t, "6e158f4ee503d5cd", got)
}
