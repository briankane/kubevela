package order

import (
	"fmt"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
)

const src = `
#Call: {$params: {...}}
#Group: {...}
#Scenario: steps: [string]: _
_base: #Scenario & {steps: {deploy: #Call, healthy: #Call}}
_up: {deploy: #Call, healthy: #Call}

single:     #Scenario & {steps: {deploy: #Call, healthy: #Call, serves: #Call}}
refOnly:    #Scenario & {steps: _up}
groupOK:    #Scenario & {steps: {up: _up, serves: #Call}}
extended:   _base & {steps: serves: #Call}
extended2:  #Scenario & _base & {steps: {serves: #Call, rollback: #Call}}
groupGrown: #Scenario & {steps: {up: _up & {extra: #Call}, serves: #Call}}
embedGrown: #Scenario & {steps: {up: {_up, extra: #Call}, serves: #Call}}
`

// literals counts the conjuncts of v that declare at least one regular field.
func literals(v cue.Value) int {
	op, args := v.Expr()
	if op == cue.AndOp {
		n := 0
		for _, a := range args {
			n += literals(a)
		}
		return n
	}
	it, err := v.Fields(cue.Hidden(false), cue.Definitions(false))
	if err != nil {
		return 0
	}
	if it.Next() {
		return 1
	}
	return 0
}

// check reports every struct under steps (the steps struct and each group)
// built from more than one literal.
func check(v cue.Value) []string {
	var bad []string
	var walk func(cue.Value)
	walk = func(s cue.Value) {
		if n := literals(s); n > 1 {
			bad = append(bad, fmt.Sprintf("%s(%d)", s.Path(), n))
		}
		it, _ := s.Fields()
		for it.Next() {
			if it.Value().LookupPath(cue.ParsePath("$params")).Exists() {
				continue // a call, not a group
			}
			walk(it.Value())
		}
	}
	walk(v.LookupPath(cue.ParsePath("steps")))
	return bad
}

func TestOrder(t *testing.T) {
	v := cuecontext.New().CompileString(src)
	for _, c := range []string{"single", "refOnly", "groupOK", "extended", "extended2", "groupGrown", "embedGrown"} {
		s := v.LookupPath(cue.ParsePath(c))
		var order []string
		it, _ := s.LookupPath(cue.ParsePath("steps")).Fields()
		for it.Next() {
			order = append(order, it.Selector().String())
		}
		fmt.Printf("%-11s order=%v flagged=%v\n", c, order, check(s))
	}
}
