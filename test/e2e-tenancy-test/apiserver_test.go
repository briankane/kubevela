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

package e2e_tenancy_test

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// kubectlAsDev is kubectl as a developer of project web, given in on its standard input.
func kubectlAsDev(in string, args ...string) (string, error) {
	return kubectl(in, append([]string{"--as=e2e-dev", "--as-group=e2e-devs", "--as-group=system:authenticated"}, args...)...)
}

func kubectl(in string, args ...string) (string, error) {
	cmd := exec.Command("kubectl", args...)
	cmd.Env, cmd.Stdin = os.Environ(), strings.NewReader(in)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("kubectl %s: %s", strings.Join(args, " "), out)
	}
	return string(out), nil
}
