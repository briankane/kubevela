// restart-workflow, generated from its CUE by structured.GenerateSDK.
import { all, and, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "workflow-step",
	name: "restart-workflow",
	imports: ["vela/builtin", "vela/kube"],
	prelude: String.raw`// #Succeeded waits until the Job applied as job has a succeeded pod.
#Succeeded: {
	#job: _
	builtin.#ConditionalWait & {
		if #job.$returns.value.status != _|_ if #job.$returns.value.status.succeeded != _|_ {
			$params: continue: #job.$returns.value.status.succeeded > 0
		}
	}
}
`,
	spec: {
		description: "Schedule the current Application's workflow to restart at a specific time, after a duration, or at recurring intervals",
		category: "Workflow Control",
		scope: "Application",
		params: decl({
			"at": t.cue("string \u0026 =~\"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(\\\\.[0-9]+)?(Z|[+-][0-9]{2}:[0-9]{2})$\"").describe("Schedule restart at a specific RFC3339 timestamp (e.g., \"2025-01-15T14:30:00Z\")").optional(),
			"after": t.cue("string \u0026 =~\"^[0-9]+(s|m|h|d)$\"").describe("Schedule restart after a relative duration from now (e.g., \"5m\", \"1h\", \"2d\")").optional(),
			"every": t.cue("string \u0026 =~\"^[0-9]+(s|m|h|d)$\"").describe("Schedule recurring restarts every specified duration (e.g., \"5m\", \"1h\", \"24h\")").optional(),
		}),
		run: cue("{\n\t_paramCount: len([for k in [\"at\", \"after\", \"every\"] if params[k].value != _|_ {1}])\n\n\tif _paramCount != 1 {\n\t\tvalidateParams: builtin.#Fail \u0026 {\n\t\t\t$params: message: \"Exactly one of 'at', 'after', or 'every' parameters must be specified (found \\(_paramCount))\"\n\t\t}\n\t}\n\n\t// The annotation value the script sets, in VALUE.\n\t_script: string\n\tif params.at.value != _|_ {\n\t\t// A fixed timestamp, as given.\n\t\t_script: \"\"\"\n\t\t\t\tVALUE=\"\\(params.at.value)\"\n\t\t\t\tkubectl annotate application \\(context.name) -n \\(context.namespace) app.oam.dev/restart-workflow=\"$VALUE\" --overwrite\n\t\t\t\t\"\"\"\n\t}\n\tif params.after.value != _|_ {\n\t\t// A duration from now, as a timestamp.\n\t\t_script: \"\"\"\n\t\t\t\tDURATION=\"\\(params.after.value)\"\n\n\t\t\t\t# Convert duration to seconds\n\t\t\t\tSECONDS=0\n\t\t\t\tif [[ \"$DURATION\" =~ ^([0-9]+)s$ ]]; then\n\t\t\t\t\tSECONDS=${BASH_REMATCH[1]}\n\t\t\t\telif [[ \"$DURATION\" =~ ^([0-9]+)m$ ]]; then\n\t\t\t\t\tSECONDS=$((${BASH_REMATCH[1]} * 60))\n\t\t\t\telif [[ \"$DURATION\" =~ ^([0-9]+)h$ ]]; then\n\t\t\t\t\tSECONDS=$((${BASH_REMATCH[1]} * 3600))\n\t\t\t\telif [[ \"$DURATION\" =~ ^([0-9]+)d$ ]]; then\n\t\t\t\t\tSECONDS=$((${BASH_REMATCH[1]} * 86400))\n\t\t\t\telse\n\t\t\t\t\techo \"ERROR: Invalid duration format: $DURATION (expected format: 30s, 5m, 1h, or 2d)\"\n\t\t\t\t\texit 1\n\t\t\t\tfi\n\n\t\t\t\t# Calculate future timestamp using seconds offset\n\t\t\t\tVALUE=$(date -u -d \"@$(($(date +%s) + SECONDS))\" +%Y-%m-%dT%H:%M:%SZ)\n\t\t\t\techo \"Calculated timestamp for after '$DURATION' ($SECONDS seconds): $VALUE\"\n\t\t\t\tkubectl annotate application \\(context.name) -n \\(context.namespace) app.oam.dev/restart-workflow=\"$VALUE\" --overwrite\n\t\t\t\t\"\"\"\n\t}\n\tif params.every.value != _|_ {\n\t\t// A recurring interval, passed as the duration.\n\t\t_script: \"\"\"\n\t\t\t\tVALUE=\"\\(params.every.value)\"\n\t\t\t\tkubectl annotate application \\(context.name) -n \\(context.namespace) app.oam.dev/restart-workflow=\"$VALUE\" --overwrite\n\t\t\t\t\"\"\"\n\t}\n\n\tjob: kube.#Apply \u0026 {\n\t\t$params: value: {\n\t\t\tapiVersion: \"batch/v1\"\n\t\t\tkind:       \"Job\"\n\t\t\tmetadata: {\n\t\t\t\tname:      \"\\(context.name)-restart-workflow-\\(context.stepSessionID)\"\n\t\t\t\tnamespace: \"vela-system\"\n\t\t\t}\n\t\t\tspec: {\n\t\t\t\tbackoffLimit: 3\n\t\t\t\ttemplate: spec: {\n\t\t\t\t\tcontainers: [{\n\t\t\t\t\t\tname:  \"kubectl-annotate\"\n\t\t\t\t\t\timage: \"bitnami/kubectl:latest\"\n\t\t\t\t\t\tcommand: [\"/bin/sh\", \"-c\"]\n\t\t\t\t\t\targs: [_script]\n\t\t\t\t\t}]\n\t\t\t\t\trestartPolicy:      \"Never\"\n\t\t\t\t\tserviceAccountName: \"kubevela-vela-core\"\n\t\t\t\t}\n\t\t\t}\n\t\t}\n\t}\n\n\twait: #Succeeded \u0026 {#job: job}\n}"),
	},
}));
