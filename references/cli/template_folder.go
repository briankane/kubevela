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
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	"k8s.io/apimachinery/pkg/util/validation"

	"github.com/oam-dev/kubevela/pkg/apptemplate"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/utils"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

// firstTemplate is the folder init writes, by file, with NAME for the template's name.
var firstTemplate = map[string]string{
	apptemplate.MetadataFile: `name: NAME
version: 0.1.0
title: NAME
description: A web service
category: web
# Every definition the template uses. Give one a version range, such as ">=1.2 <2", if it has versions.
requires:
  definitions:
    - {kind: component, name: webservice}
    - {kind: trait, name: scaler}
`,
	"parameter.cue": `// What can be set when it is installed. The comments make its form.
parameter: {
	// +usage=The image to run
	image: *"nginx:1.27" | string
	// +usage=The port it listens on
	port: *80 | int & >0 & <65536
	// +usage=How many copies to run
	// +ui:advanced
	replicas: *1 | int & >0
}
`,
	"template.cue": `// The Application an install makes.
output: components: [{
	// Named after the install, so that two in one namespace don't clash.
	name: context.install.name
	type: "webservice"
	properties: {
		image: parameter.image
		ports: [{port: parameter.port, expose: true}]
	}
	traits: [{type: "scaler", properties: replicas: parameter.replicas}]
}]
`,
	"NAME_test.cue": `import "vela/test"

"its defaults": test.#TemplateRender & {
	expect: components: test: properties: image: "nginx:1.27"
}

"more copies": test.#TemplateRender & {
	context: install: name: "shop"
	parameter: replicas: 3
	expect: components: shop: traits: [{type: "scaler", properties: replicas: 3}]
}

"a port that is not one": test.#TemplateRender & {
	parameter: port: 70000
	expect: error: =~"parameter.port"
}
`,
	"README.md": `# NAME

What it runs, who it is for, and what to know before installing it.
`,
}

func newTemplateInitCommand(streams util.IOStreams) *cobra.Command {
	var name string
	cmd := &cobra.Command{
		Use:     "init <folder>",
		Short:   "Start a template: a folder that can be published as it is. Needs no cluster.",
		Example: "  vela template init ./shop",
		Args:    templateArgs(cobra.ExactArgs(1)),
		RunE: templateRun(streams, nil, func(_ *cobra.Command, args []string, u *ui.UI) error {
			dir := args[0]
			if name == "" {
				abs, err := filepath.Abs(dir)
				if err != nil {
					return err
				}
				name = filepath.Base(abs)
			}
			if errs := validation.IsDNS1123Label(name); len(errs) > 0 {
				return ui.Usagef("%q can't be a template's name, so give it a --name: %s", name, strings.Join(errs, ", "))
			}
			if err := initTemplate(dir, name); err != nil {
				return err
			}
			u.Notef("Wrote template %s to %s. Next:", name, dir)
			for _, c := range []string{"lint", "test", "publish"} {
				u.Notef("  vela template %s %s", c, dir)
			}
			return nil
		}),
	}
	cmd.Flags().StringVar(&name, "name", "", "What to call the template. The folder's name unless given.")
	return cmd
}

// initTemplate writes firstTemplate to dir, which has nothing in it yet.
func initTemplate(dir, name string) error {
	switch entries, err := os.ReadDir(dir); {
	case errors.Is(err, os.ErrNotExist):
	case err != nil:
		return err
	case len(entries) > 0:
		return fmt.Errorf("%s has files in it: give a new folder", dir)
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	for file, content := range firstTemplate {
		file, content = strings.ReplaceAll(file, "NAME", name), strings.ReplaceAll(content, "NAME", name)
		if err := os.WriteFile(filepath.Join(dir, file), []byte(content), 0o600); err != nil {
			return err
		}
	}
	return nil
}

func newTemplateTestCommand(streams util.IOStreams) *cobra.Command {
	var format, labels string
	var verbose bool
	var focus []string
	cmd := &cobra.Command{
		Use:   "test [folder]",
		Short: "Run a template's tests. Needs no cluster.",
		Long: "Run the *_test.cue files in a template's folder, the current one unless given. A case is declared with " +
			"test.#TemplateRender from \"vela/test\", and compares what the template makes of its parameters with what it expects. " +
			"vela def test runs the same cases, and says more of how they are written.",
		Example: `  vela template test ./shop
  vela template test ./shop --focus "more copies" -v`,
		Args: templateArgs(cobra.MaximumNArgs(1)),
		RunE: templateRun(streams, &format, func(cmd *cobra.Command, args []string, u *ui.UI) error {
			dir := "."
			if len(args) > 0 {
				dir = args[0]
			}
			if format == ui.FormatTable {
				return testTemplate(cmd.Context(), dir, streams.Out, map[string][]string{
					"focus": focus, "label-filter": {labels}, "verbose": {fmt.Sprint(verbose)}})
			}
			var out bytes.Buffer
			failed := testTemplate(cmd.Context(), dir, &out, map[string][]string{"focus": focus, "label-filter": {labels}, "json": {"true"}})
			if out.Len() == 0 {
				return failed
			}
			var results []defTestResult
			if err := json.Unmarshal(out.Bytes(), &results); err != nil {
				return err
			}
			if err := u.Print(format, results, ui.Table{}); err != nil {
				return err
			}
			return failed
		}),
	}
	addTemplateOutputFlag(cmd, &format)
	cmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "List the cases that pass too.")
	cmd.Flags().StringArrayVar(&focus, "focus", nil, "Run only the cases whose name matches this regular expression. Repeatable.")
	cmd.Flags().StringVar(&labels, "label-filter", "", "Run only the cases whose labels match, such as 'smoke && !slow'.")
	return cmd
}

// testTemplate runs the tests in a template's folder as vela def test does, with its flags.
func testTemplate(ctx context.Context, dir string, out io.Writer, flags map[string][]string) error {
	if _, err := os.Stat(filepath.Join(dir, apptemplate.MetadataFile)); err != nil {
		return fmt.Errorf("%s is not a template's folder: %w", dir, err)
	}
	run := NewDefinitionTestCommand()
	run.SetContext(ctx)
	run.SetOut(out)
	for name, values := range flags {
		for _, v := range values {
			if err := run.Flags().Set(name, v); err != nil {
				return err
			}
		}
	}
	return run.RunE(run, []string{dir})
}

// passesItsTests runs the tests of a template's folder, if it has any, and writes to out only when one fails.
func passesItsTests(ctx context.Context, dir string, out io.Writer) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(entries, func(e os.DirEntry) bool { return !e.IsDir() && utils.IsCUETestFile(e.Name()) }) {
		return nil
	}
	var said bytes.Buffer
	if err := testTemplate(ctx, dir, &said, nil); err != nil {
		_, _ = out.Write(said.Bytes())
		return err
	}
	return nil
}
