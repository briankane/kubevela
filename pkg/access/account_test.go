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

package access

import "testing"

func TestIsServiceAccount(t *testing.T) {
	for _, c := range [][2]string{{"a", "b"}, {"payments-api", "vela-project"}, {"", "b"}} {
		if !isServiceAccount(ServiceAccountUser(c[0], c[1]), c[0], c[1]) {
			t.Errorf("%v is not itself", c)
		}
	}
	user := ServiceAccountUser("payments", "api")
	for _, c := range [][2]string{{"payment", "sapi"}, {"payments", "ap"}, {"payments", "bpi"}, {"paymentz", "api"}, {"payments:api", ""}} {
		if isServiceAccount(user, c[0], c[1]) != (ServiceAccountUser(c[0], c[1]) == user) {
			t.Errorf("%v against %s", c, user)
		}
	}
	if isServiceAccount("ada", "payments", "api") {
		t.Error("a person is no ServiceAccount")
	}
}
