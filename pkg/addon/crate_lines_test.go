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
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/crate"
	craterender "github.com/oam-dev/kubevela/pkg/crate/service"
	"github.com/oam-dev/kubevela/pkg/oam"
	httpoption "github.com/oam-dev/kubevela/pkg/utils/common"
)

// twoLineCrateFiles is an inline crate with lines v1 and v2, each with a
// bucket definition.
func twoLineCrateFiles(root, crateName string) map[string]string {
	files := s3CrateFiles(root, crateName)
	files[root+"/v2/_version.cue"] = `apiVersion: "v2"`
	files[root+"/v2/definitions/bucket.yaml"] = s3BucketDefinitionYAML
	return files
}

// installedLine is a line's definitions as the crate Application installs
// them, with extra annotations.
func installedLine(t *testing.T, c *crate.Crate, line string, annotations map[string]string) []client.Object {
	t.Helper()
	app, err := craterender.RenderApplication(c, "", nil)
	require.NoError(t, err)
	var out []client.Object
	for _, comp := range app["spec"].(map[string]interface{})["components"].([]interface{}) {
		comp := comp.(map[string]interface{})
		if comp["name"] != c.Name+"-"+line+"-defs" {
			continue
		}
		for _, o := range comp["properties"].(map[string]interface{})["objects"].([]interface{}) {
			u := &unstructured.Unstructured{Object: o.(map[string]interface{})}
			if len(annotations) > 0 {
				all := u.GetAnnotations()
				for k, v := range annotations {
					all[k] = v
				}
				u.SetAnnotations(all)
			}
			out = append(out, u)
		}
	}
	require.NotEmpty(t, out, "line %s renders no definitions", line)
	return out
}

func appUsing(name, typ string) *v1beta1.Application {
	return &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "team-a"}, Spec: v1beta1.ApplicationSpec{
		Components: []common.ApplicationComponent{{Name: "c", Type: typ}}}}
}

// ownedComponents are the components of the crate Application a k8s-objects
// crate component holds, by name.
func ownedComponents(t *testing.T, c cliComp) map[string]map[string]interface{} {
	t.Helper()
	owned := c.props["objects"].([]interface{})[0].(map[string]interface{})
	out := map[string]map[string]interface{}{}
	for _, comp := range owned["spec"].(map[string]interface{})["components"].([]interface{}) {
		comp := comp.(map[string]interface{})
		out[comp["name"].(string)] = comp
	}
	return out
}

func firstObjectMeta(comp map[string]interface{}) map[string]interface{} {
	obj := comp["properties"].(map[string]interface{})["objects"].([]interface{})[0].(map[string]interface{})
	return obj["metadata"].(map[string]interface{})
}

func inlineTwoLinePackage(t *testing.T) *InstallPackage {
	t.Helper()
	pkg := resourcesPackage("storage")
	pkg.Version = "2.0.0"
	files := twoLineCrateFiles("crates/aws-s3", "aws-s3")
	require.NoError(t, readInlineCratesDir(pkg, mapFileReader{files: files}, itemsFor(files), ""))
	pkg.Plan = &Plan{Addon: "storage", Version: "2.0.0", Crates: map[string]CratePlan{"aws-s3": {Lines: map[string]bool{"v1": false, "v2": true}}}}
	return pkg
}

// An upgrade whose plan leaves out an inline crate's line keeps the line,
// its definitions marked deprecated, while an Application uses one of them,
// and leaves it out once none does.
func TestCLIUpgradeKeepsADeselectedInlineCrateLineInUse(t *testing.T) {
	pkg := inlineTwoLinePackage(t)
	installed := installedLine(t, pkg.InlineCrates[0], "v1", nil)

	app, err := cliInstall(t, pkg, append(installed, appUsing("shop", "aws-s3/v1/bucket"))...)
	require.NoError(t, err)
	owned := ownedComponents(t, cliComponent(t, app, "crate-aws-s3"))
	require.Contains(t, owned, "aws-s3-v1-defs", "the line in use stays installed")
	require.Contains(t, owned, "aws-s3-v2-defs")
	v1 := firstObjectMeta(owned["aws-s3-v1-defs"])
	assert.Equal(t, "true", v1["labels"].(map[string]interface{})[oam.LabelDefinitionDeprecated])
	assert.Equal(t, "storage@2.0.0", v1["annotations"].(map[string]interface{})[oam.AnnotationAddonDeprecatedBy])
	v2 := firstObjectMeta(owned["aws-s3-v2-defs"])
	assert.NotContains(t, v2["labels"], oam.LabelDefinitionDeprecated)
	assert.Equal(t, map[string]string{"v1": "storage@2.0.0"}, pkg.Plan.Crates["aws-s3"].Deprecated, "the plan records the line it keeps")

	pkg = inlineTwoLinePackage(t)
	app, err = cliInstall(t, pkg, installed...)
	require.NoError(t, err)
	owned = ownedComponents(t, cliComponent(t, app, "crate-aws-s3"))
	assert.NotContains(t, owned, "aws-s3-v1-defs", "unused: the line goes")
	assert.Contains(t, owned, "aws-s3-v2-defs")
	assert.Empty(t, pkg.Plan.Crates["aws-s3"].Deprecated)
}

// A line kept again keeps the version that first left it out.
func TestCLIUpgradeKeepsTheVersionThatFirstDeprecatedALine(t *testing.T) {
	pkg := inlineTwoLinePackage(t)
	installed := installedLine(t, pkg.InlineCrates[0], "v1", map[string]string{oam.AnnotationAddonDeprecatedBy: "storage@1.5.0"})

	app, err := cliInstall(t, pkg, append(installed, appUsing("shop", "aws-s3/v1/bucket"))...)
	require.NoError(t, err)
	v1 := firstObjectMeta(ownedComponents(t, cliComponent(t, app, "crate-aws-s3"))["aws-s3-v1-defs"])
	assert.Equal(t, "storage@1.5.0", v1["annotations"].(map[string]interface{})[oam.AnnotationAddonDeprecatedBy])
}

// An imported crate's line is kept the same way, through the crate
// component's lines and deprecatedLines.
func TestCLIUpgradeKeepsADeselectedImportedCrateLineInUse(t *testing.T) {
	files := twoLineCrateFiles("crates/aws-s3", "aws-s3")
	parsed := &InstallPackage{}
	require.NoError(t, readInlineCratesDir(parsed, mapFileReader{files: files}, itemsFor(files), ""))
	installed := installedLine(t, parsed.InlineCrates[0], "v1", nil)
	imported := func() *InstallPackage {
		pkg := resourcesPackage("storage")
		pkg.Imports = []CrateImport{{Crate: "aws-s3", Enabled: true, Version: "1.0.0"}}
		pkg.Plan = &Plan{Addon: "storage", Version: "1.0.0", Crates: map[string]CratePlan{"aws-s3": {Lines: map[string]bool{"v1": false, "v2": true}}}}
		return pkg
	}

	app, err := cliInstall(t, imported(), append(installed, appUsing("shop", "aws-s3/v1/bucket"))...)
	require.NoError(t, err)
	c := cliComponent(t, app, "crate-aws-s3")
	assert.Equal(t, map[string]interface{}{"v1": true, "v2": true}, c.props["lines"])
	assert.Equal(t, map[string]interface{}{"v1": "storage@1.0.0"}, c.props["deprecatedLines"])

	app, err = cliInstall(t, imported(), installed...)
	require.NoError(t, err)
	c = cliComponent(t, app, "crate-aws-s3")
	assert.Equal(t, map[string]interface{}{"v1": false, "v2": true}, c.props["lines"])
	assert.NotContains(t, c.props, "deprecatedLines")
}

// A line the plan selects, or one with nothing installed, is never kept.
func TestKeepCrateLinesInUseLeavesOtherLinesAlone(t *testing.T) {
	pkg := inlineTwoLinePackage(t)
	installed := installedLine(t, pkg.InlineCrates[0], "v2", nil)
	cli := fake.NewClientBuilder().WithScheme(httpoption.Scheme).WithObjects(append(installed, appUsing("shop", "aws-s3/v2/bucket"))...).Build()

	require.NoError(t, KeepCrateLinesInUse(context.Background(), cli, pkg))
	assert.Empty(t, pkg.Plan.Crates["aws-s3"].Deprecated)
	lines, _ := pkg.Plan.CrateSelection("aws-s3")
	assert.Equal(t, map[string]bool{"v1": false, "v2": true}, lines)
}

// A kept line is selected, whatever else the plan says of it.
func TestCrateSelectionSelectsADeprecatedLine(t *testing.T) {
	p := &Plan{
		Crates:      map[string]CratePlan{"kit": {Lines: map[string]bool{"v1": false}, Deprecated: map[string]string{"v1": "a@1"}}},
		Definitions: map[string]bool{"kit/v1/*": false},
	}
	lines, _ := p.CrateSelection("kit")
	assert.Equal(t, map[string]bool{"v1": true}, lines)
	assert.Equal(t, map[string]string{"v1": "a@1"}, p.CrateDeprecated("kit"))
	assert.Nil(t, (*Plan)(nil).CrateDeprecated("kit"))
}

// inlineTwoMemberPackage is an addon whose inline crate's line v1 has a
// bucket and a queue, with a plan that keeps the line and leaves out queue.
func inlineTwoMemberPackage(t *testing.T) *InstallPackage {
	t.Helper()
	pkg := resourcesPackage("storage")
	pkg.Version = "2.0.0"
	files := s3CrateFiles("crates/aws-s3", "aws-s3")
	files["crates/aws-s3/v1/definitions/queue.yaml"] = strings.Replace(s3BucketDefinitionYAML, "name: bucket", "name: queue", 1)
	require.NoError(t, readInlineCratesDir(pkg, mapFileReader{files: files}, itemsFor(files), ""))
	pkg.Plan = &Plan{Addon: "storage", Version: "2.0.0", Definitions: map[string]bool{"aws-s3/v1/queue": false}}
	return pkg
}

// memberNames are the definitions a crate Application tier installs, by
// name, each with its deprecated label.
func memberNames(comp map[string]interface{}) map[string]string {
	out := map[string]string{}
	for _, o := range comp["properties"].(map[string]interface{})["objects"].([]interface{}) {
		u := &unstructured.Unstructured{Object: o.(map[string]interface{})}
		out[u.GetName()] = u.GetLabels()[oam.LabelDefinitionDeprecated]
	}
	return out
}

// An upgrade whose plan leaves out one member of a line it keeps keeps the
// member, marked deprecated, while an Application uses it, and leaves it out
// once none does.
func TestCLIUpgradeKeepsADeselectedInlineCrateMemberInUse(t *testing.T) {
	pkg := inlineTwoMemberPackage(t)
	installed := installedLine(t, pkg.InlineCrates[0], "v1", nil)

	app, err := cliInstall(t, pkg, append(installed, appUsing("shop", "aws-s3/v1/queue@v2"))...)
	require.NoError(t, err)
	owned := ownedComponents(t, cliComponent(t, app, "crate-aws-s3"))
	assert.Equal(t, map[string]string{"aws-s3-v1-bucket": "", "aws-s3-v1-queue": "true"}, memberNames(owned["aws-s3-v1-defs"]))
	assert.Equal(t, map[string]string{"v1/queue": "storage@2.0.0"}, pkg.Plan.Crates["aws-s3"].DeprecatedDefinitions, "the plan records the member it keeps")
	assert.Empty(t, pkg.Plan.Crates["aws-s3"].Deprecated)

	pkg = inlineTwoMemberPackage(t)
	app, err = cliInstall(t, pkg, installed...)
	require.NoError(t, err)
	owned = ownedComponents(t, cliComponent(t, app, "crate-aws-s3"))
	assert.Equal(t, map[string]string{"aws-s3-v1-bucket": ""}, memberNames(owned["aws-s3-v1-defs"]), "unused: the member goes")
	assert.Empty(t, pkg.Plan.Crates["aws-s3"].DeprecatedDefinitions)
}

// A kept member keeps the version that first left it out, and a member the
// plan selects is never kept.
func TestKeepCrateLinesInUseKeepsOnlyDeselectedMembers(t *testing.T) {
	pkg := inlineTwoMemberPackage(t)
	installed := installedLine(t, pkg.InlineCrates[0], "v1", map[string]string{oam.AnnotationAddonDeprecatedBy: "storage@1.5.0"})
	cli := fake.NewClientBuilder().WithScheme(httpoption.Scheme).WithObjects(append(installed,
		appUsing("shop", "aws-s3/v1/queue"), appUsing("cart", "aws-s3/v1/bucket"))...).Build()

	require.NoError(t, KeepCrateLinesInUse(context.Background(), cli, pkg))
	assert.Equal(t, map[string]string{"v1/queue": "storage@1.5.0"}, pkg.Plan.Crates["aws-s3"].DeprecatedDefinitions)
	assert.Equal(t, map[string]string{"v1/queue": "storage@1.5.0"}, pkg.Plan.CrateDeprecatedDefinitions("aws-s3"))
	assert.Nil(t, (*Plan)(nil).CrateDeprecatedDefinitions("aws-s3"))
}
