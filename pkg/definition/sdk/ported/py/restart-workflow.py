"""restart-workflow, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import fmt
from vela_definitions.define import (If, any_type, at, call, context, decl, def_, field, gt, hidden, len_, list_for,
                                     local, ne, only_if, param_of, param_refs, spread, string_type)
from vela_definitions.roles import define_workflow_step
from vela_definitions.kinds import job
from vela_definitions.k8s import JobRef
from vela_definitions.providers import BuiltinConditionalWait, BuiltinFail, BuiltinFailParams, KubeApply, KubeApplyParamsOf

p = param_refs()
ctx = context()
succeeded = def_("Succeeded")
job_ = def_("job")
paramCount = hidden("paramCount")
script = hidden("script")
job__ = KubeApply.of(JobRef).result("job")
params = local("params")

print(define_workflow_step(
	"restart-workflow",
	imports=["vela/builtin", "vela/kube"],
	helpers={
		# #Succeeded waits until the Job applied as job has a succeeded pod.
		succeeded: {
			job_: any_type,
			**spread(BuiltinConditionalWait.with_({
				If(job_["$returns"].value.status.is_set()): {
					If(job_["$returns"].value.status.succeeded.is_set()): {
						"$params": {
							"continue": gt(job_["$returns"].value.status.succeeded, 0),
						},
					},
				},
			})),
		},
	},
	description="Schedule the current Application's workflow to restart at a specific time, after a duration, or at recurring intervals",
	params=decl({
		"at": param_of(string_type.matches("^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(\\.[0-9]+)?(Z|[+-][0-9]{2}:[0-9]{2})$")).describe("Schedule restart at a specific RFC3339 timestamp (e.g., \"2025-01-15T14:30:00Z\")").optional(),
		"after": param_of(string_type.matches("^[0-9]+(s|m|h|d)$")).describe("Schedule restart after a relative duration from now (e.g., \"5m\", \"1h\", \"2d\")").optional(),
		"every": param_of(string_type.matches("^[0-9]+(s|m|h|d)$")).describe("Schedule recurring restarts every specified duration (e.g., \"5m\", \"1h\", \"24h\")").optional(),
	}),
	category="Workflow Control",
	scope="Application",
	idempotent=False,
	run={
		paramCount: len_(list_for([
			"at",
			"after",
			"every",
		], lambda item: only_if(field(at(params, item), "value").is_set(), 1))),
		If(ne(paramCount, 1)): {
			"validateParams": call(BuiltinFail, BuiltinFailParams(
				message=fmt("Exactly one of 'at', 'after', or 'every' parameters must be specified (found {})", paramCount),
			)),
		},
		# The annotation value the script sets, in VALUE.
		script: string_type,
		If(p.at.is_set()): {
			# A fixed timestamp, as given.
			script: fmt("VALUE=\"{}\"\nkubectl annotate application {} -n {} app.oam.dev/restart-workflow=\"$VALUE\" --overwrite", p.at, ctx.name, ctx.namespace),
		},
		If(p.after.is_set()): {
			# A duration from now, as a timestamp.
			script: fmt("DURATION=\"{}\"\n\n# Convert duration to seconds\nSECONDS=0\nif [[ \"$DURATION\" =~ ^([0-9]+)s$ ]]; then\n\tSECONDS=${{BASH_REMATCH[1]}}\nelif [[ \"$DURATION\" =~ ^([0-9]+)m$ ]]; then\n\tSECONDS=$((${{BASH_REMATCH[1]}} * 60))\nelif [[ \"$DURATION\" =~ ^([0-9]+)h$ ]]; then\n\tSECONDS=$((${{BASH_REMATCH[1]}} * 3600))\nelif [[ \"$DURATION\" =~ ^([0-9]+)d$ ]]; then\n\tSECONDS=$((${{BASH_REMATCH[1]}} * 86400))\nelse\n\techo \"ERROR: Invalid duration format: $DURATION (expected format: 30s, 5m, 1h, or 2d)\"\n\texit 1\nfi\n\n# Calculate future timestamp using seconds offset\nVALUE=$(date -u -d \"@$(($(date +%s) + SECONDS))\" +%Y-%m-%dT%H:%M:%SZ)\necho \"Calculated timestamp for after '$DURATION' ($SECONDS seconds): $VALUE\"\nkubectl annotate application {} -n {} app.oam.dev/restart-workflow=\"$VALUE\" --overwrite", p.after, ctx.name, ctx.namespace),
		},
		If(p.every.is_set()): {
			# A recurring interval, passed as the duration.
			script: fmt("VALUE=\"{}\"\nkubectl annotate application {} -n {} app.oam.dev/restart-workflow=\"$VALUE\" --overwrite", p.every, ctx.name, ctx.namespace),
		},
		"job": call(KubeApply.of(JobRef), KubeApplyParamsOf(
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
		"wait": succeeded.with_({
			job_: job__,
		}),
	},
))
