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

package composition

import (
	"context"
	"sync"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	compprovider "github.com/oam-dev/kubevela/pkg/cue/cuex/providers/composition"
)

// UnsavedRecords keeps the records a Store refused after the objects they
// name were made, so the next reconcile in this process keeps them instead
// of making the objects again. A restart loses them; a definition that sends
// context.createKey is covered there by the API, where it honours the key.
type UnsavedRecords struct {
	mu      sync.Mutex
	records map[string][]unsavedRecord
}

type unsavedRecord struct {
	record   v1beta1.CompositionRecord
	replaces *compprovider.RecordRef
}

// NewUnsavedRecords returns an empty UnsavedRecords, one per controller
// process.
func NewUnsavedRecords() *UnsavedRecords {
	return &UnsavedRecords{records: map[string][]unsavedRecord{}}
}

func (u *UnsavedRecords) add(key string, rec unsavedRecord) {
	if u == nil {
		return
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	u.records[key] = append(u.records[key], rec)
}

func (u *UnsavedRecords) take(key string) []unsavedRecord {
	if u == nil {
		return nil
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	recs := u.records[key]
	delete(u.records, key)
	return recs
}

// unsavedKey names one entry of one Application.
func (e *Engine) unsavedKey(path, cluster string) string {
	return e.App.Namespace + "/" + e.App.Name + "\x00" + path + "\x00" + Cluster(cluster)
}

// keepRecord puts rec in records, in the place of the one it replaces and
// of an earlier record of the same object.
func keepRecord(records []v1beta1.CompositionRecord, rec v1beta1.CompositionRecord, replaces *compprovider.RecordRef) []v1beta1.CompositionRecord {
	if replaces != nil {
		records = dropRecord(records, replaces.Kind, replaces.ID)
	}
	for i, have := range records {
		if have.Kind == rec.Kind && sameJSON(have.ID, rec.ID) {
			rec.RecordedAt = have.RecordedAt
			records[i] = rec
			return records
		}
	}
	return append(records, rec)
}

// restoreUnsaved puts back into entry the records its last save lost, and
// saves it. They are kept for the next reconcile again if this save fails.
func (e *Engine) restoreUnsaved(ctx context.Context, entry *v1beta1.CompositionEntry) error {
	key := e.unsavedKey(entry.Path, entry.Cluster)
	recs := e.Unsaved.take(key)
	if len(recs) == 0 {
		return nil
	}
	for _, r := range recs {
		entry.Records = keepRecord(entry.Records, r.record, r.replaces)
	}
	if err := e.Store.Save(ctx, entry); err != nil {
		for _, r := range recs {
			e.Unsaved.add(key, r)
		}
		return err
	}
	return nil
}
