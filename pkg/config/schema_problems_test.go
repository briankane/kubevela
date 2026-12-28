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

package config

import (
	"encoding/json"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/stretchr/testify/require"
)

func TestPropertiesThatFit(t *testing.T) {
	var schema openapi3.Schema
	require.NoError(t, json.Unmarshal([]byte(`{"type":"object","required":["host","port","tls"],"properties":{
		"host":{"type":"string"},"port":{"type":"integer","default":25},
		"tls":{"type":"object","required":["mode","ca"],"properties":{"mode":{"type":"string","default":"strict"},"ca":{"type":"string"}}}}}`), &schema))
	given := func(s string) map[string]any {
		var out map[string]any
		require.NoError(t, json.Unmarshal([]byte(s), &out))
		return out
	}
	left := given(`{"host":"a","tls":{"ca":"x"}}`)
	require.NoError(t, CheckProperties(&schema, left), "what has a default can be left out")
	require.Equal(t, given(`{"host":"a","tls":{"ca":"x"}}`), left, "and is not filled in, so a later default still applies")
	require.EqualError(t, CheckProperties(&schema, given(`{"tls":{"ca":"x"}}`)), `property "host" is missing`)
	require.ErrorContains(t, CheckProperties(&schema, given(`{"host":"a","tls":{}}`)), `property "ca" is missing`)
	require.ErrorContains(t, CheckProperties(&schema, given(`{"host":"a","port":"x","tls":{"ca":"x"}}`)), "/port: ")
	require.ErrorContains(t, CheckProperties(&schema, nil), `property "host" is missing`)
}
