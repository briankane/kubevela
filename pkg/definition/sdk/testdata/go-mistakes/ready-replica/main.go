// Must not compile: a Deployment's status has no readyReplica.
package main

import "github.com/oam-dev/kubevela/pkg/definition/sdk"

type ps struct {
	Image    sdk.Param[string]
	Replicas sdk.Param[int]
}

var p = &ps{Image: sdk.String(), Replicas: sdk.Int().Default(1)}

func main() {
	_, _ = sdk.PublishStep(sdk.StepDef[ps]{Name: "m", Params: p, Run: func(p *ps, ctx sdk.WorkflowstepTemplateContextRef, run *sdk.Run) {
		out := sdk.KubeApplyReturnsAt(sdk.Task(run, "output", sdk.KubeApply, sdk.KubeApplyParams{}))
		_ = sdk.DeploymentAt(sdk.Cast[sdk.Deployment](out.Value())).Status().ReadyReplica()
	}})
}
