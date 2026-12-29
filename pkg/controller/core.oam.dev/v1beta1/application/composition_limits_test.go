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
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/guardedhttp"
)

func TestCompositionSettingsLimitHosts(t *testing.T) {
	props := &compositionSettingsProps{}
	require.NoError(t, json.Unmarshal([]byte(`{"rateLimits": [
		{"host": "api.github.com", "perSecond": 5, "burst": 10},
		{"host": "dbaas.example.com", "perSecond": 0.5}]}`), props))
	limits, err := props.hostLimits()
	require.NoError(t, err)
	require.Equal(t, map[string]guardedhttp.HostLimit{
		"api.github.com":    {PerSecond: 5, Burst: 10},
		"dbaas.example.com": {PerSecond: 0.5, Burst: 1},
	}, limits)

	require.NoError(t, json.Unmarshal([]byte(`{"rateLimits": [{"host": "a.example.com", "perSecond": 1}, {"host": "A.example.com", "perSecond": 2}]}`), props))
	_, err = props.hostLimits()
	require.ErrorContains(t, err, `rateLimits names a.example.com twice`)
}
