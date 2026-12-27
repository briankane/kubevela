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

import (
	"bytes"
	"context"
	"io"
	"regexp"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/pkg/utils/util"
)

func TestWriteLogLineRawKeepsBytes(t *testing.T) {
	old := logsOutIsTerminal
	logsOutIsTerminal = func(io.Writer) bool { return false }
	t.Cleanup(func() { logsOutIsTerminal = old })
	line := "progress 50%\r\x1b[2Kprogress 100%\n"

	var raw bytes.Buffer
	writeLogLine(util.IOStreams{Out: &raw}, "raw", line)
	require.Equal(t, line, raw.String(), "-o raw must print the container's bytes unchanged")

	var def bytes.Buffer
	writeLogLine(util.IOStreams{Out: &def}, "default", line)
	require.NotContains(t, def.String(), "\x1b[2K", "default output escapes cursor/erase sequences")
}

// On a terminal -o raw is read, not piped, so pod log text cannot drive the
// terminal; the CLI's colour sequences and line ends stay.
func TestWriteLogLineRawEscapesOnTerminal(t *testing.T) {
	old := logsOutIsTerminal
	logsOutIsTerminal = func(io.Writer) bool { return true }
	t.Cleanup(func() { logsOutIsTerminal = old })

	var out bytes.Buffer
	writeLogLine(util.IOStreams{Out: &out}, "raw", "\x1b[32mok\x1b[0m\r\x1b[2K\x1b]0;t\x07done\r\n")
	require.Equal(t, "\x1b[32mok\x1b[0m\\u000d\\u001b[2K\\u001b]0;t\\u0007done\r\n", out.String())
}

func TestWriteLogLinesEndsWithTheLastLine(t *testing.T) {
	out := &bytes.Buffer{}
	logC := make(chan string, 2)
	logC <- "one"
	logC <- "two"
	close(logC)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	(&Args{Output: "raw"}).writeLogLines(ctx, util.IOStreams{Out: out, ErrOut: out}, logC, nil)
	require.NoError(t, ctx.Err(), "it ends with the channel, not with the context")
	require.Equal(t, "onetwo", out.String())
}

func TestLogLinesEndOnceWhatIsFollowedIsOver(t *testing.T) {
	over := time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)
	line := func(at time.Duration, says string) string {
		return over.Add(at).Format(time.RFC3339Nano) + " " + says + "\n"
	}
	for name, tc := range map[string]struct {
		lines []string
		want  string
	}{
		"a pod that says no more":                  {lines: []string{line(-2*time.Second, "one"), line(-time.Second, "two")}, want: "one\ntwo\n"},
		"a controller that always has more to say": {lines: []string{line(-time.Second, "one"), line(time.Second, "later"), line(2*time.Second, "later still")}, want: "one\n"},
		"a pod that said nothing":                  {},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			out, logC, ended := &bytes.Buffer{}, make(chan string, len(tc.lines)), make(chan time.Time)
			go func() {
				ended <- over
				for _, l := range tc.lines {
					logC <- l
				}
			}()
			ctx, cancel := context.WithTimeout(context.Background(), logFirstLine+5*time.Second)
			defer cancel()
			(&Args{Output: "raw", Over: ended}).writeLogLines(ctx, util.IOStreams{Out: out, ErrOut: out}, logC, nil)
			require.NoError(t, ctx.Err())
			require.Equal(t, tc.want, said(out))
		})
	}
	t.Run("not before then", func(t *testing.T) {
		t.Parallel()
		out, logC := &bytes.Buffer{}, make(chan string, 1)
		logC <- line(-time.Second, "one")
		ctx, cancel := context.WithTimeout(context.Background(), logQuietPeriod+time.Second)
		defer cancel()
		(&Args{Output: "raw", Over: make(chan time.Time)}).writeLogLines(ctx, util.IOStreams{Out: out, ErrOut: out}, logC, nil)
		require.Error(t, ctx.Err(), "a quiet pod is still followed")
		require.Equal(t, "one\n", said(out))
	})
}

// said is what was printed without the time before each line.
func said(out *bytes.Buffer) string {
	return regexp.MustCompile(`(?m)^\S+Z `).ReplaceAllString(out.String(), "")
}
