import (
	"vela/definition"
	"vela/builtin"
)

"suspend": definition.#WorkflowStep & {
	idempotent: true
	description: "Suspend the current workflow, it can be resumed by 'vela workflow resume' command."
	category:    "Process Control"
	params: {
		duration: {type: string, description: "Specify the wait duration time to resume workflow such as \"30s\", \"1min\" or \"2m15s\""}
		message: {type: string, description: "The suspend message to show"}
	}
	run: suspend: builtin.#Suspend & {
		$params: {
			if params.duration.value != _|_ {
				duration: params.duration.value
			}
			if params.message.value != _|_ {
				message: params.message.value
			}
		}
	}
}
