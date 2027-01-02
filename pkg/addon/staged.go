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

package addon

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/appkeeper"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/utils/apply"
)

const (
	stagedKey = "outputs.json.gz"
	// maxStaged leaves room for the rest of the Secret in the 1MiB etcd takes.
	maxStaged = 1000 * 1000
)

// staged is what an upgrade applies beside the addon's Application, kept in
// a Secret while an Operation holds the upgrade. The Application controller
// applies it once the Operation lets the upgrade go.
type staged struct {
	// By is the addon version it is of, addon:<addon>@<version>.
	By   string `json:"by"`
	Plan *Plan  `json:"plan,omitempty"`
	// Rendered are the definitions the version renders, applied or not, with
	// no more of each than PlanUpgrade reads.
	Rendered []*unstructured.Unstructured `json:"rendered,omitempty"`
	Outputs  []*unstructured.Unstructured `json:"outputs,omitempty"`
	// Args is the Secret with the parameters the version is enabled with, or
	// nil when there are none. Until the upgrade goes ahead the addon keeps
	// the parameters it is installed with.
	Args *unstructured.Unstructured `json:"args,omitempty"`
}

// stagedName is the Secret in which app has what digest is of.
func stagedName(app *v1beta1.Application, digest string) string {
	return app.Name + "-staged-" + digest[:min(len(digest), 10)]
}

// upgradeIsHeld reports whether an Operation is to run before the installed
// addon, of which app is the new Application, moves to app's version. Where
// the person may not see whether one is, it is taken to: the controller, which
// may, applies at once what turns out to wait for nothing. It returns the
// installed Application too, or nil.
func upgradeIsHeld(ctx context.Context, cli client.Client, app *v1beta1.Application) (*v1beta1.Application, bool, error) {
	installed := &v1beta1.Application{}
	if err := cli.Get(ctx, client.ObjectKeyFromObject(app), installed); err != nil {
		return nil, false, client.IgnoreNotFound(err)
	}
	target := operation.AddonTarget(app)
	if target == nil {
		return installed, false, nil
	}
	unseen := func(err error) (*v1beta1.Application, bool, error) {
		switch {
		case apierrors.IsForbidden(err):
			return installed, true, nil
		case meta.IsNoMatchError(err) || apierrors.IsNotFound(err):
			return installed, false, nil
		}
		return installed, false, err
	}
	templates, err := operation.UpgradeTemplates(ctx, cli, operation.AddonUpgrade(target.Name))
	if err != nil {
		return unseen(err)
	}
	if len(templates) == 0 {
		return installed, false, nil
	}
	move, err := operation.FindMove(ctx, cli, installed, app.Labels[oam.LabelAddonVersion])
	if err != nil {
		return unseen(err)
	}
	if move == nil {
		return installed, false, nil
	}
	tmpl, err := operation.FindUpgrade(ctx, cli, operation.AddonUpgrade(target.Name), move.From, move.To)
	// The controller holds an upgrade it cannot tell the template of, and says why.
	return installed, tmpl != nil || err != nil, nil
}

// stage keeps outputs for the Application controller, in a Secret that app,
// the new Application, names. installed owns it.
func stage(ctx context.Context, cli client.Client, app, installed *v1beta1.Application, s *staged) error {
	raw, err := json.Marshal(s)
	if err != nil {
		return fmt.Errorf("write down the definitions of the new version: %w", err)
	}
	var packed bytes.Buffer
	zip := gzip.NewWriter(&packed)
	if _, err := zip.Write(raw); err != nil {
		return err
	}
	if err := zip.Close(); err != nil {
		return err
	}
	if packed.Len() > maxStaged {
		return fmt.Errorf("the definitions of %s are too large to keep until its upgrade goes ahead: %d bytes compressed, and a Secret holds %d", s.By, packed.Len(), maxStaged)
	}
	sum := sha256.Sum256(packed.Bytes())
	digest := hex.EncodeToString(sum[:])
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Namespace: app.Namespace, Name: stagedName(app, digest),
			OwnerReferences: []metav1.OwnerReference{*metav1.NewControllerRef(installed, v1beta1.ApplicationKindVersionKind)}},
		Data: map[string][]byte{stagedKey: packed.Bytes()},
	}
	if err := cli.Create(ctx, secret); err != nil && !apierrors.IsAlreadyExists(err) {
		return fmt.Errorf("keep the definitions of %s until its upgrade goes ahead: %w", s.By, err)
	}
	if app.Annotations == nil {
		app.Annotations = map[string]string{}
	}
	app.Annotations[oam.AnnotationAddonStaged] = digest
	return nil
}

// dropStaged deletes what digest is of, which installed no longer names.
func dropStaged(ctx context.Context, cli client.Client, installed *v1beta1.Application, digest string) error {
	secret := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: installed.Namespace, Name: stagedName(installed, digest)}}
	if err := cli.Delete(ctx, secret); client.IgnoreNotFound(err) != nil {
		return fmt.Errorf("delete the definitions kept for an earlier upgrade: %w", err)
	}
	return nil
}

// renderedAs is as much of each definition as PlanUpgrade reads.
func renderedAs(defs []*unstructured.Unstructured) []*unstructured.Unstructured {
	out := make([]*unstructured.Unstructured, 0, len(defs))
	for _, d := range defs {
		u := &unstructured.Unstructured{Object: map[string]interface{}{}}
		u.SetGroupVersionKind(d.GroupVersionKind())
		u.SetNamespace(d.GetNamespace())
		u.SetName(d.GetName())
		u.SetLabels(d.GetLabels())
		u.SetAnnotations(d.GetAnnotations())
		for _, name := range []string{"crate", "apiVersion"} {
			if v, _, _ := unstructured.NestedString(d.Object, "spec", name); v != "" {
				_ = unstructured.SetNestedField(u.Object, v, "spec", name)
			}
		}
		out = append(out, u)
	}
	return out
}

// ApplyStaged applies what app, an addon's Application, keeps for an upgrade
// that has been let go, and reports whether there was any. It reads with
// reader and own, the caller's own access, and applies with ctx. What it does
// to definitions Applications stopped or started using since is what the
// upgrade would do now.
func ApplyStaged(ctx, own context.Context, reader client.Reader, cli client.Client, app *v1beta1.Application) (bool, error) {
	digest := app.Annotations[oam.AnnotationAddonStaged]
	if digest == "" {
		return false, nil
	}
	secret := &corev1.Secret{}
	if err := reader.Get(own, client.ObjectKey{Namespace: app.Namespace, Name: stagedName(app, digest)}, secret); err != nil {
		if apierrors.IsNotFound(err) {
			return true, fmt.Errorf("the definitions of version %s are gone, which were kept until its upgrade went ahead: enable the addon again", app.Labels[oam.LabelAddonVersion])
		}
		return true, fmt.Errorf("read the definitions kept for the upgrade: %w", err)
	}
	s, err := unpack(secret.Data[stagedKey], digest)
	if err != nil {
		return true, fmt.Errorf("read Secret %s: %w", secret.Name, err)
	}
	up, err := PlanUpgrade(ctx, cli, app.Name, s.Plan, s.Rendered)
	if err != nil {
		return true, err
	}
	if err := applyOutputs(ctx, cli, apply.NewAPIApplicator(cli), app, s.Outputs); err != nil {
		return true, err
	}
	if err := applyUpgrade(ctx, cli, s.By, up); err != nil {
		return true, err
	}
	if err := recordArgs(ctx, reader, cli, apply.NewAPIApplicator(cli), app, app.Labels[oam.LabelAddonName], s.Args); err != nil {
		return true, fmt.Errorf("record the parameters of the new version: %w", err)
	}
	// Whoever enables the addon meanwhile names another, which stays.
	done := app.DeepCopy()
	delete(done.Annotations, oam.AnnotationAddonStaged)
	if err := cli.Patch(own, done, client.MergeFromWithOptions(app.DeepCopy(), client.MergeFromWithOptimisticLock{})); err != nil {
		return true, err
	}
	if err := cli.Delete(own, secret); client.IgnoreNotFound(err) != nil {
		return true, fmt.Errorf("delete Secret %s, which has been applied: %w", secret.Name, err)
	}
	return true, nil
}

// unpack reads packed, which must be what digest is of.
func unpack(packed []byte, digest string) (*staged, error) {
	if sum := sha256.Sum256(packed); hex.EncodeToString(sum[:]) != digest {
		return nil, fmt.Errorf("it is not what the addon was enabled with: enable the addon again")
	}
	zip, err := gzip.NewReader(bytes.NewReader(packed))
	if err != nil {
		return nil, err
	}
	raw, err := io.ReadAll(zip)
	if err != nil {
		return nil, err
	}
	s := &staged{}
	return s, json.Unmarshal(raw, s)
}

// CancelUpgrade puts the addon called name back to the version that is
// installed, with the parameters it is installed with, while an Operation
// holds its upgrade. Its Application is again what last finished rolling out,
// so nothing is rolled out for it, and the controller ends the Operation.
func CancelUpgrade(ctx context.Context, cli client.Client, name string) error {
	app, err := FetchAddonRelatedApp(ctx, cli, name)
	if err != nil {
		return err
	}
	if app.Status.GetCondition(operation.ConditionUpgradeHeld).Status != corev1.ConditionTrue {
		return ErrNoUpgradeHeld
	}
	last, err := lastFinished(ctx, cli, app)
	if err != nil {
		return err
	}
	version := app.Labels[oam.LabelAddonVersion]
	if last == nil {
		return ErrNoUpgradeHeld
	}
	op, err := operation.CurrentUpgrade(ctx, cli, app, operation.MoveFrom(app, last, version))
	if err != nil && !apierrors.IsForbidden(err) {
		return err
	}
	if op != nil && operation.UpgradeLetGo(op) {
		return fmt.Errorf("%w: Operation %s has let version %s go ahead", ErrNoUpgradeHeld, op.Name, version)
	}

	if err := last.Spec.DecodeError(); err != nil {
		return fmt.Errorf("read what is installed from ApplicationRevision %s: %w", last.Name, err)
	}
	was, installed := app.Annotations[oam.AnnotationAddonStaged], last.Spec.Application.DeepCopy()
	record, recorded := app.Annotations[oam.AnnotationAddonInstalledVersion]
	app.Spec, app.Labels, app.Annotations = installed.Spec, installed.Labels, installed.Annotations
	// The revision has what this was before its own rollout succeeded.
	if recorded {
		if app.Annotations == nil {
			app.Annotations = map[string]string{}
		}
		app.Annotations[oam.AnnotationAddonInstalledVersion] = record
	}
	if err := cli.Update(ctx, app); err != nil {
		return fmt.Errorf("put addon %s back to version %s: %w", name, app.Labels[oam.LabelAddonVersion], err)
	}
	if was != "" {
		if err := dropStaged(ctx, cli, app, was); err != nil {
			return err
		}
	}
	_, err = removeUnownedPending(ctx, cli, app.Name)
	return err
}

// lastFinished is the revision of app whose rollout finished last, or nil.
func lastFinished(ctx context.Context, cli client.Client, app *v1beta1.Application) (*v1beta1.ApplicationRevision, error) {
	revisions, err := appkeeper.ListApplicationRevisions(ctx, cli, app.Name, app.Namespace)
	if err != nil {
		return nil, fmt.Errorf("list the revisions of Application %s: %w", app.Name, err)
	}
	return operation.LastFinished(revisions), nil
}
