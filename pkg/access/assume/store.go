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

// Package assume is how a client works under an assumed role (KEP-2.37, Assumed roles).
package assume

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"k8s.io/client-go/rest"
)

// Saved is a session kept on this machine: its token once open, or its key while it waits for approval, to open the
// token with.
type Saved struct {
	Namespace string    `json:"namespace"`
	Role      string    `json:"role"`
	Session   string    `json:"session"`
	Token     string    `json:"token,omitempty"`
	ExpiresAt time.Time `json:"expiresAt,omitempty"`
	PublicKey string    `json:"publicKey,omitempty"`
	Private   []byte    `json:"privateKey,omitempty"`
}

// Store keeps one person's sessions on one hub, 0600 like any kubeconfig credential.
type Store struct{ dir string }

// NewStore is the store under root for user, as the hub at cfg names them.
func NewStore(root string, cfg *rest.Config, user string) (*Store, error) {
	ca := cfg.CAData
	if len(ca) == 0 && cfg.CAFile != "" {
		var err error
		if ca, err = os.ReadFile(cfg.CAFile); err != nil {
			return nil, err
		}
	}
	// Two hubs may be reached at one address, through a tunnel, and differ only in their CA.
	return &Store{dir: filepath.Join(root, digest(strings.TrimRight(cfg.Host, "/"), string(ca)), digest(user))}, nil
}

func digest(parts ...string) string {
	h := sha256.New()
	for _, p := range parts {
		d := sha256.Sum256([]byte(p))
		h.Write(d[:])
	}
	return hex.EncodeToString(h.Sum(nil))[:16]
}

// path is a session's file. Neither a namespace nor a role has an underscore.
func (s *Store) path(namespace, role string) string {
	return filepath.Join(s.dir, filepath.Base(namespace)+"_"+filepath.Base(role)+".json")
}

// Get is the session kept for the role, or nil with none.
func (s *Store) Get(namespace, role string) (*Saved, error) {
	b, err := os.ReadFile(s.path(namespace, role))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	out := &Saved{}
	return out, json.Unmarshal(b, out)
}

// List is every session kept, in the order of their files' names. One that cannot be read is left out.
func (s *Store) List() ([]*Saved, error) {
	files, err := os.ReadDir(s.dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []*Saved
	for _, f := range files {
		ns, role, ok := strings.Cut(strings.TrimSuffix(f.Name(), ".json"), "_")
		if !ok || strings.HasPrefix(f.Name(), ".") {
			continue
		}
		if v, err := s.Get(ns, role); err == nil && v != nil {
			out = append(out, v)
		}
	}
	return out, nil
}

// Put keeps a session in place of any other for its role. Another vela reads the old file or the new, never part of one.
func (s *Store) Put(v *Saved) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(s.dir, ".session-*") // 0600
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	if err = errors.Join(err, f.Close()); err == nil {
		err = os.Rename(f.Name(), s.path(v.Namespace, v.Role))
	}
	if err != nil {
		_ = os.Remove(f.Name())
	}
	return err
}

// Drop forgets the session kept for the role.
func (s *Store) Drop(namespace, role string) error {
	if err := os.Remove(s.path(namespace, role)); !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}
