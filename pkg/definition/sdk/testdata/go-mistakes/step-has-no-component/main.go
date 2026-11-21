// Must not compile: a step's context has no componentName.
package main

import "github.com/oam-dev/kubevela/pkg/definition/sdk"

type ps struct {
	Image    sdk.Param[string]
	Replicas sdk.Param[int]
}

var p = &ps{Image: sdk.String(), Replicas: sdk.Int().Default(1)}

func main() {
	_, _ = sdk.PublishStep(sdk.StepDef[ps]{Name: "m", Params: p, Run: func(p *ps, ctx sdk.WorkflowstepTemplateContextRef, run *sdk.Run) {
		_ = sdk.Container{Name: ctx.ComponentName()}
	}})
}
