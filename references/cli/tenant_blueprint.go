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
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	"sigs.k8s.io/yaml"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	velacmd "github.com/oam-dev/kubevela/pkg/cmd"
	"github.com/oam-dev/kubevela/pkg/controller/tenancy"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

// ErrBlueprintProblems is a check that found something that would stop a plane, so vela exits 1 after printing it.
var ErrBlueprintProblems = errors.New("the blueprint has problems")

func newTenantBlueprintCommand(f velacmd.Factory, streams util.IOStreams) *cobra.Command {
	cmd := &cobra.Command{Use: "blueprint", Short: "Work with what the Platform sets up for each Tenant."}
	cmd.AddCommand(newBlueprintUseCommand(f, streams), newBlueprintCheckCommand(f, streams))
	return cmd
}

func newBlueprintCheckCommand(f clientFactory, streams util.IOStreams) *cobra.Command {
	var tenants, files []string
	var namespace, revision string
	var jsonOut bool
	cmd := &cobra.Command{
		Use:   "check [<name>]",
		Short: "Say what would go wrong if Tenants followed a blueprint. Changes nothing.",
		Long: "Render a blueprint for each Tenant, in every place it would be set up, and say what would go wrong: planes that make the same object, " +
			"values that do not fit, objects that are there already, and quotas that would refuse pods. Changes nothing.",
		Example: `  # The newest version, for the Tenants that follow it
  vela tenant blueprint check standard-team
  # For a Tenant that does not follow it yet
  vela tenant blueprint check standard-team --tenant payments
  # Before publishing: a blueprint, and any planes it needs, from files
  vela tenant blueprint check -f blueprint.yaml -f quotas.yaml --tenant payments`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			o := tenancy.CheckOptions{Ref: v1alpha1.BlueprintRef{Namespace: namespace, Revision: revision}, Tenants: tenants}
			if len(args) == 1 {
				o.Ref.Name = args[0]
			}
			for _, file := range files {
				if err := readBlueprints(file, o.Ref.Name, &o); err != nil {
					return err
				}
			}
			switch {
			case o.Blueprint != nil && revision != "":
				return fmt.Errorf("--revision is of a published blueprint, and %s is in a file", o.Blueprint.Name)
			case o.Blueprint == nil && o.Ref.Name == "":
				return fmt.Errorf("name a blueprint, or give a file with one")
			}
			r, err := tenancy.CheckBlueprint(cmd.Context(), f.Client(), o)
			if err != nil {
				return err
			}
			if jsonOut {
				b, err := json.Marshal(r)
				if err != nil {
					return err
				}
				streams.Info(string(b))
			} else {
				printReport(streams.Out, r)
			}
			if r.Problems() > 0 {
				return ErrBlueprintProblems
			}
			return nil
		},
	}
	cmd.Flags().StringSliceVar(&tenants, "tenant", nil, "Check it for these Tenants, as if they followed it. With none, for those that do.")
	cmd.Flags().StringArrayVarP(&files, "file", "f", nil, "A file with a TenantBlueprint, TenantPlanes, or both, checked as if published; - for stdin.")
	cmd.Flags().StringVarP(&namespace, "namespace", "n", "vela-system", "The namespace the blueprint lives in.")
	cmd.Flags().StringVar(&revision, "revision", "", "A published revision, in place of the newest.")
	cmd.Flags().BoolVar(&jsonOut, "json", false, "Print JSON.")
	return cmd
}

// readBlueprints adds file's planes, and its blueprint: the one called name, or the only one.
func readBlueprints(file, name string, o *tenancy.CheckOptions) error {
	raw, err := []byte(nil), error(nil)
	if file == "-" {
		raw, err = io.ReadAll(os.Stdin)
	} else {
		raw, err = os.ReadFile(file) // #nosec G304 -- the file the person names
	}
	if err != nil {
		return err
	}
	for _, doc := range strings.Split("\n"+string(raw), "\n---") {
		var kind struct {
			Kind string `json:"kind"`
		}
		if err := yaml.Unmarshal([]byte(doc), &kind); err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}
		switch kind.Kind {
		case "TenantPlane":
			p := &v1alpha1.TenantPlane{}
			if err := yaml.UnmarshalStrict([]byte(doc), p); err != nil {
				return fmt.Errorf("%s: %w", file, err)
			}
			o.Planes = append(o.Planes, p)
		case "TenantBlueprint":
			b := &v1alpha1.TenantBlueprint{}
			if err := yaml.UnmarshalStrict([]byte(doc), b); err != nil {
				return fmt.Errorf("%s: %w", file, err)
			}
			if name != "" && b.Name != name {
				continue
			}
			if o.Blueprint != nil {
				return fmt.Errorf("the files have more than one blueprint, %s and %s: name the one to check", o.Blueprint.Name, b.Name)
			}
			o.Blueprint = b
		}
	}
	return nil
}

func printReport(w io.Writer, r *tenancy.Report) {
	tenant := ""
	for _, problems := range []bool{true, false} {
		title := "Warnings"
		if problems {
			title = "Problems"
		}
		if !slices.ContainsFunc(r.Findings, func(x tenancy.Finding) bool { return x.Problem == problems }) {
			continue
		}
		fmt.Fprintf(w, "%s\n", title)
		tenant = ""
		for _, x := range r.Findings {
			if x.Problem != problems {
				continue
			}
			if x.Tenant == "" {
				fmt.Fprintf(w, "  %s\n", x.Message)
				continue
			}
			if x.Tenant != tenant {
				tenant = x.Tenant
				fmt.Fprintf(w, "  %s\n", tenant)
			}
			line := x.Message
			if x.Plane != "" {
				line = x.Plane + ": " + line
			}
			fmt.Fprintf(w, "    %s%s\n", line, where(x.Places))
		}
	}
	warnings := len(r.Findings) - r.Problems()
	fmt.Fprintf(w, "%s: %s in %s for %s. %s, %s.\n", r.Blueprint, count(r.Planes, "plane"), count(r.Places, "place"), count(len(r.Tenants), "Tenant"),
		count(r.Problems(), "problem"), count(warnings, "warning"))
}

// where names the first places a finding is so in.
func where(places []string) string {
	const most = 3
	switch {
	case len(places) == 0:
		return ""
	case len(places) > most:
		return fmt.Sprintf(" (%s and %d more)", strings.Join(places[:most], ", "), len(places)-most)
	}
	return " (" + strings.Join(places, ", ") + ")"
}

func count(n int, of string) string {
	if n == 1 {
		return "1 " + of
	}
	return fmt.Sprintf("%d %ss", n, of)
}
