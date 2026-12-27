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
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"
	authnv1 "k8s.io/api/authentication/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/client-go/tools/clientcmd"
	clientcmdapi "k8s.io/client-go/tools/clientcmd/api"
	"k8s.io/kubectl/pkg/util/i18n"
	"sigs.k8s.io/controller-runtime/pkg/client"

	accessv1alpha1 "github.com/oam-dev/kubevela/apis/access.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/access/assume"
	"github.com/oam-dev/kubevela/pkg/access/sessions"
	velacmd "github.com/oam-dev/kubevela/pkg/cmd"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

// AccessCommandGroup is vela access: assumed roles (KEP-2.37).
func AccessCommandGroup(f velacmd.Factory, order string, streams util.IOStreams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "access",
		Short: i18n.T("Assume a role for a session, and say what Tenants and projects may use."),
		Annotations: map[string]string{
			types.TagCommandType:  types.TypePlatform,
			types.TagCommandOrder: order,
		},
	}
	cmd.AddCommand(newAccessAssumeCommand(streams), newAccessTokenCommand(streams), newAccessKubeconfigCommand(streams), newAccessEndCommand(streams),
		newAccessRequestsCommand(f, streams), newAccessDecideCommand(f, streams, accessv1alpha1.DecisionApprove), newAccessDecideCommand(f, streams, accessv1alpha1.DecisionDeny),
		newAccessCanICommand(f, streams), newAccessWhyCommand(f, streams), newAccessListCommand(f, streams), newAccessRolesCommand(f, streams),
		newAccessSessionsCommand(f, streams), newAccessMigrateCommand(f, streams), newAccessRenameCommand(f, streams),
		newAccessGrantCommand(f, streams), newAccessRevokeCommand(f, streams), newAccessGrantableCommand(f, streams),
		newAccessShareCommand(f, streams), newAccessUnshareCommand(f, streams), newAccessSharedCommand(f, streams), newAccessPrivateCommand(f, streams))
	return cmd
}

type sessionFlags struct {
	duration    time.Duration
	reason      string
	baseContext string
	wait        time.Duration
	exemption   bool
}

func (s *sessionFlags) add(cmd *cobra.Command) {
	cmd.Flags().DurationVar(&s.duration, "for", 0, "How long the session lasts, at least 10m; 30m when unset, or the role's longest if that is shorter.")
	cmd.Flags().StringVar(&s.reason, "reason", "", "Why you need the role; some roles require one.")
	cmd.Flags().StringVar(&s.baseContext, "base-context", "", "The kubeconfig context to ask for the session as; the current one when empty.")
	cmd.Flags().DurationVar(&s.wait, "wait", 30*time.Second, "How long to wait for the session to open; one waiting for approval is kept, and assume again picks it up.")
	cmd.Flags().BoolVar(&s.exemption, "exemption", false, "Ask to pass the role's session limits: someone above the role must approve, and --reason is required.")
}

func newAccessAssumeCommand(streams util.IOStreams) *cobra.Command {
	var sf sessionFlags
	var printToken bool
	cmd := &cobra.Command{
		Use:   "assume <project>/<role>",
		Short: "Open a session holding a role.",
		Example: `  vela access assume payments-api/developer --for 1h --reason "INC-42"
  vela access assume payments-api/developer --exemption --reason "INC-42, second rollback today"`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cached, err := assumeRole(cmd.Context(), args[0], sf)
			var pending *assume.Pending
			if errors.As(err, &pending) {
				streams.Infof("Session %s/%s is waiting: %s. Run this again once it is approved; vela access end %s withdraws it.\n",
					pending.Namespace, pending.Session, pending.Message, args[0])
				return nil
			}
			if err != nil {
				return err
			}
			if printToken {
				streams.Info(cached.Token)
				return nil
			}
			streams.Infof("Session %s/%s open as %s until %s.\n", cached.Namespace, cached.Session, sessions.RoleAccount(cached.Role), cached.ExpiresAt.Local().Format(time.Kitchen)) //nolint:gosmopolitan // the clock of whoever reads it
			return nil
		},
	}
	sf.add(cmd)
	cmd.Flags().BoolVar(&printToken, "print-token", false, "Print the token instead of a summary.")
	return cmd
}

func newAccessTokenCommand(streams util.IOStreams) *cobra.Command {
	var sf sessionFlags
	var role string
	cmd := &cobra.Command{
		Use:    "token",
		Short:  "Print an ExecCredential for a role, opening or reusing a session: the kubeconfig exec plugin.",
		Hidden: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			cached, err := reuse(cmd.Context(), role, sf)
			if err == nil && cached == nil {
				cached, err = assumeRole(cmd.Context(), role, sf)
			}
			if err != nil {
				return err
			}
			cred := map[string]interface{}{"apiVersion": "client.authentication.k8s.io/v1", "kind": "ExecCredential",
				"status": map[string]interface{}{"token": cached.Token, "expirationTimestamp": cached.ExpiresAt.UTC().Format(time.RFC3339)}}
			b, _ := json.Marshal(cred)
			streams.Info(string(b))
			return nil
		},
	}
	sf.add(cmd)
	cmd.Flags().StringVar(&role, "role", "", "The role, <project>/<role>.")
	_ = cmd.MarkFlagRequired("role")
	return cmd
}

func newAccessKubeconfigCommand(streams util.IOStreams) *cobra.Command {
	var sf sessionFlags
	var role string
	cmd := &cobra.Command{
		Use:     "kubeconfig",
		Short:   "Print a kubeconfig whose user assumes a role, opening and refreshing sessions as kubectl needs them.",
		Example: `  vela access kubeconfig --role payments-api/developer > dev.kubeconfig`,
		RunE: func(cmd *cobra.Command, args []string) error {
			raw, err := clientcmd.NewDefaultClientConfigLoadingRules().Load()
			if err != nil {
				return err
			}
			ctxName := sf.baseContext
			if ctxName == "" {
				ctxName = raw.CurrentContext
			}
			base, ok := raw.Contexts[ctxName]
			if !ok {
				return fmt.Errorf("no kubeconfig context %q", ctxName)
			}
			ns, r, err := splitRole(role)
			if err != nil {
				return err
			}
			self, _ := os.Executable()
			execArgs := []string{"access", "token", "--role", role, "--base-context", ctxName, "--for", sf.duration.String()}
			if sf.reason != "" {
				execArgs = append(execArgs, "--reason", sf.reason)
			}
			name := ns + "-" + r
			out := clientcmdapi.NewConfig()
			out.Clusters[ctxName] = raw.Clusters[base.Cluster]
			out.AuthInfos[name] = &clientcmdapi.AuthInfo{Exec: &clientcmdapi.ExecConfig{APIVersion: "client.authentication.k8s.io/v1",
				Command: self, Args: execArgs, InteractiveMode: clientcmdapi.NeverExecInteractiveMode,
				Env: []clientcmdapi.ExecEnvVar{{Name: "KUBECONFIG", Value: kubeconfigPaths()}}}}
			out.Contexts[name] = &clientcmdapi.Context{Cluster: ctxName, AuthInfo: name, Namespace: ns}
			out.CurrentContext = name
			b, err := clientcmd.Write(*out)
			if err != nil {
				return err
			}
			streams.Info(string(b))
			return nil
		},
	}
	sf.add(cmd)
	cmd.Flags().StringVar(&role, "role", "", "The role, <project>/<role>.")
	_ = cmd.MarkFlagRequired("role")
	return cmd
}

func newAccessEndCommand(streams util.IOStreams) *cobra.Command {
	var baseContext string
	cmd := &cobra.Command{
		Use:   "end <project>/<role>",
		Short: "End your session for a role, or withdraw one waiting for approval: its token stops working within seconds.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ns, r, err := splitRole(args[0])
			if err != nil {
				return err
			}
			h, err := openHub(cmd.Context(), baseContext)
			if err != nil {
				return err
			}
			cached, err := h.Kept.Get(ns, r)
			if err != nil {
				return err
			}
			if cached == nil {
				return fmt.Errorf("no session for %s on this machine that %s opened on %s", args[0], h.Who.Username, h.Server)
			}
			said := "ended"
			if err := endSession(cmd.Context(), h.Client, cached.Namespace, cached.Session); apierrors.IsNotFound(err) {
				said = "is no longer on the hub"
			} else if err != nil {
				return err
			}
			if err := h.Kept.Drop(ns, r); err != nil {
				return err
			}
			streams.Infof("Session %s/%s %s.\n", cached.Namespace, cached.Session, said)
			return nil
		},
	}
	cmd.Flags().StringVar(&baseContext, "base-context", "", "The kubeconfig context the session was opened as.")
	return cmd
}

// endSession marks a session ended in the caller's name; admission lets its requester or the tenant admins do so.
func endSession(ctx context.Context, c client.Client, ns, name string) error {
	who := &authnv1.SelfSubjectReview{}
	if err := c.Create(ctx, who); err != nil {
		return fmt.Errorf("asking the API server who you are: %w", err)
	}
	var s accessv1alpha1.AccessSession
	if err := c.Get(ctx, client.ObjectKey{Namespace: ns, Name: name}, &s); err != nil {
		return err
	}
	patch := client.MergeFrom(s.DeepCopy())
	if s.Annotations == nil {
		s.Annotations = map[string]string{}
	}
	s.Annotations[accessv1alpha1.AnnotationEnd] = who.Status.UserInfo.Username
	return c.Patch(ctx, &s, patch)
}

func splitRole(role string) (string, string, error) {
	ns, r, ok := strings.Cut(role, "/")
	if !ok || ns == "" || r == "" {
		return "", "", fmt.Errorf("a role is <project>/<role>, not %q", role)
	}
	return ns, r, nil
}

func kubeconfigPaths() string {
	if v := os.Getenv("KUBECONFIG"); v != "" {
		return v
	}
	return clientcmd.RecommendedHomeFile
}

// openHub is the hub as a kubeconfig context reaches it, with the sessions its user keeps here.
func openHub(ctx context.Context, contextName string) (*assume.Hub, error) {
	cfg, err := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(clientcmd.NewDefaultClientConfigLoadingRules(),
		&clientcmd.ConfigOverrides{CurrentContext: contextName}).ClientConfig()
	if err != nil {
		return nil, err
	}
	root, err := sessionsDir()
	if err != nil {
		return nil, err
	}
	return assume.New(cfg, root).Hub(ctx)
}

func sessionsDir() (string, error) {
	home, err := os.UserHomeDir()
	return filepath.Join(home, ".vela", "sessions"), err
}

// reuse is the session kept for the role while it is open with a minute left, or nil.
func reuse(ctx context.Context, role string, sf sessionFlags) (*assume.Saved, error) {
	h, r, err := roleOn(ctx, role, sf.baseContext)
	if err != nil {
		return nil, err
	}
	return h.Reuse(ctx, r)
}

func assumeRole(ctx context.Context, role string, sf sessionFlags) (*assume.Saved, error) {
	h, r, err := roleOn(ctx, role, sf.baseContext)
	if err != nil {
		return nil, err
	}
	return h.Assume(ctx, r, assume.Ask{Reason: sf.reason, For: sf.duration, Exemption: sf.exemption, Wait: sf.wait})
}

func roleOn(ctx context.Context, role, contextName string) (*assume.Hub, assume.Role, error) {
	ns, name, err := splitRole(role)
	if err != nil {
		return nil, assume.Role{}, err
	}
	h, err := openHub(ctx, contextName)
	return h, assume.Role{Namespace: ns, Name: name}, err
}
