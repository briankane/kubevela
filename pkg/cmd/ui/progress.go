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

package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"charm.land/lipgloss/v2"

	"github.com/oam-dev/kubevela/pkg/utils/util"
)

// Mark is how a line of progress stands.
type Mark string

// The marks.
const (
	MarkWaiting Mark = "waiting"
	MarkRunning Mark = "running"
	MarkDone    Mark = "done"
	MarkFailed  Mark = "failed"
)

var marks = map[Mark]struct{ sign, colour string }{
	MarkWaiting: {"·", "8"},
	MarkRunning: {"~", "4"},
	MarkDone:    {"✓", "2"},
	MarkFailed:  {"✗", "1"},
}

// Line is one thing being waited for.
type Line struct {
	Name  string
	Mark  Mark
	State string
	Note  string
}

func (l Line) text() string {
	t := l.Name + " " + l.State
	if l.Note != "" {
		t += ": " + l.Note
	}
	return util.SanitizeTerminalLine(t)
}

// Watch shows what read gives until it says it is over. In a terminal the lines are redrawn in place; elsewhere each change
// is a line of its own. Leaving it does not stop what is watched.
func (u *UI) Watch(ctx context.Context, every time.Duration, read func(context.Context) (lines []Line, over bool, err error)) error {
	tick := time.NewTicker(every)
	defer tick.Stop()
	drawn, said := 0, map[string]string{}
	for {
		lines, over, err := read(ctx)
		if err != nil {
			return err
		}
		if u.interactive && !u.accessible {
			drawn = u.redraw(lines, drawn)
		} else {
			for _, l := range lines {
				if t := l.text(); said[l.Name] != t {
					said[l.Name] = t
					_, _ = fmt.Fprintln(u.ErrOut, t)
				}
			}
		}
		if over {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-tick.C:
		}
	}
}

// redraw draws lines over the ones drawn last, and gives back how many there are now.
func (u *UI) redraw(lines []Line, drawn int) int {
	name := 0
	for _, l := range lines {
		name = max(name, lipgloss.Width(util.SanitizeTerminalLine(l.Name)))
	}
	var b strings.Builder
	if drawn > 0 {
		fmt.Fprintf(&b, "\x1b[%dA", drawn)
	}
	b.WriteString("\x1b[J")
	width := u.width()
	for _, l := range lines {
		m := marks[l.Mark]
		label := util.SanitizeTerminalLine(l.Name)
		rest := util.SanitizeTerminalLine(strings.TrimSpace(l.State + "  " + l.Note))
		row := lipgloss.NewStyle().Foreground(lipgloss.Color(m.colour)).Render(m.sign) + " " + label +
			strings.Repeat(" ", name-lipgloss.Width(label)+2) + rest
		// A line that wraps would throw off how many there are to draw over.
		b.WriteString(lipgloss.NewStyle().MaxWidth(width).Render(row) + "\n")
	}
	_, _ = lipgloss.Fprint(u.ErrOut, b.String())
	return len(lines)
}
