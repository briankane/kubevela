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

package guardedhttp

import (
	"net/http"
	"strings"
	"sync"
	"time"
)

// maxKept bounds the reads kept for their ETag, and maxKeptBody the size of
// one kept.
const (
	maxKept     = 1024
	maxKeptBody = 1 << 20
)

// keptRead is a GET's answer kept with its ETag, so the next read of it asks
// only whether it changed.
type keptRead struct {
	tag    string
	body   []byte
	header http.Header
	used   time.Time
}

// keptReads are this process's kept reads, keyed by readKey.
var keptReads = struct {
	mu    sync.Mutex
	reads map[string]*keptRead
}{reads: map[string]*keptRead{}}

// readKey is what a kept read is kept under: the credentials' identity, so
// one Config's read never answers another's, the URL, and the Accept header,
// since the same URL may answer in other forms.
func readKey(req *http.Request, identity string) string {
	return identity + "\x00" + req.URL.String() + "\x00" + req.Header.Get("Accept")
}

// lastRead is the read kept under key, nil when none.
func lastRead(key string) *keptRead {
	keptReads.mu.Lock()
	defer keptReads.mu.Unlock()
	k := keptReads.reads[key]
	if k != nil {
		k.used = time.Now()
	}
	return k
}

// keepRead keeps a 200's answer under key when it carries an ETag and allows
// keeping, and drops what was kept otherwise.
func keepRead(key string, resp *http.Response, body []byte) {
	keptReads.mu.Lock()
	defer keptReads.mu.Unlock()
	tag := resp.Header.Get("ETag")
	if tag == "" || len(body) > maxKeptBody || strings.Contains(strings.ToLower(resp.Header.Get("Cache-Control")), "no-store") {
		delete(keptReads.reads, key)
		return
	}
	if _, ok := keptReads.reads[key]; !ok && len(keptReads.reads) >= maxKept {
		var oldest string
		var at time.Time
		for k, r := range keptReads.reads {
			if oldest == "" || r.used.Before(at) {
				oldest, at = k, r.used
			}
		}
		delete(keptReads.reads, oldest)
	}
	keptReads.reads[key] = &keptRead{tag: tag, body: body, header: resp.Header.Clone(), used: time.Now()}
}
