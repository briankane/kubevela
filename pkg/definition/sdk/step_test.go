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
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/kubevela/pkg/cue/cuex"
	"github.com/kubevela/pkg/util/singleton"
	"github.com/stretchr/testify/require"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/pkg/definition/cuetest"
	"github.com/oam-dev/kubevela/pkg/definition/sdk"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
)

func TestMain(m *testing.M) {
	cuex.EnableExternalPackageForDefaultCompiler = false
	singleton.KubeClient.Set(fake.NewClientBuilder().Build())
	code := m.Run()
	// The step tests' API server and etcd outlive this process unless stopped.
	_ = cuetest.StopExecCluster()
	os.Exit(code)
}

// typescript is node and the TypeScript compiler: TSC, or the first
// node_modules/typescript found above the working directory.
func typescript(t *testing.T) (node, tsc string) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node")
	}
	if tsc = os.Getenv("TSC"); tsc != "" {
		return node, tsc
	}
	dir, _ := os.Getwd()
	for ; dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
		for _, c := range []string{"node_modules/typescript/bin/tsc", "vela-vscode/node_modules/typescript/bin/tsc"} {
			if _, err := os.Stat(filepath.Join(dir, c)); err == nil {
				return node, filepath.Join(dir, c)
			}
		}
	}
	t.Skip("no TypeScript compiler (set TSC)")
	return "", ""
}

// A workflow step written in typed TypeScript, with no CUE, passes the shipped
// step's own tests against a cluster; the mistakes its types exist to catch
// do not compile.
func TestTypedWorkflowStep(t *testing.T) {
	node, tsc := typescript(t)
	args := []string{tsc, "--strict", "--target", "es2020", "--module", "commonjs"}

	bs, err := exec.Command(node, append(args, "--noEmit", "testdata/step-mistakes.ts")...).CombinedOutput()
	require.NoError(t, err, "a mistake compiled:\n%s", bs)

	out := t.TempDir()
	bs, err = exec.Command(node, append(args, "--outDir", out, "testdata/apply-deployment.ts")...).CombinedOutput()
	require.NoError(t, err, string(bs))
	var js string
	require.NoError(t, filepath.WalkDir(out, func(p string, _ fs.DirEntry, _ error) error {
		if filepath.Base(p) == "apply-deployment.js" {
			js = p
		}
		return nil
	}))
	doc, err := exec.Command(node, js).Output()
	require.NoError(t, err)
	src, err := structured.FromJSON(doc)
	require.NoError(t, err)

	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "apply-deployment.cue"), []byte(src), 0o600))
	shipped, err := os.ReadFile("../../../vela-templates/definitions/internal/workflowstep/apply-deployment_test.cue")
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "apply-deployment_test.cue"), shipped, 0o600))
	suites, err := cuetest.Load(dir)
	require.NoError(t, err)
	ran := 0
	for _, s := range suites {
		require.NoError(t, s.Err)
		for i, o := range s.Evaluate(s.Cases, cuetest.RunOptions{}) {
			require.Emptyf(t, o.Failures, "%s", s.Cases[i].Name)
		}
		ran += len(s.Cases)
	}
	require.Positive(t, ran)
	t.Logf("%d shipped cases pass", ran)
}

// deployParams are apply-deployment's parameters, typed.
type deployParams struct {
	Image       sdk.Param[string]
	Replicas    sdk.Param[int]
	Cluster     sdk.Param[string]
	Environment sdk.Param[string]
	Cmd         sdk.Param[[]string]
}

// placement is where apply-deployment applies: the namespace and cluster of
// the project's environment p names, or the step's namespace and the
// cluster given. What reads the environment sits in a branch taken only once
// it is set, as in the shipped step's _place: CUE's && evaluates both sides.
func placement(p *deployParams, ctx sdk.WorkflowstepTemplateContextRef) (namespace, cluster sdk.Dyn) {
	env, given := p.Environment.Ref(), p.Cluster.Ref()
	environments := ctx.Project().Environments()
	at := sdk.FirstOf(
		sdk.OnlyIf(sdk.At(environments, env).IsSet(), sdk.At(environments, env)),
		sdk.Fail(sdk.Fmt("the project has no environment %v", env)),
	)
	clusters := at.Get("clusters")
	inEnv := sdk.FirstOf(
		sdk.OnlyIf(sdk.And(given.Eq(sdk.V("")), sdk.Eq(sdk.Len(clusters), 1)), sdk.At(clusters, 0)),
		sdk.OnlyIf(given.Eq(sdk.V("")), sdk.Fail(sdk.Fmt("environment %v is on several clusters: set cluster", env))),
		sdk.OnlyIf(sdk.Lists.Contains(clusters, given), given),
		sdk.Fail(sdk.Fmt("environment %v is not on cluster %v", env, given)),
	)
	namespace = sdk.FirstOf(sdk.OnlyIf(env.IsUnset(), ctx.Namespace()), sdk.OnlyIf(env.IsSet(), at.Get("namespace")))
	cluster = sdk.FirstOf(sdk.OnlyIf(env.IsUnset(), given), sdk.OnlyIf(env.IsSet(), inEnv))
	return namespace, cluster
}

// goApplyDeployment is the shipped apply-deployment step in typed Go: no
// CUE. Its tasks are the generated provider actions, and the wait reads the
// apply's result as a typed Deployment.
func goApplyDeployment(name string) ([]byte, error) {
	p := &deployParams{
		Image:       sdk.String(),
		Replicas:    sdk.Int().Default(1),
		Cluster:     sdk.String().Default(""),
		Environment: sdk.String().Describe("The project's environment to use, in place of a namespace").Optional(),
		Cmd:         sdk.ListOf(sdk.String()).Optional(),
	}
	return sdk.PublishStep(sdk.StepDef[deployParams]{
		Name:        name,
		Description: "Apply deployment with specified image and cmd.",
		Category:    "Resource Management",
		Idempotent:  true,
		Params:      p,
		Run: func(p *deployParams, ctx sdk.WorkflowstepTemplateContextRef, run *sdk.Run) {
			labels := sdk.Map[string]{"workflow.oam.dev/step-name": sdk.Fmt("%v-%v", ctx.Name(), ctx.StepName())}
			namespace, cluster := placement(p, ctx)
			out := sdk.KubeApplyReturnsAt(sdk.Task(run, "output", sdk.KubeApply, sdk.KubeApplyParams{
				Cluster: sdk.As[string](cluster),
				// The typed Deployment placed where the action takes any resource.
				Value: sdk.As[map[string]any](sdk.Deployment{
					ApiVersion: sdk.V("apps/v1"),
					Kind:       sdk.V("Deployment"),
					Metadata:   sdk.ObjectMeta{Name: ctx.StepName(), Namespace: sdk.As[string](namespace)},
					Spec: sdk.DeploymentSpec{
						Selector: sdk.LabelSelector{MatchLabels: labels},
						Replicas: p.Replicas.Ref(),
						Template: sdk.PodTemplateSpec{
							Metadata: sdk.ObjectMeta{Labels: labels},
							Spec: sdk.PodSpec{Containers: sdk.List[sdk.Container]{sdk.Container{
								Name:    ctx.StepName(),
								Image:   p.Image.Ref(),
								Command: p.Cmd.Ref(),
							}}},
						},
					},
				}),
			}))
			// Kubernetes omits readyReplicas while it is zero.
			ready := sdk.DeploymentAt(sdk.Cast[sdk.Deployment](out.Value())).Status().ReadyReplicas().Default(sdk.V(0))
			sdk.Task(run, "wait", sdk.BuiltinConditionalWait, sdk.BuiltinConditionalWaitParams{Continue: ready.Eq(p.Replicas.Ref())})
		},
	})
}

// The shipped step in typed Go passes the shipped step's tests against a
// cluster. DUMP=<dir> also writes its document, to apply elsewhere.
func TestTypedGoWorkflowStep(t *testing.T) {
	doc, err := goApplyDeployment("apply-deployment")
	require.NoError(t, err)
	if d := os.Getenv("DUMP"); d != "" {
		other, err := goApplyDeployment("apply-deployment-go")
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(filepath.Join(d, "apply-deployment-go.json"), other, 0o600))
	}
	src, err := structured.FromJSON(doc)
	require.NoError(t, err)
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "apply-deployment.cue"), []byte(src), 0o600))
	shipped, err := os.ReadFile("../../../vela-templates/definitions/internal/workflowstep/apply-deployment_test.cue")
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "apply-deployment_test.cue"), shipped, 0o600))
	suites, err := cuetest.Load(dir)
	require.NoError(t, err)
	ran := 0
	for _, s := range suites {
		require.NoError(t, s.Err)
		for i, o := range s.Evaluate(s.Cases, cuetest.RunOptions{}) {
			require.Emptyf(t, o.Failures, "%s", s.Cases[i].Name)
		}
		ran += len(s.Cases)
	}
	require.Positive(t, ran)
	t.Logf("%d shipped cases pass", ran)
}

// Each program in testdata/go-mistakes is a mistake the types catch: it must
// not compile, for the reason its first line gives.
func TestGoMistakes(t *testing.T) {
	want := map[string]string{
		"count-as-image":        "cannot use p.Replicas.Ref()",
		"step-has-no-component": "has no field or method ComponentName",
		"ready-replica":         "has no field or method ReadyReplica",
		"count-as-continue":     "cannot use p.Replicas.Ref()",
		"default-of-wrong-type": `cannot use "8080"`,
		"patch-on-component":    "unknown field Patch",
	}
	for dir, msg := range want {
		t.Run(dir, func(t *testing.T) {
			out, err := exec.Command("go", "build", "-o", os.DevNull, "./testdata/go-mistakes/"+dir).CombinedOutput()
			require.Error(t, err, "compiled")
			require.Contains(t, string(out), msg)
		})
	}
}

// The shipped step in typed Python passes the shipped step's tests against a
// cluster.
func TestTypedPythonWorkflowStep(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("no python3")
	}
	cmd := exec.Command(python, "examples/apply_deployment.py")
	cmd.Dir = "python"
	cmd.Env = append(os.Environ(), "PYTHONPATH=.")
	doc, err := cmd.Output()
	require.NoError(t, err)
	src, err := structured.FromJSON(doc)
	require.NoError(t, err)
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "apply-deployment.cue"), []byte(src), 0o600))
	shipped, err := os.ReadFile("../../../vela-templates/definitions/internal/workflowstep/apply-deployment_test.cue")
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "apply-deployment_test.cue"), shipped, 0o600))
	suites, err := cuetest.Load(dir)
	require.NoError(t, err)
	ran := 0
	for _, s := range suites {
		require.NoError(t, s.Err)
		for i, o := range s.Evaluate(s.Cases, cuetest.RunOptions{}) {
			require.Emptyf(t, o.Failures, "%s", s.Cases[i].Name)
		}
		ran += len(s.Cases)
	}
	require.Positive(t, ran)
	t.Logf("%d shipped cases pass", ran)
}

// The Python SDK and its examples type-check strictly, and every mistake in
// examples/mistakes.py is an error: --strict warns of an unused ignore.
// MYPY names a mypy.
func TestPythonTypes(t *testing.T) {
	mypy := os.Getenv("MYPY")
	if mypy == "" {
		t.Skip("set MYPY to a mypy to check the Python SDK's types")
	}
	cmd := exec.Command(mypy, "--strict", "--python-version", "3.9", "vela_definitions", "examples")
	cmd.Dir = "python"
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
}
