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

package assume

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"k8s.io/client-go/rest"
)

func hubAt(host, ca string) *rest.Config {
	return &rest.Config{Host: host, TLSClientConfig: rest.TLSClientConfig{CAData: []byte(ca)}}
}

func TestStoreIsOneHubsAndOnePersons(t *testing.T) {
	root := t.TempDir()
	at := func(cfg *rest.Config, user string) *Store {
		s, err := NewStore(root, cfg, user)
		require.NoError(t, err)
		return s
	}
	mine := at(hubAt("https://hub", "ca"), "alice")
	require.NoError(t, mine.Put(&Saved{Namespace: "payments-api", Role: "developer", Session: "one"}))

	caFile := filepath.Join(t.TempDir(), "ca.crt")
	require.NoError(t, os.WriteFile(caFile, []byte("ca"), 0o600))
	for name, c := range map[string]struct {
		store *Store
		found bool
	}{
		"the same":              {at(hubAt("https://hub/", "ca"), "alice"), true},
		"its CA in a file":      {at(&rest.Config{Host: "https://hub", TLSClientConfig: rest.TLSClientConfig{CAFile: caFile}}, "alice"), true},
		"another address":       {at(hubAt("https://other", "ca"), "alice"), false},
		"another CA, as tunnel": {at(hubAt("https://hub", "other"), "alice"), false},
		"another person":        {at(hubAt("https://hub", "ca"), "bob"), false},
	} {
		got, err := c.store.Get("payments-api", "developer")
		require.NoError(t, err, name)
		require.Equal(t, c.found, got != nil, name)
	}
}

func TestStoreKeepsOneSessionForARole(t *testing.T) {
	s, err := NewStore(t.TempDir(), hubAt("https://hub", "ca"), "alice")
	require.NoError(t, err)
	require.NoError(t, s.Put(&Saved{Namespace: "ns", Role: "admin", Session: "one", Private: []byte("key")}))
	require.NoError(t, s.Put(&Saved{Namespace: "ns", Role: "admin", Session: "two", Token: "t"}))
	got, err := s.Get("ns", "admin")
	require.NoError(t, err)
	require.Equal(t, &Saved{Namespace: "ns", Role: "admin", Session: "two", Token: "t"}, got)

	files, err := os.ReadDir(s.dir)
	require.NoError(t, err)
	require.Len(t, files, 1)
	info, err := files[0].Info()
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o600), info.Mode().Perm())

	require.NoError(t, s.Drop("ns", "admin"))
	require.NoError(t, s.Drop("ns", "admin"))
	got, err = s.Get("ns", "admin")
	require.NoError(t, err)
	require.Nil(t, got)
}
