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

// Package tenancy computes what the Tenant controller writes for KEP-2.36's Tenants and Projects and KEP-2.37's
// bindings, and checks what they ask for against their ceilings.
package tenancy

import (
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
)

// Labels and annotations the Tenant controller owns.
const (
	LabelTenant  = access.LabelTenant
	LabelRetired = access.LabelRetired
	LabelManaged = "tenant.oam.dev/managed"
	// LabelMigrateTenant and LabelMigrateProject, set on a namespace ahead of vela access migrate, choose the
	// Tenant and Project name it migrates to.
	LabelMigrateTenant  = "migrate.oam.dev/tenant"
	LabelMigrateProject = "migrate.oam.dev/project"
	// LabelMigrateEnvironment names the environment a namespace becomes where several go to one Project.
	LabelMigrateEnvironment = "migrate.oam.dev/environment"
	LabelProject            = "tenant.oam.dev/project"
	// LabelEnvironment names the environment a namespace is, beside LabelTenant and LabelProject, which on a
	// namespace are its owner's names.
	LabelEnvironment = "tenant.oam.dev/environment"
	// LabelProjectPrefix starts a label for each project that may deploy to a namespace, named by its hub namespace,
	// valued by its Tenant. It describes, and grants nothing.
	LabelProjectPrefix = "project.tenant.oam.dev/"
	// AnnotationDeployed, on a Project, is the last <cluster>/<env> made for it at a first deploy; writing it has the
	// Tenant controller bind its people there.
	AnnotationDeployed = "tenant.oam.dev/deployed"
	// ReasonMoveRefused is the reason of the Ready condition of a Project written as a move that does not fit its new
	// Tenant. The project stays in the old one.
	ReasonMoveRefused = "DoesNotFit"
	// AnnotationMovedFrom, on a Project written into a new Tenant with spec.namespace, names the Tenant it moves
	// from; the controller completes the move only if that Tenant holds the namespace.
	AnnotationMovedFrom = "tenant.oam.dev/moved-from"
	// AnnotationMovedTo marks the Project a move replaced, so ending it leaves the namespace to the new one.
	AnnotationMovedTo = "tenant.oam.dev/moved-to"
	// LabelTenantNamespace marks a Tenant's own namespace with the Tenant's name.
	LabelTenantNamespace = "tenant.oam.dev/tenant-namespace"
	AnnotationEndWith    = "tenant.oam.dev/deletion-policy"
	// AnnotationRestartRemoval, on a Tenant or a Project whose removal's Operation failed, asks for that to run again. It is
	// the name of whoever asks; the Tenant controller takes it off once it has asked the Operation for them.
	AnnotationRestartRemoval = "tenant.oam.dev/restart-removal"
	// AnnotationRestartUpgrade, on a Tenant whose upgrade's Operation failed, asks for that to run again, as
	// AnnotationRestartRemoval does for a removal.
	AnnotationRestartUpgrade = "tenant.oam.dev/restart-upgrade"
	Finalizer                = "tenant.oam.dev/finalizer"
	// AnnotationDeleteData, "true" on a Project or a Tenant that is being deleted, agrees to lose the data on its clusters.
	AnnotationDeleteData = "tenant.oam.dev/delete-data"
)

// MaxDepth bounds a tenant chain.
const MaxDepth = 5

// The roles the chart ships for people in a project namespace.
const (
	RoleProjectPrefix = "vela-project-"
	RoleProjectReader = "vela-project-reader"
	RoleProjectUser   = "vela-project-user"
	// RoleSessionRequester lets anyone signed in ask for a session; the minter decides.
	RoleSessionRequester = "vela-access-session-requester"
	RoleAuthorPrefix     = "vela-project-author:"
	// RoleClustersViewer, RoleClustersOperator and RoleClustersAdmin read clusters and what they are made of, roll changes
	// out to them, and change them; RoleTemplatesPublisher publishes ApplicationTemplates and RoleAddonsAdmin enables
	// addons. No project role holds any of it: an AccessRole in vela-system grants them.
	RoleClustersViewer     = "vela-clusters-viewer"
	RoleClustersOperator   = "vela-clusters-operator"
	RoleClustersAdmin      = "vela-clusters-admin"
	RoleTemplatesPublisher = "vela-templates-publisher"
	RoleAddonsAdmin        = "vela-addons-admin"
	// RoleOperationApprover lets someone outside a project open an Operation and answer it. What they may approve is
	// the approve role bound beside it.
	RoleOperationApprover = "vela-operation-approver"
	// RoleDeployer is what a project's identity holds in its own namespace and in each env it may deploy to.
	RoleDeployer = "vela-deployer"
	// RoleWorkflowControls is what the hub account of that name holds in a project that may use the workflow controls
	// it runs, and the name of its binding there.
	RoleWorkflowControls = "vela-workflow-controls"
	// LabelEnvBinding marks an env binding the controller writes for a project, on the hub or a spoke.
	LabelEnvBinding = "tenant.oam.dev/env-binding"
	// LabelPlatformRule marks a role or binding a rule of the Platform's gives a project, on the hub or a spoke.
	LabelPlatformRule = "tenant.oam.dev/platform-rule"
	// LabelPlane marks what a blueprint's plane makes, as <home>.<name>. Only KubeVela's controllers may change it.
	LabelPlane = "tenant.oam.dev/plane"
	// LabelScope is the plane's scope an object was made for: tenant, project or destination.
	LabelScope = "tenant.oam.dev/scope"
	// AnnotationLeftBy is, on an object a plane made and was told to leave, the Tenant it was for, whose planes may take it
	// up again.
	AnnotationLeftBy = "tenant.oam.dev/left-by"
	// AnnotationExpose is how much of an object a plane made the Tenant's own people are shown: Hidden, Name or Detail.
	AnnotationExpose = "tenant.oam.dev/expose"
	// LabelInUse marks a revision that a blueprint, a Tenant or the default names, which stays until none does.
	LabelInUse = "tenant.oam.dev/in-use"
	// SetupFinalizer keeps a Tenant until what its planes made is removed or let go.
	SetupFinalizer = "tenant.oam.dev/setup"
	// AnnotationReleased on a Project holds, as JSON, what a previous Tenant's planes made for it.
	AnnotationReleased = "tenant.oam.dev/released"
)

// TenantPartRole names the role holding what of role the ceilings down to tenant's allow.
func TenantPartRole(tenant, role string) string { return "vela:tenant:" + tenant + ":within:" + role }

// ProxyRole names the role that lets a project through the hub's cluster proxy to a cluster.
func ProxyRole(cluster string) string { return "vela:clusters:" + cluster + ":proxy" }

// DestinationBinding names an env binding on a cluster.
func DestinationBinding(project string) string { return RoleDeployer + ":" + project }

// DeployerRole is the ClusterRole an env binding names, written on the hub and on every spoke.
func DeployerRole() rbacv1.ClusterRole {
	return shipped(RoleDeployer, r(write, []string{"*"}, "*"))
}

// ProjectRoleName is the shipped ClusterRole a member role binds.
func ProjectRoleName(r v1alpha1.ProjectRole) string { return RoleProjectPrefix + string(r) }

// TenantAdminRole names the ClusterRole that lets a tenant's admins edit it and everything below it.
func TenantAdminRole(tenant string) string { return "vela:tenant:" + tenant + ":admin" }

// TenantGrantBinding names the binding of a tenant-wide grant to the tenant's group.
func TenantGrantBinding(tenant, role string) string {
	return "vela:tenant:" + tenant + ":grant:" + role
}

// RoleTenantAdmin is what a Tenant's admins hold in its namespace and the namespaces of the Tenants below: their
// Projects, and the Configs and Secrets they share down.
const RoleTenantAdmin = "vela-tenant-admin"

// RoleTenantAdminName is the AccessRole role, and the name of the AccessRole, that confers a Tenant's admin rights.
const RoleTenantAdminName = "tenant-admin"

// RoleTenantAuthorName is the Tenant role that writes the Tenant's own definitions, of the kinds its chain allows.
const RoleTenantAuthorName = "tenant-author"

// ProjectEditRole names the Role, in its Tenant namespace, that lets project admins edit their Project.
func ProjectEditRole(project string) string { return "vela:project:" + project + ":edit" }

// AllLocalDefinitionKinds is what a project may author when nothing in its chain narrows it.
var AllLocalDefinitionKinds = []v1alpha1.LocalDefinitionKind{"component", "trait", "policy", "workflowstep", "source", "operation"}

var definitionResources = map[v1alpha1.LocalDefinitionKind]string{
	"component": "componentdefinitions", "trait": "traitdefinitions", "policy": "policydefinitions",
	"workflowstep": "workflowstepdefinitions", "source": "sourcedefinitions", "operation": "operationtemplates",
}

func shipped(name string, rules ...rbacv1.PolicyRule) rbacv1.ClusterRole {
	return rbacv1.ClusterRole{ObjectMeta: metav1.ObjectMeta{Name: name, Labels: map[string]string{LabelManaged: "true"}}, Rules: rules}
}

var (
	read  = []string{"get", "list", "watch"}
	write = []string{"get", "list", "watch", "create", "update", "patch", "delete"}
)

func r(verbs []string, groups []string, resources ...string) rbacv1.PolicyRule {
	return rbacv1.PolicyRule{Verbs: verbs, APIGroups: groups, Resources: resources}
}

var (
	velaApps    = []string{"applications", "workflows", "policies", "resourcetrackers"}
	velaConfigs = []string{"configs"}
)

// ShippedRoles are the ClusterRoles the chart ships for projects (KEP-2.36 Members, KEP-2.37 authors, reads and
// uses). The Tenant controller writes them on start so the prototype runs without a chart change.
func ShippedRoles() []rbacv1.ClusterRole {
	viewer := []rbacv1.PolicyRule{
		r(read, []string{"core.oam.dev"}, velaApps...),
		r(read, []string{"config.oam.dev"}, velaConfigs...),
		r(read, []string{"config.oam.dev"}, "configtemplates"),
		r(read, []string{""}, "configmaps", "pods", "pods/log", "services", "events"),
		r(read, []string{"apps"}, "deployments", "replicasets", "statefulsets", "daemonsets"),
		r(read, []string{"core.oam.dev"}, "operations", "operationtemplates"),
		// KEP-2.38's views: what the project may use, rather than raw reads in vela-system; its revisions without the
		// definitions' code an ApplicationRevision holds; and what it applied without the objects a ResourceTracker holds.
		r([]string{"get", "list"}, []string{"vela.oam.dev"}, "definitions", "packages", "destinations", "revisions", "configtemplates",
			"applicationresourcetrackers", "operationtemplates", "templates"),
	}
	// An Operation is one invocation: started and deleted, never edited. Admission checks what it may run, and lets
	// nobody but KubeVela write more of its status than a request to restart, resume, suspend or terminate it.
	invoke := []rbacv1.PolicyRule{r([]string{"get", "list", "watch", "create", "delete"}, []string{"core.oam.dev"}, "operations"),
		r([]string{"patch", "update"}, []string{"core.oam.dev"}, "operations/status")}
	developer := append(append(append([]rbacv1.PolicyRule{}, viewer...), invoke...),
		r([]string{"create"}, []string{"vela.oam.dev"}, "renders", "configs"),
		r(write, []string{"core.oam.dev"}, "applications", "workflows", "policies"),
		r([]string{access.VerbOperate}, []string{"core.oam.dev"}, "applications"),
		r(write, []string{"config.oam.dev"}, velaConfigs...),
	)
	operator := append(append(append([]rbacv1.PolicyRule{}, viewer...), invoke...),
		r([]string{access.VerbOperate}, []string{"core.oam.dev"}, "applications"),
	)
	admin := append(append([]rbacv1.PolicyRule{}, developer...),
		r([]string{access.VerbOperateIrreversible}, []string{"core.oam.dev"}, "applications"),
		// Admission narrows this to the project's tenant admins (KEP-2.37, Assumed roles).
		r(write, []string{"access.oam.dev"}, "accessroles"),
		r(write, []string{"rbac.authorization.k8s.io"}, "rolebindings"),
		rbacv1.PolicyRule{Verbs: []string{"bind"}, APIGroups: []string{"rbac.authorization.k8s.io"}, Resources: []string{"clusterroles"},
			ResourceNames: []string{"vela-project-admin", "vela-project-developer", "vela-project-operator", "vela-project-viewer", "vela-project-author"}},
	)
	author := append(append([]rbacv1.PolicyRule{}, developer...),
		r(write, []string{"cue.oam.dev"}, "packages"),
		r(write, []string{"core.oam.dev"}, "crates"),
	)
	out := []rbacv1.ClusterRole{
		shipped(ProjectRoleName(v1alpha1.ProjectRoleViewer), viewer...),
		shipped(ProjectRoleName(v1alpha1.ProjectRoleDeveloper), developer...),
		shipped(ProjectRoleName(v1alpha1.ProjectRoleOperator), operator...),
		shipped(ProjectRoleName(v1alpha1.ProjectRoleAdmin), admin...),
		shipped(ProjectRoleName(v1alpha1.ProjectRoleAuthor), author...),
		// The Kubernetes half of reaching another project: reading its objects, or placing resources in its namespace.
		shipped(RoleProjectReader, r(read, []string{"", "config.oam.dev"}, "*"),
			// Not ApplicationRevisions or definitions, which hold code.
			r(read, []string{"core.oam.dev"}, append([]string{"operations", "operationtemplates"}, velaApps...)...),
			r([]string{"get", "list"}, []string{"vela.oam.dev"}, "revisions")),
		shipped(RoleProjectUser, r(write, []string{"*"}, "*")),
		DeployerRole(),
		shipped(RoleTenantAdmin, r(write, []string{"core.oam.dev"}, "projects"), r(write, []string{"config.oam.dev"}, velaConfigs...),
			r(write, []string{"access.oam.dev"}, "accessroles"),
			r(write, []string{""}, "secrets", "configmaps")),
		// Admission holds deleting a session to tenant admins, and the minter counts an answer only from an approver.
		shipped(RoleSessionRequester, r([]string{"get", "list", "watch", "create", "update", "patch", "delete"}, []string{"access.oam.dev"}, "accesssessions"),
			r([]string{"get", "list", "watch", "create"}, []string{"access.oam.dev"}, "accessapprovals"),
			r(read, []string{"access.oam.dev"}, "accessroles"), r([]string{"create"}, []string{"vela.oam.dev"}, "roleoptions", "memberships", "grantoptions", "operationreviews")),
		// It writes any of an Application's status, so only the hub's own templates may run as the account.
		shipped(RoleWorkflowControls, r([]string{"get"}, []string{"core.oam.dev"}, "applications"),
			r([]string{"get", "patch", "update"}, []string{"core.oam.dev"}, "applications/status")),
		shipped(RoleOperationApprover, r([]string{"get"}, []string{"core.oam.dev"}, "operations"),
			r([]string{"patch"}, []string{"core.oam.dev"}, "operations/status")),
	}
	for _, k := range AllLocalDefinitionKinds {
		out = append(out, shipped(RoleAuthorPrefix+string(k), r(write, []string{"core.oam.dev"}, definitionResources[k])))
	}
	out = append(out, DestinationAccessRoles()...)
	return append(out, platformRoles()...)
}

// clusterKinds are what clusters are made of. KubeVela writes the revisions, which are only read.
var (
	clusterKinds     = []string{"spokeclusters", "clusterplanes", "clusterblueprints", "clusterpools", "clusterrollouts", "clusterrolloutstrategies", "sharedinfrastructures"}
	clusterRevisions = []string{"clusterplanerevisions", "clusterblueprintrevisions"}
)

// platformRoles are the roles for work on the Platform (KEP-2.37, Work on the Platform). The chart binds nobody to them.
func platformRoles() []rbacv1.ClusterRole {
	see := []rbacv1.PolicyRule{r(read, []string{"core.oam.dev"}, append(append([]string{"operations", "operationtemplates"}, clusterKinds...), clusterRevisions...)...)}
	operate := append(append([]rbacv1.PolicyRule{}, see...),
		// KubeVela's webhook lets nobody else write more of a rollout's status, or an Operation's, than what they ask of it.
		r([]string{"create", "patch"}, []string{"core.oam.dev"}, "clusterrollouts"),
		r([]string{"patch"}, []string{"core.oam.dev"}, "clusterrollouts/status", "operations/status"),
		r([]string{"create", "delete"}, []string{"core.oam.dev"}, "operations"),
		r([]string{access.VerbOperate}, []string{"cluster.core.oam.dev"}, "virtualclusters"))
	admin := append(append([]rbacv1.PolicyRule{}, operate...),
		r(write, []string{"core.oam.dev"}, clusterKinds...),
		// Nothing else takes a plane's or a blueprint's published versions away with it.
		r([]string{"delete"}, []string{"core.oam.dev"}, clusterRevisions...),
		// A plane is resumed or restarted through the status of the cluster it is on.
		r([]string{"patch"}, []string{"core.oam.dev"}, "spokeclusters/status", "sharedinfrastructures/status"))
	definitions := []string{"crates"}
	for _, k := range AllLocalDefinitionKinds {
		definitions = append(definitions, definitionResources[k])
	}
	return []rbacv1.ClusterRole{
		shipped(RoleClustersViewer, see...), shipped(RoleClustersOperator, operate...), shipped(RoleClustersAdmin, admin...),
		shipped(RoleTemplatesPublisher, r(write, []string{"core.oam.dev"}, "applicationtemplates")),
		// Applications in vela-system act as KubeVela, so whoever holds this has its power, whatever it leaves out.
		shipped(RoleAddonsAdmin, r(write, []string{"core.oam.dev"}, append([]string{"applications"}, definitions...)...),
			r([]string{"patch", "update"}, []string{"core.oam.dev"}, "applications/status"),
			r(write, []string{"config.oam.dev"}, "configs", "configtemplates"), r(write, []string{"cue.oam.dev"}, "packages"),
			r(write, []string{""}, "configmaps", "secrets")),
	}
}

// TenantNamespacePrefix starts every Tenant's namespace but the Platform's.
const TenantNamespacePrefix = access.TenantNamespacePrefix

// TenantNamespace, TenantOfNamespace, ProjectTenant, ProjectNamespace and ProjectRef name Tenants' namespaces and
// projects; they live in pkg/access, which the role generator shares.
var (
	TenantNamespace   = access.TenantNamespace
	TenantOfNamespace = access.TenantOfNamespace
	SharedNamespace   = access.SharedNamespace
	ProjectTenant     = access.ProjectTenant
	ProjectNamespace  = access.ProjectNamespace
	ProjectRef        = access.ProjectRef
)

// NameCleared is what a hub admin sets LabelRetired to on a removed Tenant's namespace, for its name to be used again.
const NameCleared = "false"

// NameHeld says why nobody may name a Tenant after a removed one, and what a hub admin does about it.
func NameHeld(tenant string) string {
	ns := TenantNamespacePrefix + tenant
	return "namespace " + ns + " still holds what the last Tenant named " + tenant + " left: to let the name be used again, by a Tenant that then has all of it, a hub admin runs " +
		"kubectl label namespace " + ns + " " + LabelRetired + "=" + NameCleared + " --overwrite. To start empty, they delete the namespace"
}

// RetiredNamespaces selects what removed Tenants and projects left. A Tenant's is told by its name, as anybody who may
// label a namespace may take LabelTenantNamespace off it.
func RetiredNamespaces() *metav1.LabelSelector {
	return &metav1.LabelSelector{MatchLabels: map[string]string{LabelRetired: "true"}}
}

// TenantNamespaceObject is tenant's own namespace as the Tenant controller makes it. Whoever writes a Project
// beside a new Tenant makes it first, as the controller may not have yet.
func TenantNamespaceObject(tenant string) *corev1.Namespace {
	return &corev1.Namespace{TypeMeta: metav1.TypeMeta{APIVersion: "v1", Kind: "Namespace"},
		ObjectMeta: metav1.ObjectMeta{Name: TenantNamespace(tenant), Labels: map[string]string{LabelTenantNamespace: tenant}}}
}
