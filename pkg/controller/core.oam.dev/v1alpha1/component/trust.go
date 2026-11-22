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
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/tools/record"
	"k8s.io/klog/v2"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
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
	// Reader reads past the cache from the cluster the multicluster context names
	// (multicluster.NewClusterReader), not a manager's APIReader, which reads the hub whatever
	// cluster the context names.
	Reader    client.Reader
	Namespace string
	// Clusters lists the joined clusters; the local cluster is always included.
	Clusters func(ctx context.Context) ([]string, error)
	Recorder record.EventRecorder
	Interval time.Duration
	// MaxKeyAge, when set, rotates the signing key once it has been active for longer.
	MaxKeyAge time.Duration

	// retired holds the keys this pusher retired, which leave each cluster's trust without being
	// reported as foreign.
	retired map[string]bool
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

// Push rotates the signing key if an operator asked for it or it is older than MaxKeyAge,
// retires keys no Component carries, then writes the trusted keys to every cluster and reports
// keys it did not issue.
func (p *TrustPusher) Push(ctx context.Context) error {
	keys := componentdispatch.ReadThrough{Client: p.Client, Reader: p.Reader}
	if p.MaxKeyAge > 0 {
		if err := componentdispatch.RequestRotationIfOlder(ctx, keys, p.Namespace, p.MaxKeyAge); err != nil {
			return fmt.Errorf("checking the component signing key's age: %w", err)
		}
	}
	rotated, err := componentdispatch.RotateIfRequested(ctx, keys, p.Namespace)
	if err != nil {
		return fmt.Errorf("rotating the component signing key: %w", err)
	}
	ring, err := componentdispatch.EnsureSigningKeys(ctx, keys, p.Namespace)
	if err != nil {
		return err
	}
	if rotated {
		p.Recorder.Eventf(p.signingKeysRef(), corev1.EventTypeNormal, "RotatedSigningKey",
			"component signing key %s is now active; earlier keys stay trusted until no Component carries them", ring.Active)
	}
	clusters, err := p.Clusters(ctx)
	if err != nil {
		return fmt.Errorf("listing clusters: %w", err)
	}
	all := append([]string{multicluster.ClusterLocalName}, clusters...)
	var errs []error
	// Never in the pass that rotated: a reconcile that read the keys before may still sign with
	// the old one.
	if !rotated {
		retired, err := p.retireUnused(ctx, keys, ring, all)
		if err != nil {
			errs = append(errs, err)
		}
		if retired {
			if ring, err = componentdispatch.EnsureSigningKeys(ctx, keys, p.Namespace); err != nil {
				return err
			}
		}
	}
	want := componentdispatch.TrustSecretData(ring)
	for _, cluster := range all {
		if err := p.pushTo(multicluster.ContextWithClusterName(ctx, cluster), cluster, want); err != nil {
			errs = append(errs, fmt.Errorf("cluster %s: %w", cluster, err))
		}
	}
	return errors.Join(errs...)
}

// retireUnused retires every key other than the active one that no Component on any cluster
// is signed with or has sealed values to. A cluster it cannot list holds every key in use.
func (p *TrustPusher) retireUnused(ctx context.Context, keys client.Client, ring *componentdispatch.KeyRing, clusters []string) (bool, error) {
	if len(ring.Keys) < 2 {
		return false, nil
	}
	inUse := map[string]bool{ring.Active: true}
	for _, cluster := range clusters {
		list := &v1alpha1.ComponentList{}
		err := p.Reader.List(multicluster.ContextWithClusterName(ctx, cluster), list)
		if meta.IsNoMatchError(err) {
			continue // no Component API there, so no Components
		}
		if err != nil {
			return false, fmt.Errorf("listing Components on cluster %s to retire signing keys: %w", cluster, err)
		}
		for _, c := range list.Items {
			inUse[c.Spec.Signature.KeyID] = true
			inUse[c.Status.SealedWith] = true
		}
	}
	retired := false
	for id := range ring.Keys {
		if inUse[id] {
			continue
		}
		if err := componentdispatch.RetireSigningKey(ctx, keys, p.Namespace, id); err != nil {
			return retired, fmt.Errorf("retiring component signing key %s: %w", id, err)
		}
		retired = true
		if p.retired == nil {
			p.retired = map[string]bool{}
		}
		p.retired[id] = true
		p.Recorder.Eventf(p.signingKeysRef(), corev1.EventTypeNormal, "RetiredSigningKey",
			"component signing key %s retired: no Component carries it", id)
	}
	return retired, nil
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
	if foreign := foreignKeys(secret.Data, want, p.retired); len(foreign) > 0 {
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

// foreignKeys lists the entries in have that are absent from, or differ in, want, other than
// those of a retired key that are simply absent.
func foreignKeys(have, want map[string][]byte, retired map[string]bool) []string {
	var out []string
	for k, v := range have {
		w, ok := want[k]
		if !ok && retired[componentdispatch.TrustEntryKeyID(k)] {
			continue
		}
		if !ok || !bytes.Equal(v, w) {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}
