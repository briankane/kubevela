// restart-workflow, generated from its CUE by structured.GenerateSDK.
import { all, and, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "workflow-step",
	name: "restart-workflow",
	imports: ["vela/builtin", "vela/kube"],
	helpers: {
		// #Succeeded waits until the Job applied as job has a succeeded pod.
		"#Succeeded": cue(String.raw`{
	#job: _
	builtin.#ConditionalWait & {
		if #job.$returns.value.status != _|_ if #job.$returns.value.status.succeeded != _|_ {
			$params: continue: #job.$returns.value.status.succeeded > 0
		}
	}
}`),
	},
	spec: {
		description: "Schedule the current Application's workflow to restart at a specific time, after a duration, or at recurring intervals",
		category: "Workflow Control",
		scope: "Application",
		params: decl({
			"at": t.cue("string \u0026 =~\"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(\\\\.[0-9]+)?(Z|[+-][0-9]{2}:[0-9]{2})$\"").describe("Schedule restart at a specific RFC3339 timestamp (e.g., \"2025-01-15T14:30:00Z\")").optional(),
			"after": t.cue("string \u0026 =~\"^[0-9]+(s|m|h|d)$\"").describe("Schedule restart after a relative duration from now (e.g., \"5m\", \"1h\", \"2d\")").optional(),
			"every": t.cue("string \u0026 =~\"^[0-9]+(s|m|h|d)$\"").describe("Schedule recurring restarts every specified duration (e.g., \"5m\", \"1h\", \"24h\")").optional(),
		}),
		run: {
			_paramCount: cue("len([for k in [\"at\", \"after\", \"every\"] if params[k].value != _|_ {1}])"),
			[If(ne(cue("_paramCount"), 1))]: {
				validateParams: all(cue("builtin.#Fail"), {
					$params: {
						message: cue("\"Exactly one of 'at', 'after', or 'every' parameters must be specified (found \\(_paramCount))\""),
					},
				}),
			},
			// The annotation value the script sets, in VALUE.
			_script: cue("string"),
			[If(p.at.isSet())]: {
				// A fixed timestamp, as given.
				_script: cue(String.raw`"""
				VALUE="\(params.at.value)"
				kubectl annotate application \(context.name) -n \(context.namespace) app.oam.dev/restart-workflow="$VALUE" --overwrite
				"""`),
			},
			[If(p.after.isSet())]: {
				// A duration from now, as a timestamp.
				_script: cue("\"\"\"\n\t\t\t\tDURATION=\"\\(params.after.value)\"\n\n\t\t\t\t# Convert duration to seconds\n\t\t\t\tSECONDS=0\n\t\t\t\tif [[ \"$DURATION\" =~ ^([0-9]+)s$ ]]; then\n\t\t\t\t\tSECONDS=${BASH_REMATCH[1]}\n\t\t\t\telif [[ \"$DURATION\" =~ ^([0-9]+)m$ ]]; then\n\t\t\t\t\tSECONDS=$((${BASH_REMATCH[1]} * 60))\n\t\t\t\telif [[ \"$DURATION\" =~ ^([0-9]+)h$ ]]; then\n\t\t\t\t\tSECONDS=$((${BASH_REMATCH[1]} * 3600))\n\t\t\t\telif [[ \"$DURATION\" =~ ^([0-9]+)d$ ]]; then\n\t\t\t\t\tSECONDS=$((${BASH_REMATCH[1]} * 86400))\n\t\t\t\telse\n\t\t\t\t\techo \"ERROR: Invalid duration format: $DURATION (expected format: 30s, 5m, 1h, or 2d)\"\n\t\t\t\t\texit 1\n\t\t\t\tfi\n\n\t\t\t\t# Calculate future timestamp using seconds offset\n\t\t\t\tVALUE=$(date -u -d \"@$(($(date +%s) + SECONDS))\" +%Y-%m-%dT%H:%M:%SZ)\n\t\t\t\techo \"Calculated timestamp for after '$DURATION' ($SECONDS seconds): $VALUE\"\n\t\t\t\tkubectl annotate application \\(context.name) -n \\(context.namespace) app.oam.dev/restart-workflow=\"$VALUE\" --overwrite\n\t\t\t\t\"\"\""),
			},
			[If(p.every.isSet())]: {
				// A recurring interval, passed as the duration.
				_script: cue(String.raw`"""
				VALUE="\(params.every.value)"
				kubectl annotate application \(context.name) -n \(context.namespace) app.oam.dev/restart-workflow="$VALUE" --overwrite
				"""`),
			},
			job: all(cue("kube.#Apply"), {
				$params: {
					value: {
						apiVersion: "batch/v1",
						kind: "Job",
						metadata: {
							name: cue("\"\\(context.name)-restart-workflow-\\(context.stepSessionID)\""),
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
												cue("_script"),
											],
										},
									],
									restartPolicy: "Never",
									serviceAccountName: "kubevela-vela-core",
								},
							},
						},
					},
				},
			}),
			wait: all(cue("#Succeeded"), {
				"#job": cue("job"),
			}),
		},
	},
}));
