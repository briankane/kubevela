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
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	clientcmdapi "k8s.io/client-go/tools/clientcmd/api"
	"k8s.io/kubectl/pkg/util/i18n"
	"sigs.k8s.io/controller-runtime/pkg/client"

	accessv1alpha1 "github.com/oam-dev/kubevela/apis/access.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/access/assume"
	"github.com/oam-dev/kubevela/pkg/access/sessions"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

// AccessCommandGroup is vela access: assumed roles (KEP-2.37).
func AccessCommandGroup(f clientFactory, order string, streams util.IOStreams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "access",
		Short: i18n.T("Assume a project role for a session."),
		Annotations: map[string]string{
			types.TagCommandType:  types.TypePlatform,
			types.TagCommandOrder: order,
		},
	}
	cmd.AddCommand(newAccessAssumeCommand(streams), newAccessTokenCommand(streams), newAccessKubeconfigCommand(streams), newAccessEndCommand(streams),
		newAccessRequestsCommand(f, streams), newAccessDecideCommand(f, streams, accessv1alpha1.DecisionApprove), newAccessDecideCommand(f, streams, accessv1alpha1.DecisionDeny),
		newAccessCanICommand(f, streams), newAccessWhyCommand(f, streams), newAccessListCommand(f, streams), newAccessRolesCommand(f, streams),
		newAccessSessionsCommand(f, streams), newAccessMigrateCommand(f, streams), newAccessRenameCommand(f, streams))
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

// defaultSession is a session's length when --for is unset and the role allows it.
const defaultSession = 30 * time.Minute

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
			var pending *errPending
			if errors.As(err, &pending) {
				streams.Infof("Session %s/%s is waiting: %s. Run this again once it is approved; vela access end %s withdraws it.\n",
					pending.namespace, pending.session, pending.message, args[0])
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
			cached, err := h.kept.Get(ns, r)
			if err != nil {
				return err
			}
			if cached == nil {
				return fmt.Errorf("no session for %s on this machine that %s opened on %s", args[0], h.who.Username, h.server)
			}
			said := "ended"
			if err := endSession(cmd.Context(), h.Client, cached.Namespace, cached.Session); apierrors.IsNotFound(err) {
				said = "is no longer on the hub"
			} else if err != nil {
				return err
			}
			if err := h.kept.Drop(ns, r); err != nil {
				return err
			}
			streams.Infof("Session %s/%s %s.\n", cached.Namespace, cached.Session, said)
			return nil
		},
	}
	cmd.Flags().StringVar(&baseContext, "base-context", "", "The kubeconfig context the session was opened as.")
	return cmd
}

// errPending is a session still waiting for approval.
type errPending struct{ namespace, session, message string }

func (e *errPending) Error() string {
	return fmt.Sprintf("session %s/%s is waiting: %s", e.namespace, e.session, e.message)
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

// accessHub is a hub as one kubeconfig context reaches it, with the sessions its user keeps here.
type accessHub struct {
	client.Client
	server string
	who    authnv1.UserInfo
	kept   *assume.Store
}

func openHub(ctx context.Context, contextName string) (*accessHub, error) {
	cfg, err := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(clientcmd.NewDefaultClientConfigLoadingRules(),
		&clientcmd.ConfigOverrides{CurrentContext: contextName}).ClientConfig()
	if err != nil {
		return nil, err
	}
	s := runtime.NewScheme()
	_ = clientgoscheme.AddToScheme(s)
	_ = accessv1alpha1.AddToScheme(s)
	c, err := client.New(rest.CopyConfig(cfg), client.Options{Scheme: s})
	if err != nil {
		return nil, err
	}
	who := &authnv1.SelfSubjectReview{}
	if err := c.Create(ctx, who); err != nil {
		return nil, fmt.Errorf("asking the API server who you are: %w", err)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	kept, err := assume.NewStore(filepath.Join(home, ".vela", "sessions"), cfg, who.Status.UserInfo.Username)
	if err != nil {
		return nil, err
	}
	return &accessHub{Client: c, server: cfg.Host, who: who.Status.UserInfo, kept: kept}, nil
}

// reuse is the session kept for the role while it is open with a minute left, or nil.
func reuse(ctx context.Context, role string, sf sessionFlags) (*assume.Saved, error) {
	ns, r, err := splitRole(role)
	if err != nil {
		return nil, err
	}
	h, err := openHub(ctx, sf.baseContext)
	if err != nil {
		return nil, err
	}
	cached, err := h.kept.Get(ns, r)
	if err != nil || cached == nil || time.Until(cached.ExpiresAt) < time.Minute {
		return nil, err
	}
	var s accessv1alpha1.AccessSession
	if err := h.Get(ctx, client.ObjectKey{Namespace: cached.Namespace, Name: cached.Session}, &s); err != nil {
		if apierrors.IsNotFound(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("checking that session %s/%s is still open: %w", cached.Namespace, cached.Session, err)
	}
	if s.Status.Phase != accessv1alpha1.SessionOpen {
		return nil, nil
	}
	return cached, nil
}

func assumeRole(ctx context.Context, role string, sf sessionFlags) (*assume.Saved, error) {
	ns, r, err := splitRole(role)
	if err != nil {
		return nil, err
	}
	h, err := openHub(ctx, sf.baseContext)
	if err != nil {
		return nil, err
	}
	// A session asked for earlier and kept waiting for approval is picked up rather than asked for again.
	cached, err := h.kept.Get(ns, r)
	if err != nil {
		return nil, err
	}
	if cached != nil && cached.Token == "" && len(cached.Private) == 32 {
		s := &accessv1alpha1.AccessSession{}
		err := h.Get(ctx, client.ObjectKey{Namespace: cached.Namespace, Name: cached.Session}, s)
		if err == nil {
			var priv [32]byte
			copy(priv[:], cached.Private)
			return h.settle(ctx, s, cached.PublicKey, &priv, sf.wait)
		}
		if !apierrors.IsNotFound(err) {
			return nil, fmt.Errorf("reading session %s/%s, which was waiting for approval: %w", cached.Namespace, cached.Session, err)
		}
	}
	// The session records the requester as the API server sees them; admission refuses anything else.
	pub, priv, err := sessions.NewKey()
	if err != nil {
		return nil, err
	}
	d := sf.duration
	if d == 0 {
		d = defaultSession
		ar := &accessv1alpha1.AccessRole{}
		if err := h.Get(ctx, client.ObjectKey{Namespace: ns, Name: r}, ar); err == nil && ar.Spec.MaxDuration.Duration > 0 && ar.Spec.MaxDuration.Duration < d {
			d = ar.Spec.MaxDuration.Duration
		}
	}
	s := &accessv1alpha1.AccessSession{ObjectMeta: metav1.ObjectMeta{Namespace: ns, GenerateName: r + "-",
		Annotations: sessions.Requester(h.who)},
		Spec: accessv1alpha1.AccessSessionSpec{Role: r, Duration: metav1.Duration{Duration: d}, Reason: sf.reason,
			Exemption: sf.exemption, PublicKey: pub}}
	if err := h.Create(ctx, s); err != nil {
		if apierrors.IsForbidden(err) || apierrors.IsInvalid(err) {
			return nil, fmt.Errorf("the hub refused the session: %w", err)
		}
		return nil, err
	}
	return h.settle(ctx, s, pub, priv, sf.wait)
}

// settle waits for a session to open and caches its token; one still waiting for approval is cached with its key.
func (h *accessHub) settle(ctx context.Context, s *accessv1alpha1.AccessSession, pub string, priv *[32]byte, wait time.Duration) (*assume.Saved, error) {
	deadline := time.Now().Add(wait)
	for s.Status.Phase == "" || s.Status.Phase == accessv1alpha1.SessionPending && time.Now().Before(deadline) {
		if s.Status.Phase == "" && time.Now().After(deadline) {
			return nil, fmt.Errorf("session %s/%s did not open within %s", s.Namespace, s.Name, wait)
		}
		time.Sleep(500 * time.Millisecond)
		if err := h.Get(ctx, client.ObjectKeyFromObject(s), s); err != nil {
			return nil, err
		}
	}
	switch s.Status.Phase {
	case accessv1alpha1.SessionPending:
		pending := &assume.Saved{Namespace: s.Namespace, Role: s.Spec.Role, Session: s.Name, PublicKey: pub, Private: priv[:]}
		if err := h.kept.Put(pending); err != nil {
			return nil, err
		}
		return nil, &errPending{namespace: s.Namespace, session: s.Name, message: s.Status.Message}
	case accessv1alpha1.SessionOpen:
	default:
		_ = h.kept.Drop(s.Namespace, s.Spec.Role)
		msg := fmt.Sprintf("session %s/%s is %s: %s", s.Namespace, s.Name, s.Status.Phase, s.Status.Message)
		if strings.HasSuffix(s.Status.Message, "the limit") {
			msg += "; ask for an exemption with --exemption --reason"
		}
		return nil, errors.New(msg)
	}
	tok, err := sessions.Open(pub, priv, s.Status.SealedToken)
	if err != nil {
		return nil, err
	}
	cached := &assume.Saved{Namespace: s.Namespace, Role: s.Spec.Role, Session: s.Name, Token: tok, ExpiresAt: s.Status.ExpiresAt.Time}
	return cached, h.kept.Put(cached)
}
