// Must not compile: a count is not whether to continue.
package main

import "github.com/oam-dev/kubevela/pkg/definition/sdk"

type ps struct {
	Image    sdk.Param[string]
	Replicas sdk.Param[int]
}

var p = &ps{Image: sdk.String(), Replicas: sdk.Int().Default(1)}

func main() {
	_, _ = sdk.PublishStep(sdk.StepDef[ps]{Name: "m", Params: p, Run: func(p *ps, ctx sdk.WorkflowstepTemplateContextRef, run *sdk.Run) {
		sdk.Task(run, "wait", sdk.BuiltinConditionalWait, sdk.BuiltinConditionalWaitParams{Continue: p.Replicas.Ref()})
	}})
}
