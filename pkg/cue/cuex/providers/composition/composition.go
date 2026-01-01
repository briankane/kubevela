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

// Package composition is vela/composition, the functions a composition's
// lifecycle uses beside its calls: comparing desired with live, and recording
// what it manages outside the cluster.
package composition

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"sort"
	"strings"

	workflowv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	"github.com/kubevela/pkg/cue/cuex/providers"
	cuexruntime "github.com/kubevela/pkg/cue/cuex/runtime"
	"github.com/kubevela/pkg/util/runtime"

	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/callmode"
)

// ProviderName is the package's provider, and vela/<name> its import path.
const ProviderName = "composition"

//go:embed composition.cue
var template string

// DiffVars are #Diff's parameters.
type DiffVars struct {
	Desired map[string]any `json:"desired"`
	Live    any            `json:"live"`
	// Sets are dotted paths of lists whose order means nothing.
	Sets []string `json:"sets,omitempty"`
	// Unread are fields sent that the read never returns, so they are never
	// compared with live; Sent is the Hash of them last sent.
	Unread map[string]any `json:"unread,omitempty"`
	Sent   string         `json:"sent,omitempty"`
}

// DiffParams is #Diff's input.
type DiffParams providers.Params[DiffVars]

// DiffResult is #Diff's result.
type DiffResult struct {
	Fields []string `json:"fields"`
	// UnreadHash is the Hash of Unread; Unsent is set when Unread holds
	// fields and differs from what was last sent.
	UnreadHash string `json:"unreadHash"`
	Unsent     bool   `json:"unsent"`
}

// DiffReturns is #Diff's output.
type DiffReturns providers.Returns[DiffResult]

type ignoreKey struct{}

// WithIgnore returns ctx carrying dotted paths #Diff never compares.
func WithIgnore(ctx context.Context, paths []string) context.Context {
	return context.WithValue(ctx, ignoreKey{}, paths)
}

// Diff names the fields of desired that live does not hold, by dotted path,
// leaving out those ctx says to ignore.
func Diff(ctx context.Context, in *DiffParams) (*DiffReturns, error) {
	ignore, _ := ctx.Value(ignoreKey{}).([]string)
	d := differ{ignore: ignore, sets: in.Params.Sets}
	fields := []string{}
	d.diff("", in.Params.Desired, in.Params.Live, &fields)
	unreadHash := Hash(in.Params.Unread)
	unsent := len(in.Params.Unread) > 0 && unreadHash != in.Params.Sent
	planned := slices.Clone(fields)
	if unsent {
		for k := range in.Params.Unread {
			if !slices.Contains(planned, k) {
				planned = append(planned, k)
			}
		}
	}
	sort.Strings(fields)
	sort.Strings(planned)
	if plan := callmode.From(ctx).Plan; plan != nil && len(planned) > 0 {
		if part := callmode.PartFrom(ctx); part != "" {
			plan.AddFields(part, planned)
		}
	}
	return &DiffReturns{Returns: DiffResult{Fields: fields, UnreadHash: unreadHash, Unsent: unsent}}, nil
}

// Hash is a short digest of v's JSON, comparing values by what they hold.
func Hash(v any) string {
	b, _ := json.Marshal(v)
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:8])
}

type differ struct {
	ignore, sets []string
}

// ignored is whether path, or an object it is inside, is ignored.
func (d differ) ignored(path string) bool {
	for _, p := range d.ignore {
		if path == p || strings.HasPrefix(path, p+".") {
			return true
		}
	}
	return false
}

func (d differ) diff(prefix string, desired map[string]any, live any, out *[]string) {
	liveMap, _ := live.(map[string]any)
	for k, want := range desired {
		path := k
		if prefix != "" {
			path = prefix + "." + k
		}
		if d.ignored(path) {
			continue
		}
		got, ok := liveMap[k]
		if !ok {
			*out = append(*out, path)
			continue
		}
		if w, isMap := want.(map[string]any); isMap {
			d.diff(path, w, got, out)
			continue
		}
		if !equal(want, got, slices.Contains(d.sets, path)) {
			*out = append(*out, path)
		}
	}
}

// equal compares decoded JSON values by what they mean: every number as a
// float64, so 1 and 1.0 are the same; strings that both hold a JSON object
// or list by the values they encode, so a policy document the server
// re-serialised is not drift; and, where set, lists whatever their order.
func equal(a, b any, set bool) bool {
	if fa, ok := number(a); ok {
		fb, ok := number(b)
		return ok && fa == fb
	}
	if sa, ok := a.(string); ok {
		sb, ok := b.(string)
		if !ok {
			return false
		}
		if sa == sb {
			return true
		}
		ja, okA := jsonValue(sa)
		jb, okB := jsonValue(sb)
		return okA && okB && equal(ja, jb, false)
	}
	switch x := a.(type) {
	case map[string]any:
		y, ok := b.(map[string]any)
		if !ok || len(x) != len(y) {
			return false
		}
		for k, v := range x {
			if w, ok := y[k]; !ok || !equal(v, w, false) {
				return false
			}
		}
		return true
	case []any:
		y, ok := b.([]any)
		if !ok || len(x) != len(y) {
			return false
		}
		if set {
			return sameMembers(x, y)
		}
		for i := range x {
			if !equal(x[i], y[i], false) {
				return false
			}
		}
		return true
	}
	return reflect.DeepEqual(a, b)
}

// sameMembers is whether x and y hold the same values, each as often.
func sameMembers(x, y []any) bool {
	used := make([]bool, len(y))
	for _, v := range x {
		found := false
		for j, w := range y {
			if !used[j] && equal(v, w, false) {
				used[j], found = true, true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// jsonValue decodes s when it holds a JSON object or list.
func jsonValue(s string) (any, bool) {
	t := strings.TrimSpace(s)
	if t == "" || (t[0] != '{' && t[0] != '[') {
		return nil, false
	}
	var v any
	if err := json.Unmarshal([]byte(t), &v); err != nil {
		return nil, false
	}
	return v, true
}

func number(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	}
	return 0, false
}

// RecordVars are #Record's parameters.
type RecordVars struct {
	Kind   string         `json:"kind"`
	ID     map[string]any `json:"id"`
	Fields map[string]any `json:"fields"`
	// At is where the object is read from; Desired what this placement
	// asked it to be.
	At      string         `json:"at,omitempty"`
	Desired map[string]any `json:"desired,omitempty"`
	// Sent is the Hash of the fields last sent that the read never returns.
	Sent string `json:"sent,omitempty"`
	// Secret is written before the record is kept.
	Secret *SecretVars `json:"secret,omitempty"`
	// Replaces is a record dropped as this one is kept.
	Replaces *RecordRef `json:"replaces,omitempty"`
}

// RecordRef names a record by its kind and id, or every record of the kind
// when id is left out.
type RecordRef struct {
	Kind string         `json:"kind"`
	ID   map[string]any `json:"id"`
}

// ForgetParams is #Forget's input.
type ForgetParams providers.Params[RecordRef]

// ForgetReturns is #Forget's output, which carries nothing.
type ForgetReturns providers.Returns[struct{}]

// SecretVars are #WriteSecret's parameters: a Secret's name and values.
type SecretVars struct {
	Name string            `json:"name"`
	Data map[string]string `json:"data"`
}

// WriteSecretParams is #WriteSecret's input.
type WriteSecretParams providers.Params[SecretVars]

// WriteSecretReturns is #WriteSecret's output, which carries nothing.
type WriteSecretReturns providers.Returns[struct{}]

// RecordParams is #Record's input.
type RecordParams providers.Params[RecordVars]

// RecordReturns is #Record's output, which carries nothing.
type RecordReturns providers.Returns[struct{}]

// ClaimVars are #Claim's parameters.
type ClaimVars struct {
	Kind    string         `json:"kind"`
	At      string         `json:"at"`
	Desired map[string]any `json:"desired"`
}

// ClaimParams is #Claim's input.
type ClaimParams providers.Params[ClaimVars]

// ClaimResult is #Claim's result.
type ClaimResult struct {
	OK bool `json:"ok"`
}

// ClaimReturns is #Claim's output.
type ClaimReturns providers.Returns[ClaimResult]

// ComponentVars are #Component's parameters.
type ComponentVars struct {
	Name       string         `json:"name"`
	Type       string         `json:"type"`
	Properties map[string]any `json:"properties"`
	// Outputs name what a plain component passes on, as an Application
	// component's outputs do.
	Outputs workflowv1alpha1.StepOutputs `json:"outputs,omitempty"`
	// HubOnly runs the component once at the hub, shared by every placement
	// of this composition, rather than in each.
	HubOnly bool `json:"hubOnly,omitempty"`
}

// ComponentParams is #Component's input.
type ComponentParams providers.Params[ComponentVars]

// ComponentResult is #Component's result.
type ComponentResult struct {
	Settled bool           `json:"settled"`
	Healthy bool           `json:"healthy"`
	Failed  bool           `json:"failed"`
	Outputs map[string]any `json:"outputs,omitempty"`
	Errs    []string       `json:"errs,omitempty"`
}

// ComponentReturns is #Component's output.
type ComponentReturns providers.Returns[ComponentResult]

// WaitVars are #Wait's parameters.
type WaitVars struct {
	Continue bool   `json:"continue"`
	Message  string `json:"message,omitempty"`
}

// WaitParams is #Wait's input.
type WaitParams providers.Params[WaitVars]

// WaitReturns is #Wait's output, which carries nothing.
type WaitReturns providers.Returns[struct{}]

// Engine answers the calls only whoever runs the composition can: it keeps
// the records, runs the inner components and knows whether #apply has
// settled.
type Engine interface {
	Component(context.Context, *ComponentParams) (*ComponentReturns, error)
	Wait(context.Context, *WaitParams) (*WaitReturns, error)
	// Record keeps what #Record was given, at once: a failure later in the
	// same #apply still leaves it findable.
	Record(context.Context, *RecordParams) (*RecordReturns, error)
	// Claim says whether this placement may change an object another
	// placement of the same part may also hold.
	Claim(context.Context, *ClaimParams) (*ClaimReturns, error)
	// WriteSecret writes a Secret beside the placement and marks its values
	// sensitive.
	WriteSecret(context.Context, *WriteSecretParams) (*WriteSecretReturns, error)
	// Forget drops a record.
	Forget(context.Context, *ForgetParams) (*ForgetReturns, error)
}

var errNoEngine = errors.New("runs only inside the composition engine")

// noEngine answers where nothing runs the composition (vela def render,
// dry-run, admission): #Record keeps nothing, #Claim lets every change
// through, #Component and #Wait refuse.
type noEngine struct{}

func (noEngine) Component(context.Context, *ComponentParams) (*ComponentReturns, error) {
	return nil, fmt.Errorf("#Component %w", errNoEngine)
}

func (noEngine) Wait(context.Context, *WaitParams) (*WaitReturns, error) {
	return nil, fmt.Errorf("#Wait %w", errNoEngine)
}

func (noEngine) Record(context.Context, *RecordParams) (*RecordReturns, error) {
	return &RecordReturns{}, nil
}

// WriteSecret writes nothing: with nothing running the composition, there is
// no placement to write to.
func (noEngine) WriteSecret(context.Context, *WriteSecretParams) (*WriteSecretReturns, error) {
	return &WriteSecretReturns{}, nil
}

// Forget keeps nothing to drop.
func (noEngine) Forget(context.Context, *ForgetParams) (*ForgetReturns, error) {
	return &ForgetReturns{}, nil
}

// Claim lets every change through: with nothing running the composition,
// there is no other placement to conflict with.
func (noEngine) Claim(context.Context, *ClaimParams) (*ClaimReturns, error) {
	return &ClaimReturns{Returns: ClaimResult{OK: true}}, nil
}

type engineKey struct{}

// WithEngine returns ctx carrying e, which Package's calls are answered by.
func WithEngine(ctx context.Context, e Engine) context.Context {
	return context.WithValue(ctx, engineKey{}, e)
}

// EngineFrom returns the engine ctx carries, or one that refuses what only an
// engine can answer.
func EngineFrom(ctx context.Context) Engine {
	if e, ok := ctx.Value(engineKey{}).(Engine); ok && e != nil {
		return e
	}
	return noEngine{}
}

func newPackage(engine func(context.Context) Engine) cuexruntime.Package {
	return runtime.Must(cuexruntime.NewInternalPackage(ProviderName, template, map[string]cuexruntime.ProviderFn{
		"diff": cuexruntime.GenericProviderFn[DiffParams, DiffReturns](Diff),
		"record": cuexruntime.GenericProviderFn[RecordParams, RecordReturns](func(ctx context.Context, in *RecordParams) (*RecordReturns, error) {
			return engine(ctx).Record(ctx, in)
		}),
		"claim": cuexruntime.GenericProviderFn[ClaimParams, ClaimReturns](func(ctx context.Context, in *ClaimParams) (*ClaimReturns, error) {
			return engine(ctx).Claim(ctx, in)
		}),
		"write-secret": cuexruntime.GenericProviderFn[WriteSecretParams, WriteSecretReturns](func(ctx context.Context, in *WriteSecretParams) (*WriteSecretReturns, error) {
			return engine(ctx).WriteSecret(ctx, in)
		}),
		"forget": cuexruntime.GenericProviderFn[ForgetParams, ForgetReturns](func(ctx context.Context, in *ForgetParams) (*ForgetReturns, error) {
			return engine(ctx).Forget(ctx, in)
		}),
		"component": cuexruntime.GenericProviderFn[ComponentParams, ComponentReturns](func(ctx context.Context, in *ComponentParams) (*ComponentReturns, error) {
			return engine(ctx).Component(ctx, in)
		}),
		"wait": cuexruntime.GenericProviderFn[WaitParams, WaitReturns](func(ctx context.Context, in *WaitParams) (*WaitReturns, error) {
			return engine(ctx).Wait(ctx, in)
		}),
	}))
}

// NewPackage is vela/composition with its calls answered by e, whatever the
// context carries.
func NewPackage(e Engine) cuexruntime.Package {
	return newPackage(func(context.Context) Engine { return e })
}

// Package is vela/composition answered by the engine the context carries
// (WithEngine); without one, #Component and #Wait refuse.
var Package = newPackage(EngineFrom)
