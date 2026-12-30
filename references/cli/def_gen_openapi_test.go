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

package cli

import "testing"

func TestGenOpenAPISummaryCountsInTheRightNumber(t *testing.T) {
	cases := map[string]struct {
		defs, tests int
		want        string
	}{
		"one of each": {1, 1, "wrote 1 definition (components and sources), 1 test and the vela/api Package to out; run vela def test out\n"},
		"several":     {3, 2, "wrote 3 definitions (components and sources), 2 tests and the vela/api Package to out; run vela def test out\n"},
		"no tests":    {2, 0, "wrote 2 definitions (components and sources), 0 tests and the vela/api Package to out; run vela def test out\n"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if got := genOpenAPISummary(c.defs, c.tests, "vela/api", "out"); got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}
