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

package sdk

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// OriginsEnv turns origins on: each parameter, read, call and definition
// carries "$at", where the author's code made it, so a refusal names the
// line. Off, a document is the same from every language.
const OriginsEnv = "VELA_ORIGINS"

// sdkDir is this package's directory: frames in it are the SDK's, not the
// author's.
var sdkDir = func() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Dir(file)
}()

// callSite is the first frame outside the SDK, as file:line relative to the
// working directory, or "" when origins are off.
func callSite() string {
	if os.Getenv(OriginsEnv) == "" {
		return ""
	}
	pcs := make([]uintptr, 16)
	frames := runtime.CallersFrames(pcs[:runtime.Callers(2, pcs)])
	for {
		f, more := frames.Next()
		if filepath.Dir(f.File) != sdkDir || strings.HasSuffix(f.File, "_test.go") {
			file := f.File
			if wd, err := os.Getwd(); err == nil {
				if rel, err := filepath.Rel(wd, file); err == nil && !strings.HasPrefix(rel, "..") {
					file = rel
				}
			}
			return fmt.Sprintf("%s:%d", file, f.Line)
		}
		if !more {
			return ""
		}
	}
}

// withOrigin is o with "$at" set to at, unless at is "".
func withOrigin(o Obj, at string) Obj {
	if at == "" {
		return o
	}
	return append(o, KV{"$at", at})
}
