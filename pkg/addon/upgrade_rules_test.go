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

package addon

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const crossplaneParams = "parameter: {version: *\"2.0.2\" | string}\n"

const crossplaneUpgrades = `upgrades: {
	version: parameter.version
	defaults: {skipMinor: "deny", major: "deny", downgrade: "deny"}
	allow: [{from: "~1.20.0", to: "~2.0.0", reason: "Crossplane 2 upgrades from 1.20, and the crossplane/v1 definitions keep working"}]
	deny: [{from: "<1.19.0", to: "~1.19.0", reason: "1.19 changed the lock format; go through 1.18.5 first"}]
	breaking: [{name: "lock-format", from: "<1.18.5", to: ">=1.18.5", message: "1.18.5 rewrites the package lock"}]
}
`

func crossplaneRules(t *testing.T) *UpgradeRules {
	t.Helper()
	c, err := ParseConditions("crossplane", crossplaneUpgrades, crossplaneParams)
	require.NoError(t, err)
	require.NotNil(t, c.Upgrades)
	return c.Upgrades
}

func TestParseUpgradeRules(t *testing.T) {
	u := crossplaneRules(t)
	assert.Equal(t, []string{"version"}, u.Version)
	assert.Equal(t, "deny", u.Defaults[MoveSkipMinor])
	assert.Equal(t, "allow", u.Defaults[MovePatch], "built-in defaults allow")
	assert.Len(t, u.Allow, 1)
	assert.Equal(t, "lock-format", u.Breaking[0].Name)

	cases := map[string]struct{ src, want string }{
		"an unknown kind":           {`upgrades: defaults: {sideways: "deny"}`, "upgrades.defaults.sideways is not a kind of move"},
		"a default other than deny": {`upgrades: defaults: {major: "maybe"}`, `upgrades.defaults.major must be "allow" or "deny"`},
		"a bad range":               {`upgrades: deny: [{from: "one", to: "2", reason: "r"}]`, `upgrades.deny[0].from "one" is not a version range`},
		"an entry with no reason":   {`upgrades: deny: [{from: "<1", to: "2"}]`, "upgrades.deny[0].reason is required"},
		"a boundary name":           {`upgrades: breaking: [{name: "Lock Format", from: "<1", to: ">=1", message: "m"}]`, `upgrades.breaking[0].name "Lock Format"`},
		"a version not a parameter": {`upgrades: version: "1.0.0"`, "upgrades.version names a parameter"},
		"an undeclared parameter":   {`upgrades: version: parameter.chart`, "parameter.chart is not declared"},
		"an unknown field":          {`upgrades: skip: true`, "upgrades.skip is not an upgrades field"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := ParseConditions("crossplane", tc.src, crossplaneParams)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.want)
		})
	}
}

func TestDecideUpgrade(t *testing.T) {
	u := crossplaneRules(t)
	cases := map[string]struct {
		from, to, acks string
		kind           MoveKind
		refused        string
		needsAck       string
	}{
		"a patch":                  {from: "1.20.1", to: "1.20.4", kind: MovePatch},
		"one minor up":             {from: "1.19.2", to: "1.20.0", kind: MoveMinor},
		"no move":                  {from: "1.20.1", to: "1.20.1", kind: MoveNone},
		"a skipped minor":          {from: "1.18.5", to: "1.20.0", kind: MoveSkipMinor, refused: "skips a minor version"},
		"a major, opened by allow": {from: "1.20.3", to: "2.0.1", kind: MoveMajor},
		"a major from elsewhere":   {from: "1.19.0", to: "2.0.1", kind: MoveMajor, refused: "a major version"},
		"a deny entry first":       {from: "1.18.4", to: "1.19.0", kind: MoveMinor, refused: "1.19 changed the lock format"},
		"a downgrade":              {from: "1.20.0", to: "1.19.3", kind: MoveDowngrade, refused: "a downgrade"},
		"a patch downgrade":        {from: "1.20.4", to: "1.20.1", kind: MovePatchDowngrade},
		"a breaking boundary":      {from: "1.18.4", to: "1.18.5", kind: MovePatch, needsAck: "lock-format"},
		"acknowledged":             {from: "1.18.4", to: "1.18.5", kind: MovePatch, acks: "lock-format"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			var acks []string
			if tc.acks != "" {
				acks = []string{tc.acks}
			}
			d, err := u.Decide(tc.from, tc.to, acks)
			require.NoError(t, err)
			assert.Equal(t, tc.kind, d.Kind)
			if tc.refused != "" {
				assert.False(t, d.Allowed)
				assert.Contains(t, d.Reason, tc.refused)
				return
			}
			assert.True(t, d.Allowed, d.Reason)
			if tc.needsAck != "" {
				require.Len(t, d.Unacknowledged, 1)
				assert.Equal(t, tc.needsAck, d.Unacknowledged[0].Name)
			} else {
				assert.Empty(t, d.Unacknowledged)
			}
		})
	}
}

func TestNoRulesRefuseNothing(t *testing.T) {
	var u *UpgradeRules
	d, err := u.Decide("2.0.0", "1.0.0", nil)
	require.NoError(t, err)
	assert.True(t, d.Allowed)
}

func TestCheckUpgradeSuggestsARoute(t *testing.T) {
	u := crossplaneRules(t)
	published := []string{"1.18.4", "1.18.5", "1.19.0", "1.19.3", "1.20.0", "1.20.3", "2.0.0", "2.0.2"}
	err := u.Check("crossplane", "1.19.3", "2.0.2", []string{"lock-format"}, published)
	var refused *UpgradeRefusedError
	require.True(t, errors.As(err, &refused), "%v", err)
	assert.Equal(t, MoveMajor, refused.Kind)
	assert.Equal(t, []string{"1.20.3", "2.0.2"}, refused.RouteVersions())
	assert.Equal(t, `addon crossplane cannot upgrade from 1.19.3 to 2.0.2: a major version upgrade is not allowed
Upgrade through: 1.20.x, then 2.0.x
  1.19.3 -> 1.20.3: one minor version up
  1.20.3 -> 2.0.2: Crossplane 2 upgrades from 1.20, and the crossplane/v1 definitions keep working`, err.Error())

	err = u.Check("crossplane", "1.19.3", "2.0.2", nil, nil)
	require.True(t, errors.As(err, &refused))
	assert.Empty(t, refused.Route, "no published versions, no route")

	err = u.Check("crossplane", "1.18.4", "1.18.5", nil, published)
	var unacked *UpgradeNeedsAcknowledgementError
	require.True(t, errors.As(err, &unacked), "%v", err)
	assert.Equal(t, `addon crossplane upgrade from 1.18.4 to 1.18.5 crosses lock-format: 1.18.5 rewrites the package lock
Acknowledge it to go ahead: --acknowledge lock-format`, err.Error())

	assert.NoError(t, u.Check("crossplane", "1.20.0", "1.20.3", nil, published))
}

func TestResolveVersion(t *testing.T) {
	published := []string{"1.20.3", "2.0.0", "2.0.2", "2.1.0-rc.1"}
	cases := map[string]struct{ in, want, note string }{
		"concrete":          {in: "2.0.2", want: "2.0.2"},
		"with a v":          {in: "v2.0.2", want: "2.0.2"},
		"a range, resolved": {in: "^2", want: "2.0.2"},
		"x":                 {in: "1.x", want: "1.20.3"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got, note, err := ResolveVersion(tc.in, published)
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
			assert.Empty(t, note)
		})
	}
	got, note, err := ResolveVersion("^2", nil)
	require.NoError(t, err)
	assert.Equal(t, "2.0.0", got)
	assert.Equal(t, "^2 compared as 2.0.0, its lower bound: the published versions could not be read", note)

	_, _, err = ResolveVersion("latest", nil)
	assert.Error(t, err)
}
