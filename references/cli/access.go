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
		newAccessCanICommand(f, streams), newAccessWhyCommand(f, streams), newAccessListCommand(f, streams), newAccessRolesCommand(f, streams),
		newAccessSessionsCommand(f, streams), newAccessMigrateCommand(f, streams))
	return cmd
}

type sessionFlags struct {
	duration    time.Duration
	reason      string
	baseContext string
	wait        time.Duration
}

func (s *sessionFlags) add(cmd *cobra.Command) {
	cmd.Flags().DurationVar(&s.duration, "for", 30*time.Minute, "How long the session lasts, at least 10m.")
	cmd.Flags().StringVar(&s.reason, "reason", "", "Why you need the role; some roles require one.")
	cmd.Flags().StringVar(&s.baseContext, "base-context", "", "The kubeconfig context to ask for the session as; the current one when empty.")
	cmd.Flags().DurationVar(&s.wait, "wait", 30*time.Second, "How long to wait for the session to open.")
}

func newAccessAssumeCommand(streams util.IOStreams) *cobra.Command {
	var sf sessionFlags
	var printToken bool
	cmd := &cobra.Command{
		Use:     "assume <project>/<role>",
		Short:   "Open a session holding a role.",
		Example: `  vela access assume payments-api/developer --for 1h --reason "INC-42"`,
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cached, err := assume(cmd.Context(), args[0], sf)
			if err != nil {
				return err
			}
			if printToken {
				streams.Info(cached.Token)
				return nil
			}
			streams.Infof("Session %s/%s open as %s until %s.\n", cached.Namespace, cached.Session, sessions.RoleAccount(cached.Role), cached.ExpiresAt.Local().Format(time.Kitchen))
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
			if err != nil {
				cached, err = assume(cmd.Context(), role, sf)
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
		Short: "End your session for a role: its token stops working within seconds.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cached, err := readCache(args[0])
			if err != nil {
				return fmt.Errorf("no session for %s on this machine", args[0])
			}
			c, err := baseClient(baseContext)
			if err != nil {
				return err
			}
			err = c.Delete(cmd.Context(), &accessv1alpha1.AccessSession{ObjectMeta: metav1.ObjectMeta{Namespace: cached.Namespace, Name: cached.Session}})
			if client.IgnoreNotFound(err) != nil {
				return err
			}
			_ = os.Remove(cachePath(args[0]))
			streams.Infof("Session %s/%s ended.\n", cached.Namespace, cached.Session)
			return nil
		},
	}
	cmd.Flags().StringVar(&baseContext, "base-context", "", "The kubeconfig context the session was opened as.")
	return cmd
}

// cachedSession is a session's token, kept 0600 beside the vela config like any kubeconfig credential.
type cachedSession struct {
	Namespace string    `json:"namespace"`
	Role      string    `json:"role"`
	Session   string    `json:"session"`
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expiresAt"`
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

func baseClient(contextName string) (client.Client, error) {
	cfg, err := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(clientcmd.NewDefaultClientConfigLoadingRules(),
		&clientcmd.ConfigOverrides{CurrentContext: contextName}).ClientConfig()
	if err != nil {
		return nil, err
	}
	s := runtime.NewScheme()
	_ = clientgoscheme.AddToScheme(s)
	_ = accessv1alpha1.AddToScheme(s)
	return client.New(rest.CopyConfig(cfg), client.Options{Scheme: s})
}

func cachePath(role string) string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".vela", "sessions", strings.ReplaceAll(role, "/", "_")+".json")
}

func readCache(role string) (*cachedSession, error) {
	b, err := os.ReadFile(cachePath(role)) //nolint:gosec // the path is built from the role name under the user's home
	if err != nil {
		return nil, err
	}
	var c cachedSession
	return &c, json.Unmarshal(b, &c)
}

// reuse returns the cached session's token while it has a minute left and the session is still open.
func reuse(ctx context.Context, role string, sf sessionFlags) (*cachedSession, error) {
	cached, err := readCache(role)
	if err != nil || time.Until(cached.ExpiresAt) < time.Minute {
		return nil, fmt.Errorf("no live session")
	}
	c, err := baseClient(sf.baseContext)
	if err != nil {
		return nil, err
	}
	var s accessv1alpha1.AccessSession
	if err := c.Get(ctx, client.ObjectKey{Namespace: cached.Namespace, Name: cached.Session}, &s); err != nil || s.Status.Phase != accessv1alpha1.SessionOpen {
		return nil, fmt.Errorf("the session has ended")
	}
	return cached, nil
}

func assume(ctx context.Context, role string, sf sessionFlags) (*cachedSession, error) {
	ns, r, err := splitRole(role)
	if err != nil {
		return nil, err
	}
	c, err := baseClient(sf.baseContext)
	if err != nil {
		return nil, err
	}
	// The session records the requester as the API server sees them; admission refuses anything else.
	who := &authnv1.SelfSubjectReview{}
	if err := c.Create(ctx, who); err != nil {
		return nil, fmt.Errorf("asking the API server who you are: %w", err)
	}
	pub, priv, err := sessions.NewKey()
	if err != nil {
		return nil, err
	}
	s := &accessv1alpha1.AccessSession{ObjectMeta: metav1.ObjectMeta{Namespace: ns, GenerateName: r + "-",
		Annotations: map[string]string{sessions.AnnotationUser: who.Status.UserInfo.Username, sessions.AnnotationGroups: sessions.JoinGroups(who.Status.UserInfo.Groups)}},
		Spec: accessv1alpha1.AccessSessionSpec{Role: r, Duration: metav1.Duration{Duration: sf.duration}, Reason: sf.reason, PublicKey: pub}}
	if err := c.Create(ctx, s); err != nil {
		if apierrors.IsForbidden(err) || apierrors.IsInvalid(err) {
			return nil, fmt.Errorf("the hub refused the session: %w", err)
		}
		return nil, err
	}
	deadline := time.Now().Add(sf.wait)
	for s.Status.Phase == "" || s.Status.Phase == accessv1alpha1.SessionPending && time.Now().Before(deadline) {
		if time.Now().After(deadline) {
			return nil, fmt.Errorf("session %s/%s did not open within %s", ns, s.Name, sf.wait)
		}
		time.Sleep(500 * time.Millisecond)
		if err := c.Get(ctx, client.ObjectKeyFromObject(s), s); err != nil {
			return nil, err
		}
	}
	if s.Status.Phase != accessv1alpha1.SessionOpen {
		return nil, fmt.Errorf("session %s/%s is %s: %s", ns, s.Name, s.Status.Phase, s.Status.Message)
	}
	tok, err := sessions.Open(pub, priv, s.Status.SealedToken)
	if err != nil {
		return nil, err
	}
	cached := &cachedSession{Namespace: ns, Role: r, Session: s.Name, Token: tok, ExpiresAt: s.Status.ExpiresAt.Time}
	b, _ := json.Marshal(cached)
	if err := os.MkdirAll(filepath.Dir(cachePath(role)), 0o700); err != nil {
		return nil, err
	}
	return cached, os.WriteFile(cachePath(role), b, 0o600)
}
