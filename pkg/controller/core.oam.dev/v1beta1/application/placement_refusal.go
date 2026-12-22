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

package application

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/condition"
	"github.com/oam-dev/kubevela/pkg/auth"
	velaerrors "github.com/oam-dev/kubevela/pkg/utils/errors"
)

// placementAllowedCondition is False when a cluster refused a dispatch made as the Application's project (KEP-2.36,
// the dispatch check): the cluster holds the project to its own env bindings, whatever the hub admitted.
const placementAllowedCondition = "PlacementAllowed"

// reasonPlacementNotAllowed is the reason of a False placementAllowedCondition.
const reasonPlacementNotAllowed condition.ConditionReason = "PlacementNotAllowed"

// placementRefusals are the clusters that refused a dispatch as the project in this reconcile, and why. Dispatches run
// from parallel workflow steps, so they are kept under a lock and reported on the reconcile's goroutine.
type placementRefusals struct {
	mu         sync.Mutex
	dispatched bool
	msgs       map[string]string
}

// keepPlacementRefusal keeps a refusal by cluster when the Application acts as its project, and returns err.
func (h *AppHandler) keepPlacementRefusal(ctx context.Context, cluster string, err error) error {
	if auth.ProjectIdentity == nil {
		return err
	}
	h.placementRefusals.mu.Lock()
	h.placementRefusals.dispatched = true
	h.placementRefusals.mu.Unlock()
	if err == nil {
		return nil
	}
	forbidden := findForbidden(err)
	if forbidden == nil {
		return err
	}
	if _, ok := auth.ProjectIdentity(ctx, h.app.Namespace); !ok {
		return err
	}
	if cluster == "" {
		cluster = "local"
	}
	h.placementRefusals.mu.Lock()
	defer h.placementRefusals.mu.Unlock()
	if h.placementRefusals.msgs == nil {
		h.placementRefusals.msgs = map[string]string{}
	}
	h.placementRefusals.msgs[cluster] = forbidden.Error()
	return err
}

// reportPlacementRefusals sets placementAllowedCondition once the workflow's steps have returned: False naming each
// refusing cluster, or back to True on a run that dispatched and was refused nowhere.
func (h *AppHandler) reportPlacementRefusals(status *common.AppStatus) {
	h.placementRefusals.mu.Lock()
	defer h.placementRefusals.mu.Unlock()
	if len(h.placementRefusals.msgs) == 0 {
		if h.placementRefusals.dispatched && status.GetCondition(placementAllowedCondition).Status == corev1.ConditionFalse {
			status.SetConditions(condition.Condition{Type: placementAllowedCondition, Status: corev1.ConditionTrue,
				LastTransitionTime: metav1.NewTime(time.Now()), Reason: "Allowed"})
		}
		return
	}
	var msg string
	for _, c := range sortedClusters(h.placementRefusals.msgs) {
		if msg != "" {
			msg += "; "
		}
		msg += fmt.Sprintf("cluster %s refused project %s: %s", c, h.app.Namespace, h.placementRefusals.msgs[c])
	}
	status.SetConditions(condition.Condition{
		Type:               placementAllowedCondition,
		Status:             corev1.ConditionFalse,
		LastTransitionTime: metav1.NewTime(time.Now()),
		Reason:             reasonPlacementNotAllowed,
		Message:            msg,
	})
}

// findForbidden returns the first Forbidden API error in err, looking inside KubeVela's ErrorList, which does not
// unwrap.
func findForbidden(err error) error {
	if err == nil {
		return nil
	}
	var list velaerrors.ErrorList
	if errors.As(err, &list) {
		for _, e := range list {
			if f := findForbidden(e); f != nil {
				return f
			}
		}
		return nil
	}
	var status apierrors.APIStatus
	if errors.As(err, &status) && apierrors.IsForbidden(err) {
		return status.(error)
	}
	return nil
}

func sortedClusters(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
