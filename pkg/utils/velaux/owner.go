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

// Package velaux tells which Applications VelaUX owns. VelaUX renders those
// from its own datastore at every deploy and never reads changes made to the
// Application back, so the CLI refuses to edit them and points at VelaUX.
package velaux

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"strings"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/oam"
)

// URLEnv names the environment variable holding VelaUX's address, which the
// refusal links to.
const URLEnv = "VELAUX_URL"

// OwnerName is the name VelaUX knows an Application by, and whether VelaUX owns
// it: one labelled as from VelaUX, or one VelaUX deployed before that label
// existed, which carries only its app-name annotation.
func OwnerName(app *v1beta1.Application) (string, bool) {
	if app == nil {
		return "", false
	}
	name := app.Annotations[oam.AnnotationAppName]
	if name == "" {
		name = app.Name
	}
	switch app.Labels[types.LabelSourceOfTruth] {
	case types.FromUX:
		return name, true
	case "":
		_, deployed := app.Annotations[oam.AnnotationAppName]
		return name, deployed
	}
	return "", false
}

// OwnedError refuses an edit to an Application VelaUX owns.
type OwnedError struct {
	Namespace, Name string
	// VelaUXName is the name VelaUX knows the Application by.
	VelaUXName string
	// Page is the VelaUX page to make the change on: a full URL when VelaUX's
	// address is known, else its path.
	Page string
}

func (e *OwnedError) Error() string {
	return fmt.Sprintf("%s/%s is managed in VelaUX, which overwrites changes made here at its next deploy. Edit it at %s",
		e.Namespace, e.Name, e.Page)
}

// Page is the VelaUX page of an Application, under base when given
// (VelaUX's address, e.g. https://velaux.example.com), else its path alone.
// section is the page's last segment: config, revisions, workflows.
func Page(base, velauxName, section string) string {
	path := "/applications/" + url.PathEscape(velauxName) + "/" + section
	if base == "" {
		return path
	}
	return strings.TrimSuffix(base, "/") + path
}

// RefuseOwned returns an OwnedError when app is VelaUX's, linking to section
// of its page, and nil otherwise.
func RefuseOwned(app *v1beta1.Application, section string) error {
	name, owned := OwnerName(app)
	if !owned {
		return nil
	}
	return &OwnedError{Namespace: app.Namespace, Name: app.Name, VelaUXName: name, Page: Page(os.Getenv(URLEnv), name, section)}
}

// CheckEditable reads the Application namespace/name and refuses an edit to
// it when VelaUX owns it. An Application that does not exist yet is editable.
func CheckEditable(ctx context.Context, cli client.Reader, namespace, name, section string) error {
	app := &v1beta1.Application{}
	if err := cli.Get(ctx, client.ObjectKey{Namespace: namespace, Name: name}, app); err != nil {
		if apierrors.IsNotFound(err) {
			return nil
		}
		return err
	}
	return RefuseOwned(app, section)
}
