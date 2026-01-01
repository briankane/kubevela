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

package spokecluster

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

func TestAClusterThatRefusesTheHubHasAnswered(t *testing.T) {
	now, before := metav1.Now(), metav1.NewTime(time.Now().Add(-time.Hour))
	gateway := &apierrors.StatusError{ErrStatus: metav1.Status{Code: http.StatusInternalServerError}}
	for name, tc := range map[string]struct {
		err  error
		was  *metav1.Time
		want *metav1.Time
	}{
		"timed out":              {err: context.DeadlineExceeded, want: &now},
		"timed out again":        {err: context.DeadlineExceeded, was: &before, want: &before},
		"out of reach":           {err: gateway, want: &now},
		"unknown credential":     {err: apierrors.NewUnauthorized("no"), was: &before},
		"not allowed":            {err: apierrors.NewForbidden(schema.GroupResource{}, "x", errors.New("no")), was: &before},
		"something else, unsure": {err: errors.New("x509: certificate signed by unknown authority"), was: &before},
	} {
		t.Run(name, func(t *testing.T) {
			sc := &v1beta1.SpokeCluster{Status: v1beta1.SpokeClusterStatus{UnansweredSince: tc.was}}
			require.Equal(t, tc.want, unansweredSince(sc, now, tc.err))
		})
	}
}
