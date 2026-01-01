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
	"slices"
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
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/tenancy"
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
		newAccessShareCommand(f, streams), newAccessUnshareCommand(f, streams), newAccessSharedCommand(f, streams), newAccessPrivateCommand(f, streams),
		newAccessOffersCommand(f, streams), newAccessOfferCommand(f, streams, "offer"), newAccessOfferCommand(f, streams, "withdraw"), newAccessAssumableCommand(streams))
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
		Use:   "assume [<project>/<role>]",
		Short: "Open a session holding a role. In a terminal, name none and pick one.",
		Example: `  vela access assume payments-api/developer --for 1h --reason "INC-42"
  vela access assume payments-api/developer --exemption --reason "INC-42, second rollback today"`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			role := ""
			if len(args) > 0 {
				role = args[0]
			} else {
				var err error
				if role, err = pickRole(cmd.Context(), NewUI(streams), sf.baseContext); err != nil {
					return err
				}
			}
			cached, err := assumeRole(cmd.Context(), role, sf)
			var pending *assume.Pending
			if errors.As(err, &pending) {
				streams.Infof("Session %s/%s is waiting: %s. Run this again once it is approved; vela access end %s withdraws it.\n",
					pending.Namespace, pending.Session, pending.Message, role)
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

// roleView is a role somebody may assume.
type roleView struct {
	Role            string     `json:"role"`
	Longest         string     `json:"longest"`
	RequireReason   bool       `json:"requireReason"`
	RequireApproval bool       `json:"requireApproval"`
	OpenUntil       *time.Time `json:"openUntil,omitempty"`
}

// assumableRoles are the roles somebody may assume, named as vela access assume takes them, and the sessions open here.
func assumableRoles(ctx context.Context, h *assume.Hub, in string) ([]roleView, error) {
	list, err := h.Assumable(ctx, "")
	if err != nil {
		return nil, err
	}
	out := []roleView{}
	for _, c := range list {
		ref := c.String()
		// A Tenant's own is named by the Tenant, unless a project's namespace has that name and a role of this one.
		if t, ok := strings.CutPrefix(c.Namespace, tenancy.TenantNamespacePrefix); ok &&
			!slices.ContainsFunc(list, func(x assume.Candidate) bool { return x.Role == assume.Role{Namespace: t, Name: c.Name} }) {
			ref = t + "/" + c.Name
		}
		if in != "" && c.Namespace != in && c.Namespace != tenancy.TenantNamespace(in) {
			continue
		}
		v := roleView{Role: ref, Longest: short(c.MaxDuration), RequireReason: c.RequireReason, RequireApproval: c.RequireApproval}
		kept, err := h.Kept.Get(c.Namespace, c.Name)
		if err != nil {
			return nil, err
		}
		if kept != nil && kept.Token != "" && time.Now().Before(kept.ExpiresAt) {
			v.OpenUntil = &kept.ExpiresAt
		}
		out = append(out, v)
	}
	return out, nil
}

func (v roleView) needs() string {
	var out []string
	if v.RequireReason {
		out = append(out, "a reason")
	}
	if v.RequireApproval {
		out = append(out, "an approval")
	}
	return strings.Join(out, ", ")
}

func pickRole(ctx context.Context, u *ui.UI, contextName string) (string, error) {
	const usage = "vela access assume <project>/<role>"
	if !u.Interactive() {
		return u.Pick(ctx, "role", usage, nil)
	}
	h, err := openHub(ctx, contextName)
	if err != nil {
		return "", err
	}
	list, err := assumableRoles(ctx, h, "")
	if err != nil {
		return "", err
	}
	if len(list) == 0 {
		return "", errors.New("there is no role you may assume")
	}
	of := make([]ui.Option, len(list))
	for i, r := range list {
		of[i] = ui.Option{Value: r.Role, Note: "up to " + r.Longest}
		if needs := r.needs(); needs != "" {
			of[i].Note += ", needs " + needs
		}
	}
	return u.Pick(ctx, "role", usage, of)
}

func newAccessAssumableCommand(streams util.IOStreams) *cobra.Command {
	var format, baseContext string
	cmd := &cobra.Command{
		Use: "assumable [<project>]", Args: cobra.MaximumNArgs(1),
		Short: "Show the roles you may assume, what a session in each takes, and those you have open.",
		Example: "  vela access assumable\n" +
			"  vela access assumable payments-api    # a project, by its namespace, or a Tenant",
		RunE: func(cmd *cobra.Command, args []string) error {
			in := ""
			if len(args) > 0 {
				in = args[0]
			}
			h, err := openHub(cmd.Context(), baseContext)
			if err != nil {
				return err
			}
			all, err := assumableRoles(cmd.Context(), h, in)
			if err != nil {
				return err
			}
			table := ui.Table{Columns: []string{"ROLE", "UP TO", "NEEDS", "OPEN UNTIL"}, Empty: "There is no role you may assume."}
			for _, v := range all {
				until := ""
				if v.OpenUntil != nil {
					until = v.OpenUntil.Local().Format(time.Kitchen) //nolint:gosmopolitan // the clock of whoever reads it
				}
				table.Rows = append(table.Rows, []string{v.Role, v.Longest, v.needs(), until})
			}
			return NewUI(streams).Print(format, all, table)
		},
	}
	cmd.Flags().StringVar(&baseContext, "base-context", "", "The kubeconfig context to ask as; the current one when empty.")
	addOutputFlag(cmd, &format)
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

// endSession marks a session ended in the caller's name; admission lets its requester, its role's approvers
// and the tenant admins do so.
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
