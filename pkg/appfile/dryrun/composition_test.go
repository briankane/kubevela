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

package dryrun

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"sigs.k8s.io/yaml"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

var _ = Describe("Dry run with a composition", func() {
	var app *v1beta1.Application

	BeforeEach(func() {
		b, err := os.ReadFile("./testdata/cd-mycomposition.yaml")
		Expect(err).Should(BeNil())
		def := &v1beta1.ComponentDefinition{}
		Expect(yaml.Unmarshal(b, def)).Should(BeNil())
		if err := k8sClient.Create(context.TODO(), def); err != nil {
			Expect(err.Error()).Should(ContainSubstring("already exists"))
		}
		app = &v1beta1.Application{}
		Expect(yaml.Unmarshal([]byte(readDataFromFile("./testdata/testing-dry-run-composition.yaml")), app)).Should(BeNil())
	})

	It("renders the other components and names the composition", func() {
		var buff bytes.Buffer
		Expect(dryrunOpt.ExecuteDryRunWithPolicies(context.TODO(), app, &buff)).Should(Succeed())
		Expect(buff.String()).Should(ContainSubstring("# Application(testing-app) -- Component(testing-dryrun)"))
		Expect(buff.String()).Should(ContainSubstring("kind: Deployment"))
		Expect(buff.String()).ShouldNot(ContainSubstring("Component(store)"))
		Expect(buff.String()).Should(ContainSubstring("# Application(testing-app) -- Composition(store)"))
	})

	It("hands the compositions to the hook once", func() {
		opt := *dryrunOpt
		var calls [][]string
		opt.Compositions = func(w io.Writer, a *v1beta1.Application, names []string) error {
			calls = append(calls, names)
			_, err := fmt.Fprintf(w, "# planned %s\n", a.Name)
			return err
		}
		var buff bytes.Buffer
		Expect(opt.ExecuteDryRunWithPolicies(context.TODO(), app, &buff)).Should(Succeed())
		Expect(calls).Should(Equal([][]string{{"store"}}))
		Expect(buff.String()).Should(ContainSubstring("# planned testing-app"))
		Expect(buff.String()).Should(ContainSubstring("kind: Deployment"))
	})
})
