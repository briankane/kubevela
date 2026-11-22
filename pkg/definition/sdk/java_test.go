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

package sdk_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/pkg/definition/structured"
)

// A definition written in Java against the Kotlin SDK publishes the document
// a Kotlin one does.
func TestJavaDefinition(t *testing.T) {
	kotlinc, err := exec.LookPath("kotlinc")
	if err != nil {
		t.Skip("no kotlinc")
	}
	bin := "javac"
	java := "java"
	if home := os.Getenv("JAVA_HOME"); home != "" {
		bin, java = filepath.Join(home, "bin", "javac"), filepath.Join(home, "bin", "java")
	}
	// The standard library kotlinc ships, which every Kotlin library needs.
	real, err := filepath.EvalSymlinks(kotlinc)
	require.NoError(t, err)
	stdlib := filepath.Join(filepath.Dir(real), "..", "lib", "kotlin-stdlib.jar")
	if _, err := os.Stat(stdlib); err != nil {
		stdlib = filepath.Join(filepath.Dir(real), "..", "libexec", "lib", "kotlin-stdlib.jar")
	}
	dir := t.TempDir()
	jar := filepath.Join(dir, "vela.jar")
	out, err := exec.Command(kotlinc, "kotlin/src/io/kubevela/definitions/Define.kt", "-nowarn", "-d", jar).CombinedOutput()
	require.NoError(t, err, string(out))
	cp := jar + string(os.PathListSeparator) + stdlib
	out, err = exec.Command(bin, "-cp", cp, "-d", dir, "testdata/java/Scaler.java").CombinedOutput()
	require.NoError(t, err, string(out))
	doc, err := exec.Command(java, "-cp", cp+string(os.PathListSeparator)+dir, "Scaler").Output()
	require.NoError(t, err)
	src, err := structured.FromJSON(doc)
	require.NoError(t, err, string(doc))
	for _, want := range []string{`"scaler": definition.#Trait & {`, "replicas: params.replicas.value", "if (params.mode.value != _|_)", "owner: context.appName"} {
		require.Contains(t, src, want)
	}
}
