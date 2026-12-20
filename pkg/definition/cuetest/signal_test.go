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

package cuetest

import (
	"bufio"
	"fmt"
	"net"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// A process holding a test cluster that is interrupted or terminated stops
// the cluster's API server, rather than leaving it running without a parent.
func TestTestClusterStopsWhenTheProcessIsSignalled(t *testing.T) {
	if os.Getenv("CUETEST_SIGNAL_HELPER") != "" {
		c, err := StartTestCluster(ClusterOptions{})
		require.NoError(t, err)
		fmt.Println("host " + c.Config.Host)
		select {}
	}
	for _, sig := range []syscall.Signal{syscall.SIGINT, syscall.SIGTERM} {
		t.Run(sig.String(), func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=^TestTestClusterStopsWhenTheProcessIsSignalled$")
			cmd.Env = append(os.Environ(), "CUETEST_SIGNAL_HELPER=1")
			out, err := cmd.StdoutPipe()
			require.NoError(t, err)
			require.NoError(t, cmd.Start())
			var host string
			for lines := bufio.NewScanner(out); lines.Scan(); {
				if h, ok := strings.CutPrefix(lines.Text(), "host "); ok {
					host = h
					break
				}
			}
			if host == "" {
				_ = cmd.Process.Kill()
				t.Skip("no API server started: is KUBEBUILDER_ASSETS set?")
			}
			u, err := url.Parse(host)
			require.NoError(t, err)
			require.NoError(t, cmd.Process.Signal(sig))
			_ = cmd.Wait()
			require.Eventually(t, func() bool {
				conn, err := net.DialTimeout("tcp", u.Host, time.Second)
				if err == nil {
					_ = conn.Close()
				}
				return err != nil
			}, 20*time.Second, 200*time.Millisecond, "the API server at %s still answers after %v", host, sig)
		})
	}
}
