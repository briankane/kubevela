// Must not compile: a component has no patch.
package main

import "github.com/oam-dev/kubevela/pkg/definition/sdk"

func main() {
	_, _ = sdk.ComponentDefinition{Name: "c", Patch: sdk.Obj{}}.Publish()
}
