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

package accessrules

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/pkg/errors"
	"k8s.io/apimachinery/pkg/runtime/schema"

	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/renderscope"
)

// Namespace is what the rules see of a namespace.
type Namespace = renderscope.Namespace

// Source is the rule that granted an access.
type Source struct {
	// Config is the Config's namespace/name.
	Config string
	// Rule is the rule's name; empty for a namespace-sharing Config.
	Rule string
	// Report asks for every use to be logged, recorded and counted.
	Report bool
}

type peers struct {
	from   selector
	except kinds
}

func compilePeers(p *Peers, field string) (*peers, error) {
	if p == nil {
		return nil, nil
	}
	from, err := compileSelector(p.Namespaces, field+".namespaces")
	if err != nil {
		return nil, err
	}
	except, err := compileKinds(p.Except, field+".except", true)
	if err != nil {
		return nil, err
	}
	return &peers{from: from, except: except}, nil
}

func (p *peers) covers(consumer Namespace, gk schema.GroupKind) bool {
	return p != nil && p.from.matches(consumer) && !p.except.has(gk)
}

type limit struct {
	set     bool
	enabled bool
	within  *selector
}

func compileLimit(l *SharingLimit, field string) (limit, error) {
	if l == nil {
		return limit{}, nil
	}
	out := limit{set: true, enabled: l.Enabled == nil || *l.Enabled}
	if l.Within != nil {
		w, err := compileSelector(*l.Within, field+".within")
		if err != nil {
			return out, err
		}
		out.within = &w
	}
	return out, nil
}

type namespaceRule struct {
	src         Source
	namespaces  selector
	read, write *peers
	expires     time.Time
}

type configRule struct {
	src        Source
	namespaces selector
	from       selector
	filter     ConfigFilter
	expires    time.Time
}

type clusterRule struct {
	src               Source
	namespaces        selector
	write, read, refs kinds
	expires           time.Time
	// tenant is set when the rule selects Tenants' projects; names then holds each write entry's names.
	tenant *tenantSelector
	names  []writeNames
	prefix bool
}

type writeNames struct {
	kinds kinds
	names []string
}

type platformRule struct {
	src                          Source
	sel                          tenantSelector
	namespaces                   []string
	configs, configMaps, secrets bool
	kinds                        []verbKinds
	expires                      time.Time
}

type verbKinds struct {
	kinds kinds
	verbs []string
}

type configShare struct {
	from   selector
	filter ConfigFilter
}

type sharing struct {
	src         Source
	read, write *peers
	configs     []configShare
}

// Part is one Config's rules, parsed and checked.
type Part struct {
	namespaceRules []namespaceRule
	configRules    []configRule
	clusterRules   []clusterRule
	platformRules  []platformRule
	sharing        *sharing
	namespace      string
	limits         []limit
	configLimits   []limit
}

// Parse reads the properties of the Config namespace/name of template. It
// refuses what would grant other than its author meant: an unknown field, a
// selector matching every namespace, a kind it cannot read, an admin template
// outside the system definition namespace.
func Parse(namespace, name, template string, raw []byte) (*Part, error) {
	src := Source{Config: namespace + "/" + name}
	if AdminTemplate(template) && namespace != oam.SystemDefinitionNamespace {
		return nil, errors.Errorf("a %s Config is honoured only in namespace %s", template, oam.SystemDefinitionNamespace)
	}
	if len(raw) == 0 {
		raw = []byte("{}")
	}
	p := &Part{namespace: namespace}
	var err error
	switch template {
	case TemplateNamespaceAccess:
		err = p.parseNamespaceAccess(raw, src)
	case TemplateClusterScopedAccess:
		err = p.parseClusterScopedAccess(raw, src)
	case TemplateNamespaceSharing:
		err = p.parseNamespaceSharing(raw, src)
	case TemplatePlatformNamespaceAccess:
		err = p.parsePlatformNamespaceAccess(raw, src)
	default:
		err = errors.Errorf("%s is not an access-rule template", template)
	}
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (p *Part) parseNamespaceAccess(raw []byte, src Source) error {
	var props NamespaceAccess
	if err := strictUnmarshal(raw, &props); err != nil {
		return errors.Wrap(err, "properties")
	}
	seen := map[string]bool{}
	for i, r := range props.Rules {
		field := fieldAt("rules", i)
		c, err := compileCommon(r.Common, field, seen, src)
		if err != nil {
			return err
		}
		if r.ReadableFrom == nil && r.WritableFrom == nil {
			return errors.Errorf("%s: set readableFrom, writableFrom or both", field)
		}
		nr := namespaceRule{src: c.src, namespaces: c.namespaces, expires: c.expires}
		if nr.read, err = compilePeers(r.ReadableFrom, field+".readableFrom"); err != nil {
			return err
		}
		if nr.write, err = compilePeers(r.WritableFrom, field+".writableFrom"); err != nil {
			return err
		}
		p.namespaceRules = append(p.namespaceRules, nr)
	}
	l, err := compileLimit(props.Sharing, "sharing")
	if err != nil {
		return err
	}
	p.limits = append(p.limits, l)
	if props.Configs == nil {
		return nil
	}
	for i, r := range props.Configs.Rules {
		field := fieldAt("configs.rules", i)
		c, err := compileCommon(r.Common, field, seen, src)
		if err != nil {
			return err
		}
		from, err := compileSelector(r.ReadableFrom, field+".readableFrom")
		if err != nil {
			return err
		}
		if err := compileFilter(r.ConfigFilter, field); err != nil {
			return err
		}
		p.configRules = append(p.configRules, configRule{src: c.src, namespaces: c.namespaces, from: from,
			filter: r.ConfigFilter, expires: c.expires})
	}
	l, err = compileLimit(props.Configs.Sharing, "configs.sharing")
	if err != nil {
		return err
	}
	p.configLimits = append(p.configLimits, l)
	return nil
}

func (p *Part) parseClusterScopedAccess(raw []byte, src Source) error {
	var props ClusterScopedAccess
	if err := strictUnmarshal(raw, &props); err != nil {
		return errors.Wrap(err, "properties")
	}
	seen := map[string]bool{}
	for i, r := range props.Rules {
		field := fieldAt("rules", i)
		var cr clusterRule
		if r.selectsTenants() {
			sel, err := compileTenantSelection(r.TenantSelection, field)
			if err != nil {
				return err
			}
			if len(r.Namespaces.Names) > 0 || len(r.Namespaces.MatchLabels) > 0 {
				return errors.Errorf("%s: select namespaces, or tenants and projects, not both", field)
			}
			if err := checkRuleName(r.Name, field, seen); err != nil {
				return err
			}
			exp, err := parseExpiry(r.Expires, field+".expires")
			if err != nil {
				return err
			}
			s := src
			s.Rule, s.Report = r.Name, r.Report
			cr = clusterRule{src: s, expires: exp, tenant: &sel, prefix: r.EnforceTenantPrefix}
			for j, w := range r.Write {
				wf := fmt.Sprintf("%s.write[%d]", field, j)
				if len(w.Names) == 0 {
					return errors.Errorf("%s: a rule selecting tenants or projects names the objects it writes; write [\"*\"] for every name", wf)
				}
				k, err := compileKinds([]string{w.Kind}, wf+".kind", false)
				if err != nil {
					return err
				}
				cr.names = append(cr.names, writeNames{kinds: k, names: w.Names})
			}
		} else {
			if r.EnforceTenantPrefix {
				return errors.Errorf("%s: enforceTenantPrefix applies to rules selecting tenants or projects", field)
			}
			c, err := compileCommon(r.Common, field, seen, src)
			if err != nil {
				return err
			}
			cr = clusterRule{src: c.src, namespaces: c.namespaces, expires: c.expires}
		}
		var err error
		var write []string
		for _, w := range r.Write {
			write = append(write, w.Kind)
		}
		if cr.write, err = compileKinds(write, field+".write", false); err != nil {
			return err
		}
		if cr.read, err = compileKinds(r.Read, field+".read", false); err != nil {
			return err
		}
		if cr.refs, err = compileKinds(r.RefObjects, field+".refObjects", false); err != nil {
			return err
		}
		if cr.write.empty() && cr.read.empty() && cr.refs.empty() {
			return errors.Errorf("%s: set write, read, refObjects or several", field)
		}
		p.clusterRules = append(p.clusterRules, cr)
	}
	return nil
}

func (p *Part) parseNamespaceSharing(raw []byte, src Source) error {
	var props NamespaceSharing
	if err := strictUnmarshal(raw, &props); err != nil {
		return errors.Wrap(err, "properties")
	}
	s := &sharing{src: src}
	var err error
	if s.read, err = compilePeers(props.ReadableBy, "readableBy"); err != nil {
		return err
	}
	if s.write, err = compilePeers(props.WritableBy, "writableBy"); err != nil {
		return err
	}
	for i, c := range props.Configs {
		field := fieldAt("configs", i)
		from, err := compileSelector(c.Namespaces, field+".namespaces")
		if err != nil {
			return err
		}
		if err := compileFilter(c.ConfigFilter, field); err != nil {
			return err
		}
		s.configs = append(s.configs, configShare{from: from, filter: c.ConfigFilter})
	}
	p.sharing = s
	return nil
}

type common struct {
	src        Source
	namespaces selector
	expires    time.Time
}

func compileCommon(c Common, field string, seen map[string]bool, src Source) (common, error) {
	if err := checkRuleName(c.Name, field, seen); err != nil {
		return common{}, err
	}
	ns, err := compileSelector(c.Namespaces, field+".namespaces")
	if err != nil {
		return common{}, err
	}
	exp, err := parseExpiry(c.Expires, field+".expires")
	if err != nil {
		return common{}, err
	}
	src.Rule, src.Report = c.Name, c.Report
	return common{src: src, namespaces: ns, expires: exp}, nil
}

// Set is every Config's rules together.
type Set struct {
	namespaceRules []namespaceRule
	configRules    []configRule
	clusterRules   []clusterRule
	platformRules  []platformRule
	sharing        map[string][]*sharing
	limit          limit
	configLimit    limit
}

// NewSet combines parts. Where several namespace-access Configs limit
// sharing, the strictest applies: sharing is off if any turns it off, and a
// namespace must be within every within.
func NewSet(parts ...*Part) *Set {
	s := &Set{sharing: map[string][]*sharing{}, limit: limit{enabled: true}, configLimit: limit{enabled: true}}
	var withins, configWithins []*selector
	for _, p := range parts {
		if p == nil {
			continue
		}
		s.namespaceRules = append(s.namespaceRules, p.namespaceRules...)
		s.configRules = append(s.configRules, p.configRules...)
		s.clusterRules = append(s.clusterRules, p.clusterRules...)
		s.platformRules = append(s.platformRules, p.platformRules...)
		if p.sharing != nil {
			s.sharing[p.namespace] = append(s.sharing[p.namespace], p.sharing)
		}
		for _, l := range p.limits {
			if l.set && !l.enabled {
				s.limit.enabled = false
			}
			if l.within != nil {
				withins = append(withins, l.within)
			}
		}
		for _, l := range p.configLimits {
			if l.set && !l.enabled {
				s.configLimit.enabled = false
			}
			if l.within != nil {
				configWithins = append(configWithins, l.within)
			}
		}
	}
	s.limit.within = allOf(withins)
	s.configLimit.within = allOf(configWithins)
	return s
}

// SelectorLabels returns the label keys any rule, sharing or limit matches
// namespaces on.
func (s *Set) SelectorLabels() map[string]bool {
	out := map[string]bool{}
	if s == nil {
		return out
	}
	addPeers := func(p *peers) {
		if p != nil {
			p.from.labelKeys(out)
		}
	}
	for i := range s.namespaceRules {
		r := &s.namespaceRules[i]
		r.namespaces.labelKeys(out)
		addPeers(r.read)
		addPeers(r.write)
	}
	for i := range s.configRules {
		s.configRules[i].namespaces.labelKeys(out)
		s.configRules[i].from.labelKeys(out)
	}
	for i := range s.clusterRules {
		s.clusterRules[i].namespaces.labelKeys(out)
	}
	for _, list := range s.sharing {
		for _, sh := range list {
			addPeers(sh.read)
			addPeers(sh.write)
			for i := range sh.configs {
				sh.configs[i].from.labelKeys(out)
			}
		}
	}
	if s.limit.within != nil {
		s.limit.within.labelKeys(out)
	}
	if s.configLimit.within != nil {
		s.configLimit.within.labelKeys(out)
	}
	return out
}

// allOf is a selector matching what every one of sels matches, as a
// predicate wrapped in a selector-shaped value.
func allOf(sels []*selector) *selector {
	if len(sels) == 0 {
		return nil
	}
	if len(sels) == 1 {
		return sels[0]
	}
	return &selector{all: sels}
}

func (l limit) allows(consumer Namespace) bool {
	return l.enabled && (l.within == nil || l.within.matches(consumer))
}

func live(expires, now time.Time) bool { return expires.IsZero() || now.Before(expires) }

// CrossNamespace returns the rule that lets an Application in consumer read
// or write objects of gk in target, or nil. Built-in exclusions (Secrets, and
// for writes RBAC and the like) are the caller's to refuse first.
func (s *Set) CrossNamespace(now time.Time, access renderscope.Access, consumer, target Namespace, gk schema.GroupKind) *Source {
	if s == nil || consumer.Name == target.Name || Isolated(target.Annotations) {
		return nil
	}
	pick := func(read, write *peers) *peers {
		if access == renderscope.Write {
			return write
		}
		return read
	}
	for i := range s.namespaceRules {
		r := &s.namespaceRules[i]
		if live(r.expires, now) && r.namespaces.matches(target) && pick(r.read, r.write).covers(consumer, gk) {
			return &r.src
		}
	}
	if src := s.platform(now, consumer, target, func(r *platformRule) bool { return r.allows(access, gk) }); src != nil {
		return src
	}
	if !s.limit.allows(consumer) {
		return nil
	}
	for _, sh := range s.sharing[target.Name] {
		if pick(sh.read, sh.write).covers(consumer, gk) {
			return &sh.src
		}
	}
	return nil
}

// platform returns the first live platform-namespace-access rule taking
// consumer into target for which ok holds. A project's or Tenant's namespace
// is never a platform namespace, whatever a rule names.
func (s *Set) platform(now time.Time, consumer, target Namespace, ok func(*platformRule) bool) *Source {
	if target.Annotations[AnnotationProjectRef] != "" || target.Annotations[AnnotationTenantNamespace] != "" || target.Labels[labelTenant] != "" || strings.HasPrefix(target.Name, tenantNamespacePrefix) {
		return nil
	}
	for i := range s.platformRules {
		r := &s.platformRules[i]
		if live(r.expires, now) && slices.Contains(r.namespaces, target.Name) && r.sel.matches(consumer, r.src.Rule, AnnotationPlatformNamespaceRules) && ok(r) {
			return &r.src
		}
	}
	return nil
}

// allows reports whether the rule opens gk for access: the ConfigMap switch
// for reads, or a kind listed with a verb of the access.
func (r *platformRule) allows(access renderscope.Access, gk schema.GroupKind) bool {
	if gk == (schema.GroupKind{Kind: "ConfigMap"}) && access == renderscope.Read && r.configMaps {
		return true
	}
	verbs := writeVerbs
	if access == renderscope.Read {
		verbs = readVerbs
	}
	for _, k := range r.kinds {
		if k.kinds.has(gk) && slices.ContainsFunc(k.verbs, func(v string) bool { return slices.Contains(verbs, v) }) {
			return true
		}
	}
	return false
}

var (
	readVerbs  = []string{"get", "list", "watch"}
	writeVerbs = []string{"create", "update", "patch"}
)

// ClusterScoped returns the rule that lets an Application in app read or
// write cluster-scoped objects of gk, or nil.
func (s *Set) ClusterScoped(now time.Time, access renderscope.Access, app Namespace, gk schema.GroupKind) *Source {
	if s == nil {
		return nil
	}
	for i := range s.clusterRules {
		r := &s.clusterRules[i]
		k := r.read
		if access == renderscope.Write {
			k = r.write
		}
		if live(r.expires, now) && r.applies(app) && k.has(gk) {
			return &r.src
		}
	}
	return nil
}

// ClusterScopedObject returns the rule that lets an Application in app write
// the cluster-scoped object gk/name on cluster, or nil. A rule selecting
// namespaces covers every name and cluster.
func (s *Set) ClusterScopedObject(now time.Time, app Namespace, cluster string, gk schema.GroupKind, name string) *Source {
	if s == nil {
		return nil
	}
	for i := range s.clusterRules {
		r := &s.clusterRules[i]
		if !live(r.expires, now) || !r.applies(app) {
			continue
		}
		if r.tenant == nil {
			if r.write.has(gk) {
				return &r.src
			}
			continue
		}
		if !r.tenant.onCluster(cluster) || (r.prefix && !strings.HasPrefix(name, ownTenant(app)+"-")) {
			continue
		}
		for _, w := range r.names {
			if w.kinds.has(gk) && matchesAny(w.names, name) {
				return &r.src
			}
		}
	}
	return nil
}

// ClusterScopedGrant is what a rule for Tenants or projects opens of a cluster-scoped object.
type ClusterScopedGrant int

const (
	// ClusterScopedNone opens nothing.
	ClusterScopedNone ClusterScopedGrant = iota
	// ClusterScopedRead opens every object of the kind to reading.
	ClusterScopedRead ClusterScopedGrant = 1
	// ClusterScopedWrite opens the name to writing, for an object of the project's own Tenant.
	ClusterScopedWrite ClusterScopedGrant = 2
)

// ClusterScopedRequest is what the rules for Tenants and projects, those selecting namespaces apart, open to an
// Application in app of the cluster-scoped object gk/name on cluster, or with no name of all of the kind: the grants
// add up.
func (s *Set) ClusterScopedRequest(now time.Time, app Namespace, cluster string, gk schema.GroupKind, name string) ClusterScopedGrant {
	out := ClusterScopedNone
	if s == nil {
		return out
	}
	for i := range s.clusterRules {
		r := &s.clusterRules[i]
		if r.tenant == nil || !live(r.expires, now) || !r.applies(app) || !r.tenant.onCluster(cluster) {
			continue
		}
		if r.read.has(gk) {
			out |= ClusterScopedRead
		}
		if name == "" || (r.prefix && !strings.HasPrefix(name, ownTenant(app)+"-")) {
			continue
		}
		for _, w := range r.names {
			if w.kinds.has(gk) && matchesAny(w.names, name) {
				out |= ClusterScopedWrite
			}
		}
	}
	return out
}

func (r *clusterRule) applies(app Namespace) bool {
	if r.tenant != nil {
		return r.tenant.matches(app, r.src.Rule, AnnotationClusterScopedRules)
	}
	return r.namespaces.matches(app)
}

// ClusterScopedGained returns a live rule that gives Applications in target
// a cluster-scoped kind, to write, read or refer to, that owner does not
// hold, or nil. ownerWrites are the kinds owner's Namespace annotation lets
// it write.
func (s *Set) ClusterScopedGained(now time.Time, owner, target Namespace, ownerWrites map[schema.GroupKind]struct{}) *Source {
	if s == nil {
		return nil
	}
	var held [3][]kinds // write, read, refs of the rules owner has
	for i := range s.clusterRules {
		r := &s.clusterRules[i]
		if live(r.expires, now) && r.namespaces.matches(owner) {
			held[0] = append(held[0], r.write)
			held[1] = append(held[1], r.read)
			held[2] = append(held[2], r.refs)
		}
	}
	holds := func(which int, gk schema.GroupKind) bool {
		if which == 0 {
			if _, ok := ownerWrites[gk]; ok {
				return true
			}
		}
		for _, k := range held[which] {
			if k.has(gk) {
				return true
			}
		}
		return false
	}
	holdsGroup := func(which int, group string) bool {
		for _, k := range held[which] {
			if k.holdsGroup(group) {
				return true
			}
		}
		return false
	}
	for i := range s.clusterRules {
		r := &s.clusterRules[i]
		if !live(r.expires, now) || !r.namespaces.matches(target) || r.namespaces.matches(owner) {
			continue
		}
		for which, k := range [3]kinds{r.write, r.read, r.refs} {
			for gk := range k.exact {
				if !holds(which, gk) {
					return &r.src
				}
			}
			for _, g := range k.groups {
				if !holdsGroup(which, g) {
					return &r.src
				}
			}
		}
	}
	return nil
}

// RefObjects returns the rule that lets a ref-objects component of an
// Application in app refer to cluster-scoped objects of gk, or nil.
func (s *Set) RefObjects(now time.Time, app Namespace, gk schema.GroupKind) *Source {
	if s == nil {
		return nil
	}
	for i := range s.clusterRules {
		r := &s.clusterRules[i]
		if live(r.expires, now) && r.namespaces.matches(app) && r.refs.has(gk) {
			return &r.src
		}
	}
	return nil
}

// ConfigRead returns the rule that lets an Application in consumer read the
// Config name, made from template, in target, or nil. name is empty for a
// list of template's Configs. Sensitive templates are the caller's to refuse
// first.
func (s *Set) ConfigRead(now time.Time, consumer, target Namespace, template, name string) *Source {
	if s == nil || consumer.Name == target.Name || Isolated(target.Annotations) {
		return nil
	}
	for i := range s.configRules {
		r := &s.configRules[i]
		if live(r.expires, now) && r.namespaces.matches(target) && r.from.matches(consumer) && r.filter.covers(template, name) {
			return &r.src
		}
	}
	if src := s.platform(now, consumer, target, func(r *platformRule) bool { return r.configs }); src != nil {
		return src
	}
	if !s.configLimit.allows(consumer) {
		return nil
	}
	for _, sh := range s.sharing[target.Name] {
		for _, c := range sh.configs {
			if c.from.matches(consumer) && c.filter.covers(template, name) {
				return &sh.src
			}
		}
	}
	return nil
}

// Expired returns the rules that have expired by now.
func (s *Set) Expired(now time.Time) []Source {
	if s == nil {
		return nil
	}
	var out []Source
	for _, r := range s.namespaceRules {
		if !live(r.expires, now) {
			out = append(out, r.src)
		}
	}
	for _, r := range s.configRules {
		if !live(r.expires, now) {
			out = append(out, r.src)
		}
	}
	for _, r := range s.clusterRules {
		if !live(r.expires, now) {
			out = append(out, r.src)
		}
	}
	for _, r := range s.platformRules {
		if !live(r.expires, now) {
			out = append(out, r.src)
		}
	}
	return out
}
