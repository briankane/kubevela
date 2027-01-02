/*
 Copyright 2026. The KubeVela Authors.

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

package operation

import (
	"context"
	"errors"
	"net"
	"net/http"
	"slices"

	kerrors "k8s.io/apimachinery/pkg/api/errors"
	utilerrors "k8s.io/apimachinery/pkg/util/errors"
)

// Passing reports whether err is about reaching what KubeVela reads rather than about what was asked of it.
func Passing(err error) bool {
	var several utilerrors.Aggregate
	if errors.As(err, &several) {
		return slices.ContainsFunc(several.Errors(), Passing)
	}
	var network net.Error
	var answered kerrors.APIStatus
	if errors.As(err, &answered) && answered.Status().Code >= http.StatusInternalServerError {
		return true
	}
	return errors.As(err, &network) || errors.Is(err, ErrProjectNotRead) || errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) ||
		kerrors.IsServerTimeout(err) || kerrors.IsTimeout(err) || kerrors.IsTooManyRequests(err) ||
		kerrors.IsServiceUnavailable(err) || kerrors.IsInternalError(err)
}
