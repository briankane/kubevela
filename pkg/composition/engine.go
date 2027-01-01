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

// Package composition runs compositions: ComponentDefinitions of type
// composition, whose #apply, #read and #delete call out to APIs and keep
// what they made as records. It keeps each run's state in a Store, one entry
// per composition path and cluster.
package composition

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	workflowv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	"github.com/kubevela/pkg/cue/cuex"
	"github.com/kubevela/pkg/multicluster"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

const (
	// MaxDepth is how deep compositions may nest, the outermost counted.
	MaxDepth = 8
	// MinReadInterval is the least time between two reads of a healthy part.
	MinReadInterval = time.Minute
	// DefaultReadInterval is how often a healthy part is read when neither
	// the controller nor its #read says.
	DefaultReadInterval = 5 * time.Minute
	// DefaultRecheck is how soon an unsettled or unhealthy part runs again.
	DefaultRecheck = 15 * time.Second
	// DefaultRateLimitWait is how long a part waits on an API that asked it
	// to (a 429 or 503) without saying for how long.
	DefaultRateLimitWait = 30 * time.Second
	// MaxRateLimitWait is the longest a part waits on an API's Retry-After.
	MaxRateLimitWait = time.Hour
	// DefaultMaxCorrections within DefaultCorrectionWindow stop drift
	// correction when neither the drift policy nor composition-settings say.
	DefaultMaxCorrections   = 5
	DefaultCorrectionWindow = time.Hour
	// DriftCorrect, DriftReport and DriftObserve are the drift policy's modes.
	DriftCorrect = v1alpha1.DriftCorrect
	DriftReport  = v1alpha1.DriftReport
	DriftObserve = v1alpha1.DriftObserve
	// observeOnly is why changing calls are refused under DriftObserve.
	observeOnly = "the drift policy only observes, so nothing is created, changed or deleted"
	// adoptOnly is why changing calls are refused while a part adopts.
	adoptOnly = "the part is adopting what is there, so nothing is created, changed or deleted until it is found"
)

// Definition is what the engine needs of a ComponentDefinition.
type Definition struct {
	// Name and Namespace are where the definition was read from.
	Name, Namespace string
	// Revision changes whenever the definition does, so a new revision runs
	// #apply again.
	Revision string
	// Composition is whether it is of type composition.
	Composition bool
	// Template is the CUE template, imports included.
	Template string
	// HealthPolicy and CustomStatus are the status rules.
	HealthPolicy, CustomStatus string
}

// Definitions finds the ComponentDefinition a type names, refusing one the
// Application may not use.
type Definitions interface {
	Get(ctx context.Context, typ string) (*Definition, error)
}

// KeptDefinitions are Definitions that keep each copy a run used, so #delete
// runs the one that made the entry after the definition is republished.
type KeptDefinitions interface {
	// Kept returns the copy of definition (namespace/name) at revision, or
	// nil when none is kept.
	Kept(definition, revision string) *Definition
}

// App is the Application the compositions run for.
type App struct {
	Name, Namespace string
}

// Placement is the cluster and namespace a run is for.
type Placement struct {
	Cluster, Namespace string
}

// PlainComponent is an inner part that renders objects rather than calling
// out: the controller renders and dispatches it.
type PlainComponent struct {
	Path, Name, Type string
	Properties       map[string]any
	// Outputs name the values the part passes on, each looked up in its
	// live objects as an Application component's outputs are.
	Outputs    workflowv1alpha1.StepOutputs
	Placement  Placement
	Definition *Definition
}

// PlainResult is what rendering or checking a plain part found.
type PlainResult struct {
	Healthy bool
	Message string
	Outputs map[string]any
	// Waiting says which output is not there yet; the part has not settled
	// until it is.
	Waiting string
	// Objects are what the part dispatched.
	Objects []common.ClusterObjectReference
}

// Plain renders, checks and deletes plain inner parts.
type Plain interface {
	// Apply renders and dispatches the part.
	Apply(ctx context.Context, c PlainComponent) (*PlainResult, error)
	// Check judges the part's health from what it dispatched before.
	Check(ctx context.Context, c PlainComponent, objects []common.ClusterObjectReference) (*PlainResult, error)
	// Delete deletes what a part dispatched.
	Delete(ctx context.Context, objects []common.ClusterObjectReference) error
}

// Store keeps the engine's entries between reconciles, one per path and
// cluster. Get returns a copy the caller may change and Save.
type Store interface {
	Get(path, cluster string) *v1beta1.CompositionEntry
	List() []v1beta1.CompositionEntry
	Save(ctx context.Context, entry *v1beta1.CompositionEntry) error
	Remove(ctx context.Context, path, cluster string) error

	// Retired are the entries of types that components had, which Get and
	// List leave out. Save keeps one under the type it is retired as.
	Retired() []v1beta1.CompositionEntry
	// Retire has the entries of component in cluster that are retired as
	// from, and its parts', be retired as to; "" is for the current ones.
	Retire(ctx context.Context, component, cluster, from, to string) error
	// Drop removes entry, retired or not.
	Drop(ctx context.Context, entry *v1beta1.CompositionEntry) error
}

// Engine runs one Application's compositions.
type Engine struct {
	Compiler    *cuex.Compiler
	Definitions Definitions
	Plain       Plain
	Store       Store
	App         App
	// Now is the clock; time.Now when nil.
	Now func() time.Time
	// ReadInterval is how often a healthy part is read when its #read does
	// not say; DefaultReadInterval when zero.
	ReadInterval time.Duration
	// Recheck is how soon an unsettled or unhealthy part runs again;
	// DefaultRecheck when zero.
	Recheck time.Duration
	// Drift is how drift #read finds is treated.
	Drift DriftPolicy
	// Secrets writes what #WriteSecret is given; nil refuses it.
	Secrets Secrets
	// Unsaved keeps records Store refused until the next reconcile; nil
	// keeps none.
	Unsaved *UnsavedRecords
	// Retires reports whether a component that was of type was and is typ now
	// is another composition: what it was is then kept beside what it is until
	// PruneRetired deletes it. Neither type has a version. Where it is nil,
	// the new type takes over what the old one had.
	Retires func(ctx context.Context, was, typ string) (bool, error)
	// SameType reports whether types a and b, which differ in more than their
	// version, are one definition all the same. Where it is nil, they are not.
	// A part keeps the type it was made as: what its composition then has under
	// its name as another is not applied.
	SameType func(ctx context.Context, a, b string) (bool, error)
	// Migrations take a part to the type its composition now has it as. Where
	// it is nil, or has no way there, the part stays as it is.
	Migrations Migrations
	// Removals hold a part that is to be deleted until what runs first has.
	// Nothing does where it is nil.
	Removals Removals
	// RunScope, when set, is given the context of every #apply, #read and
	// #delete with the definition it runs, so the calls it makes are
	// checked against what that definition may use.
	RunScope func(ctx context.Context, def *Definition) context.Context

	// secret is the values written to Secrets, which nothing else this
	// engine records or returns may hold.
	secret *sensitive
	// unanswered, when set, is told of every #read that could not finish and
	// every run an API asked to wait.
	unanswered func(path, cluster, message string)
	// readAlways runs every #read, however recently it last ran.
	readAlways bool
}

// DriftPolicy is how drift is treated: corrected unless Mode is
// DriftReport, until MaxCorrections were made within Window.
type DriftPolicy struct {
	Mode           string
	MaxCorrections int
	Window         time.Duration
	// Orphan keeps what the part made outside the cluster when it goes;
	// DriftObserve always does.
	Orphan bool
	// Ignore are dotted parameter paths #Diff never compares.
	Ignore []string
	// Adopt are objects already there that parts take on.
	Adopt []Adopt
}

// Adopt is an object a part takes on: its first record of Kind is ID.
type Adopt struct {
	Path, Kind string
	ID         map[string]any
}

// adopting is what the part at entry is still to take on: an Adopt for its
// path whose kind it has no record of yet.
func (d DriftPolicy) adopting(entry *v1beta1.CompositionEntry) *Adopt {
	for i, a := range d.Adopt {
		if a.Path == entry.Path && !hasKind(entry.Records, a.Kind) {
			return &d.Adopt[i]
		}
	}
	return nil
}

func hasKind(records []v1beta1.CompositionRecord, kind string) bool {
	for _, r := range records {
		if r.Kind == kind {
			return true
		}
	}
	return false
}

// Message is why a part could not take on what it was to adopt.
func (a Adopt) Message() string {
	id, _ := json.Marshal(a.ID)
	return fmt.Sprintf("%s %s is not there to adopt: nothing is created", a.Kind, id)
}

// observes is whether the policy forbids every change.
func (d DriftPolicy) observes() bool { return d.Mode == DriftObserve }

// orphans is whether the policy keeps what a part made when it goes.
func (d DriftPolicy) orphans() bool { return d.Orphan || d.observes() }

// DriftHold is a placement whose drift is no longer corrected, because
// another writer kept changing it back.
type DriftHold struct {
	Path, Cluster string
	Fields        []string
}

// Message is how the CompositionDrift condition names the hold.
func (d DriftHold) Message() string {
	return fmt.Sprintf("%s at %s keeps drifting (%s); it is reported, not corrected, until its inputs change",
		d.Path, clusterName(d.Cluster), strings.Join(d.Fields, ", "))
}

// Result is what reconciling a component found.
type Result struct {
	Settled, Healthy, Failed bool
	Message                  string
	// Outputs are there once the component has settled.
	Outputs map[string]any
	// Errs are what stopped #apply, its parts' included.
	Errs []string
	// Next is when the component wants to run again: the next read due, or
	// Recheck while it is unsettled or unhealthy. Zero is never.
	Next time.Duration
	// Parts are the inner parts, outermost first, each named by its path.
	Parts []Part
	// Conflicts are the objects this placement was refused a change to,
	// because another placement recorded them first wanting something else.
	Conflicts []Conflict
	// DriftHolds are the parts whose drift correction stopped.
	DriftHolds []DriftHold
}

// rollUp is a part's health from its own settling and its children's: the
// message is base, else the first unhealthy child's.
func rollUp(entry *v1beta1.CompositionEntry, children map[string]*nodeResult, base string) (healthy, failed bool, message string, next time.Duration) {
	healthy, message = entry.Settled, base
	for _, c := range entry.Children {
		res := children[c.Name]
		if res == nil {
			continue
		}
		healthy = healthy && res.Healthy
		failed = failed || res.Failed
		if message == "" && !res.Healthy {
			message = c.Name + ": " + res.Message
		}
		next = soonest(next, res.Next)
	}
	return healthy, failed, message, next
}

// Conflict is a placement held back from changing an object another
// placement of the same part recorded first, with different inputs.
type Conflict struct {
	// Path and Cluster are the part held; Holder the cluster keeping it.
	Path, Cluster, Holder string
	// Kind and At name the object: its record's kind and where it is read.
	Kind, At string
}

// Message names both placements and the object.
func (c Conflict) Message() string {
	return fmt.Sprintf("%s at %s wants %s %s changed differently from %s, which recorded it first; %s is held until they agree",
		c.Path, clusterName(c.Cluster), c.Kind, c.At, clusterName(c.Holder), clusterName(c.Cluster))
}

// clusterName is how a message names a placement's cluster, the hub's
// included.
func clusterName(c string) string { return Cluster(c) }

// Cluster is a placement's cluster as entries are kept under it: the hub is
// "local" whether a caller names it or leaves it empty, so one part on the
// hub is one entry, and one object, however it was reconciled.
func Cluster(c string) string {
	if c == "" {
		return multicluster.Local
	}
	return c
}

// Part is an inner part's status, for status.services.
type Part struct {
	// Path is <component>/<inner>, deeper parts adding a segment each.
	Path, Type      string
	Healthy, Failed bool
	Message         string
	Outputs         map[string]any
	// Migrating is the migration that holds the part, or nil.
	Migrating *v1beta1.CompositionMigration
}

func (e *Engine) now() time.Time {
	if e.Now != nil {
		return e.Now()
	}
	return time.Now()
}

func (e *Engine) readInterval() time.Duration {
	if e.ReadInterval > 0 {
		return max(e.ReadInterval, MinReadInterval)
	}
	return DefaultReadInterval
}

func (e *Engine) recheck() time.Duration {
	if e.Recheck > 0 {
		return e.Recheck
	}
	return DefaultRecheck
}

// Reconcile converges the composition a component names at one placement:
// #apply when its inputs changed or it has not settled, #read when one is
// due, and health from the status rules. A Store failure is returned; what
// the composition reports goes in the Result.
func (e *Engine) Reconcile(ctx context.Context, name, typ string, properties map[string]any, p Placement) (*Result, error) {
	p.Cluster = Cluster(p.Cluster)
	e.sensitiveValues()
	if waits, err := e.retire(ctx, name, typ, p.Cluster); err != nil {
		return nil, err
	} else if waits != "" {
		return &Result{Message: waits, Next: e.recheck()}, nil
	}
	n, err := e.reconcile(ctx, name, typ, properties, nil, p)
	if err != nil {
		return nil, err
	}
	r := &Result{Settled: n.Settled, Healthy: n.Healthy, Failed: n.Failed, Message: n.Message, Errs: n.Errs, Next: n.Next, Conflicts: n.Conflicts, DriftHolds: n.DriftHolds}
	if n.Settled {
		r.Outputs = n.Outputs
	}
	if root := e.Store.Get(name, p.Cluster); root != nil {
		r.Parts = e.parts(root)
	}
	return r, nil
}

// nodeResult is one part's reconcile.
type nodeResult struct {
	Settled, Healthy, Failed bool
	Message                  string
	Outputs                  map[string]any
	Errs                     []string
	Next                     time.Duration
	Conflicts                []Conflict
	DriftHolds               []DriftHold
	// Migrating is whether a migration holds the part, or one in it.
	Migrating bool
}

func (e *Engine) reconcile(ctx context.Context, path, typ string, properties map[string]any, outputs workflowv1alpha1.StepOutputs, p Placement) (*nodeResult, error) {
	if depth := strings.Count(path, "/") + 1; depth > MaxDepth {
		return &nodeResult{Errs: []string{fmt.Sprintf("%s: compositions nest at most %d deep", path, MaxDepth)}, Next: e.recheck()}, nil
	}
	entry := e.Store.Get(path, p.Cluster)
	if waits, err := e.takeBack(ctx, entry); err != nil {
		return nil, err
	} else if waits != "" {
		return e.stay(ctx, entry, waits)
	}
	if out, now, err := e.migrate(ctx, entry, path, typ, properties, outputs, p); err != nil || out != nil {
		return out, err
	} else {
		entry = now
	}
	return e.reconcileAs(ctx, entry, path, typ, properties, outputs, p)
}

// reconcileAs is reconcile for the part that is entry, or has none, as typ.
func (e *Engine) reconcileAs(ctx context.Context, entry *v1beta1.CompositionEntry, path, typ string, properties map[string]any, outputs workflowv1alpha1.StepOutputs, p Placement) (*nodeResult, error) {
	if entry != nil {
		if other, err := e.retypes(ctx, entry, typ); err != nil {
			return nil, err
		} else if other {
			return e.holdType(ctx, entry, typ, outputs, p)
		}
	}
	def, err := e.Definitions.Get(ctx, typ)
	if err != nil {
		return &nodeResult{Errs: []string{err.Error()}, Message: err.Error(), Next: e.recheck()}, nil //nolint:nilerr // reported in the result: only a Store failure fails the reconcile
	}
	if entry == nil {
		entry = &v1beta1.CompositionEntry{Path: path, Cluster: p.Cluster}
	}
	if err := e.restoreUnsaved(ctx, entry); err != nil {
		return nil, err
	}
	entry.Namespace, entry.Type, entry.Definition, entry.DefinitionRevision = p.Namespace, typ, def.Namespace+"/"+def.Name, def.Revision
	entry.Orphan = e.Drift.orphans()
	hash, err := inputHash(def.Revision, properties, p)
	if err != nil {
		return nil, err
	}
	if !def.Composition {
		return e.reconcilePlain(ctx, entry, def, hash, properties, outputs, p)
	}
	return e.reconcileComposition(ctx, entry, def, hash, properties, p)
}

func (e *Engine) reconcileComposition(ctx context.Context, entry *v1beta1.CompositionEntry, def *Definition, hash string, properties map[string]any, p Placement) (*nodeResult, error) {
	fields := TemplateFields(def.Template)
	if entry.InputHash != hash {
		entry.Corrections, entry.DriftHold = nil, nil
	}
	// A hold with no conflicts is an API's wait: it ends with its time or
	// its inputs, and a preview, which reads afresh, does not keep it.
	if h := entry.Hold; h != nil && len(h.Conflicts) == 0 && (e.readAlways || h.InputHash != hash || !e.now().Before(h.Until.Time)) {
		entry.Hold = nil
	}
	if h := entry.Hold; h != nil && h.InputHash == hash && e.now().Before(h.Until.Time) {
		return e.waitOutHold(entry), nil
	}
	out := &nodeResult{}
	var children map[string]*nodeResult
	// base is why the part is not done, from this reconcile's #apply.
	base := ""
	// waited is whether that #apply waited itself, as on an operation it
	// started: there is nothing for #read to find yet.
	waited := false
	// A template reading context.placements runs #apply again when what it
	// read there changed.
	placements := e.placementsFor(def, entry.Path)
	placementsHash := ""
	if placements != nil {
		placementsHash = hashOf(placements)
	}
	if entry.InputHash != hash || !entry.Settled || entry.PlacementsHash != placementsHash {
		if err := e.keepCreateKey(ctx, entry, def); err != nil {
			return nil, err
		}
		r := newRun(e, entry, p)
		r.placements = placements
		entry.PlacementsHash = placementsHash
		adopt := e.Drift.adopting(entry)
		v, runErr := e.run(ctx, r, def, "#apply", properties, entry)
		if err := r.err; err != nil {
			return nil, err
		}
		children = r.results
		entry.Properties = rawOf(properties)
		var errs []string
		limit, limitMessage, limited := r.rateLimited()
		switch {
		case limited:
		case runErr != nil:
			errs = []string{runErr.Error()}
		default:
			errs = decodeErrs(v)
		}
		if adopt != nil && runErr == nil && !hasKind(entry.Records, adopt.Kind) {
			errs = []string{adopt.Message()}
		}
		for _, c := range r.children {
			for _, ce := range r.results[c.Name].Errs {
				errs = append(errs, c.Name+": "+ce)
			}
		}
		waiting := r.waiting
		waited = waiting
		var migrating []string
		out.Conflicts = r.conflicts
		for _, c := range r.children {
			waiting = waiting || !r.results[c.Name].Settled
			if res := r.results[c.Name]; res.Migrating {
				out.Migrating = true
				migrating = append(migrating, c.Name+": "+res.Message)
			}
			out.Conflicts = append(out.Conflicts, r.results[c.Name].Conflicts...)
			out.DriftHolds = append(out.DriftHolds, r.results[c.Name].DriftHolds...)
		}
		e.hold(entry, hash, len(r.conflicts) > 0, out.Conflicts)
		switch {
		case limited:
			entry.Settled = false
			base = limitMessage
			entry.Children = mergeChildren(entry.Children, r.children)
			e.waitFor(entry, hash, limit, limitMessage)
		case len(r.conflicts) > 0:
			entry.Settled = false
			msgs := make([]string, 0, len(r.conflicts))
			for _, c := range r.conflicts {
				msgs = append(msgs, c.Message())
			}
			base = strings.Join(msgs, "; ")
			entry.Children = mergeChildren(entry.Children, r.children)
		case len(errs) > 0:
			entry.Settled = false
			base = strings.Join(errs, "; ")
			entry.Children = mergeChildren(entry.Children, r.children)
			out.Errs = errs
		case waiting:
			entry.Settled = false
			base = r.waitMessage
			if base == "" {
				base = strings.Join(migrating, "; ")
			}
			if base == "" {
				base = "waiting for " + strings.Join(unsettled(r), ", ")
			}
			entry.Children = mergeChildren(entry.Children, r.children)
		default:
			outputs := map[string]any{}
			if o := v.LookupPath(pathOf("outputs")); o.Exists() {
				if err := o.Decode(&outputs); err != nil {
					out.Errs = []string{"outputs: " + err.Error()}
					entry.Settled, base = false, out.Errs[0]
					break
				}
			}
			if field := e.secret.find(outputs); field != "" {
				out.Errs = []string{refuseSensitive("outputs", field).Error()}
				entry.Settled, base = false, out.Errs[0]
				break
			}
			kept, held, err := e.removeUnasked(ctx, entry, r.children)
			if err != nil {
				return nil, err
			}
			for i := range kept {
				if res, ok := r.results[kept[i].Name]; ok {
					kept[i].OutputsHash = hashOf(res.Outputs)
				}
			}
			entry.Children = kept
			entry.Outputs = rawOf(outputs)
			entry.Settled, entry.InputHash = held == "", hash
			if entry.Settled {
				entry.CreateKey = ""
			}
			base = held
		}
	} else {
		children = map[string]*nodeResult{}
		moved := false
		var err error
		for _, c := range entry.Children {
			child := e.Store.Get(entry.Path+"/"+c.Name, clusterOf(entry, c))
			if child == nil && !c.HubOnly {
				continue
			}
			// A migration applies the part with what #apply asks for it with now.
			if moved, err = e.moves(ctx, child, c.Type); err != nil {
				return nil, err
			} else if moved {
				break
			}
			var res *nodeResult
			if c.HubOnly {
				res, err = e.rereadHub(ctx, entry.Path+"/"+c.Name, c)
			} else {
				res, err = e.reconcile(ctx, child.Path, c.Type, mapOf(child.Properties), c.Outputs, p)
			}
			if err != nil {
				return nil, err
			}
			// A part whose outputs differ from what #apply last passed on, as
			// one made again does, is read by the parts after it and by this
			// part's outputs: #apply runs before a sibling runs on the old ones.
			if res == nil || res.Settled && c.OutputsHash != hashOf(res.Outputs) {
				moved = true
				break
			}
			children[c.Name] = res
			out.Conflicts = append(out.Conflicts, res.Conflicts...)
			out.DriftHolds = append(out.DriftHolds, res.DriftHolds...)
		}
		if moved {
			entry.Settled = false
			return e.reconcileComposition(ctx, entry, def, hash, properties, p)
		}
	}

	out.Settled = entry.Settled
	healthy, failed, message, next := rollUp(entry, children, base)
	if fields["#read"] && len(out.Errs) == 0 && entry.Hold == nil && !waited {
		h, f, m, n, err := e.observe(ctx, entry, def, properties, p)
		if err != nil {
			return nil, err
		}
		healthy, failed = healthy && h, failed || f
		if m != "" && len(out.Conflicts) == 0 {
			message = m
		}
		next = soonest(next, n)
		if h := entry.DriftHold; h != nil {
			out.DriftHolds = append(out.DriftHolds, DriftHold{Path: entry.Path, Cluster: entry.Cluster, Fields: h.Fields})
		}
	}
	switch {
	case entry.Hold != nil:
		next = e.untilHoldEnds(entry)
	case !healthy || !entry.Settled:
		next = soonest(next, e.recheck())
	}
	entry.Healthy, entry.Failed, entry.Message = healthy, failed, message
	if err := e.Store.Save(ctx, entry); err != nil {
		return nil, err
	}
	out.Healthy, out.Failed, out.Message, out.Next = healthy, failed, message, next
	out.Outputs = mapOf(entry.Outputs)
	return out, nil
}

// keepCreateKey gives an entry whose definition reads context.createKey a
// key before #apply runs, saved first, so a create repeated after a crash or
// a lost answer sends the key the first one did. The key is cleared once
// #apply settles, and when an operation it started is forgotten, so the next
// create is a new one.
func (e *Engine) keepCreateKey(ctx context.Context, entry *v1beta1.CompositionEntry, def *Definition) error {
	if entry.CreateKey != "" || !strings.Contains(def.Template, "context.createKey") {
		return nil
	}
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return err
	}
	entry.CreateKey = hex.EncodeToString(b)
	return e.Store.Save(ctx, entry)
}

// hold holds entry for conflicts at inputs hash when held, and clears its
// hold when not. The wait is the recheck when the hold is new or its inputs
// changed, else twice the last wait, never past the part's read interval.
func (e *Engine) hold(entry *v1beta1.CompositionEntry, hash string, held bool, conflicts []Conflict) {
	if !held {
		entry.Hold = nil
		return
	}
	wait := e.recheck()
	if h := entry.Hold; h != nil && h.InputHash == hash {
		wait = min(2*h.Backoff.Duration, e.intervalOf(entry))
	}
	kept := make([]v1beta1.CompositionConflict, 0, len(conflicts))
	for _, c := range conflicts {
		kept = append(kept, v1beta1.CompositionConflict{Path: c.Path, Cluster: c.Cluster, Holder: c.Holder, Kind: c.Kind, At: c.At})
	}
	entry.Hold = &v1beta1.CompositionHold{InputHash: hash, Backoff: metav1.Duration{Duration: wait},
		Until: metav1.NewTime(e.now().Add(wait)), Conflicts: kept}
}

// waitFor holds entry at inputs hash for wait, as an API asked, and tells a
// preview, for which the call went unanswered.
func (e *Engine) waitFor(entry *v1beta1.CompositionEntry, hash string, wait time.Duration, message string) {
	entry.Hold = &v1beta1.CompositionHold{InputHash: hash, Backoff: metav1.Duration{Duration: wait},
		Until: metav1.NewTime(e.now().Add(wait))}
	if e.unanswered != nil {
		e.unanswered(entry.Path, entry.Cluster, message)
	}
}

// waitOutHold is a held part's result while its hold has not ended: what it
// was held for, and to run again when the hold ends. Nothing is called.
func (e *Engine) waitOutHold(entry *v1beta1.CompositionEntry) *nodeResult {
	out := &nodeResult{Healthy: entry.Healthy, Failed: entry.Failed, Message: entry.Message, Next: e.untilHoldEnds(entry)}
	for _, c := range entry.Hold.Conflicts {
		out.Conflicts = append(out.Conflicts, Conflict{Path: c.Path, Cluster: c.Cluster, Holder: c.Holder, Kind: c.Kind, At: c.At})
	}
	return out
}

func (e *Engine) untilHoldEnds(entry *v1beta1.CompositionEntry) time.Duration {
	return max(entry.Hold.Until.Sub(e.now()), time.Second)
}

// intervalOf is how often entry's #read runs once healthy: the interval it
// kept, else the controller's.
func (e *Engine) intervalOf(entry *v1beta1.CompositionEntry) time.Duration {
	if s, ok := mapOf(entry.Observed)[intervalKey].(string); ok {
		if d, err := time.ParseDuration(s); err == nil {
			return max(d, MinReadInterval)
		}
	}
	return e.readInterval()
}

// observe runs #read when it is due and judges health from what it kept:
// due on the first reconcile, on every one while unhealthy or correcting
// drift, and on its interval once healthy, or always with readAlways.
func (e *Engine) observe(ctx context.Context, entry *v1beta1.CompositionEntry, def *Definition, properties map[string]any, p Placement) (healthy, failed bool, message string, next time.Duration, err error) {
	observed := mapOf(entry.Observed)
	interval := e.intervalOf(entry)
	due := e.readAlways || observed == nil || !entry.Healthy
	if !due {
		at, perr := time.Parse(time.RFC3339, fmt.Sprint(observed["observedAt"]))
		due = perr != nil || e.now().Sub(at) >= interval || correctedSince(entry, at)
	}
	if due {
		r := newRun(e, entry, p)
		r.placements = e.placementsFor(def, entry.Path)
		v, runErr := e.run(ctx, r, def, "#read", properties, entry)
		if r.err != nil {
			return false, false, "", 0, r.err
		}
		if wait, msg, limited := r.rateLimited(); limited {
			// Nothing was learned, so the part stands as its last read left it.
			e.waitFor(entry, entry.InputHash, wait, msg)
			return entry.Healthy, entry.Failed, msg, wait, nil
		}
		if runErr != nil {
			return e.readFailure(entry, "#read: "+runErr.Error())
		}
		if errs := decodeErrs(v); len(errs) > 0 {
			return e.readFailure(entry, "#read: "+strings.Join(errs, "; "))
		}
		observed = map[string]any{"observedAt": e.now().UTC().Format(time.RFC3339)}
		for _, f := range []string{"exists", "drift", "keep"} {
			var x any
			if err := v.LookupPath(pathOf(f)).Decode(&x); err != nil {
				return e.readFailure(entry, fmt.Sprintf("#read: %s: %v", f, err))
			}
			observed[f] = x
		}
		interval = e.readInterval()
		if iv := v.LookupPath(pathOf("interval")); iv.Exists() {
			s, serr := iv.String()
			d, perr := time.ParseDuration(s)
			if serr != nil || perr != nil {
				return e.readFailure(entry, "#read: interval must be a duration such as 10m")
			}
			interval = max(d, MinReadInterval)
		}
		observed[intervalKey] = interval.String()
		if exists, _ := observed["exists"].(bool); !exists {
			// Gone from outside: #apply makes it again next reconcile.
			entry.Settled = false
		}
		var outputs map[string]any
		if o := v.LookupPath(pathOf("outputs")); o.Exists() && o.Decode(&outputs) == nil && len(outputs) > 0 {
			if field := e.secret.find(outputs); field != "" {
				return e.readFailure(entry, "#read: "+refuseSensitive("outputs", field).Error())
			}
			entry.Outputs = rawOf(outputs)
		}
		entry.Observed = rawOf(observed)
		e.correctDrift(entry, observed)
	}
	healthy, failed, message, err = judge(def, contextObserved(observed), mapOf(entry.Outputs))
	if err != nil {
		return false, false, err.Error(), e.recheck(), nil //nolint:nilerr // reported in the result: only a Store failure fails the reconcile
	}
	if healthy {
		at, _ := time.Parse(time.RFC3339, fmt.Sprint(observed["observedAt"]))
		next = max(interval-e.now().Sub(at), time.Second)
	}
	return healthy, failed, message, next, nil
}

// readFailure is observe's result for a #read that could not finish.
func (e *Engine) readFailure(entry *v1beta1.CompositionEntry, message string) (healthy, failed bool, msg string, next time.Duration, err error) {
	if e.unanswered != nil {
		e.unanswered(entry.Path, entry.Cluster, message)
	}
	return false, false, message, e.recheck(), nil
}

// correctedSince is whether drift was corrected at or after at, so the read
// that found it runs again to see the correction.
func correctedSince(entry *v1beta1.CompositionEntry, at time.Time) bool {
	n := len(entry.Corrections)
	return n > 0 && !entry.Corrections[n-1].Time.Before(at)
}

// correctDrift unsettles entry when the read just kept found drift, so #apply
// puts it back, unless the drift policy only reports or entry already made
// its maxCorrections within the window, when it is held instead. A read that
// finds no drift ends a hold.
func (e *Engine) correctDrift(entry *v1beta1.CompositionEntry, observed map[string]any) {
	var fields []string
	if list, ok := observed["drift"].([]any); ok {
		for _, f := range list {
			fields = append(fields, fmt.Sprint(f))
		}
	}
	if exists, _ := observed["exists"].(bool); !exists || len(fields) == 0 {
		entry.DriftHold = nil
		return
	}
	if e.Drift.Mode == DriftReport || e.Drift.observes() || entry.DriftHold != nil {
		return
	}
	now := e.now().UTC().Truncate(time.Second)
	window, limit := e.Drift.Window, e.Drift.MaxCorrections
	if window <= 0 {
		window = DefaultCorrectionWindow
	}
	if limit <= 0 {
		limit = DefaultMaxCorrections
	}
	var kept []metav1.Time
	for _, c := range entry.Corrections {
		if now.Sub(c.Time) < window {
			kept = append(kept, c)
		}
	}
	if len(kept) >= limit {
		entry.Corrections = kept
		entry.DriftHold = &v1beta1.CompositionDriftHold{InputHash: entry.InputHash, Fields: fields, Since: metav1.NewTime(now)}
		return
	}
	entry.Corrections = append(kept, metav1.NewTime(now))
	entry.Settled = false
}

func (e *Engine) reconcilePlain(ctx context.Context, entry *v1beta1.CompositionEntry, def *Definition, hash string, properties map[string]any, outputs workflowv1alpha1.StepOutputs, p Placement) (*nodeResult, error) {
	if e.Plain == nil {
		msg := fmt.Sprintf("%s is not a composition, and plain components cannot run here", entry.Type)
		return &nodeResult{Errs: []string{msg}, Message: msg, Next: e.recheck()}, nil
	}
	if field := e.secret.find(properties); field != "" {
		msg := refuseSensitive(entry.Path+" properties", field).Error()
		return &nodeResult{Errs: []string{msg}, Message: msg, Next: e.recheck()}, nil
	}
	c := PlainComponent{Path: entry.Path, Name: lastSegment(entry.Path), Type: entry.Type, Properties: properties, Outputs: outputs, Placement: p, Definition: def}
	var res *PlainResult
	var err error
	if entry.InputHash != hash || !entry.Settled {
		res, err = e.Plain.Apply(ctx, c)
		if err == nil {
			if gone := missing(entry.Objects, res.Objects); len(gone) > 0 {
				err = e.Plain.Delete(ctx, gone)
			}
		}
		if err == nil {
			entry.Objects, entry.InputHash, entry.Settled = res.Objects, hash, true
			entry.Properties = rawOf(properties)
		}
	} else {
		res, err = e.Plain.Check(ctx, c, entry.Objects)
	}
	if err != nil {
		entry.Settled, entry.Healthy, entry.Message = false, false, err.Error()
		if serr := e.Store.Save(ctx, entry); serr != nil {
			return nil, serr
		}
		return &nodeResult{Errs: []string{err.Error()}, Message: err.Error(), Next: e.recheck()}, nil
	}
	entry.Healthy, entry.Message, entry.Outputs = res.Healthy, res.Message, rawOf(res.Outputs)
	if res.Waiting != "" {
		entry.Message, entry.Outputs = res.Waiting, nil
	}
	if err := e.Store.Save(ctx, entry); err != nil {
		return nil, err
	}
	out := &nodeResult{Settled: true, Healthy: res.Healthy, Message: res.Message, Outputs: res.Outputs}
	if res.Waiting != "" {
		out.Settled, out.Outputs, out.Message = false, nil, res.Waiting
	}
	if !res.Healthy || !out.Settled {
		out.Next = e.recheck()
	}
	return out, nil
}

// removeUnasked deletes the children #apply no longer asked for, in the
// reverse of the order they were made. A delete that holds keeps the child,
// and the rest of the removal waits behind it; the hold is returned as the
// message. From one that something runs before, they are left to PruneDropped
// instead, and entry is done with them.
func (e *Engine) removeUnasked(ctx context.Context, entry *v1beta1.CompositionEntry, asked []v1beta1.CompositionChild) ([]v1beta1.CompositionChild, string, error) {
	wanted := map[string]bool{}
	for _, c := range asked {
		wanted[c.Name] = true
	}
	kept := append([]v1beta1.CompositionChild{}, asked...)
	waits := false
	for i := len(entry.Children) - 1; i >= 0; i-- {
		c := entry.Children[i]
		if wanted[c.Name] {
			continue
		}
		if !waits {
			var err error
			if waits, err = e.holdsIn(ctx, entry.Path+"/"+c.Name, clusterOf(entry, c)); err != nil {
				return nil, "", err
			}
		}
		if waits {
			if err := e.drop(ctx, entry, c, i); err != nil {
				return nil, "", err
			}
			continue
		}
		res := &DeleteResult{}
		if err := e.deleteChild(ctx, entry, c, res); err != nil {
			return nil, "", err
		}
		if len(res.Held) > 0 {
			for _, behind := range entry.Children[:i+1] {
				if !wanted[behind.Name] {
					kept = append(kept, behind)
				}
			}
			return kept, res.Held[0].Message(), nil
		}
	}
	return kept, "", nil
}

// RecordedParts are the inner parts of the component at path as last
// recorded, for a placement reported without running it.
func (e *Engine) RecordedParts(path, cluster string) []Part {
	entry := e.Store.Get(path, cluster)
	if entry == nil {
		return nil
	}
	return e.parts(entry)
}

func (e *Engine) parts(entry *v1beta1.CompositionEntry) []Part {
	var parts []Part
	for _, c := range entry.Children {
		child := e.Store.Get(entry.Path+"/"+c.Name, clusterOf(entry, c))
		if child == nil {
			continue
		}
		parts = append(parts, Part{Path: child.Path, Type: child.Type, Healthy: child.Healthy, Failed: child.Failed,
			Message: child.Message, Outputs: mapOf(child.Outputs), Migrating: child.Migrating})
		parts = append(parts, e.parts(child)...)
	}
	return parts
}

// inputHash is what decides whether #apply runs again: the definition's
// revision, the properties and the placement.
func inputHash(revision string, properties map[string]any, p Placement) (string, error) {
	b, err := json.Marshal(map[string]any{"revision": revision, "properties": properties, "cluster": p.Cluster, "namespace": p.Namespace})
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:16]), nil
}

func mergeChildren(have, asked []v1beta1.CompositionChild) []v1beta1.CompositionChild {
	out := append([]v1beta1.CompositionChild{}, have...)
	for _, c := range asked {
		found := false
		for i := range out {
			if out[i].Name == c.Name {
				out[i], found = c, true
			}
		}
		if !found {
			out = append(out, c)
		}
	}
	return out
}

func unsettled(r *run) []string {
	var names []string
	for _, c := range r.children {
		if !r.results[c.Name].Settled {
			names = append(names, c.Name)
		}
	}
	return names
}

func missing(had, have []common.ClusterObjectReference) []common.ClusterObjectReference {
	keep := map[string]bool{}
	for _, o := range have {
		keep[objectKey(o)] = true
	}
	var gone []common.ClusterObjectReference
	for _, o := range had {
		if !keep[objectKey(o)] {
			gone = append(gone, o)
		}
	}
	return gone
}

func objectKey(o common.ClusterObjectReference) string {
	return strings.Join([]string{o.Cluster, o.APIVersion, o.Kind, o.Namespace, o.Name}, "/")
}

func soonest(a, b time.Duration) time.Duration {
	if a == 0 || (b != 0 && b < a) {
		return b
	}
	return a
}

func lastSegment(path string) string {
	return path[strings.LastIndex(path, "/")+1:]
}
