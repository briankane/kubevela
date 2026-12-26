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

package roles

import (
	"fmt"
	"testing"
)

// BenchmarkDesired is every role vela-access holds for a catalogue of defs definitions.
func BenchmarkDesired(b *testing.B) {
	for _, defs := range []int{500, 2000, 10000} {
		in := Inputs{SystemNamespace: "vela-system", Config: Parity()}
		for i := 0; i < defs; i++ {
			in.Definitions = append(in.Definitions, Definition{Kind: DefinitionKinds[i%5], Namespace: "vela-system", Name: fmt.Sprintf("d%d", i), Module: fmt.Sprintf("m%d", i%100), Category: fmt.Sprintf("c%d", i%12)})
		}
		b.Run(fmt.Sprintf("definitions=%d", defs), func(b *testing.B) {
			b.ReportAllocs()
			n := 0
			for i := 0; i < b.N; i++ {
				n = len(Desired(in).Roles)
			}
			b.ReportMetric(float64(n), "roles")
		})
	}
}
