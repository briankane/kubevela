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
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/spf13/cobra"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/util/wait"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/yaml"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/apptemplate"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

// NewTemplateCommandGroup is vela template.
func NewTemplateCommandGroup(f clientFactory, order string, streams util.IOStreams) *cobra.Command {
	cmd := &cobra.Command{
		Use:         "template",
		Short:       "Check and publish Application templates.",
		Long:        "Work with Application templates: ready-made Applications, each a folder of files, that projects install with a few parameters.",
		Annotations: map[string]string{types.TagCommandOrder: order, types.TagCommandType: types.TypeExtension},
	}
	cmd.AddCommand(newTemplateLintCommand(streams), newTemplatePackageCommand(streams), newTemplatePublishCommand(f, streams))
	return cmd
}

func newTemplateLintCommand(streams util.IOStreams) *cobra.Command {
	return &cobra.Command{
		Use:     "lint <folder>",
		Short:   "Check a template's folder and render it with its defaults. Needs no cluster.",
		Example: "  vela template lint ./redis",
		Args:    cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			t, err := lintTemplate(args[0], streams.ErrOut)
			if err != nil {
				return err
			}
			streams.Infof("%s %s is ready to publish\n", t.Name, t.Annotations[v1alpha1.AnnotationTemplateVersion])
			return nil
		},
	}
}

func newTemplatePackageCommand(streams util.IOStreams) *cobra.Command {
	return &cobra.Command{
		Use:     "package <folder>",
		Short:   "Write the ApplicationTemplate a folder publishes, as YAML.",
		Example: "  vela template package ./redis > redis.yaml",
		Args:    cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			t, err := lintTemplate(args[0], streams.ErrOut)
			if err != nil {
				return err
			}
			out, err := yaml.Marshal(map[string]any{"apiVersion": t.APIVersion, "kind": t.Kind, "spec": t.Spec,
				"metadata": map[string]any{"name": t.Name, "namespace": t.Namespace, "annotations": t.Annotations}})
			if err != nil {
				return err
			}
			streams.Info(string(out))
			return nil
		},
	}
}

func newTemplatePublishCommand(f clientFactory, streams util.IOStreams) *cobra.Command {
	var timeout time.Duration
	cmd := &cobra.Command{
		Use:   "publish <folder>",
		Short: "Publish a template to the hub.",
		Long: "Publish a version of a template to the hub, once what it requires is there. A version never changes: " +
			"publishing it again with other content is refused.",
		Example: "  vela template publish ./redis",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			t, err := lintTemplate(args[0], streams.ErrOut)
			if err != nil {
				return err
			}
			rev, err := publishTemplate(cmd.Context(), f.Client(), t, timeout)
			if err != nil {
				return err
			}
			streams.Infof("Published %s %s\n", t.Name, rev.Spec.Version)
			if len(rev.Spec.Definitions) > 0 {
				streams.Infof("\nWhoever may install it uses these through it, with no grant on them:\n")
			}
			for _, d := range rev.Spec.Definitions {
				streams.Infof("  %-13s %s\n", d.Kind, d.Type)
			}
			return nil
		},
	}
	cmd.Flags().DurationVar(&timeout, "timeout", 30*time.Second, "How long to wait for the hub to publish it.")
	return cmd
}

// lintTemplate loads a template's folder and renders its defaults, writing what is worth fixing to warn.
func lintTemplate(dir string, warn io.Writer) (*v1alpha1.ApplicationTemplate, error) {
	t, err := apptemplate.Load(dir)
	if err != nil {
		return nil, err
	}
	switch _, err := apptemplate.Render(t.Spec, apptemplate.Install{Name: t.Name}); {
	case errors.Is(err, apptemplate.ErrParameters):
		_, _ = fmt.Fprintf(warn, "warning: not rendered, as its defaults are not enough: %v\n", err)
	case err != nil:
		return nil, err
	}
	for _, d := range t.Spec.Requires.Definitions {
		if d.Version == "" {
			_, _ = fmt.Fprintf(warn, "warning: requires any version of %s %s, so only rendering it on a hub can say whether it fits\n", d.Kind, d.Name)
		}
	}
	if t.Spec.Files["README.md"] == "" {
		_, _ = fmt.Fprintln(warn, "warning: it has no README.md, which is what people read before installing it")
	}
	return t, nil
}

// publishSettle is how long the hub is given to answer for the version just applied.
const publishSettle = 2 * time.Second

// publishTemplate applies t and waits for the hub to publish it, or to say why not.
func publishTemplate(ctx context.Context, cli client.Client, t *v1alpha1.ApplicationTemplate, timeout time.Duration) (*v1alpha1.ApplicationTemplateRevision, error) {
	key, version := client.ObjectKeyFromObject(t), t.Annotations[v1alpha1.AnnotationTemplateVersion]
	name := tenancy.RevisionName(t.Name, version)
	rev := &v1alpha1.ApplicationTemplateRevision{}
	err := cli.Get(ctx, client.ObjectKey{Namespace: t.Namespace, Name: name}, rev)
	switch {
	case meta.IsNoMatchError(err):
		return nil, errors.New("this hub has no Application templates: install their CRDs and turn on the EnableApplicationTemplates feature gate")
	case err == nil && rev.Spec.Hash == tenancy.SpecHash(t.Spec):
		return rev, nil
	case err == nil:
		return nil, fmt.Errorf("version %s of %s is published with other content: a change needs a new version", version, t.Name)
	case !kerrors.IsNotFound(err):
		return nil, err
	}
	live := &v1alpha1.ApplicationTemplate{}
	switch err := cli.Get(ctx, key, live); {
	case kerrors.IsNotFound(err):
		live = t.DeepCopy()
		if err := cli.Create(ctx, live); err != nil {
			return nil, err
		}
	case err != nil:
		return nil, err
	default:
		if live.Annotations == nil {
			live.Annotations = map[string]string{}
		}
		live.Annotations[v1alpha1.AnnotationTemplateVersion] = version
		live.Spec = t.Spec
		if err := cli.Update(ctx, live); err != nil {
			return nil, err
		}
	}
	applied := time.Now()
	why, answered := "nothing on the hub has looked at it: is the EnableApplicationTemplates feature gate on?", false
	err = wait.PollUntilContextTimeout(ctx, 500*time.Millisecond, timeout, true, func(ctx context.Context) (bool, error) {
		if err := cli.Get(ctx, client.ObjectKey{Namespace: t.Namespace, Name: name}, rev); err == nil || !kerrors.IsNotFound(err) {
			return err == nil, err
		}
		if err := cli.Get(ctx, key, live); err != nil {
			return false, err
		}
		if c := meta.FindStatusCondition(live.Status.Conditions, "Published"); c != nil && c.ObservedGeneration == live.Generation && c.Status == "False" {
			// A new version of the same content leaves the generation as it was, so an answer this soon may be about the last one.
			why, answered = c.Message, time.Since(applied) > publishSettle
		}
		return answered, nil
	})
	// The client gives up a little before the deadline, with an error of its own.
	if answered || err != nil && time.Since(applied) > timeout-2*time.Second {
		return nil, fmt.Errorf("%s %s is not published: %s", t.Name, version, why)
	}
	return rev, err
}
