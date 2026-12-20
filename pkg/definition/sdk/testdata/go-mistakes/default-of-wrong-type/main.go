// Must not compile: a default must be of the parameter's type.
package main

import "github.com/oam-dev/kubevela/pkg/definition/sdk"

func main() {
	_ = sdk.Int().Default("8080")
}
