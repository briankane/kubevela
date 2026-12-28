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

// Package ui is how vela commands ask and answer: prompts in a terminal, plain errors and data in a script. Prompts and
// progress go to stderr, so stdout holds only what the command was asked for.
package ui

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"charm.land/huh/v2"
	"github.com/mattn/go-isatty"
	"golang.org/x/term"

	"github.com/oam-dev/kubevela/pkg/utils/util"
)

// filterFrom is how many options a list has before it can be typed into.
const filterFrom = 8

// listHeight is how many lines a list takes before it scrolls.
const listHeight = 12

// optionWidth is what an option with a note may take, so that it stays on one line of a terminal 80 wide.
const optionWidth = 74

// UI asks and answers for one command.
type UI struct {
	util.IOStreams
	interactive bool
	yes         bool
	accessible  bool
}

// Options are what a person set for every prompt.
type Options struct {
	// NoInput asks nothing, as in a script.
	NoInput bool
	// Yes agrees to every confirmation.
	Yes bool
}

// New is the UI for streams. It is interactive only where both stdin and stderr are terminals.
func New(streams util.IOStreams, o Options) *UI {
	return &UI{
		IOStreams:   streams,
		interactive: !o.NoInput && os.Getenv("CI") == "" && isTerminal(streams.In) && isTerminal(streams.ErrOut),
		yes:         o.Yes,
		accessible:  os.Getenv("ACCESSIBLE") != "" || os.Getenv("TERM") == "dumb",
	}
}

// Answering is a UI where somebody types plain lines into streams.In, for tests of what a command asks. Of the options,
// only Yes applies.
func Answering(streams util.IOStreams, o ...Options) *UI {
	u := &UI{IOStreams: streams, interactive: true, accessible: true}
	for _, set := range o {
		u.yes = u.yes || set.Yes
	}
	return u
}

// typed is the input of plain prompts. It gives a byte at a time, since each of huh's prompts scans it with a buffer of
// its own, which must not hold what the next prompt is to read.
type typed struct {
	io.Reader
	// midLine is set part way through a line, and ended once the input ends with no answer given.
	midLine, ended bool
}

func (r *typed) Read(p []byte) (int, error) {
	if len(p) > 1 {
		p = p[:1]
	}
	n, err := r.Reader.Read(p)
	if n > 0 {
		r.midLine = p[0] != '\n'
	}
	if errors.Is(err, io.EOF) {
		r.ended = r.ended || !r.midLine
		r.midLine = false
	}
	return n, err
}

func isTerminal(stream any) bool {
	f, ok := stream.(*os.File)
	return ok && (isatty.IsTerminal(f.Fd()) || isatty.IsCygwinTerminal(f.Fd()))
}

// width is how wide the terminal is.
func (u *UI) width() int {
	if f, ok := u.ErrOut.(*os.File); ok {
		if w, _, err := term.GetSize(int(f.Fd())); err == nil && w > 0 { //nolint:gosec // file descriptors fit in int
			return w
		}
	}
	return 80
}

// Interactive reports whether there is somebody to ask.
func (u *UI) Interactive() bool { return u.interactive }

// Notef says something about the command that is not its answer.
func (u *UI) Notef(format string, args ...any) {
	_, _ = fmt.Fprintln(u.ErrOut, util.SanitizeTerminalKeepSGR(fmt.Sprintf(format, args...)))
}

// Option is one thing to pick.
type Option struct {
	// Value is what picking it gives.
	Value string
	// Label is what is shown, Value when empty.
	Label string
	// Note is shown after the label, such as a version or a state.
	Note string
}

// options lines the labels up, so the notes read as a column.
func options(of []Option) []huh.Option[string] {
	width := 0
	labels := make([]string, len(of))
	for i, o := range of {
		labels[i] = o.Label
		if labels[i] == "" {
			labels[i] = o.Value
		}
		labels[i] = util.SanitizeTerminalLine(labels[i])
		width = max(width, len([]rune(labels[i])))
	}
	out := make([]huh.Option[string], len(of))
	for i, o := range of {
		label := labels[i]
		if o.Note != "" {
			label += strings.Repeat(" ", width-len([]rune(label))+2) + util.SanitizeTerminalLine(o.Note)
			if r := []rune(label); len(r) > optionWidth && width < optionWidth {
				label = strings.TrimRight(string(r[:optionWidth-1]), " ") + "…"
			}
		}
		out[i] = huh.NewOption(label, o.Value)
	}
	return out
}

// Pick asks for one of the options. what names it, such as "cluster". Without anybody to ask it is an error that says how
// to name it.
func (u *UI) Pick(ctx context.Context, what, usage string, of []Option) (string, error) {
	if !u.interactive {
		return "", Usagef("a %s is required: %s", what, usage)
	}
	if len(of) == 0 {
		return "", fmt.Errorf("there is no %s to pick", what)
	}
	var picked string
	if err := u.runForm(ctx, list(what, of, &picked)); err != nil {
		return "", err
	}
	u.answered(what, picked)
	return picked, nil
}

// list asks for one of the options. A long one opens ready to type into, and since what is typed takes the place of the
// list's own title, the title goes on the group.
func list(title string, of []Option, picked *string) *huh.Form {
	l := huh.NewSelect[string]().Options(options(of)...).Height(min(len(of)+1, listHeight)).Value(picked)
	if len(of) < filterFrom {
		return huh.NewForm(huh.NewGroup(l.Title(titled(title))))
	}
	keys := huh.NewDefaultKeyMap()
	// huh leaves the keys of a list that opens ready to type into as they are for any other.
	keys.Select.Prev.SetEnabled(false)
	keys.Select.Next.SetEnabled(false)
	keys.Select.Filter.SetEnabled(false)
	keys.Select.SetFilter.SetEnabled(true)
	keys.Select.SetFilter.SetHelp("esc", "stop typing")
	// It draws what is typed only for a list with a title of its own.
	return huh.NewForm(huh.NewGroup(l.Title(" ").Filtering(true)).Title(titled(title))).WithKeyMap(keys)
}

// Menu asks which of the options to go on with, leaving nothing on screen. Without anybody to ask it picks none.
func (u *UI) Menu(ctx context.Context, title string, of []Option) (string, error) {
	if !u.interactive || len(of) == 0 {
		return "", nil
	}
	picked := of[0].Value
	err := u.runForm(ctx, list(title, of, &picked))
	return picked, err
}

// answered leaves an answer on screen, where the prompt was.
// terminal is typed from a terminal, whose descriptor a prompt for a secret needs so as not to show what is typed.
type terminal struct {
	*typed
	fd interface{ Fd() uintptr }
}

func (t terminal) Fd() uintptr { return t.fd.Fd() }

func (u *UI) answered(what, answer string) {
	u.Notef("%s: %s", titled(what), util.SanitizeTerminalLine(answer))
}

// Confirm asks before a change. detail says what changes. Without anybody to ask it needs --yes.
func (u *UI) Confirm(ctx context.Context, question, detail string) error {
	if u.yes {
		return nil
	}
	if !u.interactive {
		return Usagef("this needs --yes: %s", question)
	}
	if u.accessible && detail != "" {
		// huh leaves a description out of its plain prompts.
		u.Notef("%s", detail)
	}
	var agreed bool
	if err := u.run(ctx, huh.NewConfirm().Title(util.SanitizeTerminalLine(question)).Description(util.SanitizeTerminal(detail)).
		Affirmative("Yes").Negative("No").Value(&agreed)); err != nil {
		return err
	}
	if !agreed {
		return ErrCancelled
	}
	return nil
}

// Ask asks a question that decides what is asked next. It agrees to nothing, so --yes does not answer it, and without
// anybody to ask the answer is no.
func (u *UI) Ask(ctx context.Context, question string) (bool, error) {
	if !u.interactive {
		return false, nil
	}
	var yes bool
	err := u.run(ctx, huh.NewConfirm().Title(util.SanitizeTerminalLine(question)).Affirmative("Yes").Negative("No").Value(&yes))
	return yes && err == nil, err
}

func (u *UI) run(ctx context.Context, fields ...huh.Field) error {
	return u.runForm(ctx, huh.NewForm(huh.NewGroup(fields...)))
}

func (u *UI) runForm(ctx context.Context, form *huh.Form) error {
	form = form.WithInput(u.In).WithOutput(u.ErrOut).WithTheme(huh.ThemeFunc(huh.ThemeBase16))
	var err error
	if u.accessible {
		err = runPlain(ctx, form, &typed{Reader: u.In})
	} else {
		err = form.RunWithContext(ctx)
	}
	if errors.Is(err, huh.ErrUserAborted) || errors.Is(err, io.EOF) {
		return ErrCancelled
	}
	return err
}

// runPlain runs a form as plain prompts. Input that ends before an answer is io.EOF, where huh's list panics and its
// other prompts take their defaults.
func runPlain(ctx context.Context, form *huh.Form, in *typed) (err error) {
	defer func() {
		if !in.ended {
			return
		}
		_ = recover()
		err = io.EOF
	}()
	var from io.Reader = in
	if fd, ok := in.Reader.(interface{ Fd() uintptr }); ok {
		from = terminal{in, fd}
	}
	return form.WithInput(from).WithAccessible(true).RunWithContext(ctx)
}

func titled(what string) string {
	what = util.SanitizeTerminalLine(what)
	if what == "" {
		return ""
	}
	return strings.ToUpper(what[:1]) + what[1:]
}
