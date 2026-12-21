/*
Copyright 2026 The KubeVela Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package cuex

import (
	"context"
	"sync/atomic"

	"cuelang.org/go/cue"
	"github.com/kubevela/pkg/cue/cuex"
	cuexruntime "github.com/kubevela/pkg/cue/cuex/runtime"
)

var callCheck atomic.Pointer[cuex.CallCheck]

// SetCallCheck decides every provider call vela-core's compilers make from now on, those built before it
// included; nil lets every call run.
func SetCallCheck(f cuex.CallCheck) {
	if f == nil {
		callCheck.Store(nil)
		return
	}
	callCheck.Store(&f)
}

// CheckCall is the cuex.CallCheck every vela-core compiler carries, deciding by what SetCallCheck set.
func CheckCall(ctx context.Context, provider cuexruntime.Provider, fn string, call cue.Value) error {
	if f := callCheck.Load(); f != nil {
		return (*f)(ctx, provider, fn, call)
	}
	return nil
}

func checked(c *cuex.Compiler) *cuex.Compiler {
	c.CallCheck = CheckCall
	return c
}
