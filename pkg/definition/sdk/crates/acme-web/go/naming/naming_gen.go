// Code generated from the provider packages; DO NOT EDIT.

package naming

import "github.com/oam-dev/kubevela/pkg/definition/sdk"

// NamingNameParams is what NamingName takes.
type NamingNameParams struct {
	sdk.ValOf[NamingNameParams] `json:"-"`
	// The team that owns the resource
	Team sdk.Val[string] `json:"team,omitzero"`
	// The application the resource belongs to
	App sdk.Val[string] `json:"app,omitzero"`
}

// NamingNameParamsRef reads a NamingNameParams through its fields.
type NamingNameParamsRef struct{ sdk.Ref[NamingNameParams] }

// NamingNameParamsAt reads r through its fields.
func NamingNameParamsAt(r sdk.Ref[NamingNameParams]) NamingNameParamsRef {
	return NamingNameParamsRef{r}
}

func (r NamingNameParamsRef) Team() sdk.Ref[string] { return sdk.Child[string](r.Ref, "team") }

func (r NamingNameParamsRef) App() sdk.Ref[string] { return sdk.Child[string](r.Ref, "app") }

// NamingNameReturns is what NamingName returns.
type NamingNameReturns struct {
	sdk.ValOf[NamingNameReturns] `json:"-"`
	// The name
	Name sdk.Val[string] `json:"name,omitzero"`
}

// NamingNameReturnsRef reads a NamingNameReturns through its fields.
type NamingNameReturnsRef struct{ sdk.Ref[NamingNameReturns] }

// NamingNameReturnsAt reads r through its fields.
func NamingNameReturnsAt(r sdk.Ref[NamingNameReturns]) NamingNameReturnsRef {
	return NamingNameReturnsRef{r}
}

func (r NamingNameReturnsRef) Name() sdk.Ref[string] { return sdk.Child[string](r.Ref, "name") }

// NamingName is the action naming.#Name of acme-web/v1/naming.
var NamingName = sdk.NewAction[NamingNameParams, NamingNameReturns, NamingNameReturnsRef]("acme-web/v1/naming", "naming.#Name", NamingNameReturnsAt)
