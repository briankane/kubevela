// service-account, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "trait",
	name: "service-account",
	helpers: {
		// What one RBAC rule allows.
		"#Privileges": {
			[Doc("verbs")]: "+usage=Specify the verbs to be allowed for the resource",
			verbs: cue("[...string]"),
			[Doc("apiGroups?")]: "+usage=Specify the apiGroups of the resource",
			"apiGroups?": cue("[...string]"),
			[Doc("resources?")]: "+usage=Specify the resources to be allowed",
			"resources?": cue("[...string]"),
			[Doc("resourceNames?")]: "+usage=Specify the resourceNames to be allowed",
			"resourceNames?": cue("[...string]"),
			[Doc("nonResourceURLs?")]: "+usage=Specify the resource url to be allowed",
			"nonResourceURLs?": cue("[...string]"),
			[Doc("scope")]: "+usage=Specify the scope of the privileges, default to be namespace scope",
			scope: cue("*\"namespace\" | \"cluster\""),
		},
		// A Role or ClusterRole granting the privileges given.
		"#Role": {
			"#kind": cue("\"Role\" | \"ClusterRole\""),
			"#name": cue("string"),
			"#privileges": cue("[...#Privileges]"),
			apiVersion: "rbac.authorization.k8s.io/v1",
			kind: cue("#kind"),
			metadata: {
				name: cue("#name"),
			},
			rules: [
				each(For("p", cue("#privileges")), {
					verbs: cue("p.verbs"),
					[If(cue("p.apiGroups").isSet())]: {
						apiGroups: cue("p.apiGroups"),
					},
					[If(cue("p.resources").isSet())]: {
						resources: cue("p.resources"),
					},
					[If(cue("p.resourceNames").isSet())]: {
						resourceNames: cue("p.resourceNames"),
					},
					[If(cue("p.nonResourceURLs").isSet())]: {
						nonResourceURLs: cue("p.nonResourceURLs"),
					},
				}),
			],
		},
		// A RoleBinding or ClusterRoleBinding of the role of the same name to the ServiceAccount.
		"#Binding": {
			"#kind": cue("\"Role\" | \"ClusterRole\""),
			"#name": cue("string"),
			"#account": cue("string"),
			apiVersion: "rbac.authorization.k8s.io/v1",
			kind: cue("#kind + \"Binding\""),
			metadata: {
				name: cue("#name"),
			},
			roleRef: {
				apiGroup: "rbac.authorization.k8s.io",
				kind: cue("#kind"),
				name: cue("#name"),
			},
			subjects: [
				{
					kind: "ServiceAccount",
					name: cue("#account"),
					[If(eq(cue("#kind"), "ClusterRole"))]: {
						namespace: ctx.namespace,
					},
				},
			],
		},
	},
	spec: {
		description: "Specify serviceAccount for your workload which follows the pod spec in path 'spec.template'.",
		podDisruptive: false,
		appliesTo: [
			"deployments.apps",
			"statefulsets.apps",
			"daemonsets.apps",
			"jobs.batch",
		],
		params: decl({
			"name": t.string().describe("Specify the name of ServiceAccount"),
			"create": t.bool().describe("Specify whether to create new ServiceAccount or not").default(false),
			"privileges": t.cue("[...#Privileges]").describe("Specify the privileges of the ServiceAccount, if not empty, RoleBindings(ClusterRoleBindings) will be created").optional(),
		}),
		[Doc("patch")]: "+patchStrategy=retainKeys",
		patch: {
			spec: {
				template: {
					spec: {
						serviceAccountName: p.name,
					},
				},
			},
		},
		[Let("account")]: p.name,
		[Let("clusterName")]: cue("\"\\(context.namespace):\\(account)\""),
		[Let("granted")]: cue("*params.privileges.value | []"),
		[Let("cluster")]: cue("[for p in granted if p.scope == \"cluster\" {p}]"),
		[Let("namespaced")]: cue("[for p in granted if p.scope == \"namespace\" {p}]"),
		outputs: {
			"service-account": {
				when: p.create,
				resource: {
					apiVersion: "v1",
					kind: "ServiceAccount",
					metadata: {
						name: cue("account"),
					},
				},
			},
			"cluster-role": {
				when: cue("len(cluster) \u003e 0"),
				resource: all(cue("#Role"), {
					"#kind": "ClusterRole",
					"#name": cue("clusterName"),
					"#privileges": cue("cluster"),
				}),
			},
			"cluster-role-binding": {
				when: cue("len(cluster) \u003e 0"),
				resource: all(cue("#Binding"), {
					"#kind": "ClusterRole",
					"#name": cue("clusterName"),
					"#account": cue("account"),
				}),
			},
			role: {
				when: cue("len(namespaced) \u003e 0"),
				resource: all(cue("#Role"), {
					"#kind": "Role",
					"#name": cue("account"),
					"#privileges": cue("namespaced"),
				}),
			},
			"role-binding": {
				when: cue("len(namespaced) \u003e 0"),
				resource: all(cue("#Binding"), {
					"#kind": "Role",
					"#name": cue("account"),
					"#account": cue("account"),
				}),
			},
		},
	},
}));
