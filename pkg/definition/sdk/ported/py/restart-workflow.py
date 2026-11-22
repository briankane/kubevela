"""restart-workflow, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, fmt, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, any_type, at, call, clauses,
                                     context, cue, decl, def_, each, embed, eq, field, gt, hidden, len_, local, ne,
                                     not_, or_, param_of, param_refs, raw_param, string_type)
from vela_definitions.roles import define_workflow_step
from vela_definitions.kinds import job
from vela_definitions.providers import BuiltinConditionalWait, BuiltinFail, BuiltinFailParams, KubeApply, KubeApplyParams

p = param_refs()
ctx = context()
succeeded = def_("Succeeded")
job_ = def_("job")
paramCount = hidden("paramCount")
script = hidden("script")
job__ = local("job")
k = local("k")
params = local("params")

print(define_workflow_step(
	"restart-workflow",
	imports=["vela/builtin", "vela/kube"],
	helpers={
		# #Succeeded waits until the Job applied as job has a succeeded pod.
		succeeded: {
			job_: any_type,
			embed(): all_of(BuiltinConditionalWait, {
				clauses(If(job_["$returns"].value.status.is_set()), If(job_["$returns"].value.status.succeeded.is_set())): {
					"$params": {
						"continue": gt(job_["$returns"].value.status.succeeded, 0),
					},
				},
			}),
		},
	},
	description="Schedule the current Application's workflow to restart at a specific time, after a duration, or at recurring intervals",
	category="Workflow Control",
	scope="Application",
	params=decl({
		"at": param_of(string_type.matches("^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(\\.[0-9]+)?(Z|[+-][0-9]{2}:[0-9]{2})$")).describe("Schedule restart at a specific RFC3339 timestamp (e.g., \"2025-01-15T14:30:00Z\")").optional(),
		"after": param_of(string_type.matches("^[0-9]+(s|m|h|d)$")).describe("Schedule restart after a relative duration from now (e.g., \"5m\", \"1h\", \"2d\")").optional(),
		"every": param_of(string_type.matches("^[0-9]+(s|m|h|d)$")).describe("Schedule recurring restarts every specified duration (e.g., \"5m\", \"1h\", \"24h\")").optional(),
	}),
	run={
		paramCount: len_([
			each(clauses(For("k", [
				"at",
				"after",
				"every",
			]), If(field(at(params, k), "value").is_set())), 1),
		]),
		If(ne(paramCount, 1)): {
			"validateParams": call(BuiltinFail, BuiltinFailParams(
				message=fmt("Exactly one of 'at', 'after', or 'every' parameters must be specified (found {})", paramCount),
			)),
		},
		# The annotation value the script sets, in VALUE.
		script: string_type,
		If(p.at.is_set()): {
			# A fixed timestamp, as given.
			script: cue(r'''"""
				VALUE="\(params.at.value)"
				kubectl annotate application \(context.name) -n \(context.namespace) app.oam.dev/restart-workflow="$VALUE" --overwrite
				"""'''),
		},
		If(p.after.is_set()): {
			# A duration from now, as a timestamp.
			script: cue(r'''"""
				DURATION="\(params.after.value)"

				# Convert duration to seconds
				SECONDS=0
				if [[ "$DURATION" =~ ^([0-9]+)s$ ]]; then
					SECONDS=${BASH_REMATCH[1]}
				elif [[ "$DURATION" =~ ^([0-9]+)m$ ]]; then
					SECONDS=$((${BASH_REMATCH[1]} * 60))
				elif [[ "$DURATION" =~ ^([0-9]+)h$ ]]; then
					SECONDS=$((${BASH_REMATCH[1]} * 3600))
				elif [[ "$DURATION" =~ ^([0-9]+)d$ ]]; then
					SECONDS=$((${BASH_REMATCH[1]} * 86400))
				else
					echo "ERROR: Invalid duration format: $DURATION (expected format: 30s, 5m, 1h, or 2d)"
					exit 1
				fi

				# Calculate future timestamp using seconds offset
				VALUE=$(date -u -d "@$(($(date +%s) + SECONDS))" +%Y-%m-%dT%H:%M:%SZ)
				echo "Calculated timestamp for after '$DURATION' ($SECONDS seconds): $VALUE"
				kubectl annotate application \(context.name) -n \(context.namespace) app.oam.dev/restart-workflow="$VALUE" --overwrite
				"""'''),
		},
		If(p.every.is_set()): {
			# A recurring interval, passed as the duration.
			script: cue(r'''"""
				VALUE="\(params.every.value)"
				kubectl annotate application \(context.name) -n \(context.namespace) app.oam.dev/restart-workflow="$VALUE" --overwrite
				"""'''),
		},
		"job": call(KubeApply, KubeApplyParams(
			value=job({
				"metadata": {
					"name": fmt("{}-restart-workflow-{}", ctx.name, ctx.stepSessionID),
					"namespace": "vela-system",
				},
				"spec": {
					"backoffLimit": 3,
					"template": {
						"spec": {
							"containers": [
								{
									"name": "kubectl-annotate",
									"image": "bitnami/kubectl:latest",
									"command": [
										"/bin/sh",
										"-c",
									],
									"args": [
										script,
									],
								},
							],
							"restartPolicy": "Never",
							"serviceAccountName": "kubevela-vela-core",
						},
					},
				},
			}),
		)),
		"wait": all_of(succeeded, {
			job_: job__,
		}),
	},
))
