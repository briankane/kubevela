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
	"fmt"

	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/types"
	cmdutil "github.com/oam-dev/kubevela/pkg/utils/util"
	"github.com/oam-dev/kubevela/pkg/workflow/providers/multicluster"
)

// printLeaving prints the components of app that a cluster has until an Operation lets them go.
func printLeaving(ioStreams cmdutil.IOStreams, app *v1beta1.Application) {
	if len(app.Status.Leaving) == 0 {
		return
	}
	ioStreams.Infof("Leaving:\n\n")
	for _, l := range app.Status.Leaving {
		name := l.Component
		if l.Part != "" {
			name = l.Part
		}
		ioStreams.Infof("  - Name: %s\n", tl(name))
		ioStreams.Infof("    Type: %s\n", tl(l.Type))
		where := l.Cluster
		if l.Namespace != "" {
			where += "/" + l.Namespace
		}
		ioStreams.Infof("    Still In: %s\n", tl(where))
		ioStreams.Infof("    State: %s\n", tl(string(l.State)))
		if l.Message != "" {
			ioStreams.Infof("    Message: %s\n", tb(l.Message))
		}
		if l.Operation == "" {
			continue
		}
		on := fmt.Sprintf("%s -n %s", tl(l.Operation), tl(app.Namespace))
		ioStreams.Infof("    To see how it goes: vela operation status %s\n", on)
		if l.State == common.LeavingFailed {
			ioStreams.Infof("    To run it again: vela operation restart %s\n", on)
			ioStreams.Infof("    To go on without it: vela operation skip %s\n", on)
		}
	}
	ioStreams.Infof("\n")
}

// writeLeaversNotice says what applying app would take out of a cluster, and what runs first.
func writeLeaversNotice(ctx context.Context, cli client.Client, namespace string, app *v1beta1.Application, buff *bytes.Buffer) {
	was := &v1beta1.Application{}
	err := cli.Get(ctx, client.ObjectKey{Namespace: namespace, Name: app.Name}, was)
	if kerrors.IsNotFound(err) || kerrors.IsForbidden(err) {
		return
	}
	var leavers []multicluster.Leaver
	if err == nil {
		leavers, err = multicluster.Leavers(ctx, cli, was, app)
	}
	if err != nil {
		fmt.Fprintf(buff, "# What this would take out of a cluster is not known: %s\n", tl(err.Error()))
		return
	}
	for _, l := range leavers {
		where := "cluster " + l.Cluster
		if l.Namespace != "" {
			where = "namespace " + l.Namespace + " of " + where
		}
		first := ""
		switch {
		case namespace == types.DefaultKubeVelaNS:
		case l.Refused != "":
			first = ", and waits there: " + l.Refused
		case l.Template != nil:
			first = fmt.Sprintf(" once OperationTemplate %s has run", l.Template.Name)
		}
		fmt.Fprintf(buff, "# component %s (%s) leaves %s%s\n", tl(l.Component), tl(l.Type), tl(where), tl(first))
	}
}
