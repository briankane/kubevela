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

package application

import (
	"context"

	kerrors "k8s.io/apimachinery/pkg/api/errors"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"k8s.io/klog/v2"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/apptemplate"
	"github.com/oam-dev/kubevela/pkg/features"
)

// installs gives what Applications made from templates run, each rendered once however many quotas count it.
type installs struct {
	cli client.Client
	// revisions reads ApplicationRevisions, of every shard.
	revisions client.Reader
	made      map[string]*v1beta1.Application
}

func countsInstalls() bool {
	return utilfeature.DefaultFeatureGate.Enabled(features.EnableApplicationTemplates)
}

// of is app as its template makes it. One that cannot be rendered keeps running what it last deployed, so that is what it is.
func (i *installs) of(ctx context.Context, app *v1beta1.Application) (*v1beta1.Application, error) {
	if app.Spec.Template == nil || !countsInstalls() {
		return app, nil
	}
	key := app.Namespace + "/" + app.Name
	if made := i.made[key]; made != nil {
		return made, nil
	}
	made := app.DeepCopy()
	if err := apptemplate.Expand(ctx, i.cli, made); err != nil {
		if kerrors.ReasonForError(err) != "" || ctx.Err() != nil {
			return nil, err
		}
		klog.InfoS("a quota counts what an Application last deployed, as its template cannot be rendered", "app", klog.KObj(app), "err", err)
		if made, err = i.lastDeployed(ctx, app); err != nil {
			return nil, err
		}
	}
	if i.made == nil {
		i.made = map[string]*v1beta1.Application{}
	}
	i.made[key] = made
	return made, nil
}

func (i *installs) lastDeployed(ctx context.Context, app *v1beta1.Application) (*v1beta1.Application, error) {
	last := app.Status.LatestRevision
	if last == nil {
		return app, nil
	}
	rev := &v1beta1.ApplicationRevision{}
	if err := i.revisions.Get(ctx, client.ObjectKey{Namespace: app.Namespace, Name: last.Name}, rev); err != nil {
		return nil, err
	}
	if err := rev.Spec.DecodeError(); err != nil {
		return nil, err
	}
	return &rev.Spec.Application, nil
}
