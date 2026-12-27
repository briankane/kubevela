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
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"cuelang.org/go/cue"
	"github.com/kubevela/pkg/cue/cuex"
	"github.com/pkg/errors"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/yaml"

	"github.com/oam-dev/kubevela/apis/definition.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/util"
	"github.com/oam-dev/kubevela/pkg/workflow/providers"
	ktypes "k8s.io/apimachinery/pkg/types"
)

// v2Sources are the definitions at path, each as a vela/definition source: a
// directory compiled together, a .cue file, or an SDK's .json document.
func v2Sources(path string) (map[string]string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		return structured.LoadDir(path)
	}
	bs, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if strings.HasSuffix(path, ".json") {
		src, err := structured.FromJSON(bs)
		if err != nil {
			return nil, err
		}
		bs = []byte(src)
	}
	defs, ok, err := structured.Split(string(bs))
	if err == nil && !ok {
		err = fmt.Errorf("%s is not written against vela/definition", filepath.Base(path))
	}
	return defs, err
}

// defApplyV2 reads the definitions at path as data and applies them as
// Definitions 2.0 Definitions.
func defApplyV2(ctx context.Context, c common.Args, io util.IOStreams, namespace, path string, dryRun bool) error {
	srcs, err := v2Sources(path)
	if err != nil {
		return err
	}
	names := make([]string, 0, len(srcs))
	for n := range srcs {
		names = append(names, n)
	}
	sort.Strings(names)
	compile := func(s string) (cue.Value, error) {
		return providers.DefaultCompiler.Get().CompileStringWithOptions(ctx, s, cuex.DisableResolveProviderFunctions{})
	}
	for _, name := range names {
		spec, _, err := structured.Read(srcs[name], compile)
		if err != nil {
			return err
		}
		labels, annotations, err := structured.Metadata(spec)
		if err != nil {
			return err
		}
		d := &v2alpha1.Definition{
			TypeMeta:   metav1.TypeMeta{APIVersion: v2alpha1.SchemeGroupVersion.String(), Kind: v2alpha1.DefinitionKind},
			ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: namespace, Labels: labels, Annotations: annotations},
			Spec:       *spec,
		}
		if dryRun {
			bs, err := yaml.Marshal(d)
			if err != nil {
				return err
			}
			io.Infonln("---\n" + string(bs))
			continue
		}
		cli, err := c.GetClient()
		if err != nil {
			return err
		}
		existing := &v2alpha1.Definition{}
		err = cli.Get(ctx, ktypes.NamespacedName{Namespace: namespace, Name: name}, existing)
		switch {
		case kerrors.IsNotFound(err):
			if err := cli.Create(ctx, d); err != nil {
				return errors.Wrapf(err, "create definition %s", name)
			}
			io.Infonln(fmt.Sprintf("Definition %s/%s created", namespace, name))
		case err != nil:
			return err
		default:
			existing.Spec = d.Spec
			for k, v := range d.Labels {
				metav1.SetMetaDataLabel(&existing.ObjectMeta, k, v)
			}
			for k, v := range d.Annotations {
				metav1.SetMetaDataAnnotation(&existing.ObjectMeta, k, v)
			}
			if err := cli.Update(ctx, existing); err != nil {
				return errors.Wrapf(err, "update definition %s", name)
			}
			io.Infonln(fmt.Sprintf("Definition %s/%s updated", namespace, name))
		}
	}
	return nil
}
