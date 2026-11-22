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

package component

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/tools/record"
	"k8s.io/klog/v2"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/pkg/componentdispatch"
	"github.com/oam-dev/kubevela/pkg/multicluster"
)

const defaultTrustInterval = time.Minute

// SecretKeySource reads the keys this cluster trusts from the trust Secret.
type SecretKeySource struct {
	Reader    client.Reader
	Namespace string
}

// TrustedKeys returns the trusted keys; none if the hub has not pushed them yet.
func (s SecretKeySource) TrustedKeys(ctx context.Context) (componentdispatch.TrustedKeys, error) {
	secret, err := s.secret(ctx)
	if secret == nil || err != nil {
		return componentdispatch.TrustedKeys{}, err
	}
	return componentdispatch.TrustedKeysFromSecret(secret)
}

// SealingKeys returns the hub's sealing keys; none if the hub has not pushed them yet.
func (s SecretKeySource) SealingKeys(ctx context.Context) (componentdispatch.SealingKeys, error) {
	secret, err := s.secret(ctx)
	if secret == nil || err != nil {
		return componentdispatch.SealingKeys{}, err
	}
	return componentdispatch.SealingKeysFromSecret(secret)
}

// secret is the trust Secret, nil if there is none yet.
func (s SecretKeySource) secret(ctx context.Context) (*corev1.Secret, error) {
	secret := &corev1.Secret{}
	err := s.Reader.Get(ctx, client.ObjectKey{Namespace: s.Namespace, Name: componentdispatch.TrustSecret}, secret)
	if kerrors.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return secret, nil
}

// TrustPusher keeps every cluster's trust Secret equal to the public half of the hub's
// signing keys, reverting anything else written there.
type TrustPusher struct {
	// Client writes to each cluster through the multicluster context.
	Client client.Client
	// Reader reads from each cluster through the multicluster context. It must not be a
	// cached client: vela-core's cache holds the hub's objects only, whatever cluster the
	// context names, so a cached read would compare every cluster against the hub's copy.
	Reader    client.Reader
	Namespace string
	// Clusters lists the joined clusters; the local cluster is always included.
	Clusters func(ctx context.Context) ([]string, error)
	Recorder record.EventRecorder
	Interval time.Duration
}

// Start pushes on every interval until ctx ends.
func (p *TrustPusher) Start(ctx context.Context) error {
	interval := p.Interval
	if interval <= 0 {
		interval = defaultTrustInterval
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		if err := p.Push(ctx); err != nil {
			klog.ErrorS(err, "Failed to push trusted component signing keys")
		}
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}

// NeedLeaderElection is true: one replica pushes.
func (p *TrustPusher) NeedLeaderElection() bool { return true }

// Push writes the trusted keys to every cluster and reports keys it did not issue.
func (p *TrustPusher) Push(ctx context.Context) error {
	ring, err := componentdispatch.EnsureSigningKeys(ctx, componentdispatch.ReadThrough{Client: p.Client, Reader: p.Reader}, p.Namespace)
	if err != nil {
		return err
	}
	want := componentdispatch.TrustSecretData(ring)
	clusters, err := p.Clusters(ctx)
	if err != nil {
		return fmt.Errorf("listing clusters: %w", err)
	}
	var errs []error
	for _, cluster := range append([]string{multicluster.ClusterLocalName}, clusters...) {
		if err := p.pushTo(multicluster.ContextWithClusterName(ctx, cluster), cluster, want); err != nil {
			errs = append(errs, fmt.Errorf("cluster %s: %w", cluster, err))
		}
	}
	return errors.Join(errs...)
}

func (p *TrustPusher) pushTo(ctx context.Context, cluster string, want map[string][]byte) error {
	secret := &corev1.Secret{}
	err := p.Reader.Get(ctx, client.ObjectKey{Namespace: p.Namespace, Name: componentdispatch.TrustSecret}, secret)
	if kerrors.IsNotFound(err) {
		return p.Client.Create(ctx, &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Namespace: p.Namespace, Name: componentdispatch.TrustSecret},
			Data:       want,
		})
	}
	if err != nil {
		return err
	}
	if sameData(secret.Data, want) {
		return nil
	}
	if foreign := foreignKeys(secret.Data, want); len(foreign) > 0 {
		p.Recorder.Eventf(p.signingKeysRef(), corev1.EventTypeWarning, "ForeignTrustedKey",
			"cluster %s trusted component signing keys the hub did not issue, now removed: %v", cluster, foreign)
	}
	secret.Data = want
	return p.Client.Update(ctx, secret)
}

// signingKeysRef is what trust events are recorded against: the hub's signing keys Secret.
func (p *TrustPusher) signingKeysRef() *corev1.Secret {
	return &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: p.Namespace, Name: componentdispatch.SigningKeysSecret}}
}

func sameData(a, b map[string][]byte) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if !bytes.Equal(v, b[k]) {
			return false
		}
	}
	return true
}

// foreignKeys lists key IDs in have that are absent from, or differ in, want.
func foreignKeys(have, want map[string][]byte) []string {
	var out []string
	for k, v := range have {
		if w, ok := want[k]; !ok || !bytes.Equal(v, w) {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}
