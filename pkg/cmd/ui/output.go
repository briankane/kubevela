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
	"encoding/json"
	"fmt"
	"strings"
	"text/tabwriter"

	"sigs.k8s.io/yaml"

	"github.com/oam-dev/kubevela/pkg/utils/util"
)

// The formats every list and show takes.
const (
	FormatTable = "table"
	FormatJSON  = "json"
	FormatYAML  = "yaml"
)

// Table is an answer as rows.
type Table struct {
	// Columns head the table; one with none has no heading.
	Columns []string
	Rows    [][]string
	// Empty is said, on stderr, where there are no rows.
	Empty string
}

// Print answers with data in format, or with the table.
func (u *UI) Print(format string, data any, table Table) error {
	switch format {
	case FormatJSON:
		e := json.NewEncoder(u.Out)
		e.SetIndent("", "  ")
		return e.Encode(data)
	case FormatYAML:
		b, err := yaml.Marshal(data)
		if err != nil {
			return err
		}
		_, err = u.Out.Write(b)
		return err
	case FormatTable, "":
	default:
		return Usagef("-o %s is not one of table, json, yaml", format)
	}
	if len(table.Rows) == 0 {
		if table.Empty != "" {
			u.Notef("%s", table.Empty)
		}
		return nil
	}
	w := tabwriter.NewWriter(u.Out, 0, 4, 3, ' ', 0)
	rows := table.Rows
	if len(table.Columns) > 0 {
		rows = append([][]string{table.Columns}, rows...)
	}
	for _, row := range rows {
		cells := make([]string, len(row))
		for i, c := range row {
			if cells[i] = util.SanitizeTerminalLine(c); cells[i] == "" {
				cells[i] = "-"
			}
		}
		if _, err := fmt.Fprintln(w, strings.Join(cells, "\t")); err != nil {
			return err
		}
	}
	return w.Flush()
}

// Arg is one flag or argument of a command to run again.
type Arg struct {
	// Flag is the flag, such as --set, or empty for an argument.
	Flag  string
	Value string
	// Secret keeps the value out. For --set, Value is then only the parameter's name.
	Secret bool
}

// Repeat says how to do the same again without being asked. It says nothing in a script.
func (u *UI) Repeat(command string, args ...Arg) {
	if !u.interactive {
		return
	}
	u.Notef("To do this again:\n  %s", Command(command, args...))
}

// Command is a command line to copy, with command and args, each quoted where a shell needs it.
func Command(command string, args ...Arg) string {
	var b strings.Builder
	b.WriteString(command)
	for _, a := range args {
		if a.Flag != "" {
			b.WriteString(" " + a.Flag)
		}
		switch {
		case a.Secret && a.Flag == "--set":
			b.WriteString(" " + quote(a.Value) + "=...")
		case a.Secret:
			b.WriteString(" ...")
		case a.Value != "" || a.Flag == "":
			b.WriteString(" " + quote(a.Value))
		}
	}
	return b.String()
}

const unquoted = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_./:=@,+%"

// quote writes s so a shell reads it back as one word.
func quote(s string) string {
	if s != "" && strings.Trim(s, unquoted) == "" {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
