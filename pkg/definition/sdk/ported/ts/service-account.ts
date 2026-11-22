// service-account, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, Doc, each, enumType, eq, For, If, Let, listType, local, ne, not, or, paramRefs, rawParam, stringType, t } from "../../ts/typed";
import { defineTrait } from "../../ts/roles";
import { serviceAccount } from "../../ts/kinds";

const p = paramRefs();
const ctx = context();
const account = local("account");
const cluster = local("cluster");
const clusterName = local("clusterName");
const namespaced = local("namespaced");
const p_ = local("p");

console.log(defineTrait({
	name: "service-account",
	helpers: {
		// What one RBAC rule allows.
		"#Privileges": {
			[Doc("verbs")]: "+usage=Specify the verbs to be allowed for the resource",
			verbs: listType(stringType),
			[Doc("apiGroups?")]: "+usage=Specify the apiGroups of the resource",
			"apiGroups?": listType(stringType),
			[Doc("resources?")]: "+usage=Specify the resources to be allowed",
			"resources?": listType(stringType),
			[Doc("resourceNames?")]: "+usage=Specify the resourceNames to be allowed",
			"resourceNames?": listType(stringType),
			[Doc("nonResourceURLs?")]: "+usage=Specify the resource url to be allowed",
			"nonResourceURLs?": listType(stringType),
			[Doc("scope")]: "+usage=Specify the scope of the privileges, default to be namespace scope",
			scope: cue("*\"namespace\" | \"cluster\""),
		},
		// A Role or ClusterRole granting the privileges given.
		"#Role": {
			"#kind": enumType("Role", "ClusterRole"),
			"#name": stringType,
			"#privileges": cue("[...#Privileges]"),
			apiVersion: "rbac.authorization.k8s.io/v1",
			kind: cue("#kind"),
			metadata: {
				name: cue("#name"),
			},
			rules: [
				each(For("p", cue("#privileges")), {
					verbs: p_.verbs,
					[If(p_.apiGroups.isSet())]: {
						apiGroups: p_.apiGroups,
					},
					[If(p_.resources.isSet())]: {
						resources: p_.resources,
					},
					[If(p_.resourceNames.isSet())]: {
						resourceNames: p_.resourceNames,
					},
					[If(p_.nonResourceURLs.isSet())]: {
						nonResourceURLs: p_.nonResourceURLs,
					},
				}),
			],
		},
		// A RoleBinding or ClusterRoleBinding of the role of the same name to the ServiceAccount.
		"#Binding": {
			"#kind": enumType("Role", "ClusterRole"),
			"#name": stringType,
			"#account": stringType,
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
	more: {
		[Doc("patch")]: "+patchStrategy=retainKeys",
		[Let("account")]: p.name,
		[Let("clusterName")]: cue("\"\\(context.namespace):\\(account)\""),
		[Let("granted")]: cue("*params.privileges.value | []"),
		[Let("cluster")]: cue("[for p in granted if p.scope == \"cluster\" {p}]"),
		[Let("namespaced")]: cue("[for p in granted if p.scope == \"namespace\" {p}]"),
	},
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
	patch: {
		spec: {
			template: {
				spec: {
					serviceAccountName: p.name,
				},
			},
		},
	},
	outputs: {
		"service-account": {
			when: p.create,
			resource: serviceAccount({
				metadata: {
					name: account,
				},
			}),
		},
		"cluster-role": {
			when: cue("len(cluster) \u003e 0"),
			resource: all(cue("#Role"), {
				"#kind": "ClusterRole",
				"#name": clusterName,
				"#privileges": cluster,
			}),
		},
		"cluster-role-binding": {
			when: cue("len(cluster) \u003e 0"),
			resource: all(cue("#Binding"), {
				"#kind": "ClusterRole",
				"#name": clusterName,
				"#account": account,
			}),
		},
		role: {
			when: cue("len(namespaced) \u003e 0"),
			resource: all(cue("#Role"), {
				"#kind": "Role",
				"#name": account,
				"#privileges": namespaced,
			}),
		},
		"role-binding": {
			when: cue("len(namespaced) \u003e 0"),
			resource: all(cue("#Binding"), {
				"#kind": "Role",
				"#name": account,
				"#account": account,
			}),
		},
	},
}));
