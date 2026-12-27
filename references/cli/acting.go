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
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/pkg/access/assume"
	velacmd "github.com/oam-dev/kubevela/pkg/cmd"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

// approvalWait is how long a command waits for somebody to approve the role it asked for.
var approvalWait = 30 * time.Second

// acting is how a command that writes acts as somebody who may: the person, or a role they assume.
type acting struct {
	role, reason string
	length       time.Duration
	// repeat is the command's own arguments and flags, for the line that says how to do it again: from a command that
	// knows which of its parameters are secret, or that asked for some of them. Without it they are read from the command
	// line, and a value that may be secret is left out.
	repeat func() []ui.Arg
	// ends is set where the command says how to do it again once it is done, with roleFlags.
	ends bool
	// in is the role it acts in, "" for the person.
	in string
}

// roleClient reaches the hub in a role.
var roleClient = func(cfg *rest.Config) (client.Client, error) {
	return client.New(cfg, client.Options{Scheme: common.Scheme})
}

func (a *acting) addFlags(cmd *cobra.Command) {
	cmd.Flags().StringVar(&a.role, "as-role", "", "Do this in a role you may assume, <project>/<role>, the project by its namespace. In a terminal you are offered one where you need it.")
	cmd.Flags().StringVar(&a.reason, "reason", "", "Why you need the role; some roles require one.")
	cmd.Flags().DurationVar(&a.length, "for", 0, "How long the role is assumed for, at least 10m; 30m when unset, or the role's longest if that is shorter.")
}

// as is f and c as whoever may do all of needs, before anything is written. It asks in a terminal, and never in a script:
// there a refusal exits 3 with the command that would work, and a role waiting for approval exits 4.
func (a *acting) as(cmd *cobra.Command, args []string, u *ui.UI, f velacmd.Factory, c common.Args, needs ...assume.Need) (velacmd.Factory, common.Args, error) {
	base := f.Config()
	if base == nil || base.Host == "" {
		return f, c, nil // a client with no hub of its own
	}
	root, err := sessionsDir()
	if err != nil {
		return nil, c, err
	}
	l := assume.New(base, root)
	chosen := false
	if u.Interactive() {
		l.Chooser = func(ctx context.Context, needs []assume.Need, from []assume.Candidate) (assume.Candidate, assume.Ask, error) {
			chosen = true
			return a.choose(ctx, u, needs, from)
		}
	}
	id, err := a.identity(contextOf(cmd), l, needs)
	if err != nil {
		return nil, c, a.explain(cmd, args, err)
	}
	if id.Role == nil {
		return f, c, nil
	}
	a.in = id.Role.String()
	u.Notef("Using %s in %s until %s.", id.Role.Name, id.Role.Namespace, id.Until.Local().Format(time.Kitchen)) //nolint:gosmopolitan // the clock of whoever reads it
	if chosen && !a.ends {
		u.Repeat(cmd.CommandPath(), a.again(cmd, args, id.Role.String())...)
	}
	own, err := c.GetConfig()
	if err != nil {
		return nil, c, err
	}
	in := common.Args{Schema: c.Schema}
	if err := in.SetConfig(id.On(own)); err != nil {
		return nil, c, err
	}
	// base is routed to other clusters already, so the client is made over it as it is.
	cli, err := roleClient(id.Config)
	if err != nil {
		return nil, c, err
	}
	return velacmd.NewDelegateFactory(func() (client.Client, error) { return cli, nil }, func() (*rest.Config, error) { return id.Config, nil }), in, nil
}

// asArgs is as for a command that makes its clients from c alone.
func (a *acting) asArgs(cmd *cobra.Command, args []string, u *ui.UI, c common.Args, needs ...assume.Need) (common.Args, error) {
	_, in, err := a.as(cmd, args, u, velacmd.NewDelegateFactory(c.GetClient, c.GetConfig), c, needs...)
	return in, err
}

// on is a need of verb on one object.
func on(verb string, gvr schema.GroupVersionResource, namespace, name string) assume.Need {
	return assume.Need{Verb: verb, Group: gvr.Group, Resource: gvr.Resource, Name: name, Namespace: namespace}
}

// writing is what it takes to create obj, or to change the one there is with change, update or patch. Where that cannot be
// read, it is what either takes.
func writing(ctx context.Context, cli client.Client, gvr schema.GroupVersionResource, obj client.Object, change string) ([]assume.Need, error) {
	need := func(verb, name string) assume.Need {
		return assume.Need{Verb: verb, Group: gvr.Group, Resource: gvr.Resource, Name: name, Namespace: obj.GetNamespace()}
	}
	get, create, edit := need("get", obj.GetName()), need("create", ""), need(change, obj.GetName())
	err := cli.Get(ctx, client.ObjectKeyFromObject(obj), obj)
	switch {
	case err == nil:
		return []assume.Need{edit}, nil
	case apierrors.IsNotFound(err):
		return []assume.Need{get, create}, nil
	case apierrors.IsForbidden(err):
		return []assume.Need{get, create, edit}, nil
	case meta.IsNoMatchError(err):
		return nil, nil // the command says what the hub does not serve
	}
	return nil, err
}

func (a *acting) identity(ctx context.Context, l *assume.Layer, needs []assume.Need) (*assume.Identity, error) {
	if a.role == "" {
		return l.Ensure(ctx, needs...)
	}
	h, err := l.Hub(ctx)
	if err != nil {
		return nil, err
	}
	role, err := h.Resolve(ctx, a.role)
	if err != nil {
		return nil, ui.Exit(ui.CodeUsage, "--as-role: %w", err)
	}
	return l.As(ctx, role, assume.Ask{Reason: a.reason, For: a.length, Wait: approvalWait}, needs...)
}

// choose offers from, and asks what a session in the one picked needs that no flag gave.
func (a *acting) choose(ctx context.Context, u *ui.UI, needs []assume.Need, from []assume.Candidate) (assume.Candidate, assume.Ask, error) {
	none := assume.Candidate{}
	would := "that may"
	if from[0].Likely {
		would = "that usually may"
	}
	u.Notef("You may not %s. You can assume a role %s.", assume.What(needs), would)
	picked := from[0]
	if len(from) == 1 {
		yes, err := u.Ask(ctx, fmt.Sprintf("Assume %s in %s (%s)?", picked.Name, picked.Namespace, takes(picked)))
		if err != nil {
			return none, assume.Ask{}, err
		}
		if !yes {
			return none, assume.Ask{}, ui.ErrCancelled
		}
	} else {
		of := make([]ui.Option, len(from))
		for i, c := range from {
			of[i] = ui.Option{Value: c.String(), Label: c.Name, Note: "in " + c.Namespace + ", " + takes(c)}
		}
		value, err := u.Pick(ctx, "role", "--as-role <project>/<role>", of)
		if err != nil {
			return none, assume.Ask{}, err
		}
		for _, c := range from {
			if c.String() == value {
				picked = c
			}
		}
	}
	given := map[string]any{}
	if a.reason != "" {
		given["reason"] = a.reason
	}
	if a.length != 0 {
		given["for"] = short(a.length)
	}
	usual := 30 * time.Minute
	if picked.MaxDuration > 0 && picked.MaxDuration < usual {
		usual = picked.MaxDuration
	}
	fields := []ui.Field{{Name: "for", Title: "For", Kind: ui.KindString, Default: short(usual), Check: func(v any) error { return lasts(v, picked.MaxDuration) }}}
	if picked.RequireReason {
		fields = append([]ui.Field{{Name: "reason", Title: "Reason", Kind: ui.KindString, Required: true}}, fields...)
	}
	answers, err := u.Fill(ctx, fields, given)
	if err != nil {
		return none, assume.Ask{}, err
	}
	a.role = picked.String()
	if r, ok := answers["reason"].(string); ok {
		a.reason = r
	}
	if s, ok := answers["for"].(string); ok && s != "" {
		if a.length, err = time.ParseDuration(s); err != nil {
			return none, assume.Ask{}, err
		}
	}
	if picked.RequireApproval {
		u.Notef("Waiting %s for somebody to approve it.", approvalWait)
	}
	return picked, assume.Ask{Reason: a.reason, For: a.length, Wait: approvalWait}, nil
}

func lasts(v any, longest time.Duration) error {
	s, _ := v.(string)
	if s == "" {
		return nil
	}
	d, err := time.ParseDuration(s)
	switch {
	case err != nil:
		return errors.New("write a length such as 30m or 1h")
	case d < 10*time.Minute:
		return errors.New("a session lasts at least 10m")
	case longest > 0 && d > longest:
		return fmt.Errorf("this role lasts at most %s", short(longest))
	}
	return nil
}

// takes says what a session in c takes.
func takes(c assume.Candidate) string {
	s := "up to " + short(c.MaxDuration)
	if c.MaxDuration == 0 {
		s = "for a while"
	}
	switch {
	case c.RequireReason && c.RequireApproval:
		s += ", needs a reason and an approval"
	case c.RequireApproval:
		s += ", needs an approval"
	case c.RequireReason:
		s += ", needs a reason"
	}
	return s
}

// short is d as somebody would write it: 1h, not 1h0m0s.
func short(d time.Duration) string {
	s := d.String()
	if strings.HasSuffix(s, "m0s") {
		s = s[:len(s)-2]
	}
	if strings.HasSuffix(s, "h0m") {
		s = s[:len(s)-2]
	}
	return s
}

// explain is err with its exit code, and what to do next.
func (a *acting) explain(cmd *cobra.Command, args []string, err error) error {
	var refused *assume.NotPermitted
	var pending *assume.Pending
	var short *assume.RoleNotEnough
	switch {
	case errors.As(err, &short):
		return ui.Exit(ui.CodeNotPermitted, "%w", err)
	case errors.As(err, &refused):
		if len(refused.Candidates) == 0 {
			return ui.Exit(ui.CodeNotPermitted, "%w", err)
		}
		c := refused.Candidates[0]
		if c.RequireReason && a.reason == "" {
			a.reason = "..."
		}
		would := "This would work"
		if c.Likely {
			would = "This may work"
		}
		if c.RequireApproval {
			would += ", once somebody approves the role"
		}
		return ui.Exit(ui.CodeNotPermitted, "%w. %s:\n  %s", err, would, ui.Command(cmd.CommandPath(), a.again(cmd, args, c.String())...))
	case errors.As(err, &pending):
		return ui.Exit(ui.CodeAwaitingApproval, "%s in %s is %s. Run this again once it is approved; vela access end %s withdraws it",
			pending.Name, pending.Namespace, pending.Message, pending.Role)
	}
	return err
}

// again is the command as it was given, in role.
func (a *acting) again(cmd *cobra.Command, args []string, role string) []ui.Arg {
	out := given(cmd, args)
	if a.repeat != nil {
		out = a.repeat()
	}
	return append(out, a.roleFlags(role)...)
}

// roleFlags are what has a command act in role.
func (a *acting) roleFlags(role string) []ui.Arg {
	out := []ui.Arg{{Flag: "--as-role", Value: role}}
	if a.reason != "" {
		out = append(out, ui.Arg{Flag: "--reason", Value: a.reason})
	}
	if a.length != 0 {
		out = append(out, ui.Arg{Flag: "--for", Value: short(a.length)})
	}
	return out
}

// given is cmd's arguments and flags as they were given, without the values that may be secret: a parameter's, name=value
// among the arguments or in --set and its like, and any flag that is called one.
func given(cmd *cobra.Command, args []string) []ui.Arg {
	var out []ui.Arg
	for _, v := range args {
		if name, _, ok := strings.Cut(v, "="); ok {
			v = name + "=..."
		}
		out = append(out, ui.Arg{Value: v})
	}
	cmd.Flags().Visit(func(f *pflag.Flag) {
		flag := "--" + f.Name
		if slices.Contains([]string{"as-role", "reason", "for", "no-input", "yes"}, f.Name) {
			return
		}
		values := []string{f.Value.String()}
		switch v := f.Value.(type) {
		case pflag.SliceValue:
			values = v.GetSlice()
		default:
			if f.Value.Type() == "stringToString" {
				values = strings.Split(strings.Trim(values[0], "[]"), ",")
			}
		}
		for _, v := range values {
			switch {
			case slices.Contains([]string{"set", "param", "params", "parameter", "properties"}, f.Name):
				name, _, _ := strings.Cut(v, "=")
				out = append(out, ui.Arg{Flag: flag, Value: name + "=..."})
			case secretFlag.MatchString(f.Name):
				out = append(out, ui.Arg{Flag: flag, Secret: true})
			case f.Value.Type() == "bool" && v == "true":
				out = append(out, ui.Arg{Flag: flag})
			case f.Value.Type() == "bool":
				out = append(out, ui.Arg{Flag: flag + "=" + v})
			default:
				if u, err := url.Parse(v); err == nil && u.User != nil {
					v = u.Redacted()
				}
				out = append(out, ui.Arg{Flag: flag, Value: v})
			}
		}
	})
	return out
}

var secretFlag = regexp.MustCompile(`(?i)password|passwd|token|secret|credential|private|api-?key`)

// contextOf is cmd's context; one run without Execute has none.
func contextOf(cmd *cobra.Command) context.Context {
	if ctx := cmd.Context(); ctx != nil {
		return ctx
	}
	return context.Background()
}
