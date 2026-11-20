package order

import (
	"fmt"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
)

const src2 = `
#Call: {$params: {...}}
#Scenario: steps: [string]: #Call
_base: #Scenario & {steps: {deploy: #Call, healthy: #Call}}
a: _base & {steps: serves: #Call}
c: #Scenario & _base & {steps: {serves: #Call, rollback: #Call}}
_up: {deploy: #Call, healthy: #Call}
g: {steps: {up: _up & {extra: #Call}}}
`

func TestCLIvsGo(t *testing.T) {
	v := cuecontext.New().CompileString(src2)
	for _, p := range []string{"a.steps", "c.steps", "g.steps.up"} {
		var order []string
		it, _ := v.LookupPath(cue.ParsePath(p)).Fields()
		for it.Next() {
			order = append(order, it.Selector().String())
		}
		fmt.Printf("go  %-11s %v\n", p, order)
	}
}
