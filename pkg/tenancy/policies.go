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

package tenancy

import (
	"fmt"
	"reflect"
	"slices"
	"strings"

	admissionv1 "k8s.io/api/admissionregistration/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apiserver/pkg/authentication/serviceaccount"
	"k8s.io/apiserver/pkg/authentication/user"
	"k8s.io/utils/ptr"

	accessv1alpha1 "github.com/oam-dev/kubevela/apis/access.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/onclusters"
	"github.com/oam-dev/kubevela/pkg/access/people"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/access/sessions"
	"github.com/oam-dev/kubevela/pkg/accessrules"
)

// tenantOwnedFields are the Project fields only its tenant admins may change (KEP-2.36, Who writes which fields).
var tenantOwnedFields = []string{"attributes", "localDefinitions", "clusters", "envs", "allowedDestinations", "grants", "reads", "uses", "sharingRules", "clusterScopedRules", "platformNamespaceRules", "operations", "operateClusters"}

// SystemControllers are the Kubernetes controllers that write what the guards protect: role aggregation, and
// namespace and garbage collection deleting a namespace's bindings with it.
var SystemControllers = []string{
	"system:kube-controller-manager",
	"system:serviceaccount:kube-system:clusterrole-aggregation-controller",
	"system:serviceaccount:kube-system:namespace-controller",
	"system:serviceaccount:kube-system:generic-garbage-collector",
}

// grantable matches the roles a Tenant's admins may grant: those vela-access writes that give KubeVela's own verbs on what
// Applications are made of. Not vela:system, which stays when a hub turns vela:all off, nor those that reach a Tenant, a
// project or a cluster, which have fields of their own.
const grantable = "^vela:(all|all:use|(definitions|packages|operations|templates|planes):.+)$"

// ownAccounts are what the usernames of ServiceAccounts in KubeVela's own namespaces start with: the Platform's, and any
// that controllers run in.
func ownAccounts(controllers []string) []string {
	const sa = "system:serviceaccount:"
	out := []string{sa + PlatformTenant() + ":"}
	for _, c := range controllers {
		ns, _, ok := strings.Cut(strings.TrimPrefix(c, sa), ":")
		if own := sa + ns + ":"; ok && strings.HasPrefix(c, sa) && !slices.Contains(SystemControllers, c) && !slices.Contains(out, own) {
			out = append(out, own)
		}
	}
	return out
}

// Policies are the ValidatingAdmissionPolicies that guard what the Tenant controller owns. controllers are the
// usernames allowed past the guards, the Tenant controller's own among them.
func Policies(controllers []string) ([]admissionv1.ValidatingAdmissionPolicy, []admissionv1.ValidatingAdmissionPolicyBinding) {
	quoted := make([]string, len(controllers))
	for i, c := range controllers {
		quoted[i] = "'" + c + "'"
	}
	isController := "request.userInfo.username in [" + strings.Join(quoted, ", ") + "]"
	canUpdate := func(nameExpr string) string {
		return "authorizer.group('core.oam.dev').resource('tenants').name(" + nameExpr + ").check('update').allowed()"
	}
	hubAdmin := "authorizer.group('core.oam.dev').resource('tenants').check('update').allowed()"
	label := func(obj, key string) string {
		return "(" + obj + " != null && has(" + obj + ".metadata.labels) && '" + key + "' in " + obj + ".metadata.labels ? " + obj + ".metadata.labels['" + key + "'] : '')"
	}
	// ownerTenant is the Tenant a namespace belongs to: a project namespace's, or a Tenant namespace's own.
	ownerTenant := "(" + label("namespaceObject", LabelTenant) + " != '' ? " + label("namespaceObject", LabelTenant) + " : " + label("namespaceObject", LabelTenantNamespace) + ")"
	changed := func(key string) string {
		return label("object", key) + " != " + label("oldObject", key)
	}
	annotation := func(obj, key string) string {
		return obj + ".metadata.?annotations[?'" + key + "'].orValue('')"
	}
	field := func(obj, f string) string { return obj + ".?spec.?" + f + ".orValue(null)" }
	// reaching are a Project's environments that go outside its own name.
	reaching := func(obj string) string {
		return obj + ".?spec.?environments.orValue([]).filter(e, has(e.namespace) || has(e.allowedDestinations) || has(e.adoption))"
	}
	platform := "'" + PlatformTenant() + "'"
	// A Project's Tenant is the namespace it lives in.
	inTenantNS := "(request.namespace == " + platform + " || (request.namespace.startsWith('" + TenantNamespacePrefix + "') && size(request.namespace) > " + fmt.Sprint(len(TenantNamespacePrefix)) + "))"
	tenantOf := "(request.namespace == " + platform + " ? " + platform + " : request.namespace.substring(" + fmt.Sprint(len(TenantNamespacePrefix)) + "))"
	movedFrom := annotation("object", AnnotationMovedFrom)
	// A move is a Project's creation; the controller gives it only what the old one held.
	isMove := "request.operation == 'CREATE' && " + movedFrom + " != '' && " + canUpdate(movedFrom) + " && variables.tenantAdmin"
	newNS := field("object", "namespace")
	isTenants := "(request.resource.resource == 'tenants')"

	meta := func(obj, f, none string) string { return obj + ".metadata.?" + f + ".orValue(" + none + ")" }
	same := func(f, none string) string { return meta("object", f, none) + " == " + meta("oldObject", f, none) }
	// Anybody with every right in a namespace has the one to finalizers, so it takes an account of KubeVela's own too.
	holdsCluster := strings.Join([]string{"request.operation == 'UPDATE'", "request.resource.group == '" + SpokeClusterGVK.Group + "'", "request.resource.resource == 'spokeclusters'",
		"['" + strings.Join(ownAccounts(controllers), "', '") + "'].exists(p, request.userInfo.username.startsWith(p))",
		same("labels", "{}"), same("annotations", "{}"), same("ownerReferences", "[]"), "object.?spec.orValue(null) == oldObject.?spec.orValue(null)",
		"authorizer.group('" + SpokeClusterGVK.Group + "').resource('spokeclusters').subresource('finalizers').namespace(request.namespace).name(request.name).check('update').allowed()"}, " && ")

	var aboveUnchanged []string
	for _, f := range aboveFields {
		aboveUnchanged = append(aboveUnchanged, field("object", f)+" == "+field("oldObject", f))
	}

	var fieldsUnchanged []string
	for _, f := range tenantOwnedFields {
		fieldsUnchanged = append(fieldsUnchanged, field("object", f)+" == "+field("oldObject", f))
	}

	ops := func(o ...admissionv1.OperationType) []admissionv1.OperationType { return o }
	rule := func(group, resource string, o []admissionv1.OperationType) admissionv1.NamedRuleWithOperations {
		return admissionv1.NamedRuleWithOperations{RuleWithOperations: admissionv1.RuleWithOperations{Operations: o,
			Rule: admissionv1.Rule{APIGroups: []string{group}, APIVersions: []string{"*"}, Resources: []string{resource}}}}
	}
	// A role's ServiceAccount is shared, so whoever asks or answers as one gives the credential that says whose session
	// it is. Nobody else has one to give.
	credential := func(obj string) string { return annotation(obj, sessions.AnnotationCredential) }
	ownCredential := "(request.userInfo.username.matches('^" + serviceaccount.ServiceAccountUsernamePrefix + "[^:]+:" + sessions.RolePrefix + "') ? " +
		credential("object") + " != '' && " + credential("object") + " == request.userInfo.?extra[?'" + user.CredentialIDKey + "'][?0].orValue('') : " +
		credential("object") + " == '')"
	credentialMessage := "in a role, " + sessions.AnnotationCredential + " is the credential ID the API server gives the session, and otherwise it is left out: vela access sets it"
	// mayAnswer is whether somebody holds verb on the role of the session they write to.
	mayAnswer := func(verb string) string {
		return "authorizer.group('access.oam.dev').resource('roles').namespace(request.namespace).name(oldObject.spec.role).check('" + verb + "').allowed()"
	}
	tokenFor := annotation("object", corev1.ServiceAccountNameKey)
	type spec struct {
		name     string
		selector *metav1.LabelSelector
		// retired judges the write against each retired namespace, as params.
		retired     bool
		rules       []admissionv1.NamedRuleWithOperations
		conditions  []admissionv1.MatchCondition
		variables   []admissionv1.Variable
		validations []admissionv1.Validation
	}
	cu := ops(admissionv1.Create, admissionv1.Update)
	cud := ops(admissionv1.Create, admissionv1.Update, admissionv1.Delete)
	// restart is an annotation that asks for the failed Operation to run again that something waits for: a removal or an
	// upgrade, as of says, which condition says is held.
	type restart struct{ name, annotation, condition, of, on, verb, use string }
	// The controller asks the Operation in the name the annotation gives, so only the API server's word for it stands.
	restarts := func(r restart, rules ...admissionv1.NamedRuleWithOperations) spec {
		by := annotation("object", r.annotation)
		return spec{
			name:  r.name,
			rules: rules,
			conditions: []admissionv1.MatchCondition{{Name: "not-the-controller", Expression: "!(" + isController + ")"},
				{Name: "asked", Expression: by + " != '' && (request.operation == 'CREATE' || " + by + " != " + annotation("oldObject", r.annotation) + ")"}},
			validations: []admissionv1.Validation{
				{Expression: "request.operation == 'UPDATE' && " + r.on + " && oldObject.?status.?conditions.orValue([]).exists(c, c.type == '" +
					r.condition + "' && c.status == 'True' && c.reason in ['" + RemovalOperationFailed + "', '" + RemovalRestartRefused + "'])",
					Message: "there is nothing to restart: " + r.annotation + " is for when the Operation of its " + r.of + " has failed"},
				{Expression: by + " == request.userInfo.username",
					Message: "whoever asks sets " + r.annotation + " to their own name, or uses " + r.use},
				{Expression: "authorizer.group('core.oam.dev').resource(request.resource.resource).namespace(request.?namespace.orValue('')).name(object.metadata.name).check('" + r.verb + "').allowed()",
					Message: "only somebody who may " + r.verb + " it may restart its " + r.of},
			},
		}
	}
	specs := []spec{
		{
			name:  "vela-tenancy-namespace-label",
			rules: []admissionv1.NamedRuleWithOperations{rule("", "namespaces", cu)},
			conditions: []admissionv1.MatchCondition{{Name: "label-changed",
				Expression: changed(LabelTenant) + " || " + changed(LabelRetired) + " || " + changed(LabelManaged) + " || " + changed(LabelProject) + " || " + changed(LabelEnvironment) + " || " + strings.Join(annotationsChanged(namespaceAnnotationKeys), " || ")}},
			// A hub admin says a removed Tenant's name may be used again. What else they may not change stays as it was.
			validations: []admissionv1.Validation{{Expression: isController + " || (request.operation == 'UPDATE' && object.metadata.name.startsWith('" + TenantNamespacePrefix + "') && " +
				label("oldObject", LabelRetired) + " == 'true' && " + label("object", LabelRetired) + " == '" + NameCleared + "' && !(" + changed(LabelTenant) + " || " + changed(LabelManaged) + " || " +
				changed(LabelProject) + " || " + changed(LabelEnvironment) + " || " + strings.Join(annotationsChanged(namespaceAnnotationKeys), " || ") + ") && " + hubAdmin + ")",
				Message: "the " + LabelTenant + ", " + LabelRetired + ", " + LabelManaged + ", " + LabelProject + " and " + LabelEnvironment + " labels are the Tenant controller's, and so are the namespace's tenant.oam.dev annotations: change the Project instead"}},
		},
		{
			name: "vela-tenancy-managed-rbac",
			rules: []admissionv1.NamedRuleWithOperations{rule("rbac.authorization.k8s.io", "rolebindings", cud), rule("rbac.authorization.k8s.io", "roles", cud),
				rule("rbac.authorization.k8s.io", "clusterrolebindings", cud), rule("rbac.authorization.k8s.io", "clusterroles", cud)},
			conditions: []admissionv1.MatchCondition{{Name: "managed",
				Expression: label("object", LabelManaged) + " == 'true' || " + label("oldObject", LabelManaged) + " == 'true' || " +
					label("object", "access.oam.dev/managed") + " == 'true' || " + label("oldObject", "access.oam.dev/managed") + " == 'true'"}},
			validations: []admissionv1.Validation{{Expression: isController,
				Message: "this role or binding is written by KubeVela from Tenants, Projects and the access-roles Config: change those instead"}},
		},
		{
			name:  "vela-tenancy-project-identity",
			rules: []admissionv1.NamedRuleWithOperations{rule("rbac.authorization.k8s.io", "rolebindings", cu), rule("rbac.authorization.k8s.io", "clusterrolebindings", cu)},
			conditions: []admissionv1.MatchCondition{{Name: "binds-a-project",
				Expression: "object.?subjects.orValue([]).exists(s, s.kind == 'ServiceAccount' && s.name == 'vela-project')"}},
			validations: []admissionv1.Validation{{Expression: isController,
				Message: "a project's grants come from its Tenant: add them to the Project's spec, which its tenant admins write"}},
		},
		{
			name:       "vela-tenancy-project-fields",
			rules:      []admissionv1.NamedRuleWithOperations{rule("core.oam.dev", "projects", cu)},
			conditions: []admissionv1.MatchCondition{{Name: "not-the-controller", Expression: "!(" + isController + ")"}},
			// Kubernetes bounds what one expression costs at two of these checks. A variable is costed by itself, and once.
			variables: []admissionv1.Variable{
				{Name: "hubAdmin", Expression: hubAdmin},
				{Name: "tenantAdmin", Expression: canUpdate(tenantOf)},
				{Name: "isMove", Expression: isMove}},
			validations: []admissionv1.Validation{
				{Expression: inTenantNS,
					Message: "a Project lives in its Tenant's namespace, " + TenantNamespacePrefix + "<tenant>"},
				{Expression: "!" + inTenantNS + " || request.operation != 'CREATE' || variables.tenantAdmin",
					MessageExpression: "'creating a Project in Tenant ' + " + tenantOf + " + ' needs update on tenants/' + " + tenantOf},
				{Expression: "!" + inTenantNS + " || request.operation != 'UPDATE' || (" + strings.Join(fieldsUnchanged, " && ") + ") || variables.tenantAdmin",
					MessageExpression: "'only Tenant ' + " + tenantOf + " + \"'s admins change a Project's " + strings.Join(tenantOwnedFields, ", ") + "; project admins change description, members and the environments under its name\""},
				{Expression: "!" + inTenantNS + " || " + newNS + " == (request.operation == 'UPDATE' ? " + field("oldObject", "namespace") + " : null) || variables.hubAdmin || variables.isMove",
					Message: "spec.namespace adopts an existing namespace, which hands the Tenant whatever runs there: a hub admin sets it, or a move (vela project move) by an admin of both Tenants"},
				{Expression: "['" + strings.Join([]string{AnnotationEndWith, AnnotationMovedTo, AnnotationReleased}, "', '") + "'].all(k, object.?metadata.annotations[k] == (request.operation == 'UPDATE' ? oldObject.?metadata.annotations[k] : optional.none())) || variables.hubAdmin",
					Message: "how a Project ends, and what a move left, are KubeVela's to write: its Tenant's deletionPolicy says what happens to its namespace"},
				{Expression: "!" + inTenantNS + " || " + annotation("object", AnnotationDeleteData) + " == (request.operation == 'UPDATE' ? " + annotation("oldObject", AnnotationDeleteData) + " : '') || variables.tenantAdmin",
					MessageExpression: "'only Tenant ' + " + tenantOf + " + \"'s admins agree to lose the data on a project's cluster (" + AnnotationDeleteData + ")\""},
				{Expression: "request.operation != 'UPDATE' || " + annotation("oldObject", AnnotationMovedFrom) + " == '' || " + movedFrom + " == " + annotation("oldObject", AnnotationMovedFrom) + " || variables.hubAdmin",
					Message: "the " + AnnotationMovedFrom + " annotation goes when the move finishes: only a hub admin takes it off sooner"},
				{Expression: "!" + inTenantNS + " || " + reaching("object") + " == (request.operation == 'UPDATE' ? " + reaching("oldObject") + " : []) || variables.hubAdmin || variables.isMove",
					Message: "an environment's namespace, allowedDestinations and adoption reach outside the project's name: a hub admin sets them, or a move (vela project move) by an admin of both Tenants"},
				{Expression: "!" + inTenantNS + " || object.?spec.?environments.orValue([]).all(e, !has(e.namespace) || !(e.namespace.startsWith('vela-') || e.namespace.startsWith('kube-')))",
					Message: "namespaces starting vela- and kube- are reserved: an environment adopts another"},
				{Expression: "!" + inTenantNS + " || object.?spec.?environments.orValue([]).all(e, has(e.namespace) || e.name == 'default' || size(" + tenantOf + ") + size(object.metadata.name) + size(e.name) + 2 <= 63)",
					MessageExpression: "'an environment namespace, ' + " + tenantOf + " + '-' + object.metadata.name + '-<environment>, is longer than 63 characters'"},
				{Expression: "!" + inTenantNS + " || " + field("object", "adoption") + " == (request.operation == 'UPDATE' ? " + field("oldObject", "adoption") + " : null) || variables.hubAdmin",
					Message: "spec.adoption says what KubeVela may write on a namespace something else owns: a hub admin sets it"},
				{Expression: "!" + inTenantNS + " || " + newNS + " != null || size(" + tenantOf + ") + 1 + size(object.metadata.name) <= 63",
					MessageExpression: "'the project namespace ' + " + tenantOf + " + '-' + object.metadata.name + ' is longer than 63 characters'"},
				{Expression: "!" + inTenantNS + " || " + newNS + " == null || !string(" + newNS + ").startsWith('vela-') || request.namespace == " + platform,
					Message: "namespaces starting vela- are reserved for KubeVela and Tenant namespaces"},
			},
		},
		{
			name:       "vela-tenancy-tenant-parent",
			rules:      []admissionv1.NamedRuleWithOperations{rule("core.oam.dev", "tenants", cu)},
			conditions: []admissionv1.MatchCondition{{Name: "not-the-controller", Expression: "!(" + isController + ")"}},
			validations: []admissionv1.Validation{
				{Expression: "request.operation != 'CREATE' || (" + field("object", "parent") + " == null ? " + hubAdmin + " : " + canUpdate("object.spec.parent") + ")",
					Message: "a top-level Tenant is a hub admin's to create; a child needs update on its parent"},
				{Expression: field("object", "namespace") + " == (request.operation == 'UPDATE' ? " + field("oldObject", "namespace") + " : null) || " + hubAdmin,
					Message: "spec.namespace hands the Tenant whatever is in an existing namespace: a hub admin sets it"},
				{Expression: "(" + field("object", "blueprintRef") + " == (request.operation == 'UPDATE' ? " + field("oldObject", "blueprintRef") + " : null) && " +
					field("object", "values") + " == (request.operation == 'UPDATE' ? " + field("oldObject", "values") + " : null)) || " + hubAdmin,
					Message: "a Tenant's blueprint and its values are what the Platform sets up for it: a hub admin sets them"},
				{Expression: field("object", "namespace") + " == null || !(string(object.spec.namespace).startsWith('vela-') || string(object.spec.namespace).startsWith('kube-'))",
					Message: "namespaces starting vela- and kube- are KubeVela's and Kubernetes': a Tenant keeps its shared objects in another"},
				{Expression: "request.operation != 'UPDATE' || " + field("object", "parent") + " == " + field("oldObject", "parent") + " || ((" +
					field("object", "parent") + " == null ? " + hubAdmin + " : " + canUpdate("object.spec.parent") + ") && (" +
					field("oldObject", "parent") + " == null ? " + hubAdmin + " : " + canUpdate("oldObject.spec.parent") + "))",
					Message: "moving a Tenant needs update on its old and its new parent"},
			},
		},
		{
			// A Tenant is given vela-tenant-<name> and all that is in it, so a removed one's name is refused to everybody,
			// KubeVela's own included, until a hub admin clears it.
			name:    "vela-tenancy-tenant-name",
			rules:   []admissionv1.NamedRuleWithOperations{rule("core.oam.dev", "tenants", ops(admissionv1.Create))},
			retired: true,
			validations: []admissionv1.Validation{{Expression: "params.metadata.name != '" + TenantNamespacePrefix + "' + object.metadata.name",
				Message:           "a removed Tenant's namespace still holds what it left: a hub admin clears its name first",
				MessageExpression: "'" + strings.ReplaceAll(NameHeld("%s"), "%s", "' + object.metadata.name + '") + "'"}},
		},
		{
			// A Tenant's admins run its people; everything it may reach is decided a level up, so no Tenant widens itself.
			name:       "vela-tenancy-tenant-fields",
			rules:      []admissionv1.NamedRuleWithOperations{rule("core.oam.dev", "tenants", ops(admissionv1.Update))},
			conditions: []admissionv1.MatchCondition{{Name: "not-the-controller", Expression: "!(" + isController + ")"}},
			validations: []admissionv1.Validation{{
				Expression:        "(" + strings.Join(aboveUnchanged, " && ") + ") || (" + field("oldObject", "parent") + " == null ? " + hubAdmin + " : " + canUpdate("oldObject.spec.parent") + ")",
				MessageExpression: "'only ' + (" + field("oldObject", "parent") + " == null ? 'a hub admin changes' : oldObject.spec.parent + \"'s admins change\") + ' what Tenant ' + object.metadata.name + \" may reach; its own admins change its people, sharing, and what its projects get within its ceiling\""}, {
				// An assume-only admin stays one until the level above says otherwise.
				Expression: "oldObject.?spec.?admins.orValue([]).filter(o, o.?assume.orValue(false)).all(o, !object.?spec.?admins.orValue([]).exists(a, a.subject == o.subject && !a.?assume.orValue(false))) || (" +
					field("oldObject", "parent") + " == null ? " + hubAdmin + " : " + canUpdate("oldObject.spec.parent") + ")",
				MessageExpression: "'only ' + (" + field("oldObject", "parent") + " == null ? 'a hub admin' : oldObject.spec.parent + \"'s admins\") + ' make an assume-only admin of Tenant ' + object.metadata.name + ' a standing one'"}},
		},
		// Whoever may delete a Tenant or a Project may have what holds its removal run again.
		restarts(restart{name: "vela-tenancy-restart-removal", annotation: AnnotationRestartRemoval, condition: ConditionRemovalHeld, of: "removal",
			on: "oldObject.?metadata.?deletionTimestamp.hasValue()", verb: "delete", use: "vela tenant restart-removal or vela project restart-removal"},
			rule("core.oam.dev", "tenants", cu), rule("core.oam.dev", "projects", cu)),
		// Whoever may change a Tenant may have what holds its upgrade run again.
		restarts(restart{name: "vela-tenancy-restart-upgrade", annotation: AnnotationRestartUpgrade, condition: ConditionUpgradeHeld, of: "upgrade",
			on: "!oldObject.?metadata.?deletionTimestamp.hasValue()", verb: "update", use: "vela tenant restart-upgrade"},
			rule("core.oam.dev", "tenants", cu)),
		{
			// Binding a role takes holding it, or bind on it. The controller holds everything, so a grant asks the same of
			// whoever writes one, but for the roles that only let definitions, packages and operations be used. A grant
			// already there stays, and a selector's is asked of again when any selector changes, as that may widen it.
			name:       "vela-tenancy-grants",
			rules:      []admissionv1.NamedRuleWithOperations{rule("core.oam.dev", "tenants", cu), rule("core.oam.dev", "projects", cu)},
			conditions: []admissionv1.MatchCondition{{Name: "not-the-controller", Expression: "!(" + isController + ")"}},
			variables: []admissionv1.Variable{
				{Name: "had", Expression: "request.operation == 'UPDATE' ? oldObject.?spec.?grants.orValue([]) : []"},
				{Name: "added", Expression: "object.?spec.?grants.orValue([]).filter(g, !g.matches('" + grantable + "') && !(g in variables.had))"},
				{Name: "selected", Expression: "(request.operation == 'UPDATE' && " + field("object", "selectorGrants") + " == " + field("oldObject", "selectorGrants") + ") || " +
					"object.?spec.?selectorGrants.orValue([]).all(s, s.grants.all(g, g.matches('" + grantable + "')))"},
			},
			validations: []admissionv1.Validation{{
				Expression: "(size(variables.added) == 0 && variables.selected) || authorizer.group('rbac.authorization.k8s.io').resource('clusterroles').check('bind').allowed()",
				MessageExpression: "'only somebody who may bind any ClusterRole grants ' + (size(variables.added) == 0 ? 'the roles in these selectorGrants' : variables.added.join(', ')) + " +
					"': a Tenant\\'s admins grant vela:all and the vela:definitions, vela:packages, vela:operations, vela:templates and vela:planes roles'",
			}},
		},
		{
			// The Platform holds the system namespace, where write access is close to cluster-admin: its people are a
			// hub admin's to choose, it keeps its grant, and it is never deleted, nested or shared with another Project.
			name:       "vela-tenancy-platform",
			rules:      []admissionv1.NamedRuleWithOperations{rule("core.oam.dev", "tenants", cud), rule("core.oam.dev", "projects", cud)},
			conditions: []admissionv1.MatchCondition{{Name: "not-the-controller", Expression: "!(" + isController + ")"}},
			validations: []admissionv1.Validation{
				{Expression: "request.operation != 'DELETE' || oldObject.metadata.name != " + platform,
					Message: "the Platform Tenant and its " + PlatformTenant() + " Project stay while KubeVela runs"},
				{Expression: "request.operation == 'DELETE' || !" + isTenants + " || object.metadata.name != " + platform + " || " + field("object", "parent") + " == null",
					Message: "the Platform Tenant is top-level"},
				{Expression: "request.operation == 'DELETE' || !" + isTenants + " || " + field("object", "parent") + " != " + platform,
					Message: "nothing goes under the Platform Tenant"},
				{Expression: "request.operation != 'UPDATE' || !" + isTenants + " || object.metadata.name != " + platform + " || (" +
					field("object", "admins") + " == " + field("oldObject", "admins") + " && " + field("object", "members") + " == " + field("oldObject", "members") + ") || " + hubAdmin,
					Message: "only a hub admin chooses who holds roles in the Platform Tenant: write access to " + PlatformTenant() + " is close to cluster-admin"},
				{Expression: "request.operation == 'DELETE' || !" + isTenants + " || object.metadata.name != " + platform + " || object.?spec.?grants.orValue([]).exists(g, g == '" + roles.RoleSystem + "')",
					Message: roles.RoleSystem + " stays in the Platform Tenant's grants: addons in " + PlatformTenant() + " render and deploy through it"},
				{Expression: "request.operation != 'CREATE' || !" + isTenants + " || object.metadata.name == " + platform + " || !(object.metadata.name == 'vela' || object.metadata.name.startsWith('vela-'))",
					Message: "Tenant names vela and vela-* are reserved: a project's namespace is <tenant>-<project>, and vela- names KubeVela's own"},
				{Expression: "request.operation == 'DELETE' || " + isTenants + " || (request.namespace == " + platform + ") == (object.metadata.name == " + platform + ")",
					Message: "the Platform Tenant holds only the " + PlatformTenant() + " Project, and that Project stays in it"},
			},
		},
		{
			// A plane renders and applies as its home, so putting one in a blueprint borrows that home's power.
			name:       "vela-tenancy-plane-use",
			rules:      []admissionv1.NamedRuleWithOperations{rule("core.oam.dev", "tenantblueprints", cu)},
			conditions: []admissionv1.MatchCondition{{Name: "not-the-controller", Expression: "!(" + isController + ")"}},
			variables: []admissionv1.Variable{
				{Name: "added", Expression: "object.?spec.?planes.orValue([]).filter(p, oldObject == null || !oldObject.?spec.?planes.orValue([]).exists(o, o.ref == p.ref))" +
					".map(p, p.ref.?namespace.orValue(request.namespace) + '.' + p.ref.name)"},
				{Name: "all", Expression: "size(variables.added) == 0 || authorizer.group('core.oam.dev').resource('tenantplanes').check('use').allowed()"}},
			validations: planeUse(),
		},
		{
			// A published version always means the same thing.
			name:       "vela-tenancy-published",
			rules:      []admissionv1.NamedRuleWithOperations{rule("core.oam.dev", "tenantplanes", ops(admissionv1.Update)), rule("core.oam.dev", "tenantblueprints", ops(admissionv1.Update))},
			conditions: []admissionv1.MatchCondition{{Name: "spec-changed", Expression: "object.?spec.orValue(null) != oldObject.?spec.orValue(null)"}},
			validations: []admissionv1.Validation{{
				Expression: "[" + annotation("object", v1alpha1.AnnotationPlaneVersion) + ", " + annotation("object", v1alpha1.AnnotationBlueprintVersion) + "].all(v, v == '' || !(v in [" +
					annotation("oldObject", v1alpha1.AnnotationPlaneVersion) + ", " + annotation("oldObject", v1alpha1.AnnotationBlueprintVersion) + "]))",
				Message: "this version is published already, and a published version does not change: raise the publishVersion annotation with the change"}},
		},
		{
			// A revision is the controller's to write, and stays while a blueprint, a Tenant or the default names it.
			name:       "vela-tenancy-revisions",
			rules:      []admissionv1.NamedRuleWithOperations{rule("core.oam.dev", "tenantplanerevisions", cud), rule("core.oam.dev", "tenantblueprintrevisions", cud)},
			conditions: []admissionv1.MatchCondition{{Name: "not-the-controller", Expression: "!(" + isController + ")"}},
			validations: []admissionv1.Validation{
				{Expression: "request.operation == 'DELETE'", Message: "KubeVela writes a revision when a plane or a blueprint is published, and it does not change"},
				{Expression: "request.operation != 'DELETE' || " + label("oldObject", LabelInUse) + " != 'true'", Message: "this revision is in use: move the blueprints or Tenants naming it to another first"}},
		},
		{
			// What a plane makes is not the project's to change. The controller that joins clusters has an account of its own,
			// and holds a SpokeCluster by its finalizers: the labels, which say whose the cluster is, are not its to write.
			name:     "vela-tenancy-plane-objects",
			selector: &metav1.LabelSelector{MatchExpressions: []metav1.LabelSelectorRequirement{{Key: LabelPlane, Operator: metav1.LabelSelectorOpExists}}},
			rules:    []admissionv1.NamedRuleWithOperations{rule("*", "*", cud)},
			validations: []admissionv1.Validation{{Expression: isController + " || (" + holdsCluster + ")",
				Message: "the Platform set this object up for the Tenant (tenant.oam.dev/plane): change the plane or the Tenant's values, not the object"}},
		},
		{
			// A project's identity may write anything in its namespace, and what a cluster is made of is applied as KubeVela.
			// What was there before may still go, and be let go.
			name: "vela-tenancy-clusters",
			rules: []admissionv1.NamedRuleWithOperations{rule("core.oam.dev", "spokeclusters", cu),
				rule("core.oam.dev", "clusterplanes", cu), rule("core.oam.dev", "clusterplanerevisions", cu),
				rule("core.oam.dev", "clusterblueprints", cu), rule("core.oam.dev", "clusterblueprintrevisions", cu),
				rule("core.oam.dev", "clusterpools", cu), rule("core.oam.dev", "clusterrollouts", cu),
				rule("core.oam.dev", "clusterrolloutstrategies", cu), rule("core.oam.dev", "sharedinfrastructures", cu)},
			conditions: []admissionv1.MatchCondition{{Name: "written-or-changed",
				Expression: "request.operation == 'CREATE' || object.?spec.orValue(null) != oldObject.?spec.orValue(null)"}},
			validations: []admissionv1.Validation{{Expression: ownerTenant + " in ['', '" + PlatformTenant() + "']",
				Message: "clusters and what they are made of are the Platform's: they do not go in a Tenant's or a project's namespace"}},
		},
		{
			// The minter acts for whoever these name, so only the API server's word for the requester stands.
			name:  "vela-access-session-requester",
			rules: []admissionv1.NamedRuleWithOperations{rule("access.oam.dev", "accesssessions", cud)},
			variables: []admissionv1.Variable{
				{Name: "tenantAdmin", Expression: label("namespaceObject", LabelTenant) + " != '' ? " + canUpdate(label("namespaceObject", LabelTenant)) + " : " + hubAdmin},
				// A Tenant may have no admins of its own, and whoever lets somebody in can see them out.
				{Name: "approver", Expression: mayAnswer(access.VerbApprove) + " || (oldObject.spec.?exemption.orValue(false) && " + mayAnswer(access.VerbExempt) + ")"}},
			validations: []admissionv1.Validation{
				{Expression: "request.operation != 'CREATE' || (" + annotation("object", sessions.AnnotationUser) + " == request.userInfo.username && " +
					annotation("object", sessions.AnnotationGroups) + " == " + sessions.JoinedGroups("request.userInfo.?groups.orValue([])") + ")",
					Message: "a session records its requester as the API server sees them: set " + sessions.AnnotationUser + " and " +
						sessions.AnnotationGroups + " from kubectl auth whoami, with a comma in a group's name written %2C and a percent sign %25, or use vela access assume"},
				{Expression: "request.operation != 'CREATE' || " + ownCredential, Message: credentialMessage},
				{Expression: "request.operation != 'UPDATE' || (" + annotation("object", sessions.AnnotationUser) + " == " + annotation("oldObject", sessions.AnnotationUser) +
					" && " + credential("object") + " == " + credential("oldObject") + " && " + annotation("object", sessions.AnnotationGroups) + " == " + annotation("oldObject", sessions.AnnotationGroups) + ")",
					Message: "a session's requester cannot change"},
				{Expression: "request.operation != 'UPDATE' || " + annotation("object", accessv1alpha1.AnnotationEnd) + " == " + annotation("oldObject", accessv1alpha1.AnnotationEnd) +
					" || (" + annotation("object", accessv1alpha1.AnnotationEnd) + " == request.userInfo.username && (" + annotation("oldObject", sessions.AnnotationUser) +
					" == request.userInfo.username || variables.tenantAdmin || variables.approver))", Reason: ptr.To(metav1.StatusReasonForbidden),
					Message: "a session is ended by its requester, whoever may approve its role, or the project's tenant admins, who set " + accessv1alpha1.AnnotationEnd + " to their own name"},
				// A session is the record its role's limits count, so its requester ends it (access.oam.dev/end) and
				// the minter removes it once no window reaches it.
				{Expression: "request.operation != 'DELETE' || " + isController + " || request.userInfo.username == '" + sessions.Minter + "' || variables.tenantAdmin", Reason: ptr.To(metav1.StatusReasonForbidden),
					Message: "a session is ended, not deleted, by its requester (set " + accessv1alpha1.AnnotationEnd + "); it is removed by the project's tenant admins"},
			},
		},
		{
			// The credential in a session's status says who is behind a role's ServiceAccount.
			name:  "vela-access-session-status",
			rules: []admissionv1.NamedRuleWithOperations{rule("access.oam.dev", "accesssessions/status", ops(admissionv1.Update))},
			validations: []admissionv1.Validation{{Expression: isController + " || request.userInfo.username == '" + sessions.Minter + "'",
				Message: "a session's status is written by KubeVela"}},
		},
		{
			// Whoever could take a link away could approve what they asked for under their other name.
			name:  "vela-access-identity-links",
			rules: []admissionv1.NamedRuleWithOperations{rule("config.oam.dev", "configs", cud)},
			conditions: []admissionv1.MatchCondition{{Name: "identity-links", Expression: "request.namespace == " + platform +
				" && (object != null ? object : oldObject).metadata.?name.orValue('') == '" + people.LinksConfig + "'"}},
			validations: []admissionv1.Validation{{Expression: isController + " || " + hubAdmin,
				Message: "only a hub admin says which usernames are one person"}},
		},
		{
			// It gives people access to whole clusters, cluster-admin included.
			name:  "vela-access-cluster-access",
			rules: []admissionv1.NamedRuleWithOperations{rule("config.oam.dev", "configs", cud)},
			conditions: []admissionv1.MatchCondition{{Name: "cluster-access", Expression: "request.namespace == " + platform +
				" && (object != null ? object : oldObject).metadata.?name.orValue('') == '" + onclusters.ConfigName + "'"}},
			validations: []admissionv1.Validation{{Expression: isController + " || " + hubAdmin,
				Message: "only a hub admin says who holds what on joined clusters"}},
		},
		{
			// The minter counts an answer from whoever this names, so only the API server's word for the approver stands.
			name:  "vela-access-approval-approver",
			rules: []admissionv1.NamedRuleWithOperations{rule("access.oam.dev", "accessapprovals", cud)},
			validations: []admissionv1.Validation{
				{Expression: "request.operation != 'CREATE' || (" + annotation("object", sessions.AnnotationUser) + " == request.userInfo.username && " +
					annotation("object", sessions.AnnotationGroups) + " == " + sessions.JoinedGroups("request.userInfo.?groups.orValue([])") + ")",
					Message: "an approval records its approver as the API server sees them: set " + sessions.AnnotationUser + " and " +
						sessions.AnnotationGroups + " from kubectl auth whoami, with a comma in a group's name written %2C and a percent sign %25"},
				{Expression: "request.operation != 'CREATE' || " + ownCredential, Message: credentialMessage},
				{Expression: "request.operation != 'UPDATE' || (" + annotation("object", sessions.AnnotationUser) + " == " + annotation("oldObject", sessions.AnnotationUser) +
					" && " + credential("object") + " == " + credential("oldObject") + " && " + annotation("object", sessions.AnnotationGroups) + " == " + annotation("oldObject", sessions.AnnotationGroups) + ")",
					Message: "an approval's approver cannot change"},
				{Expression: "request.operation != 'DELETE' || " + isController + " || request.userInfo.username == '" + sessions.Minter + "' || " +
					"(" + label("namespaceObject", LabelTenant) + " != '' ? " + canUpdate(label("namespaceObject", LabelTenant)) + " : " + hubAdmin + ")",
					Message: "an approval is removed with its session, or by the project's tenant admins"},
			},
		},
		{
			// Minting a token is acting as its ServiceAccount, so only the minter mints role tokens, and only those.
			name:  "vela-access-role-tokens",
			rules: []admissionv1.NamedRuleWithOperations{rule("", "serviceaccounts/token", ops(admissionv1.Create))},
			conditions: []admissionv1.MatchCondition{{Name: "role-or-minter",
				Expression: "request.name.startsWith('" + sessions.RolePrefix + "') || request.userInfo.username == '" + sessions.Minter + "'"}},
			validations: []admissionv1.Validation{
				{Expression: "request.userInfo.username == '" + sessions.Minter + "'",
					Message: "a role's tokens come from an AccessSession: vela access assume"},
				{Expression: "request.name.startsWith('" + sessions.RolePrefix + "')",
					Message: "vela-access-sessions mints tokens for " + sessions.RolePrefix + "* ServiceAccounts only"},
				{Expression: "object.?spec.?expirationSeconds.orValue(3600) <= " + fmt.Sprint(int64(sessions.MaxDuration.Seconds())),
					Message: "longer than the hub's session limit"},
			},
		},
		{
			// A Secret of this type is filled with a token that never expires, past any session, approval or grant that ends.
			name:  "vela-access-token-secrets",
			rules: []admissionv1.NamedRuleWithOperations{rule("", "secrets", cu)},
			conditions: []admissionv1.MatchCondition{{Name: "holds-a-token",
				Expression: "object.?type.orValue('') == '" + string(corev1.SecretTypeServiceAccountToken) + "'"}},
			validations: []admissionv1.Validation{{
				Expression: "!(" + tokenFor + ".startsWith('" + sessions.RolePrefix + "') || " + tokenFor + " in ['" + access.ProjectServiceAccount + "', '" + access.TenantDefinitionAccount + "'])",
				Message:    "KubeVela acts as this ServiceAccount, and this Secret would hold a token that never expires for it: use an account of your own, or vela access assume for a role"}},
		},
		{
			name:  "vela-access-role-accounts",
			rules: []admissionv1.NamedRuleWithOperations{rule("", "serviceaccounts", cud)},
			// A collection delete names no account, so it is held to the controllers too.
			conditions: []admissionv1.MatchCondition{{Name: "role-account", Expression: "!has(request.name) || request.name == '' || request.name.startsWith('" + sessions.RolePrefix + "')"}},
			validations: []admissionv1.Validation{{Expression: isController,
				Message: sessions.RolePrefix + "* ServiceAccounts are vela-access's, written from AccessRoles"}},
		},
		{
			// A project cannot widen who reaches it: its roles are its tenant admins' to write.
			name:       "vela-access-roles",
			rules:      []admissionv1.NamedRuleWithOperations{rule("access.oam.dev", "accessroles", cud)},
			conditions: []admissionv1.MatchCondition{{Name: "not-the-controller", Expression: "!(" + isController + ")"}},
			validations: []admissionv1.Validation{
				{Expression: "!(" + label("object", LabelManaged) + " == 'true' || " + label("oldObject", LabelManaged) + " == 'true')",
					Message: "this AccessRole is the Tenant controller's, from standingGrants: false: change the Tenant's members instead"},
				{Expression: "object == null || object.?spec.?role.orValue('') != '" + RoleTenantAdminName + "'",
					Message: "tenant-admin is the Tenant controller's, from the Tenant's assume-only admins and adminSessions"},
				{Expression: "(" + ownerTenant + " != '' ? " + canUpdate(ownerTenant) + " : " + hubAdmin + ")",
					MessageExpression: "(" + ownerTenant + " != '' ? 'only Tenant ' + " + ownerTenant +
						" + \"'s admins write its AccessRoles\" : 'only hub admins write a hub role')"},
			},
		},
	}
	var pols []admissionv1.ValidatingAdmissionPolicy
	var binds []admissionv1.ValidatingAdmissionPolicyBinding
	fail := admissionv1.Fail
	// Kubernetes' own controllers pass every guard: aggregation fills roles, and the namespace and garbage
	// collectors delete what a namespace held, with collection deletes that name no object.
	var system []string
	for _, u := range SystemControllers {
		system = append(system, "'"+u+"'")
	}
	notSystem := admissionv1.MatchCondition{Name: "not-a-system-controller", Expression: "!(request.userInfo.username in [" + strings.Join(system, ", ") + "])"}
	for _, s := range specs {
		// One that asks who somebody is refuses them, not what they wrote.
		for i := range s.validations {
			if strings.Contains(s.validations[i].Expression, "authorizer.") {
				s.validations[i].Reason = ptr.To(metav1.StatusReasonForbidden)
			}
		}
		var kind *admissionv1.ParamKind
		var ref *admissionv1.ParamRef
		if s.retired {
			kind = &admissionv1.ParamKind{APIVersion: "v1", Kind: "Namespace"}
			ref = &admissionv1.ParamRef{ParameterNotFoundAction: ptr.To(admissionv1.AllowAction), Selector: RetiredNamespaces()}
		}
		pols = append(pols, admissionv1.ValidatingAdmissionPolicy{
			ObjectMeta: metav1.ObjectMeta{Name: s.name, Labels: map[string]string{LabelManaged: "true"}},
			Spec: admissionv1.ValidatingAdmissionPolicySpec{FailurePolicy: &fail, ParamKind: kind,
				MatchConstraints: &admissionv1.MatchResources{ResourceRules: s.rules, ObjectSelector: s.selector},
				MatchConditions:  append([]admissionv1.MatchCondition{notSystem}, s.conditions...), Variables: s.variables, Validations: s.validations},
		})
		binds = append(binds, admissionv1.ValidatingAdmissionPolicyBinding{
			ObjectMeta: metav1.ObjectMeta{Name: s.name, Labels: map[string]string{LabelManaged: "true"}},
			Spec: admissionv1.ValidatingAdmissionPolicyBindingSpec{PolicyName: s.name, ParamRef: ref,
				ValidationActions: []admissionv1.ValidationAction{admissionv1.Deny}},
		})
	}
	return pols, binds
}

// planesAtOnce bounds the planes added to a blueprint in one write by someone who may use only some. The API server lets one
// expression make two authorization checks and one policy 28, so each plane has an expression of its own.
const planesAtOnce = 20

func planeUse() []admissionv1.Validation {
	out := []admissionv1.Validation{{Expression: fmt.Sprintf("variables.all || size(variables.added) <= %d", planesAtOnce),
		Message: fmt.Sprintf("add up to %d planes at a time: each needs its own check that you may use it", planesAtOnce)}}
	for i := 0; i < planesAtOnce; i++ {
		out = append(out, admissionv1.Validation{
			Expression:        fmt.Sprintf("variables.all || size(variables.added) <= %d || authorizer.group('core.oam.dev').resource('tenantplanes').name(variables.added[%d]).check('use').allowed()", i, i),
			MessageExpression: fmt.Sprintf("'putting a plane in a blueprint needs use on it, since it runs as its home: tenantplanes/' + variables.added[%d]", i)})
	}
	return out
}

// SpokePolicyName is the one policy every spoke holds: what a plane makes there is not the project's.
const SpokePolicyName = "vela-tenancy-plane-objects"

// SpokePolicies is the policy a spoke holds, letting past controllers: the hub's credential there and the spoke's
// own Kubernetes controllers.
func SpokePolicies(controllers []string) ([]admissionv1.ValidatingAdmissionPolicy, []admissionv1.ValidatingAdmissionPolicyBinding) {
	pols, binds := Policies(controllers)
	for i := range pols {
		if pols[i].Name == SpokePolicyName {
			return pols[i : i+1], binds[i : i+1]
		}
	}
	return nil, nil
}

// aboveFields are a Tenant's spec fields that only the level above changes: every field but its people, its parent,
// which moving guards, its blueprint and values, which are a hub admin's, and its sharing rules, which a
// connection caps, the Platform's rules it takes, which apply only where the Platform names it, and its grants and operations, which
// every ceiling from its own up caps, as it does the grants its admins write on each Project.
var aboveFields = func() []string {
	var out []string
	t := reflect.TypeOf(v1alpha1.TenantSpec{})
	for i := 0; i < t.NumField(); i++ {
		name := strings.Split(t.Field(i).Tag.Get("json"), ",")[0]
		if name != "" && !slices.Contains([]string{"admins", "members", "parent", "blueprintRef", "values", "sharingRules", "targets", "grants", "operations", "clusterScopedRules", "platformNamespaceRules"}, name) {
			out = append(out, name)
		}
	}
	return out
}()

var namespaceAnnotationKeys = []string{accessrules.AnnotationProjectRef, accessrules.AnnotationTenantChain,
	accessrules.AnnotationClusterScopedRules, accessrules.AnnotationPlatformNamespaceRules}

// annotationsChanged is a CEL test per key, true when a write changes that annotation.
func annotationsChanged(keys []string) []string {
	out := make([]string, len(keys))
	for i, k := range keys {
		get := func(o string) string { return o + ".?metadata.annotations[" + "'" + k + "'" + "].orValue('')" }
		out[i] = "(oldObject == null ? " + get("object") + " != '' : " + get("object") + " != " + get("oldObject") + ")"
	}
	return out
}
