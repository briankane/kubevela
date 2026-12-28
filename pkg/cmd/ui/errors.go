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

package ui

import (
	"errors"
	"fmt"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
)

// The codes a vela command exits with.
const (
	// CodeFailed is any failure without a code of its own.
	CodeFailed = 1
	// CodeUsage is a command that was not asked for correctly.
	CodeUsage = 2
	// CodeNotPermitted is a command the person may not run.
	CodeNotPermitted = 3
	// CodeAwaitingApproval is one held until somebody approves a role or an Operation.
	CodeAwaitingApproval = 4
	// CodeSuspended is one whose workflow is suspended.
	CodeSuspended = 5
)

// ErrCancelled is returned when the person leaves a prompt.
var ErrCancelled = errors.New("cancelled")

// ExitError is an error with the code to exit with.
type ExitError struct {
	Code int
	Err  error
}

// Error implements error.
func (e *ExitError) Error() string { return e.Err.Error() }

// Unwrap gives the error the code was put on.
func (e *ExitError) Unwrap() error { return e.Err }

// Exit is an error that exits with code.
func Exit(code int, format string, args ...any) error {
	return &ExitError{Code: code, Err: fmt.Errorf(format, args...)}
}

// Usagef is an error in how the command was asked for.
func Usagef(format string, args ...any) error { return Exit(CodeUsage, format, args...) }

// ExitCode is the code to exit with for err.
func ExitCode(err error) int {
	if err == nil {
		return 0
	}
	var e *ExitError
	if errors.As(err, &e) {
		return e.Code
	}
	if apierrors.IsForbidden(err) {
		return CodeNotPermitted // the hub's own refusal, by a role or an admission policy
	}
	return CodeFailed
}
