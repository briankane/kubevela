/*
 Copyright 2026. The KubeVela Authors.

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

package operation

import (
	"context"
	"encoding/json"
	"slices"
	"sync"

	process "github.com/kubevela/workflow/pkg/cue/process"
	wfTypes "github.com/kubevela/workflow/pkg/types"
	"github.com/pkg/errors"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/controller/core.oam.dev/v1beta1/application"
	velaprocess "github.com/oam-dev/kubevela/pkg/cue/process"
	"github.com/oam-dev/kubevela/pkg/definition/propexpr"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/sources"
)

// sourceDefinitions reads the pinned revisions, by the type the template writes.
func (r *Reconciler) sourceDefinitions(ctx context.Context, pins []v2alpha1.OperationStepDefinition) (map[string]*v1beta1.SourceDefinition, error) {
	defs := make(map[string]*v1beta1.SourceDefinition, len(pins))
	for _, pin := range pins {
		rev := &v1beta1.DefinitionRevision{}
		if err := r.Get(ctx, client.ObjectKey{Namespace: pin.Namespace, Name: pin.Revision}, rev); err != nil {
			if kerrors.IsNotFound(err) {
				return nil, errors.Errorf("source type %s: DefinitionRevision %s/%s, which the Operation started with, is gone", pin.Type, pin.Namespace, pin.Revision)
			}
			return nil, errors.Wrapf(err, "source type %s", pin.Type)
		}
		defs[pin.Type] = rev.Spec.SourceDefinition.DeepCopy()
	}
	return defs, nil
}

// expressions are how the engine works out what op's steps in ws's cluster say in $( ). It answers context, steps and
// each itself, from pCtx; the template's sources are read here, with KubeVela's own access, as an Application's are: what
// is read is cached for every other reader, so never as the identity the steps run as.
func (r *Reconciler) expressions(ctx context.Context, op *v2alpha1.Operation, ws *v2alpha1.OperationWorkflowStatus, pCtx process.Context) (*wfTypes.ExpressionOptions, error) {
	tmpl := op.Status.Template
	if len(tmpl.Spec.Sources) == 0 {
		return &wfTypes.ExpressionOptions{}, nil
	}
	defs, err := r.sourceDefinitions(ctx, tmpl.SourceDefinitions)
	if err != nil {
		return nil, err
	}
	props, types := map[string]map[string]interface{}{}, map[string]string{}
	templates, homes, sensitive := map[string]string{}, map[string]string{}, map[string][]string{}
	for _, s := range tmpl.Spec.Sources {
		values := map[string]interface{}{}
		if s.Properties != nil && len(s.Properties.Raw) > 0 {
			if err := json.Unmarshal(s.Properties.Raw, &values); err != nil {
				return nil, errors.Wrapf(err, "read the properties of source %s", s.Name)
			}
		}
		props[s.Name], types[s.Name] = values, s.Type
		if def := defs[s.Type]; def != nil && def.Spec.Schematic != nil && def.Spec.Schematic.CUE != nil {
			homes[s.Type] = def.Namespace
			templates[s.Type] = def.Spec.Schematic.CUE.Template
			sensitive[s.Type] = sources.ExtractSensitiveOutputPaths(def.Spec.Schematic.CUE.Template)
		}
	}
	cache := application.NewSourceCacheStore(ctx, r.Client, op.Namespace, defs)
	if at := ws.SourcesRefreshedAt; at != nil {
		cache = sources.ReadSince(cache, at.Time)
	}
	given := map[string]interface{}{
		velaprocess.ContextAppNamespace:            op.Namespace,
		velaprocess.ContextAppSources:              props,
		velaprocess.ContextAppSourceTypes:          types,
		velaprocess.ContextAppSourceTemplates:      templates,
		velaprocess.ContextAppSourceNamespaces:     homes,
		velaprocess.ContextAppSourceSensitivePaths: sensitive,
		velaprocess.ContextAppSourceCacheStore:     cache,
	}
	pins := application.NewSourcePins(r.Client, r.APIReader, op, v2alpha1.SchemeGroupVersion.WithKind(v2alpha1.OperationKind), instanceName(op, ws.Cluster))
	opts := sources.StepExpressions(opoperation.StepContext(&tmpl.Spec).Key(), func(string, string) process.Context {
		return newOverlay(pCtx, given)
	}, sourceRecorder(ws), pins)
	delete(opts.Resolvers, propexpr.ContextIdent)
	return &opts, nil
}

// overlay is a process context with fields of its own, which leave the one beneath as it is.
type overlay struct {
	process.Context
	own map[string]interface{}
}

func newOverlay(beneath process.Context, given map[string]interface{}) *overlay {
	o := &overlay{Context: beneath, own: make(map[string]interface{}, len(given)+2)}
	for k, v := range given {
		o.own[k] = v
	}
	return o
}

// PushData implements process.Context.
func (o *overlay) PushData(key string, data interface{}) { o.own[key] = data }

// GetData implements process.Context.
func (o *overlay) GetData(key string) interface{} {
	if v, ok := o.own[key]; ok {
		return v
	}
	return o.Context.GetData(key)
}

// sourceRecorder notes in ws which sources each step read, and what came of it, but never a value.
func sourceRecorder(ws *v2alpha1.OperationWorkflowStatus) func(step, stepType string, statuses map[string]sources.SourceResolutionStatus) {
	var mu sync.Mutex
	return func(step, _ string, statuses map[string]sources.SourceResolutionStatus) {
		mu.Lock()
		defer mu.Unlock()
		for name, st := range statuses {
			i := slices.IndexFunc(ws.Sources, func(s v2alpha1.OperationSourceStatus) bool { return s.Name == name })
			read := len(st.ConsumedFields) > 0 || st.Phase == sources.PhaseFailed
			if i < 0 {
				if !read {
					continue
				}
				ws.Sources = append(ws.Sources, v2alpha1.OperationSourceStatus{Name: name})
				i = len(ws.Sources) - 1
			}
			// One that has its value keeps it for the run, and what was said when it was read.
			if at := &ws.Sources[i]; at.ResolvedAt == nil {
				at.Phase, at.Message = st.Phase, st.Message
				if st.Phase == sources.PhaseResolved {
					now := metav1.Now()
					at.ResolvedAt = &now
				}
			}
			if at := &ws.Sources[i]; read && !slices.Contains(at.ReadBySteps, step) {
				at.ReadBySteps = append(at.ReadBySteps, step)
			}
		}
		slices.SortFunc(ws.Sources, func(a, b v2alpha1.OperationSourceStatus) int {
			if a.Name < b.Name {
				return -1
			}
			return 1
		})
	}
}
