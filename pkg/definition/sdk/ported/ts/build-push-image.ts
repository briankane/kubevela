// build-push-image, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, clauses, context, cue, decl, def, Doc, each, eq, fmt, For, If, Let, local, ne, not, oneOf, optional, or, paramOf, paramRefs, rawParam, stringType, t, usage } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { pod } from "../../ts/kinds";
import { strings } from "../../ts/stdlib";
import { builtin, kube, util } from "../../ts/providers";

const p = paramRefs();
const ctx = context();
const git = def("Git");
const address = local("address");
const arg = local("arg");
const build = local("build");
const creds = local("creds");
const pod_ = local("pod");
const read = local("read");
const url = local("url");

console.log(defineWorkflowStep({
	name: "build-push-image",
	imports: ["vela/builtin", "vela/kube", "vela/util"],
	helpers: {
		// #Git is a build context in a branch of a git repository.
		[git]: {
			git: stringType,
			branch: stringType.default("master"),
		},
	},
	description: "Build and push image from git url",
	alias: "",
	attributes: {},
	category: "CI Integration",
	params: decl({
		"kanikoExecutor": t.string().describe("Specify the kaniko executor image, default to ghcr.io/osscontainertools/kaniko:v1.29.1@sha256:e7cba1f7e70c01c8ee1cbe622d07990c04dea550430c4c81319d26679226cd37").default("ghcr.io/osscontainertools/kaniko:v1.29.1@sha256:e7cba1f7e70c01c8ee1cbe622d07990c04dea550430c4c81319d26679226cd37"),
		"context": paramOf(oneOf(git, stringType)).describe("Specify the context to build image, you can use context with git and branch or directly specify the context, please refer to https://github.com/GoogleContainerTools/kaniko#kaniko-build-contexts"),
		"dockerfile": t.string().describe("Specify the dockerfile").default("./Dockerfile"),
		"image": t.string().describe("Specify the image"),
		"platform": t.string().describe("Specify the platform to build").optional(),
		"buildArgs": t.list(t.string()).describe("Specify the build args").optional(),
		"credentials": paramOf({
	[Doc(optional("git"))]: usage("Specify the credentials to access git"),
	[optional("git")]: {
		[Doc("name")]: usage("Specify the secret name"),
		name: stringType,
		[Doc("key")]: usage("Specify the secret key"),
		key: stringType,
	},
	[Doc(optional("image"))]: usage("Specify the credentials to access image registry"),
	[optional("image")]: {
		[Doc("name")]: usage("Specify the secret name"),
		name: stringType,
		[Doc("key")]: usage("Specify the secret key"),
		key: stringType.default(".dockerconfigjson"),
	},
}).describe("Specify the credentials to access git and image registry").optional(),
		"verbosity": t.enum("panic", "fatal", "error", "warn", "debug", "trace", "info").describe("Specify the verbosity level").default("info"),
	}),
	run: {
		[Let("build")]: p.context,
		[Let("creds")]: p.credentials,
		[Let("pod")]: fmt`${ctx.name}-${ctx.stepSessionID}-kaniko`,
		url: {
			[If(build.git.isSet())]: {
				address: strings.trimPrefix(build.git, "git://"),
				value: fmt`git://${address}#refs/heads/${build.branch}`,
			},
			[If(not(build.git.isSet()))]: {
				value: build,
			},
		},
		kaniko: call(kube.Apply, {
			value: pod({
				metadata: {
					name: pod_,
					namespace: ctx.namespace,
				},
				spec: {
					containers: [
						{
							args: [
								fmt`--dockerfile=${p.dockerfile}`,
								fmt`--context=${url.value}`,
								fmt`--destination=${p.image}`,
								fmt`--verbosity=${p.verbosity}`,
								each(If(p.platform.isSet()), fmt`--customPlatform=${p.platform}`),
								each(clauses(If(p.buildArgs.isSet()), For("arg", p.buildArgs)), fmt`--build-arg=${arg}`),
							],
							image: p.kanikoExecutor,
							name: "kaniko",
							[clauses(If(creds.isSet()), If(creds.image.isSet()))]: {
								volumeMounts: [
									{
										mountPath: "/kaniko/.docker/",
										name: creds.image.name,
									},
								],
							},
							[clauses(If(creds.isSet()), If(creds.git.isSet()))]: {
								env: [
									{
										name: "GIT_TOKEN",
										valueFrom: {
											secretKeyRef: {
												key: creds.git.key,
												name: creds.git.name,
											},
										},
									},
								],
							},
						},
					],
					[clauses(If(creds.isSet()), If(creds.image.isSet()))]: {
						volumes: [
							{
								name: creds.image.name,
								secret: {
									defaultMode: 420,
									items: [
										{
											key: creds.image.key,
											path: "config.json",
										},
									],
									secretName: creds.image.name,
								},
							},
						],
					},
					restartPolicy: "Never",
				},
			}),
		}),
		log: call(util.Log, {
			source: {
				resources: [
					{
						name: pod_,
						namespace: ctx.namespace,
					},
				],
			},
		}),
		read: call(kube.Read, {
			value: pod({
				metadata: {
					name: pod_,
					namespace: ctx.namespace,
				},
			}),
		}),
		wait: all(builtin.ConditionalWait, {
			[If(read.$returns.value.status.isSet())]: {
				$params: {
					continue: eq(read.$returns.value.status.phase, "Succeeded"),
				},
			},
		}),
	},
}));
