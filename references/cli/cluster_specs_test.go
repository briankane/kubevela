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

package cli

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/yaml"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/oam/fleet"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

const hidden = "hunter2"

func rawJSON(s string) *runtime.RawExtension { return &runtime.RawExtension{Raw: []byte(s)} }

// theNet is the plane net, published at 1.0.0 and 1.1.0 and left as it was then.
func theNet() []client.Object {
	spec := v1beta1.ClusterPlaneSpec{Description: "Gateway", Parameter: "// +usage=Where it answers\ndomain: string\nreplicas: *2 | int\ntls: *false | bool\n",
		Components: []common.ApplicationComponent{{Name: "gw", Type: "helmchart", Properties: rawJSON(`{"chart":"envoy","password":"` + hidden + `","version":"1.6.0"}`)}},
		Triggers: []v1beta1.ClusterPlaneTrigger{{Name: "nightly", Source: v1beta1.ClusterPlaneTriggerSource{Type: v1beta1.PlaneTriggerSchedule, Properties: rawJSON(`{"schedule":"0 1 * * 1,3"}`)},
			Operation: v1beta1.ClusterPlaneTriggerOperation{Template: "backup", ServiceAccountName: "ops", Parameters: rawJSON(`{"token":"` + hidden + `"}`)}}}}
	before := *spec.DeepCopy()
	before.Components[0].Properties = rawJSON(`{"chart":"envoy","password":"` + hidden + `","version":"1.5.0"}`)
	version := func(v string, of v1beta1.ClusterPlaneSpec) *v1beta1.ClusterPlaneRevision {
		return &v1beta1.ClusterPlaneRevision{ObjectMeta: inPlatform("net-v" + v), Spec: v1beta1.ClusterPlaneRevisionSpec{Version: v, Hash: tenancy.SpecHash(of), Plane: of}}
	}
	return []client.Object{&v1beta1.ClusterPlane{ObjectMeta: inPlatform("net"), Spec: spec}, version("1.0.0", before), version("1.1.0", spec)}
}

// infraHub has the plane net, and the blueprint edge of it, which is published at 1.0.0 and has no cluster.
func infraHub(more ...client.Object) *rolloutHub {
	edge := &v1beta1.ClusterBlueprint{ObjectMeta: inPlatform("edge"), Spec: v1beta1.ClusterBlueprintSpec{Description: "At the edge",
		Planes: []v1beta1.ClusterBlueprintPlane{{Name: "net", Ref: v1beta1.BlueprintReference{Name: "net", Revision: "net-v1.0.0"}, Properties: rawJSON(`{"domain":"` + hidden + `"}`)}}}}
	published := &v1beta1.ClusterBlueprintRevision{ObjectMeta: inPlatform("edge-v1.0.0"), Spec: v1beta1.ClusterBlueprintRevisionSpec{Version: "1.0.0", Hash: tenancy.SpecHash(edge.Spec), Blueprint: *edge.Spec.DeepCopy()}}
	return newRolloutHub(append(append(theNet(), edge, published), more...)...)
}

func (h *rolloutHub) plane(t *testing.T, name string) *v1beta1.ClusterPlane {
	t.Helper()
	p := &v1beta1.ClusterPlane{}
	require.NoError(t, h.Client.Get(context.Background(), client.ObjectKey{Namespace: "vela-system", Name: name}, p))
	return p
}

func (h *rolloutHub) blueprint(t *testing.T, name string) *v1beta1.ClusterBlueprint {
	t.Helper()
	b := &v1beta1.ClusterBlueprint{}
	require.NoError(t, h.Client.Get(context.Background(), client.ObjectKey{Namespace: "vela-system", Name: name}, b))
	return b
}

func plane(t *testing.T, h *rolloutHub, args ...string) (out, errOut string, err error) {
	t.Helper()
	out, errOut, err = asScript(t, h, NewPlaneCommand, "", args...)
	require.NotContains(t, out+errOut, hidden)
	return out, errOut, err
}

func blueprint(t *testing.T, h *rolloutHub, args ...string) (out, errOut string, err error) {
	t.Helper()
	out, errOut, err = asScript(t, h, NewBlueprintCommand, "", args...)
	require.NotContains(t, out+errOut, hidden)
	return out, errOut, err
}

func exits(t *testing.T, code int, err error, says string) {
	t.Helper()
	require.Error(t, err)
	require.Contains(t, err.Error(), says)
	require.Equal(t, code, ui.ExitCode(err), err)
}

// manifestOf is a plane as a file, once change has had it.
func manifestOf(t *testing.T, h *rolloutHub, name string, change func(string) string) string {
	t.Helper()
	p := h.plane(t, name)
	raw, err := yaml.Marshal(map[string]any{"apiVersion": "core.oam.dev/v1beta1", "kind": "ClusterPlane", "metadata": map[string]any{"name": name}, "spec": p.Spec})
	require.NoError(t, err)
	file := filepath.Join(t.TempDir(), "plane.yaml")
	require.NoError(t, os.WriteFile(file, []byte(change(string(raw))), 0o600))
	return file
}

func to17(s string) string { return strings.Replace(s, "1.6.0", "1.7.0", 1) }

func TestPlanesAndBlueprintsAreListed(t *testing.T) {
	draft := &v1beta1.ClusterPlane{ObjectMeta: inPlatform("draft"), Spec: v1beta1.ClusterPlaneSpec{Stage: v1beta1.ClusterPlaneProvision}}
	h := infraHub(draft)
	p := h.plane(t, "net")
	p.Spec.Description = "Gateways"
	require.NoError(t, h.Client.Update(context.Background(), p))
	out, _, err := plane(t, h, "ls")
	require.NoError(t, err)
	require.Equal(t, "NAME|VERSION|STAGE|BLUEPRINTS|CLUSTERS|UNPUBLISHED|AGE|DESCRIPTION\ndraft|-|provision|0|0|never published|5h|-\nnet|1.1.0|deploy|1|0|1 change|5h|Gateways\n", squeeze(out))
	out, _, err = blueprint(t, h, "list")
	require.NoError(t, err)
	require.Contains(t, squeeze(out), "NAME|VERSION|CLUSTERS|UNPUBLISHED|ROLLOUT|AGE|DESCRIPTION\n")
	require.Contains(t, squeeze(out), "edge|1.0.0|0|-|-|5h|At the edge\n")
	require.Contains(t, squeeze(out), "gpu|2.0.0|2|-|-|5h|-\n")
	out, _, err = blueprint(t, h, "list", "-A", "-o", "json")
	require.NoError(t, err)
	var got []fleet.Blueprint
	require.NoError(t, json.Unmarshal([]byte(out), &got))
	require.Len(t, got, 4)
}

func TestAPlaneAndABlueprintAreShown(t *testing.T) {
	h := infraHub()
	out, _, err := plane(t, h, "show", "net")
	require.NoError(t, err)
	for _, want := range []string{"Version:|1.1.0", "Stage:|deploy", "gw|helmchart", "domain|string|yes|Where it answers", "nightly|cronjob 0 1 * * 1,3|backup|ops", "edge|1.0.0|1.0.0"} {
		require.Contains(t, squeeze(out), want)
	}
	out, _, err = blueprint(t, h, "show", "edge@v1.0.0")
	require.NoError(t, err)
	require.Contains(t, squeeze(out), "PLANE|FROM|VERSION|STAGE|AFTER|SETS\nnet|net|1.0.0|deploy|-|domain\n")
	_, _, err = blueprint(t, h, "show", "edge@3.0.0")
	exits(t, 1, err, "blueprint edge has no version 3.0.0: it has 1.0.0")
	_, _, err = blueprint(t, h, "show", "edge@")
	exits(t, 2, err, "edge@")
	_, _, err = plane(t, h, "show", "none")
	exits(t, 1, err, "none")
	_, _, err = plane(t, h, "show")
	exits(t, 2, err, "a plane is required: vela plane show <name>")
	out, _, err = plane(t, h, "show", "net", "-o", "yaml")
	require.NoError(t, err)
	require.Contains(t, out, "version: 1.1.0")
}

func TestVersionsAreListedAndCompared(t *testing.T) {
	h := infraHub()
	out, _, err := plane(t, h, "versions", "net")
	require.NoError(t, err)
	require.Equal(t, "VERSION|PUBLISHED|CLUSTERS\n1.1.0|5h|0\n1.0.0|5h|0\n", squeeze(out))
	out, _, err = blueprint(t, h, "versions", "gpu", "-o", "json")
	require.NoError(t, err)
	require.Contains(t, out, `"clusters": 2`)

	out, said, err := plane(t, h, "diff", "net")
	require.NoError(t, err)
	require.Empty(t, out)
	require.Equal(t, "Nothing has changed since version 1.1.0.\n", said)
	out, _, err = plane(t, h, "diff", "net", "--from", "1.0.0", "--to", "1.1.0")
	require.NoError(t, err)
	require.Equal(t, "PART|NAME|CHANGE|FIELD\ncomponents|gw|changed|properties.version\n", squeeze(out))
	out, _, err = plane(t, h, "diff", "net", "--from", "1.0.0", "--values")
	require.NoError(t, err)
	require.Equal(t, "PART|NAME|CHANGE|FIELD|FROM|TO\ncomponents|gw|changed|properties.version|1.5.0|1.6.0\n", squeeze(out))
	out, _, err = plane(t, h, "diff", "net", "--from", "1.0.0", "-o", "json")
	require.NoError(t, err)
	var got []fleet.SpecChange
	require.NoError(t, json.Unmarshal([]byte(out), &got))
	require.Len(t, got, 1)
	_, _, err = plane(t, h, "diff", "net", "--to", "9.0.0")
	exits(t, 1, err, "has no version 9.0.0")
	h.fail = func(verb string, o any) error {
		if _, ok := o.(*v1beta1.ClusterPlane); ok && verb == "patch" {
			return refusedByRBAC(o)
		}
		return nil
	}
	_, _, err = plane(t, h, "diff", "net", "--values")
	exits(t, 3, err, "forbidden")
	_, _, err = plane(t, h, "diff", "net")
	require.NoError(t, err)
}

func TestAPlaneIsEditedFromAFile(t *testing.T) {
	h := infraHub()
	file := manifestOf(t, h, "net", to17)
	_, _, err := plane(t, h, "edit", "net", "-f", file)
	exits(t, 2, err, "--yes")
	require.NotContains(t, string(h.plane(t, "net").Spec.Components[0].Properties.Raw), "1.7.0")
	require.Equal(t, 1, h.dryRuns, "KubeVela is asked first")

	setGlobal(t, &assumeYes, true)
	out, says, err := plane(t, h, "edit", "-f", file)
	require.NoError(t, err)
	require.Contains(t, out, "Plane net saved, and not published.")
	require.Contains(t, squeeze(says), "components|gw|changed|properties.version")
	require.Contains(t, says, "vela plane publish net --version 1.2.0")
	p := h.plane(t, "net")
	require.Contains(t, string(p.Spec.Components[0].Properties.Raw), "1.7.0")
	require.Empty(t, p.Annotations)

	_, says, err = plane(t, h, "edit", "net", "-f", file)
	require.NoError(t, err)
	require.Contains(t, says, "Nothing to change")
}

func TestWhatTheHubFillsInIsNoChange(t *testing.T) {
	h := infraHub()
	fill := func(p *v1beta1.ClusterPlane) {
		if p.Spec.Namespace == "" {
			p.Spec.Namespace = "vela-system"
		}
	}
	p := h.plane(t, "net")
	fill(p)
	require.NoError(t, h.Client.Update(context.Background(), p))
	h.fail = func(verb string, o any) error {
		if p, ok := o.(*v1beta1.ClusterPlane); ok && verb == "update" {
			fill(p)
		}
		return nil
	}
	without := func(s string) string { return strings.Replace(s, "  namespace: vela-system\n", "", 1) }
	file := manifestOf(t, h, "net", without)
	raw, err := os.ReadFile(file)
	require.NoError(t, err)
	require.NotContains(t, string(raw), "vela-system")
	setGlobal(t, &assumeYes, true)
	out, says, err := plane(t, h, "edit", "-f", file)
	require.NoError(t, err)
	require.Empty(t, out)
	require.Equal(t, "Nothing to change.\n", says)

	_, says, err = plane(t, h, "edit", "-f", manifestOf(t, h, "net", func(s string) string { return to17(without(s)) }))
	require.NoError(t, err)
	require.Contains(t, says, "properties.version")
	require.NotContains(t, says, "removed")
}

func TestAValueTooLongToShowIsSaidToBe(t *testing.T) {
	table := changeTable([]fleet.SpecChange{{Section: "triggers", Name: "new", Kind: "added"}, {Section: "components", Name: "gw", Kind: "changed", Fields: []fleet.FieldChange{
		{Path: "a", Kind: "changed", To: "short"}, {Path: "b", Kind: "added"}, {Path: "c", Kind: "removed"}}}}, true)
	require.Equal(t, [][]string{{"triggers", "new", "added", "", "", ""}, {"components", "gw", "changed", "a", "(long)", "short"},
		{"components", "gw", "added", "b", "", "(long)"}, {"components", "gw", "removed", "c", "(long)", ""}}, table.Rows)
}

func TestATriggerThatIsNotAllowedIsNotPermitted(t *testing.T) {
	h := infraHub()
	h.fail = func(verb string, o any) error {
		if _, ok := o.(*v1beta1.ClusterPlane); !ok || verb != "update" {
			return nil
		}
		err := refusedByWebhook("spec.triggers[0].operation.serviceAccountName: Forbidden: aoife may not use ServiceAccount vela-system/ops").(*apierrors.StatusError)
		err.ErrStatus.Details = &metav1.StatusDetails{Causes: []metav1.StatusCause{{Type: metav1.CauseTypeForbidden, Message: "Forbidden: aoife may not use ServiceAccount vela-system/ops"}}}
		return err
	}
	_, _, err := plane(t, h, "edit", "-f", manifestOf(t, h, "net", to17))
	exits(t, 3, err, "aoife may not use ServiceAccount vela-system/ops")
}

func TestAFileThatIsNotTheOneNamedIsRefused(t *testing.T) {
	setGlobal(t, &assumeYes, true)
	h := infraHub()
	for name, tt := range map[string]struct {
		change func(string) string
		says   string
	}{
		"another name":  {func(s string) string { return strings.Replace(s, "name: net\n", "name: web\n", 1) }, "is of web, not net"},
		"another kind":  {func(s string) string { return strings.Replace(s, "kind: ClusterPlane", "kind: ClusterBlueprint", 1) }, "is a ClusterBlueprint, not a ClusterPlane"},
		"another place": {func(s string) string { return strings.Replace(s, "name: net\n", "name: net\n  namespace: edge\n", 1) }, "-n edge"},
		"no such field": {func(s string) string { return strings.Replace(s, "components:", "componnets:", 1) }, `unknown field "componnets"`},
		"a revision":    {func(s string) string { return s + "\n---\nkind: ClusterPlane\n" }, "one"},
		"no spec": {func(string) string {
			return "apiVersion: core.oam.dev/v1beta1\nkind: ClusterPlane\nmetadata: {name: net}\n"
		}, "has no spec"},
	} {
		t.Run(name, func(t *testing.T) {
			_, _, err := plane(t, h, "edit", "net", "-f", manifestOf(t, h, "net", tt.change))
			exits(t, 2, err, tt.says)
		})
	}
	_, says, err := plane(t, h, "edit", "net", "-f", manifestOf(t, h, "net", func(s string) string {
		return strings.Replace(to17(s), "name: net\n", "name: net\n  annotations: {"+v1alpha1.AnnotationPlaneVersion+": 9.0.0}\n", 1)
	}))
	require.NoError(t, err)
	require.Contains(t, says, "labels and annotations")
	require.Empty(t, h.plane(t, "net").Annotations, "a file publishes nothing")
	_, _, err = plane(t, h, "edit", "net")
	exits(t, 2, err, "-f")
}

// editsWith has $EDITOR run these, one after another, on the file.
func editsWith(t *testing.T, scripts ...string) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("TMPDIR", dir)
	run := "n=$(cat '" + dir + "/n' 2>/dev/null || echo 0); echo $((n+1)) > '" + dir + "/n'\ncase $n in\n"
	for i, s := range scripts {
		run += string(rune('0'+i)) + ") " + s + ";;\n"
	}
	file := filepath.Join(t.TempDir(), "editor.sh")
	require.NoError(t, os.WriteFile(file, []byte(run+"esac\n"), 0o600))
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "sh '"+file+"'")
	return dir
}

const changesTo17 = `sed 's/1\.6\.0/1.7.0/' "$1" > "$1.n" && mv "$1.n" "$1"`

func TestAPlaneIsEditedInAnEditor(t *testing.T) {
	h := infraHub()
	dir := editsWith(t, `sed 's/components:/componnets:/' "$1" > "$1.n" && mv "$1.n" "$1"`, `sed 's/componnets:/components:/' "$1" > "$1.n" && mv "$1.n" "$1"; `+changesTo17)
	out, screen, err := asPerson(t, h, NewPlaneCommand, []string{"y"}, "edit", "net")
	require.NoError(t, err, screen)
	require.Contains(t, screen, `unknown field "componnets"`)
	require.Contains(t, out, "Plane net saved, and not published.")
	require.Contains(t, string(h.plane(t, "net").Spec.Components[0].Properties.Raw), "1.7.0")
	left, err := filepath.Glob(filepath.Join(dir, "vela-*"))
	require.NoError(t, err)
	require.Empty(t, left, "it can hold passwords")

	editsWith(t, "true")
	_, screen, err = asPerson(t, h, NewPlaneCommand, nil, "edit", "net")
	require.NoError(t, err)
	require.Contains(t, screen, "Nothing to change")
}

func TestWhatIsRefusedInAnEditorIsKept(t *testing.T) {
	h := infraHub()
	h.fail = func(verb string, _ any) error {
		if verb == "update" {
			return refusedByWebhook("spec.components: no such type")
		}
		return nil
	}
	editsWith(t, changesTo17)
	_, _, err := asPerson(t, h, NewPlaneCommand, []string{"n"}, "edit", "net")
	exits(t, 1, err, "no such type")
	kept := regexp.MustCompile(`\S+/vela-\S+\.yaml`).FindString(err.Error())
	raw, readErr := os.ReadFile(kept)
	require.NoError(t, readErr, err)
	require.Contains(t, string(raw), "1.7.0")
}

func TestAChangeMeanwhileIsNotOverwritten(t *testing.T) {
	h := infraHub()
	h.fail = func(verb string, o any) error {
		if verb == "update" {
			return apierrors.NewConflict(v1beta1.SchemeGroupVersion.WithResource("clusterplanes").GroupResource(), "net", nil)
		}
		return nil
	}
	setGlobal(t, &assumeYes, true)
	_, _, err := plane(t, h, "edit", "net", "-f", manifestOf(t, h, "net", to17))
	exits(t, 1, err, "somebody else changed it")
	editsWith(t, `echo '# mine' >> "$1"; sed 's/description: .*/description: Mine/' "$1" > "$1.n" && mv "$1.n" "$1"`)
	_, screen, err := asPerson(t, h, NewPlaneCommand, nil, "edit", "net")
	exits(t, 1, err, "What you wrote is in ")
	require.NotContains(t, screen, "Edit it again?")
}

func TestAPlaneIsCreated(t *testing.T) {
	setGlobal(t, &assumeYes, true)
	h := infraHub()
	file := manifestOf(t, h, "net", func(s string) string {
		return strings.Replace(s, "name: net\n", "name: dns\n  labels: {team: net}\n  annotations: {"+v1alpha1.AnnotationPlaneVersion+": 1.0.0}\n", 1)
	})
	out, says, err := plane(t, h, "create", "-f", file)
	require.NoError(t, err)
	require.Equal(t, "Plane dns created, and not published.\n", out)
	require.Contains(t, says, "vela plane publish dns --version 1.0.0")
	p := h.plane(t, "dns")
	require.Equal(t, "net", p.Labels["team"])
	require.Empty(t, p.Annotations)
	_, _, err = plane(t, h, "create", "-f", file)
	exits(t, 1, err, "there is a plane dns in vela-system already")
	_, _, err = plane(t, h, "create", "dns")
	exits(t, 2, err, "-f")
}

func TestNothingIsCreatedWithoutAYes(t *testing.T) {
	h := infraHub()
	_, _, err := blueprint(t, h, "create", "shop", "--plane", "net@1.1.0", "--set", "net.domain=a")
	exits(t, 2, err, "--yes")
	_, _, err = plane(t, h, "create", "-f", manifestOf(t, h, "net", func(s string) string { return strings.Replace(s, "name: net\n", "name: dns\n", 1) }))
	exits(t, 2, err, "--yes")
	require.True(t, apierrors.IsNotFound(h.Client.Get(context.Background(), client.ObjectKey{Namespace: "vela-system", Name: "shop"}, &v1beta1.ClusterBlueprint{})))
	require.True(t, apierrors.IsNotFound(h.Client.Get(context.Background(), client.ObjectKey{Namespace: "vela-system", Name: "dns"}, &v1beta1.ClusterPlane{})))
}

func TestAPlaneIsCreatedInAnEditor(t *testing.T) {
	h := infraHub()
	editsWith(t, `sed 's/description: .*/description: Mine/' "$1" > "$1.n" && mv "$1.n" "$1"`)
	out, screen, err := asPerson(t, h, NewPlaneCommand, []string{"mine"}, "create")
	require.NoError(t, err, screen)
	require.Contains(t, out, "Plane mine created")
	require.Equal(t, "Mine", h.plane(t, "mine").Spec.Description)
	editsWith(t, "true")
	_, screen, err = asPerson(t, h, NewPlaneCommand, nil, "create", "other")
	require.NoError(t, err)
	require.Contains(t, screen, "Nothing is created")
}

func TestABlueprintIsCreatedFromFlags(t *testing.T) {
	setGlobal(t, &assumeYes, true)
	h := infraHub()
	_, says, err := blueprint(t, h, "create", "shop", "--description", "For shops", "--plane", "net@1.1.0", "--plane", "inner=net", "--set", "net.domain=07", "--set", "net.replicas=3")
	require.NoError(t, err)
	require.Contains(t, says, "inner takes the newest version of plane net each time the blueprint is published")
	b := h.blueprint(t, "shop")
	require.Equal(t, "For shops", b.Spec.Description)
	require.Equal(t, v1beta1.BlueprintReference{Name: "net", Revision: "net-v1.1.0"}, b.Spec.Planes[0].Ref)
	require.JSONEq(t, `{"domain":"07","replicas":3}`, string(b.Spec.Planes[0].Properties.Raw))
	require.Equal(t, "inner", b.Spec.Planes[1].Name)
	require.Equal(t, v1beta1.BlueprintReference{Name: "net"}, b.Spec.Planes[1].Ref)
	require.Nil(t, b.Spec.Planes[1].Properties)

	for _, tt := range []struct{ arg, says string }{
		{"--plane=net@3.0.0", "plane net has no version 3.0.0: it has 1.1.0, 1.0.0"},
		{"--plane=net@net-v1.0.0", "plane net has no version net-v1.0.0"},
		{"--plane=none", "none"},
		{"--plane=net@", "net@"},
	} {
		_, _, err := blueprint(t, h, "create", "other", tt.arg)
		require.ErrorContains(t, err, tt.says)
	}
	_, _, err = blueprint(t, h, "create", "other", "--plane", "net", "--plane", "net")
	exits(t, 2, err, "twice")
	_, _, err = blueprint(t, h, "create", "other", "--plane", "net", "--set", "nte.domain=x")
	exits(t, 2, err, "nte")
	_, _, err = blueprint(t, h, "create", "other", "--plane", "net", "--set", "net.replicas=many")
	exits(t, 2, err, "net.replicas")
	_, _, err = blueprint(t, h, "create", "other")
	exits(t, 2, err, "--plane")
	_, _, err = blueprint(t, h, "create", "other", "-f", "x.yaml", "--plane", "net")
	exits(t, 2, err, "-f")
}

func TestABlueprintIsCreatedInATerminal(t *testing.T) {
	h := infraHub(&v1beta1.ClusterPlane{ObjectMeta: inPlatform("zone")})
	// It is net at its newest version, no more planes, and then net's domain, replicas and tls.
	_, screen, err := asPerson(t, h, NewBlueprintCommand, []string{"shop", "For shops", "1", "1", "2", "shop.example", "", "", "y"}, "create")
	require.NoError(t, err, screen)
	b := h.blueprint(t, "shop")
	require.Equal(t, "net-v1.1.0", b.Spec.Planes[0].Ref.Revision)
	require.JSONEq(t, `{"domain":"shop.example"}`, string(b.Spec.Planes[0].Properties.Raw))
	require.Contains(t, screen, "vela blueprint create shop --description 'For shops' --plane net@1.1.0 --set net.domain=shop.example --yes")
}

func TestAPlaneIsPublished(t *testing.T) {
	h := infraHub()
	_, _, err := plane(t, h, "publish", "net")
	exits(t, 2, err, "--version")
	_, _, err = plane(t, h, "publish", "net", "--version", "one")
	exits(t, 2, err, "three numbers")
	_, _, err = plane(t, h, "publish", "net", "--version", "1.2.0")
	exits(t, 2, err, "--yes")
	require.Empty(t, h.plane(t, "net").Annotations)

	setGlobal(t, &assumeYes, true)
	_, _, err = plane(t, h, "publish", "net", "--version", "1.1.0")
	exits(t, 1, err, "already published")
	_, _, err = plane(t, h, "edit", "net", "-f", manifestOf(t, h, "net", to17))
	require.NoError(t, err)
	out, says, err := plane(t, h, "publish", "net", "--version", "v1.2.0")
	require.NoError(t, err)
	require.Equal(t, "KubeVela is to publish plane net 1.2.0.\n", out)
	require.Contains(t, squeeze(says), "components|gw|changed|properties.version")
	require.Contains(t, says, "A published version can't be changed.")
	require.Equal(t, "1.2.0", h.plane(t, "net").Annotations[v1alpha1.AnnotationPlaneVersion])
}

func TestWhatIsUsedAtNoVersionIsSaidBeforeItIsPublished(t *testing.T) {
	setGlobal(t, &assumeYes, true)
	h := infraHub(&v1beta1.ComponentDefinition{ObjectMeta: inPlatform("helmchart")})
	_, says, err := plane(t, h, "publish", "net", "--version", "1.2.0")
	require.NoError(t, err)
	require.Contains(t, squeeze(says), "helmchart|component|gw\n")
}

func TestPublishingIsWaitedFor(t *testing.T) {
	quickly(t)
	setGlobal(t, &assumeYes, true)
	h := infraHub()
	asked := 0
	h.fail = func(verb string, o any) error {
		if _, ok := o.(*v1beta1.ClusterBlueprintRevisionList); ok && verb == "list" {
			b := h.blueprint(t, "edge")
			if b.Annotations[v1alpha1.AnnotationBlueprintVersion] != "" {
				if asked++; asked == 3 {
					require.NoError(t, h.Client.Create(context.Background(), &v1beta1.ClusterBlueprintRevision{ObjectMeta: inPlatform("edge-v1.1.0"), Spec: v1beta1.ClusterBlueprintRevisionSpec{Version: "1.1.0"}}))
				}
			}
		}
		return nil
	}
	out, says, err := blueprint(t, h, "publish", "edge", "--version", "1.1.0", "--wait")
	require.NoError(t, err)
	require.Equal(t, "Blueprint edge 1.1.0 published.\n", out)
	require.Contains(t, says, "vela rollout start edge --to 1.1.0")

	h = infraHub()
	refused := h.plane(t, "net")
	refused.Status.Conditions = []metav1.Condition{{Type: "Published", Status: metav1.ConditionFalse, Reason: "Invalid", Message: "gw has no chart"}}
	require.NoError(t, h.Client.Update(context.Background(), refused))
	_, _, err = plane(t, h, "publish", "net", "--version", "1.2.0", "--wait")
	exits(t, 1, err, "gw has no chart")
	h = infraHub()
	_, _, err = plane(t, h, "publish", "net", "--version", "1.2.0", "--wait", "--timeout", "20ms")
	exits(t, 1, err, "is not published after 20ms")
}

func TestPublishingAsksForTheVersion(t *testing.T) {
	h := infraHub()
	_, screen, err := asPerson(t, h, NewPlaneCommand, []string{"", "y"}, "publish", "net")
	require.NoError(t, err, screen)
	require.Equal(t, "1.2.0", h.plane(t, "net").Annotations[v1alpha1.AnnotationPlaneVersion])
	require.Contains(t, screen, "vela plane publish net --version 1.2.0 --yes")
}

func TestChangesAreDiscarded(t *testing.T) {
	setGlobal(t, &assumeYes, true)
	h := infraHub(&v1beta1.ClusterPlane{ObjectMeta: inPlatform("draft")})
	_, says, err := plane(t, h, "discard", "net")
	require.NoError(t, err)
	require.Contains(t, says, "Nothing has changed since version 1.1.0")
	_, _, err = plane(t, h, "edit", "net", "-f", manifestOf(t, h, "net", to17))
	require.NoError(t, err)
	setGlobal(t, &assumeYes, false)
	_, _, err = plane(t, h, "discard", "net")
	exits(t, 2, err, "--yes")
	setGlobal(t, &assumeYes, true)
	out, says, err := plane(t, h, "discard", "net")
	require.NoError(t, err)
	require.Equal(t, "Plane net is as version 1.1.0 again.\n", out)
	require.Contains(t, squeeze(says), "properties.version")
	require.NotContains(t, string(h.plane(t, "net").Spec.Components[0].Properties.Raw), "1.7.0")
	_, _, err = plane(t, h, "discard", "draft")
	exits(t, 1, err, "no published version")
}

func TestOnlyWhatNothingUsesIsDeleted(t *testing.T) {
	h := infraHub()
	_, _, err := plane(t, h, "delete", "net")
	exits(t, 1, err, "plane net is in use by blueprint edge, blueprint edge 1.0.0")
	_, _, err = blueprint(t, h, "delete", "gpu")
	exits(t, 1, err, "blueprint gpu is in use by cluster eu, cluster us")
	_, _, err = blueprint(t, h, "delete", "edge")
	exits(t, 2, err, "--yes")

	// A later edge does without net, which leaves only its first version in need of it.
	edge := h.blueprint(t, "edge")
	edge.Spec.Planes = nil
	require.NoError(t, h.Client.Update(context.Background(), edge))
	require.NoError(t, h.Client.Create(context.Background(), &v1beta1.ClusterBlueprintRevision{ObjectMeta: inPlatform("edge-v2.0.0"), Spec: v1beta1.ClusterBlueprintRevisionSpec{Version: "2.0.0"}}))
	setGlobal(t, &assumeYes, true)
	_, says, err := plane(t, h, "delete", "net")
	exits(t, 2, err, "--break-versions")
	require.Contains(t, says, "edge 1.0.0")
	h.plane(t, "net")
	out, _, err := plane(t, h, "delete", "net", "--break-versions")
	require.NoError(t, err)
	require.Equal(t, "Plane net deleted, with its versions 1.1.0, 1.0.0.\n", out)
	var left v1beta1.ClusterPlaneRevisionList
	require.NoError(t, h.Client.List(context.Background(), &left))
	require.Empty(t, left.Items)
	_, _, err = blueprint(t, h, "delete", "edge")
	require.NoError(t, err)
}

func aTemplate() *v2alpha1.OperationTemplate {
	return &v2alpha1.OperationTemplate{ObjectMeta: inPlatform("restore"), Spec: v2alpha1.OperationTemplateSpec{Description: "Restore", Attach: v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeNone},
		Parameters: &v2alpha1.OperationTemplateParameters{CUE: "parameter: {\n\t// +usage=Which\n\tcluster: string\n\tkeep: *3 | int\n}"}}}
}

func TestAPlanesTriggersAreShown(t *testing.T) {
	h := infraHub()
	out, _, err := plane(t, h, "trigger", "ls", "net")
	require.NoError(t, err)
	require.Equal(t, "NAME|FIRES ON|STARTS|SERVICE ACCOUNT|COOLDOWN\nnightly|cronjob 0 1 * * 1,3|backup|ops|-\n", squeeze(out))
	out, _, err = plane(t, h, "trigger", "show", "net", "nightly")
	require.NoError(t, err)
	require.Contains(t, squeeze(out), "Sets:|token")
	_, _, err = plane(t, h, "trigger", "show", "net", "none")
	exits(t, 1, err, "plane net has no trigger none: it has nightly")
	_, _, err = plane(t, h, "trigger", "ls")
	exits(t, 2, err, "a plane is required")
}

func TestATriggerIsAddedChangedAndRemoved(t *testing.T) {
	setGlobal(t, &assumeYes, true)
	h := infraHub(aTemplate())
	out, says, err := plane(t, h, "trigger", "create", "net", "on-ready", "--source", "resource-watcher", "--source-param", "apiVersion=v1", "--source-param", "kind=ConfigMap",
		"--source-param", "matchingLabels.app.kubernetes.io/name=db", "--source-param", "events=create,update", "--cooldown", "1h", "--template", "restore", "--service-account", "ops", "--set", "cluster=07")
	require.NoError(t, err, says)
	require.Equal(t, "Trigger on-ready added to plane net, and not published.\n", out)
	made := h.plane(t, "net").Spec.Triggers[1]
	require.JSONEq(t, `{"apiVersion":"v1","kind":"ConfigMap","matchingLabels":{"app.kubernetes.io/name":"db"},"events":["create","update"]}`, string(made.Source.Properties.Raw))
	require.JSONEq(t, `{"cluster":"07"}`, string(made.Operation.Parameters.Raw))
	require.Equal(t, "1h0m0s", made.Cooldown.Duration.String())
	require.Empty(t, h.plane(t, "net").Annotations)

	_, _, err = plane(t, h, "trigger", "create", "net", "on-ready", "--source", "cronjob", "--source-param", "schedule=@daily", "--template", "restore", "--service-account", "ops", "--set", "cluster=a")
	exits(t, 1, err, "there is a trigger on-ready already")
	_, _, err = plane(t, h, "trigger", "create", "net", "x", "--source", "cronjob", "--source-param", "schedule=@daily", "--template", "restore", "--service-account", "ops")
	exits(t, 2, err, "missing cluster")
	_, _, err = plane(t, h, "trigger", "create", "net", "x", "--source", "cronjob")
	exits(t, 2, err, "schedule")
	_, _, err = plane(t, h, "trigger", "create", "net", "x", "--source", "webhook")
	exits(t, 2, err, "cronjob, resource-watcher")
	_, _, err = plane(t, h, "trigger", "create", "net", "x", "--source", "cronjob", "--source-param", "kind=Pod")
	exits(t, 2, err, "kind")

	_, _, err = plane(t, h, "trigger", "edit", "net", "nightly", "--source-param", "schedule=0 2 * * 1,3", "--cooldown", "30m")
	require.NoError(t, err)
	edited := h.plane(t, "net").Spec.Triggers[0]
	require.JSONEq(t, `{"schedule":"0 2 * * 1,3"}`, string(edited.Source.Properties.Raw))
	require.Contains(t, string(edited.Operation.Parameters.Raw), hidden, "what is not named stays")
	_, _, err = plane(t, h, "trigger", "edit", "net", "nightly", "--cooldown", "0")
	require.NoError(t, err)
	require.Nil(t, h.plane(t, "net").Spec.Triggers[0].Cooldown)
	_, _, err = plane(t, h, "trigger", "edit", "net", "nightly")
	exits(t, 2, err, "nothing to change")

	out, _, err = plane(t, h, "trigger", "delete", "net", "nightly")
	require.NoError(t, err)
	require.Equal(t, "Trigger nightly removed from plane net, and not published.\n", out)
	require.Len(t, h.plane(t, "net").Spec.Triggers, 1)
	setGlobal(t, &assumeYes, false)
	_, _, err = plane(t, h, "trigger", "delete", "net", "on-ready")
	exits(t, 2, err, "--yes")
}

func TestATriggerFromAFile(t *testing.T) {
	setGlobal(t, &assumeYes, true)
	h := infraHub()
	file := filepath.Join(t.TempDir(), "t.yaml")
	require.NoError(t, os.WriteFile(file, []byte("name: weekly\nsource: {type: cronjob, properties: {schedule: '@weekly'}}\noperation: {template: restore, serviceAccountName: ops}\n"), 0o600))
	_, _, err := plane(t, h, "trigger", "create", "net", "-f", file)
	require.NoError(t, err)
	require.Equal(t, "weekly", h.plane(t, "net").Spec.Triggers[1].Name)
	_, _, err = plane(t, h, "trigger", "edit", "net", "nightly", "-f", file)
	exits(t, 2, err, "is of weekly, not nightly")
	_, _, err = plane(t, h, "trigger", "create", "net", "-f", file, "--template", "x")
	exits(t, 2, err, "-f")
}

func TestATriggerIsAskedFor(t *testing.T) {
	h := infraHub(aTemplate(), &corev1.ServiceAccount{ObjectMeta: inPlatform("ops")})
	// Name, source, schedule, time zone, template, service account, no advanced settings, the template's cluster and keep, and yes.
	_, screen, err := asPerson(t, h, NewPlaneCommand, []string{"daily", "1", "0 2 * * *", "", "1", "ops", "n", "eu", "", "y"}, "trigger", "create", "net")
	require.NoError(t, err, screen)
	made := h.plane(t, "net").Spec.Triggers[1]
	require.Equal(t, "daily", made.Name)
	require.JSONEq(t, `{"schedule":"0 2 * * *"}`, string(made.Source.Properties.Raw))
	require.JSONEq(t, `{"cluster":"eu"}`, string(made.Operation.Parameters.Raw))
	require.Contains(t, screen, "vela plane trigger create net daily --source cronjob --source-param 'schedule=0 2 * * *' --template restore --service-account ops --set cluster=eu --yes")
}
