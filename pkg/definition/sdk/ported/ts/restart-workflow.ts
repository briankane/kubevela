// restart-workflow, generated from its CUE by structured.GenerateSDK.
import { all, and, anyType, at, call, Clause, clauses, context, cue, decl, def, Doc, each, embed, eq, field, fmt, For, gt, hidden, If, len, Let, local, ne, not, or, paramOf, paramRefs, rawParam, stringType, t } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { job } from "../../ts/kinds";
import { builtin, kube } from "../../ts/providers";

const p = paramRefs();
const ctx = context();
const succeeded = def("Succeeded");
const job_ = def("job");
const paramCount = hidden("paramCount");
const script = hidden("script");
const job__ = local("job");
const k = local("k");
const params = local("params");

console.log(defineWorkflowStep({
	name: "restart-workflow",
	imports: ["vela/builtin", "vela/kube"],
	helpers: {
		// #Succeeded waits until the Job applied as job has a succeeded pod.
		[succeeded]: {
			[job_]: anyType,
			[embed()]: all(builtin.ConditionalWait, {
				[clauses(If(job_.$returns.value.status.isSet()), If(job_.$returns.value.status.succeeded.isSet()))]: {
					$params: {
						continue: gt(job_.$returns.value.status.succeeded, 0),
					},
				},
			}),
		},
	},
	description: "Schedule the current Application's workflow to restart at a specific time, after a duration, or at recurring intervals",
	category: "Workflow Control",
	scope: "Application",
	params: decl({
		"at": paramOf(stringType.matches("^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(\\.[0-9]+)?(Z|[+-][0-9]{2}:[0-9]{2})$")).describe("Schedule restart at a specific RFC3339 timestamp (e.g., \"2025-01-15T14:30:00Z\")").optional(),
		"after": paramOf(stringType.matches("^[0-9]+(s|m|h|d)$")).describe("Schedule restart after a relative duration from now (e.g., \"5m\", \"1h\", \"2d\")").optional(),
		"every": paramOf(stringType.matches("^[0-9]+(s|m|h|d)$")).describe("Schedule recurring restarts every specified duration (e.g., \"5m\", \"1h\", \"24h\")").optional(),
	}),
	run: {
		[paramCount]: len([
			each(clauses(For("k", [
				"at",
				"after",
				"every",
			]), If(field(at(params, k), "value").isSet())), 1),
		]),
		[If(ne(paramCount, 1))]: {
			validateParams: call(builtin.Fail, {
				message: fmt`Exactly one of 'at', 'after', or 'every' parameters must be specified (found ${paramCount})`,
			}),
		},
		// The annotation value the script sets, in VALUE.
		[script]: stringType,
		[If(p.at.isSet())]: {
			// A fixed timestamp, as given.
			[script]: fmt`VALUE=\"${p.at}\"\nkubectl annotate application ${ctx.name} -n ${ctx.namespace} app.oam.dev/restart-workflow=\"$VALUE\" --overwrite`,
		},
		[If(p.after.isSet())]: {
			// A duration from now, as a timestamp.
			[script]: fmt`DURATION=\"${p.after}\"\n\n# Convert duration to seconds\nSECONDS=0\nif [[ \"$DURATION\" =~ ^([0-9]+)s$ ]]; then\n\tSECONDS=\${BASH_REMATCH[1]}\nelif [[ \"$DURATION\" =~ ^([0-9]+)m$ ]]; then\n\tSECONDS=$((\${BASH_REMATCH[1]} * 60))\nelif [[ \"$DURATION\" =~ ^([0-9]+)h$ ]]; then\n\tSECONDS=$((\${BASH_REMATCH[1]} * 3600))\nelif [[ \"$DURATION\" =~ ^([0-9]+)d$ ]]; then\n\tSECONDS=$((\${BASH_REMATCH[1]} * 86400))\nelse\n\techo \"ERROR: Invalid duration format: $DURATION (expected format: 30s, 5m, 1h, or 2d)\"\n\texit 1\nfi\n\n# Calculate future timestamp using seconds offset\nVALUE=$(date -u -d \"@$(($(date +%s) + SECONDS))\" +%Y-%m-%dT%H:%M:%SZ)\necho \"Calculated timestamp for after '$DURATION' ($SECONDS seconds): $VALUE\"\nkubectl annotate application ${ctx.name} -n ${ctx.namespace} app.oam.dev/restart-workflow=\"$VALUE\" --overwrite`,
		},
		[If(p.every.isSet())]: {
			// A recurring interval, passed as the duration.
			[script]: fmt`VALUE=\"${p.every}\"\nkubectl annotate application ${ctx.name} -n ${ctx.namespace} app.oam.dev/restart-workflow=\"$VALUE\" --overwrite`,
		},
		job: call(kube.Apply, {
			value: job({
				metadata: {
					name: fmt`${ctx.name}-restart-workflow-${ctx.stepSessionID}`,
					namespace: "vela-system",
				},
				spec: {
					backoffLimit: 3,
					template: {
						spec: {
							containers: [
								{
									name: "kubectl-annotate",
									image: "bitnami/kubectl:latest",
									command: [
										"/bin/sh",
										"-c",
									],
									args: [
										script,
									],
								},
							],
							restartPolicy: "Never",
							serviceAccountName: "kubevela-vela-core",
						},
					},
				},
			}),
		}),
		wait: all(succeeded, {
			[job_]: job__,
		}),
	},
}));
