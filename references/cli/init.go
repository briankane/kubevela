/*
Copyright 2021 The KubeVela Authors.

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
	"fmt"
	"os"
	"time"

	"github.com/pkg/errors"
	"github.com/spf13/cobra"
	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/yaml"

	commontypes "github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/access/assume"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/appedit"
	"github.com/oam-dev/kubevela/pkg/schema/form"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	cmdutil "github.com/oam-dev/kubevela/pkg/utils/util"
)

// initFile is where an application that vela init makes is written.
const initFile = "vela.yaml"

// initFlags are what vela init takes besides the flags of any command that writes an Application.
type initFlags struct {
	partFlags
	component  string
	renderOnly bool
	wait       bool
	timeout    time.Duration
}

// NewInitCommand creates `init` command
func NewInitCommand(c common.Args, order string, streams cmdutil.IOStreams) *cobra.Command {
	cmd := &cobra.Command{Use: "init", Short: "Create an application.",
		Long: "Create an application with one component. In a terminal it asks for what is left out, with the form of the component's type, " +
			"and keeps the application in " + initFile + " too, if there is none in this folder.",
		Example: "vela init\nvela init shop --type webservice --set image=ghcr.io/acme/shop:1.4.0 --yes\nvela init shop --type webservice --render-only",
		Annotations: map[string]string{
			types.TagCommandOrder: order,
			types.TagCommandType:  types.TypeStart,
		},
	}
	f := &initFlags{}
	cmd.Flags().StringVar(&f.typ, "type", "", "the type of its component, such as webservice")
	cmd.Flags().StringVar(&f.component, "component", "", "the name of its component, if not that of the application")
	cmd.Flags().BoolVar(&f.renderOnly, "render-only", false, "write "+initFile+" in this folder, and do not deploy")
	cmd.Flags().BoolVarP(&f.wait, "wait", "w", false, "wait until it is deployed, which a terminal does unless this is false")
	cmd.Flags().DurationVar(&f.timeout, "timeout", 5*time.Minute, "how long to wait")
	f.values.AddTo(cmd.Flags())
	onApp(cmd, c, streams, nil, func(ctx context.Context, r *appEditor) error { return r.initApp(ctx, f) }, f.needsType(cmd),
		func(bool) error { return notEmpty(cmd, "component")(nil) })
	cmd.SetOut(streams.Out)
	return cmd
}

func (r *appEditor) initApp(ctx context.Context, f *initFlags) error {
	r.values = &f.values
	if err := r.connect(); err != nil {
		return err
	}
	if !f.renderOnly {
		if err := r.may(ctx, appNeed("get", r.ns, ""), appNeed("create", r.ns, "")); err != nil {
			return err
		}
	}
	name, err := r.newName(ctx, 0, func(name string) error {
		if err := appedit.CheckName(name); err != nil || f.renderOnly {
			return err
		}
		err := r.hub.Get(ctx, client.ObjectKey{Namespace: r.ns, Name: name}, &v1beta1.Application{})
		if err == nil {
			return errors.Errorf("there is an application %s in %s already: vela component add %s adds to it", name, r.ns, name)
		}
		return notPermitted(client.IgnoreNotFound(err))
	})
	if err != nil {
		return err
	}
	r.app = &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: r.ns, Name: name}}
	r.app.SetGroupVersionKind(v1beta1.ApplicationKindVersionKind)
	if r.publish != "" {
		oam.SetPublishVersion(r.app, r.publish)
	}
	component := f.component
	if component == "" {
		component = name
	}
	if err := appedit.AddComponent(&v1beta1.ApplicationSpec{}, commontypes.ApplicationComponent{Name: component}); err != nil {
		return ui.Exit(ui.CodeUsage, "%w", err)
	}
	typ, err := r.pickType(ctx, partComponent, f.typ)
	if err != nil {
		return err
	}
	if err := r.checkUsable(ctx, partComponent, typ); err != nil {
		return err
	}
	properties, err := r.fill(ctx, partComponent, typ, form.ModeNew, nil)
	if err != nil {
		return err
	}
	r.app.Spec.Components = []commontypes.ApplicationComponent{{Name: component, Type: typ, Properties: properties}}

	if f.renderOnly {
		if err := r.writeFile(ctx, true); err != nil {
			return err
		}
		r.Notef("To deploy it: vela up -f %s -n %s", initFile, r.ns)
		r.sayAgain()
		return nil
	}
	written := r.app.DeepCopy()
	if err := r.create(ctx); err != nil {
		return err
	}
	_, _ = fmt.Fprintf(r.Out, "Application %s is created in %s.\n", name, r.ns)
	if r.Interactive() {
		r.app = written
		if err := r.writeFile(ctx, false); err != nil {
			r.Notef("It is not in %s: %s", initFile, err)
		}
	}
	at := name + " -n " + r.ns
	r.Notef("To add to it: vela component add %s, or vela trait add %s", at, at)
	r.sayAgain()
	if f.wait || r.Interactive() && !r.cmd.Flags().Changed("wait") {
		return r.follow(ctx, f.timeout)
	}
	r.Notef("To see how it goes: vela status %s", at)
	return nil
}

// create makes the Application, and its namespace where there is none, once the person agrees.
func (r *appEditor) create(ctx context.Context) error {
	question := fmt.Sprintf("Create application %s in %s? It deploys at once.", r.app.Name, r.ns)
	// Whoever may not read namespaces is told by the hub if this one is not there.
	bare := kerrors.IsNotFound(r.hub.Get(ctx, client.ObjectKey{Name: r.ns}, &corev1.Namespace{}))
	if bare {
		question = fmt.Sprintf("Create application %s in %s, a new namespace? It deploys at once.", r.app.Name, r.ns)
	} else if err := r.make(ctx, r.app.DeepCopy(), client.DryRunAll); err != nil {
		return err
	}
	if err := r.Confirm(ctx, question, ""); err != nil {
		return err
	}
	if bare {
		err := r.hub.Create(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: r.ns}})
		if kerrors.IsForbidden(err) {
			return ui.Exit(ui.CodeNotPermitted, "there is no namespace %s, and you may not create it", r.ns)
		}
		if err != nil && !kerrors.IsAlreadyExists(err) {
			return err
		}
	}
	return r.make(ctx, r.app)
}

func (r *appEditor) make(ctx context.Context, app *v1beta1.Application, opts ...client.CreateOption) error {
	err := r.hub.Create(ctx, app, opts...)
	if kerrors.IsForbidden(err) {
		return r.notEnough(ctx, []assume.Need{appNeed("create", r.ns, app.Name)}, err)
	}
	return err
}

// writeFile writes the Application to initFile. One that is there already is replaced if asked is set and the person agrees,
// and is otherwise left.
func (r *appEditor) writeFile(ctx context.Context, asked bool) error {
	about := map[string]any{"name": r.app.Name, "namespace": r.app.Namespace}
	if len(r.app.Annotations) > 0 {
		about["annotations"] = r.app.Annotations
	}
	out, err := yaml.Marshal(map[string]any{"apiVersion": r.app.APIVersion, "kind": r.app.Kind, "metadata": about, "spec": r.app.Spec})
	if err != nil {
		return err
	}
	was, err := os.ReadFile(initFile)
	switch {
	case err == nil && bytes.Equal(was, out):
		return nil
	case err == nil && !asked:
		r.Notef("There is a %s here already, which is left as it is.", initFile)
		return nil
	case err == nil:
		if err := r.Confirm(ctx, "Replace "+initFile+", which is here already?", ""); err != nil {
			return err
		}
	case !os.IsNotExist(err):
		return err
	}
	if err := os.WriteFile(initFile, out, 0600); err != nil {
		return err
	}
	r.Notef("It is written to %s.", initFile)
	return nil
}

// follow waits until the Application is deployed, and shows how it is.
func (r *appEditor) follow(ctx context.Context, timeout time.Duration) error {
	streams := cmdutil.IOStreams{In: r.In, Out: r.Out, ErrOut: r.ErrOut}
	status, err := printTrackingDeployStatus(r.from, streams, r.app.Name, r.ns, timeout)
	if err != nil {
		return err
	}
	if status != appDeployedHealthy {
		return ui.Exit(ui.CodeFailed, "application %s is created, and is not deployed yet", r.app.Name)
	}
	return printAppStatus(ctx, r.hub, streams, r.app.Name, r.ns, r.cmd, r.from, false)
}
