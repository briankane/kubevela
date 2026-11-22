// Code generated from the provider packages; DO NOT EDIT.

package sdk

// AddonRenderParamsPlacement is generated.
type AddonRenderParamsPlacement struct {
	ValOf[AddonRenderParamsPlacement] `json:"-"`
	Clusters                          Val[[]string]          `json:"clusters,omitzero"`
	ClusterLabelSelector              Val[map[string]string] `json:"clusterLabelSelector,omitzero"`
	AllowEmpty                        Val[bool]              `json:"allowEmpty,omitzero"`
}

// AddonRenderParamsPlacementRef reads a AddonRenderParamsPlacement through its fields.
type AddonRenderParamsPlacementRef struct {
	Ref[AddonRenderParamsPlacement]
}

// AddonRenderParamsPlacementAt reads r through its fields.
func AddonRenderParamsPlacementAt(r Ref[AddonRenderParamsPlacement]) AddonRenderParamsPlacementRef {
	return AddonRenderParamsPlacementRef{r}
}

func (r AddonRenderParamsPlacementRef) Clusters() Ref[[]string] {
	return Child[[]string](r.Ref, "clusters")
}

func (r AddonRenderParamsPlacementRef) ClusterLabelSelector() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "clusterLabelSelector")
}

func (r AddonRenderParamsPlacementRef) AllowEmpty() Ref[bool] {
	return Child[bool](r.Ref, "allowEmpty")
}

// AddonRenderParams is what AddonRender takes.
type AddonRenderParams struct {
	ValOf[AddonRenderParams] `json:"-"`
	Addon                    Val[string]         `json:"addon,omitzero"`
	Version                  Val[string]         `json:"version,omitzero"`
	Registry                 Val[string]         `json:"registry,omitzero"`
	Properties               Val[map[string]any] `json:"properties,omitzero"`
	SkipVersionValidate      Val[bool]           `json:"skipVersionValidate,omitzero"`
	// Namespace of the Application that installs the addon; the addon's modules install their definitions into it.
	Namespace Val[string] `json:"namespace,omitzero"`
	// Where the installer wants the addon. Absent means the addon places itself, if at all.
	Placement Val[AddonRenderParamsPlacement] `json:"placement,omitzero"`
}

// AddonRenderParamsRef reads a AddonRenderParams through its fields.
type AddonRenderParamsRef struct{ Ref[AddonRenderParams] }

// AddonRenderParamsAt reads r through its fields.
func AddonRenderParamsAt(r Ref[AddonRenderParams]) AddonRenderParamsRef {
	return AddonRenderParamsRef{r}
}

func (r AddonRenderParamsRef) Addon() Ref[string] { return Child[string](r.Ref, "addon") }

func (r AddonRenderParamsRef) Version() Ref[string] { return Child[string](r.Ref, "version") }

func (r AddonRenderParamsRef) Registry() Ref[string] { return Child[string](r.Ref, "registry") }

func (r AddonRenderParamsRef) Properties() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "properties")
}

func (r AddonRenderParamsRef) SkipVersionValidate() Ref[bool] {
	return Child[bool](r.Ref, "skipVersionValidate")
}

func (r AddonRenderParamsRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

func (r AddonRenderParamsRef) Placement() AddonRenderParamsPlacementRef {
	return AddonRenderParamsPlacementAt(Child[AddonRenderParamsPlacement](r.Ref, "placement"))
}

// AddonRenderReturns is what AddonRender returns.
type AddonRenderReturns struct {
	ValOf[AddonRenderReturns] `json:"-"`
	ResolvedVersion           Val[string]         `json:"resolvedVersion,omitzero"`
	Registry                  Val[string]         `json:"registry,omitzero"`
	Application               Val[map[string]any] `json:"application,omitzero"`
}

// AddonRenderReturnsRef reads a AddonRenderReturns through its fields.
type AddonRenderReturnsRef struct{ Ref[AddonRenderReturns] }

// AddonRenderReturnsAt reads r through its fields.
func AddonRenderReturnsAt(r Ref[AddonRenderReturns]) AddonRenderReturnsRef {
	return AddonRenderReturnsRef{r}
}

func (r AddonRenderReturnsRef) ResolvedVersion() Ref[string] {
	return Child[string](r.Ref, "resolvedVersion")
}

func (r AddonRenderReturnsRef) Registry() Ref[string] { return Child[string](r.Ref, "registry") }

func (r AddonRenderReturnsRef) Application() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "application")
}

// AddonRender is the action addon.#Render of vela/addon.
var AddonRender = NewAction[AddonRenderParams, AddonRenderReturns]("vela/addon", "addon.#Render")

// BuiltinDoVarParams is what BuiltinDoVar takes.
type BuiltinDoVarParams struct {
	ValOf[BuiltinDoVarParams] `json:"-"`
	// The method to call on the variable
	Method Val[string] `json:"method,omitzero"`
	// The path to the variable
	Path Val[string] `json:"path,omitzero"`
	// The value of the variable
	Value Val[any] `json:"value,omitzero"`
}

// BuiltinDoVarParamsRef reads a BuiltinDoVarParams through its fields.
type BuiltinDoVarParamsRef struct{ Ref[BuiltinDoVarParams] }

// BuiltinDoVarParamsAt reads r through its fields.
func BuiltinDoVarParamsAt(r Ref[BuiltinDoVarParams]) BuiltinDoVarParamsRef {
	return BuiltinDoVarParamsRef{r}
}

func (r BuiltinDoVarParamsRef) Method() Ref[string] { return Child[string](r.Ref, "method") }

func (r BuiltinDoVarParamsRef) Path() Ref[string] { return Child[string](r.Ref, "path") }

func (r BuiltinDoVarParamsRef) Value() Ref[any] { return Child[any](r.Ref, "value") }

// BuiltinDoVarReturns is what BuiltinDoVar returns.
type BuiltinDoVarReturns struct {
	ValOf[BuiltinDoVarReturns] `json:"-"`
	// The value of the variable
	Value Val[any] `json:"value,omitzero"`
}

// BuiltinDoVarReturnsRef reads a BuiltinDoVarReturns through its fields.
type BuiltinDoVarReturnsRef struct{ Ref[BuiltinDoVarReturns] }

// BuiltinDoVarReturnsAt reads r through its fields.
func BuiltinDoVarReturnsAt(r Ref[BuiltinDoVarReturns]) BuiltinDoVarReturnsRef {
	return BuiltinDoVarReturnsRef{r}
}

func (r BuiltinDoVarReturnsRef) Value() Ref[any] { return Child[any](r.Ref, "value") }

// BuiltinDoVar is the action builtin.#DoVar of vela/builtin.
var BuiltinDoVar = NewAction[BuiltinDoVarParams, BuiltinDoVarReturns]("vela/builtin", "builtin.#DoVar")

// BuiltinConditionalWaitParams is what BuiltinConditionalWait takes.
type BuiltinConditionalWaitParams struct {
	ValOf[BuiltinConditionalWaitParams] `json:"-"`
	// If continue is false, the step will wait for continue to be true.
	Continue Val[bool] `json:"continue,omitzero"`
	// Optional message that will be shown in workflow step status, note that the message might be override by other actions.
	Message Val[string] `json:"message,omitzero"`
}

// BuiltinConditionalWaitParamsRef reads a BuiltinConditionalWaitParams through its fields.
type BuiltinConditionalWaitParamsRef struct {
	Ref[BuiltinConditionalWaitParams]
}

// BuiltinConditionalWaitParamsAt reads r through its fields.
func BuiltinConditionalWaitParamsAt(r Ref[BuiltinConditionalWaitParams]) BuiltinConditionalWaitParamsRef {
	return BuiltinConditionalWaitParamsRef{r}
}

func (r BuiltinConditionalWaitParamsRef) Continue() Ref[bool] { return Child[bool](r.Ref, "continue") }

func (r BuiltinConditionalWaitParamsRef) Message() Ref[string] {
	return Child[string](r.Ref, "message")
}

// BuiltinConditionalWaitReturns is what BuiltinConditionalWait returns.
type BuiltinConditionalWaitReturns struct {
	ValOf[BuiltinConditionalWaitReturns] `json:"-"`
}

// BuiltinConditionalWaitReturnsRef reads a BuiltinConditionalWaitReturns through its fields.
type BuiltinConditionalWaitReturnsRef struct {
	Ref[BuiltinConditionalWaitReturns]
}

// BuiltinConditionalWaitReturnsAt reads r through its fields.
func BuiltinConditionalWaitReturnsAt(r Ref[BuiltinConditionalWaitReturns]) BuiltinConditionalWaitReturnsRef {
	return BuiltinConditionalWaitReturnsRef{r}
}

// BuiltinConditionalWait is the action builtin.#ConditionalWait of vela/builtin.
var BuiltinConditionalWait = NewAction[BuiltinConditionalWaitParams, BuiltinConditionalWaitReturns]("vela/builtin", "builtin.#ConditionalWait")

// BuiltinSuspendParams is what BuiltinSuspend takes.
type BuiltinSuspendParams struct {
	ValOf[BuiltinSuspendParams] `json:"-"`
	// Specify the wait duration time to resume automaticlly such as "30s", "1min" or "2m15s"
	Duration Val[string] `json:"duration,omitzero"`
	// Optional message that will be shown in workflow step status, note that the message might be override by other actions.
	Message Val[string] `json:"message,omitzero"`
}

// BuiltinSuspendParamsRef reads a BuiltinSuspendParams through its fields.
type BuiltinSuspendParamsRef struct{ Ref[BuiltinSuspendParams] }

// BuiltinSuspendParamsAt reads r through its fields.
func BuiltinSuspendParamsAt(r Ref[BuiltinSuspendParams]) BuiltinSuspendParamsRef {
	return BuiltinSuspendParamsRef{r}
}

func (r BuiltinSuspendParamsRef) Duration() Ref[string] { return Child[string](r.Ref, "duration") }

func (r BuiltinSuspendParamsRef) Message() Ref[string] { return Child[string](r.Ref, "message") }

// BuiltinSuspendReturns is what BuiltinSuspend returns.
type BuiltinSuspendReturns struct {
	ValOf[BuiltinSuspendReturns] `json:"-"`
}

// BuiltinSuspendReturnsRef reads a BuiltinSuspendReturns through its fields.
type BuiltinSuspendReturnsRef struct{ Ref[BuiltinSuspendReturns] }

// BuiltinSuspendReturnsAt reads r through its fields.
func BuiltinSuspendReturnsAt(r Ref[BuiltinSuspendReturns]) BuiltinSuspendReturnsRef {
	return BuiltinSuspendReturnsRef{r}
}

// BuiltinSuspend is the action builtin.#Suspend of vela/builtin.
var BuiltinSuspend = NewAction[BuiltinSuspendParams, BuiltinSuspendReturns]("vela/builtin", "builtin.#Suspend")

// BuiltinBreakParams is what BuiltinBreak takes.
type BuiltinBreakParams struct {
	ValOf[BuiltinBreakParams] `json:"-"`
	// Optional message that will be shown in workflow step status, note that the message might be override by other actions.
	Message Val[string] `json:"message,omitzero"`
}

// BuiltinBreakParamsRef reads a BuiltinBreakParams through its fields.
type BuiltinBreakParamsRef struct{ Ref[BuiltinBreakParams] }

// BuiltinBreakParamsAt reads r through its fields.
func BuiltinBreakParamsAt(r Ref[BuiltinBreakParams]) BuiltinBreakParamsRef {
	return BuiltinBreakParamsRef{r}
}

func (r BuiltinBreakParamsRef) Message() Ref[string] { return Child[string](r.Ref, "message") }

// BuiltinBreakReturns is what BuiltinBreak returns.
type BuiltinBreakReturns struct {
	ValOf[BuiltinBreakReturns] `json:"-"`
}

// BuiltinBreakReturnsRef reads a BuiltinBreakReturns through its fields.
type BuiltinBreakReturnsRef struct{ Ref[BuiltinBreakReturns] }

// BuiltinBreakReturnsAt reads r through its fields.
func BuiltinBreakReturnsAt(r Ref[BuiltinBreakReturns]) BuiltinBreakReturnsRef {
	return BuiltinBreakReturnsRef{r}
}

// BuiltinBreak is the action builtin.#Break of vela/builtin.
var BuiltinBreak = NewAction[BuiltinBreakParams, BuiltinBreakReturns]("vela/builtin", "builtin.#Break")

// BuiltinFailParams is what BuiltinFail takes.
type BuiltinFailParams struct {
	ValOf[BuiltinFailParams] `json:"-"`
	// Optional message that will be shown in workflow step status, note that the message might be override by other actions.
	Message Val[string] `json:"message,omitzero"`
}

// BuiltinFailParamsRef reads a BuiltinFailParams through its fields.
type BuiltinFailParamsRef struct{ Ref[BuiltinFailParams] }

// BuiltinFailParamsAt reads r through its fields.
func BuiltinFailParamsAt(r Ref[BuiltinFailParams]) BuiltinFailParamsRef {
	return BuiltinFailParamsRef{r}
}

func (r BuiltinFailParamsRef) Message() Ref[string] { return Child[string](r.Ref, "message") }

// BuiltinFailReturns is what BuiltinFail returns.
type BuiltinFailReturns struct {
	ValOf[BuiltinFailReturns] `json:"-"`
}

// BuiltinFailReturnsRef reads a BuiltinFailReturns through its fields.
type BuiltinFailReturnsRef struct{ Ref[BuiltinFailReturns] }

// BuiltinFailReturnsAt reads r through its fields.
func BuiltinFailReturnsAt(r Ref[BuiltinFailReturns]) BuiltinFailReturnsRef {
	return BuiltinFailReturnsRef{r}
}

// BuiltinFail is the action builtin.#Fail of vela/builtin.
var BuiltinFail = NewAction[BuiltinFailParams, BuiltinFailReturns]("vela/builtin", "builtin.#Fail")

// BuiltinMessageParams is what BuiltinMessage takes.
type BuiltinMessageParams struct {
	ValOf[BuiltinMessageParams] `json:"-"`
	// Optional message that will be shown in workflow step status, note that the message might be override by other actions.
	Message Val[string] `json:"message,omitzero"`
}

// BuiltinMessageParamsRef reads a BuiltinMessageParams through its fields.
type BuiltinMessageParamsRef struct{ Ref[BuiltinMessageParams] }

// BuiltinMessageParamsAt reads r through its fields.
func BuiltinMessageParamsAt(r Ref[BuiltinMessageParams]) BuiltinMessageParamsRef {
	return BuiltinMessageParamsRef{r}
}

func (r BuiltinMessageParamsRef) Message() Ref[string] { return Child[string](r.Ref, "message") }

// BuiltinMessageReturns is what BuiltinMessage returns.
type BuiltinMessageReturns struct {
	ValOf[BuiltinMessageReturns] `json:"-"`
}

// BuiltinMessageReturnsRef reads a BuiltinMessageReturns through its fields.
type BuiltinMessageReturnsRef struct{ Ref[BuiltinMessageReturns] }

// BuiltinMessageReturnsAt reads r through its fields.
func BuiltinMessageReturnsAt(r Ref[BuiltinMessageReturns]) BuiltinMessageReturnsRef {
	return BuiltinMessageReturnsRef{r}
}

// BuiltinMessage is the action builtin.#Message of vela/builtin.
var BuiltinMessage = NewAction[BuiltinMessageParams, BuiltinMessageReturns]("vela/builtin", "builtin.#Message")

// ConfigCreateConfigParams is what ConfigCreateConfig takes.
type ConfigCreateConfigParams struct {
	ValOf[ConfigCreateConfigParams] `json:"-"`
	Name                            Val[string]         `json:"name,omitzero"`
	Namespace                       Val[string]         `json:"namespace,omitzero"`
	Template                        Val[string]         `json:"template,omitzero"`
	Config                          Val[map[string]any] `json:"config,omitzero"`
}

// ConfigCreateConfigParamsRef reads a ConfigCreateConfigParams through its fields.
type ConfigCreateConfigParamsRef struct{ Ref[ConfigCreateConfigParams] }

// ConfigCreateConfigParamsAt reads r through its fields.
func ConfigCreateConfigParamsAt(r Ref[ConfigCreateConfigParams]) ConfigCreateConfigParamsRef {
	return ConfigCreateConfigParamsRef{r}
}

func (r ConfigCreateConfigParamsRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r ConfigCreateConfigParamsRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

func (r ConfigCreateConfigParamsRef) Template() Ref[string] { return Child[string](r.Ref, "template") }

func (r ConfigCreateConfigParamsRef) Config() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "config")
}

// ConfigCreateConfigReturns is what ConfigCreateConfig returns.
type ConfigCreateConfigReturns struct {
	ValOf[ConfigCreateConfigReturns] `json:"-"`
}

// ConfigCreateConfigReturnsRef reads a ConfigCreateConfigReturns through its fields.
type ConfigCreateConfigReturnsRef struct{ Ref[ConfigCreateConfigReturns] }

// ConfigCreateConfigReturnsAt reads r through its fields.
func ConfigCreateConfigReturnsAt(r Ref[ConfigCreateConfigReturns]) ConfigCreateConfigReturnsRef {
	return ConfigCreateConfigReturnsRef{r}
}

// ConfigCreateConfig is the action config.#CreateConfig of vela/config.
var ConfigCreateConfig = NewAction[ConfigCreateConfigParams, ConfigCreateConfigReturns]("vela/config", "config.#CreateConfig")

// ConfigDeleteConfigParams is what ConfigDeleteConfig takes.
type ConfigDeleteConfigParams struct {
	ValOf[ConfigDeleteConfigParams] `json:"-"`
	Name                            Val[string] `json:"name,omitzero"`
	Namespace                       Val[string] `json:"namespace,omitzero"`
}

// ConfigDeleteConfigParamsRef reads a ConfigDeleteConfigParams through its fields.
type ConfigDeleteConfigParamsRef struct{ Ref[ConfigDeleteConfigParams] }

// ConfigDeleteConfigParamsAt reads r through its fields.
func ConfigDeleteConfigParamsAt(r Ref[ConfigDeleteConfigParams]) ConfigDeleteConfigParamsRef {
	return ConfigDeleteConfigParamsRef{r}
}

func (r ConfigDeleteConfigParamsRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r ConfigDeleteConfigParamsRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

// ConfigDeleteConfigReturns is what ConfigDeleteConfig returns.
type ConfigDeleteConfigReturns struct {
	ValOf[ConfigDeleteConfigReturns] `json:"-"`
}

// ConfigDeleteConfigReturnsRef reads a ConfigDeleteConfigReturns through its fields.
type ConfigDeleteConfigReturnsRef struct{ Ref[ConfigDeleteConfigReturns] }

// ConfigDeleteConfigReturnsAt reads r through its fields.
func ConfigDeleteConfigReturnsAt(r Ref[ConfigDeleteConfigReturns]) ConfigDeleteConfigReturnsRef {
	return ConfigDeleteConfigReturnsRef{r}
}

// ConfigDeleteConfig is the action config.#DeleteConfig of vela/config.
var ConfigDeleteConfig = NewAction[ConfigDeleteConfigParams, ConfigDeleteConfigReturns]("vela/config", "config.#DeleteConfig")

// ConfigReadConfigParams is what ConfigReadConfig takes.
type ConfigReadConfigParams struct {
	ValOf[ConfigReadConfigParams] `json:"-"`
	Name                          Val[string] `json:"name,omitzero"`
	Namespace                     Val[string] `json:"namespace,omitzero"`
}

// ConfigReadConfigParamsRef reads a ConfigReadConfigParams through its fields.
type ConfigReadConfigParamsRef struct{ Ref[ConfigReadConfigParams] }

// ConfigReadConfigParamsAt reads r through its fields.
func ConfigReadConfigParamsAt(r Ref[ConfigReadConfigParams]) ConfigReadConfigParamsRef {
	return ConfigReadConfigParamsRef{r}
}

func (r ConfigReadConfigParamsRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r ConfigReadConfigParamsRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

// ConfigReadConfigReturns is what ConfigReadConfig returns.
type ConfigReadConfigReturns struct {
	ValOf[ConfigReadConfigReturns] `json:"-"`
	Config                         Val[map[string]any] `json:"config,omitzero"`
}

// ConfigReadConfigReturnsRef reads a ConfigReadConfigReturns through its fields.
type ConfigReadConfigReturnsRef struct{ Ref[ConfigReadConfigReturns] }

// ConfigReadConfigReturnsAt reads r through its fields.
func ConfigReadConfigReturnsAt(r Ref[ConfigReadConfigReturns]) ConfigReadConfigReturnsRef {
	return ConfigReadConfigReturnsRef{r}
}

func (r ConfigReadConfigReturnsRef) Config() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "config")
}

// ConfigReadConfig is the action config.#ReadConfig of vela/config.
var ConfigReadConfig = NewAction[ConfigReadConfigParams, ConfigReadConfigReturns]("vela/config", "config.#ReadConfig")

// ConfigListConfigParams is what ConfigListConfig takes.
type ConfigListConfigParams struct {
	ValOf[ConfigListConfigParams] `json:"-"`
	// Must query with the template
	Template  Val[string] `json:"template,omitzero"`
	Namespace Val[string] `json:"namespace,omitzero"`
}

// ConfigListConfigParamsRef reads a ConfigListConfigParams through its fields.
type ConfigListConfigParamsRef struct{ Ref[ConfigListConfigParams] }

// ConfigListConfigParamsAt reads r through its fields.
func ConfigListConfigParamsAt(r Ref[ConfigListConfigParams]) ConfigListConfigParamsRef {
	return ConfigListConfigParamsRef{r}
}

func (r ConfigListConfigParamsRef) Template() Ref[string] { return Child[string](r.Ref, "template") }

func (r ConfigListConfigParamsRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

// ConfigListConfigReturns is what ConfigListConfig returns.
type ConfigListConfigReturns struct {
	ValOf[ConfigListConfigReturns] `json:"-"`
	Configs                        Val[[]map[string]any] `json:"configs,omitzero"`
}

// ConfigListConfigReturnsRef reads a ConfigListConfigReturns through its fields.
type ConfigListConfigReturnsRef struct{ Ref[ConfigListConfigReturns] }

// ConfigListConfigReturnsAt reads r through its fields.
func ConfigListConfigReturnsAt(r Ref[ConfigListConfigReturns]) ConfigListConfigReturnsRef {
	return ConfigListConfigReturnsRef{r}
}

func (r ConfigListConfigReturnsRef) Configs() Ref[[]map[string]any] {
	return Child[[]map[string]any](r.Ref, "configs")
}

// ConfigListConfig is the action config.#ListConfig of vela/config.
var ConfigListConfig = NewAction[ConfigListConfigParams, ConfigListConfigReturns]("vela/config", "config.#ListConfig")

// EmailSendEmailParamsFrom is generated.
type EmailSendEmailParamsFrom struct {
	ValOf[EmailSendEmailParamsFrom] `json:"-"`
	// The address of the sender
	Address Val[string] `json:"address,omitzero"`
	// The alias of the sender
	Alias Val[string] `json:"alias,omitzero"`
	// The password of the sender
	Password Val[string] `json:"password,omitzero"`
	// The host of the sender server
	Host Val[string] `json:"host,omitzero"`
	// The port of the sender server
	Port Val[int] `json:"port,omitzero"`
}

// EmailSendEmailParamsFromRef reads a EmailSendEmailParamsFrom through its fields.
type EmailSendEmailParamsFromRef struct{ Ref[EmailSendEmailParamsFrom] }

// EmailSendEmailParamsFromAt reads r through its fields.
func EmailSendEmailParamsFromAt(r Ref[EmailSendEmailParamsFrom]) EmailSendEmailParamsFromRef {
	return EmailSendEmailParamsFromRef{r}
}

func (r EmailSendEmailParamsFromRef) Address() Ref[string] { return Child[string](r.Ref, "address") }

func (r EmailSendEmailParamsFromRef) Alias() Ref[string] { return Child[string](r.Ref, "alias") }

func (r EmailSendEmailParamsFromRef) Password() Ref[string] { return Child[string](r.Ref, "password") }

func (r EmailSendEmailParamsFromRef) Host() Ref[string] { return Child[string](r.Ref, "host") }

func (r EmailSendEmailParamsFromRef) Port() Ref[int] { return Child[int](r.Ref, "port") }

// EmailSendEmailParamsContent is generated.
type EmailSendEmailParamsContent struct {
	ValOf[EmailSendEmailParamsContent] `json:"-"`
	// The subject of the email
	Subject Val[string] `json:"subject,omitzero"`
	// The body of the email
	Body Val[string] `json:"body,omitzero"`
}

// EmailSendEmailParamsContentRef reads a EmailSendEmailParamsContent through its fields.
type EmailSendEmailParamsContentRef struct {
	Ref[EmailSendEmailParamsContent]
}

// EmailSendEmailParamsContentAt reads r through its fields.
func EmailSendEmailParamsContentAt(r Ref[EmailSendEmailParamsContent]) EmailSendEmailParamsContentRef {
	return EmailSendEmailParamsContentRef{r}
}

func (r EmailSendEmailParamsContentRef) Subject() Ref[string] { return Child[string](r.Ref, "subject") }

func (r EmailSendEmailParamsContentRef) Body() Ref[string] { return Child[string](r.Ref, "body") }

// EmailSendEmailParams is what EmailSendEmail takes.
type EmailSendEmailParams struct {
	ValOf[EmailSendEmailParams] `json:"-"`
	// The info of the sender
	From Val[EmailSendEmailParamsFrom] `json:"from,omitzero"`
	To   Val[[]string]                 `json:"to,omitzero"`
	// The content of the email
	Content Val[EmailSendEmailParamsContent] `json:"content,omitzero"`
}

// EmailSendEmailParamsRef reads a EmailSendEmailParams through its fields.
type EmailSendEmailParamsRef struct{ Ref[EmailSendEmailParams] }

// EmailSendEmailParamsAt reads r through its fields.
func EmailSendEmailParamsAt(r Ref[EmailSendEmailParams]) EmailSendEmailParamsRef {
	return EmailSendEmailParamsRef{r}
}

func (r EmailSendEmailParamsRef) From() EmailSendEmailParamsFromRef {
	return EmailSendEmailParamsFromAt(Child[EmailSendEmailParamsFrom](r.Ref, "from"))
}

func (r EmailSendEmailParamsRef) To() Ref[[]string] { return Child[[]string](r.Ref, "to") }

func (r EmailSendEmailParamsRef) Content() EmailSendEmailParamsContentRef {
	return EmailSendEmailParamsContentAt(Child[EmailSendEmailParamsContent](r.Ref, "content"))
}

// EmailSendEmailReturns is what EmailSendEmail returns.
type EmailSendEmailReturns struct {
	ValOf[EmailSendEmailReturns] `json:"-"`
}

// EmailSendEmailReturnsRef reads a EmailSendEmailReturns through its fields.
type EmailSendEmailReturnsRef struct{ Ref[EmailSendEmailReturns] }

// EmailSendEmailReturnsAt reads r through its fields.
func EmailSendEmailReturnsAt(r Ref[EmailSendEmailReturns]) EmailSendEmailReturnsRef {
	return EmailSendEmailReturnsRef{r}
}

// EmailSendEmail is the action email.#SendEmail of vela/email.
var EmailSendEmail = NewAction[EmailSendEmailParams, EmailSendEmailReturns]("vela/email", "email.#SendEmail")

// HelmRenderParamsChartAuthSecretRef is generated.
type HelmRenderParamsChartAuthSecretRef struct {
	ValOf[HelmRenderParamsChartAuthSecretRef] `json:"-"`
	// Secret name.
	Name Val[string] `json:"name,omitzero"`
	// Secret namespace. MAY be omitted (defaults to the Application namespace). When set, it MUST equal the Application namespace; the release namespace is refused.
	Namespace Val[string] `json:"namespace,omitzero"`
}

// HelmRenderParamsChartAuthSecretRefRef reads a HelmRenderParamsChartAuthSecretRef through its fields.
type HelmRenderParamsChartAuthSecretRefRef struct {
	Ref[HelmRenderParamsChartAuthSecretRef]
}

// HelmRenderParamsChartAuthSecretRefAt reads r through its fields.
func HelmRenderParamsChartAuthSecretRefAt(r Ref[HelmRenderParamsChartAuthSecretRef]) HelmRenderParamsChartAuthSecretRefRef {
	return HelmRenderParamsChartAuthSecretRefRef{r}
}

func (r HelmRenderParamsChartAuthSecretRefRef) Name() Ref[string] {
	return Child[string](r.Ref, "name")
}

func (r HelmRenderParamsChartAuthSecretRefRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

// HelmRenderParamsChartAuth is generated.
type HelmRenderParamsChartAuth struct {
	ValOf[HelmRenderParamsChartAuth] `json:"-"`
	// Reference to a Kubernetes Secret containing credentials.
	SecretRef Val[HelmRenderParamsChartAuthSecretRef] `json:"secretRef,omitzero"`
}

// HelmRenderParamsChartAuthRef reads a HelmRenderParamsChartAuth through its fields.
type HelmRenderParamsChartAuthRef struct{ Ref[HelmRenderParamsChartAuth] }

// HelmRenderParamsChartAuthAt reads r through its fields.
func HelmRenderParamsChartAuthAt(r Ref[HelmRenderParamsChartAuth]) HelmRenderParamsChartAuthRef {
	return HelmRenderParamsChartAuthRef{r}
}

func (r HelmRenderParamsChartAuthRef) SecretRef() HelmRenderParamsChartAuthSecretRefRef {
	return HelmRenderParamsChartAuthSecretRefAt(Child[HelmRenderParamsChartAuthSecretRef](r.Ref, "secretRef"))
}

// HelmRenderParamsChart is generated.
type HelmRenderParamsChart struct {
	ValOf[HelmRenderParamsChart] `json:"-"`
	// Chart location (OCI: "oci://...", URL: "https://.../*.tgz", Repo: "chartname")
	Source Val[string] `json:"source,omitzero"`
	// Repository URL for repository-based charts
	RepoURL Val[string] `json:"repoURL,omitzero"`
	// Version/tag for repository and OCI charts
	Version Val[string] `json:"version,omitzero"`
	// Authentication for private chart repositories. The referenced Secret MUST be one of: kubernetes.io/basic-auth, kubernetes.io/dockerconfigjson, kubernetes.io/tls, or Opaque. User-supplied bearer tokens MUST NOT be used with OCI sources; the registry performs its own Basic->Bearer exchange per the OCI Distribution Spec. Tokens are treated as opaque per RFC 7519.
	Auth Val[HelmRenderParamsChartAuth] `json:"auth,omitzero"`
}

// HelmRenderParamsChartRef reads a HelmRenderParamsChart through its fields.
type HelmRenderParamsChartRef struct{ Ref[HelmRenderParamsChart] }

// HelmRenderParamsChartAt reads r through its fields.
func HelmRenderParamsChartAt(r Ref[HelmRenderParamsChart]) HelmRenderParamsChartRef {
	return HelmRenderParamsChartRef{r}
}

func (r HelmRenderParamsChartRef) Source() Ref[string] { return Child[string](r.Ref, "source") }

func (r HelmRenderParamsChartRef) RepoURL() Ref[string] { return Child[string](r.Ref, "repoURL") }

func (r HelmRenderParamsChartRef) Version() Ref[string] { return Child[string](r.Ref, "version") }

func (r HelmRenderParamsChartRef) Auth() HelmRenderParamsChartAuthRef {
	return HelmRenderParamsChartAuthAt(Child[HelmRenderParamsChartAuth](r.Ref, "auth"))
}

// HelmRenderParamsRelease is generated.
type HelmRenderParamsRelease struct {
	ValOf[HelmRenderParamsRelease] `json:"-"`
	// Release name
	Name Val[string] `json:"name,omitzero"`
	// Target namespace
	Namespace Val[string] `json:"namespace,omitzero"`
}

// HelmRenderParamsReleaseRef reads a HelmRenderParamsRelease through its fields.
type HelmRenderParamsReleaseRef struct{ Ref[HelmRenderParamsRelease] }

// HelmRenderParamsReleaseAt reads r through its fields.
func HelmRenderParamsReleaseAt(r Ref[HelmRenderParamsRelease]) HelmRenderParamsReleaseRef {
	return HelmRenderParamsReleaseRef{r}
}

func (r HelmRenderParamsReleaseRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r HelmRenderParamsReleaseRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

// HelmRenderParamsValuesFrom is generated.
type HelmRenderParamsValuesFrom struct {
	ValOf[HelmRenderParamsValuesFrom] `json:"-"`
	// Source kind. Only Secret and ConfigMap are supported.
	Kind Val[string] `json:"kind,omitzero"`
	// Resource name
	Name Val[string] `json:"name,omitzero"`
	// Resource namespace. MAY be omitted (defaults to the Application namespace). When set, it MUST equal the Application namespace.
	Namespace Val[string] `json:"namespace,omitzero"`
	// Specific key in ConfigMap/Secret
	Key Val[string] `json:"key,omitzero"`
	// Don't fail if source doesn't exist
	Optional Val[bool] `json:"optional,omitzero"`
}

// HelmRenderParamsValuesFromRef reads a HelmRenderParamsValuesFrom through its fields.
type HelmRenderParamsValuesFromRef struct {
	Ref[HelmRenderParamsValuesFrom]
}

// HelmRenderParamsValuesFromAt reads r through its fields.
func HelmRenderParamsValuesFromAt(r Ref[HelmRenderParamsValuesFrom]) HelmRenderParamsValuesFromRef {
	return HelmRenderParamsValuesFromRef{r}
}

func (r HelmRenderParamsValuesFromRef) Kind() Ref[string] { return Child[string](r.Ref, "kind") }

func (r HelmRenderParamsValuesFromRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r HelmRenderParamsValuesFromRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

func (r HelmRenderParamsValuesFromRef) Key() Ref[string] { return Child[string](r.Ref, "key") }

func (r HelmRenderParamsValuesFromRef) Optional() Ref[bool] { return Child[bool](r.Ref, "optional") }

// HelmRenderParamsContext is generated.
type HelmRenderParamsContext struct {
	ValOf[HelmRenderParamsContext] `json:"-"`
	// Application name
	AppName Val[string] `json:"appName,omitzero"`
	// Application namespace
	AppNamespace Val[string] `json:"appNamespace,omitzero"`
	// Component name
	Name Val[string] `json:"name,omitzero"`
	// Component namespace
	Namespace Val[string] `json:"namespace,omitzero"`
	// Cluster the component is rendered for, the local cluster when unset
	Cluster Val[string] `json:"cluster,omitzero"`
}

// HelmRenderParamsContextRef reads a HelmRenderParamsContext through its fields.
type HelmRenderParamsContextRef struct{ Ref[HelmRenderParamsContext] }

// HelmRenderParamsContextAt reads r through its fields.
func HelmRenderParamsContextAt(r Ref[HelmRenderParamsContext]) HelmRenderParamsContextRef {
	return HelmRenderParamsContextRef{r}
}

func (r HelmRenderParamsContextRef) AppName() Ref[string] { return Child[string](r.Ref, "appName") }

func (r HelmRenderParamsContextRef) AppNamespace() Ref[string] {
	return Child[string](r.Ref, "appNamespace")
}

func (r HelmRenderParamsContextRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r HelmRenderParamsContextRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

func (r HelmRenderParamsContextRef) Cluster() Ref[string] { return Child[string](r.Ref, "cluster") }

// HelmRenderParamsOptionsCache is generated.
type HelmRenderParamsOptionsCache struct {
	ValOf[HelmRenderParamsOptionsCache] `json:"-"`
	// Cache key prefix
	Key Val[string] `json:"key,omitzero"`
	// TTL for all versions
	Ttl Val[string] `json:"ttl,omitzero"`
	// TTL for immutable versions
	ImmutableTTL Val[string] `json:"immutableTTL,omitzero"`
	// TTL for mutable versions
	MutableTTL Val[string] `json:"mutableTTL,omitzero"`
}

// HelmRenderParamsOptionsCacheRef reads a HelmRenderParamsOptionsCache through its fields.
type HelmRenderParamsOptionsCacheRef struct {
	Ref[HelmRenderParamsOptionsCache]
}

// HelmRenderParamsOptionsCacheAt reads r through its fields.
func HelmRenderParamsOptionsCacheAt(r Ref[HelmRenderParamsOptionsCache]) HelmRenderParamsOptionsCacheRef {
	return HelmRenderParamsOptionsCacheRef{r}
}

func (r HelmRenderParamsOptionsCacheRef) Key() Ref[string] { return Child[string](r.Ref, "key") }

func (r HelmRenderParamsOptionsCacheRef) Ttl() Ref[string] { return Child[string](r.Ref, "ttl") }

func (r HelmRenderParamsOptionsCacheRef) ImmutableTTL() Ref[string] {
	return Child[string](r.Ref, "immutableTTL")
}

func (r HelmRenderParamsOptionsCacheRef) MutableTTL() Ref[string] {
	return Child[string](r.Ref, "mutableTTL")
}

// HelmRenderParamsOptionsPostRenderKustomize is generated.
type HelmRenderParamsOptionsPostRenderKustomize struct {
	ValOf[HelmRenderParamsOptionsPostRenderKustomize] `json:"-"`
	Patches                                           Val[[]any] `json:"patches,omitzero"`
	PatchesJson6902                                   Val[[]any] `json:"patchesJson6902,omitzero"`
	PatchesStrategicMerge                             Val[[]any] `json:"patchesStrategicMerge,omitzero"`
	Images                                            Val[[]any] `json:"images,omitzero"`
	Replicas                                          Val[[]any] `json:"replicas,omitzero"`
}

// HelmRenderParamsOptionsPostRenderKustomizeRef reads a HelmRenderParamsOptionsPostRenderKustomize through its fields.
type HelmRenderParamsOptionsPostRenderKustomizeRef struct {
	Ref[HelmRenderParamsOptionsPostRenderKustomize]
}

// HelmRenderParamsOptionsPostRenderKustomizeAt reads r through its fields.
func HelmRenderParamsOptionsPostRenderKustomizeAt(r Ref[HelmRenderParamsOptionsPostRenderKustomize]) HelmRenderParamsOptionsPostRenderKustomizeRef {
	return HelmRenderParamsOptionsPostRenderKustomizeRef{r}
}

func (r HelmRenderParamsOptionsPostRenderKustomizeRef) Patches() Ref[[]any] {
	return Child[[]any](r.Ref, "patches")
}

func (r HelmRenderParamsOptionsPostRenderKustomizeRef) PatchesJson6902() Ref[[]any] {
	return Child[[]any](r.Ref, "patchesJson6902")
}

func (r HelmRenderParamsOptionsPostRenderKustomizeRef) PatchesStrategicMerge() Ref[[]any] {
	return Child[[]any](r.Ref, "patchesStrategicMerge")
}

func (r HelmRenderParamsOptionsPostRenderKustomizeRef) Images() Ref[[]any] {
	return Child[[]any](r.Ref, "images")
}

func (r HelmRenderParamsOptionsPostRenderKustomizeRef) Replicas() Ref[[]any] {
	return Child[[]any](r.Ref, "replicas")
}

// HelmRenderParamsOptionsPostRenderExec is generated.
type HelmRenderParamsOptionsPostRenderExec struct {
	ValOf[HelmRenderParamsOptionsPostRenderExec] `json:"-"`
	Command                                      Val[string] `json:"command,omitzero"`
	Args                                         Val[[]any]  `json:"args,omitzero"`
	Env                                          Val[[]any]  `json:"env,omitzero"`
}

// HelmRenderParamsOptionsPostRenderExecRef reads a HelmRenderParamsOptionsPostRenderExec through its fields.
type HelmRenderParamsOptionsPostRenderExecRef struct {
	Ref[HelmRenderParamsOptionsPostRenderExec]
}

// HelmRenderParamsOptionsPostRenderExecAt reads r through its fields.
func HelmRenderParamsOptionsPostRenderExecAt(r Ref[HelmRenderParamsOptionsPostRenderExec]) HelmRenderParamsOptionsPostRenderExecRef {
	return HelmRenderParamsOptionsPostRenderExecRef{r}
}

func (r HelmRenderParamsOptionsPostRenderExecRef) Command() Ref[string] {
	return Child[string](r.Ref, "command")
}

func (r HelmRenderParamsOptionsPostRenderExecRef) Args() Ref[[]any] {
	return Child[[]any](r.Ref, "args")
}

func (r HelmRenderParamsOptionsPostRenderExecRef) Env() Ref[[]any] { return Child[[]any](r.Ref, "env") }

// HelmRenderParamsOptionsPostRender is generated.
type HelmRenderParamsOptionsPostRender struct {
	ValOf[HelmRenderParamsOptionsPostRender] `json:"-"`
	// Kustomize patches
	Kustomize Val[HelmRenderParamsOptionsPostRenderKustomize] `json:"kustomize,omitzero"`
	// External binary
	Exec Val[HelmRenderParamsOptionsPostRenderExec] `json:"exec,omitzero"`
}

// HelmRenderParamsOptionsPostRenderRef reads a HelmRenderParamsOptionsPostRender through its fields.
type HelmRenderParamsOptionsPostRenderRef struct {
	Ref[HelmRenderParamsOptionsPostRender]
}

// HelmRenderParamsOptionsPostRenderAt reads r through its fields.
func HelmRenderParamsOptionsPostRenderAt(r Ref[HelmRenderParamsOptionsPostRender]) HelmRenderParamsOptionsPostRenderRef {
	return HelmRenderParamsOptionsPostRenderRef{r}
}

func (r HelmRenderParamsOptionsPostRenderRef) Kustomize() HelmRenderParamsOptionsPostRenderKustomizeRef {
	return HelmRenderParamsOptionsPostRenderKustomizeAt(Child[HelmRenderParamsOptionsPostRenderKustomize](r.Ref, "kustomize"))
}

func (r HelmRenderParamsOptionsPostRenderRef) Exec() HelmRenderParamsOptionsPostRenderExecRef {
	return HelmRenderParamsOptionsPostRenderExecAt(Child[HelmRenderParamsOptionsPostRenderExec](r.Ref, "exec"))
}

// HelmRenderParamsOptions is generated.
type HelmRenderParamsOptions struct {
	ValOf[HelmRenderParamsOptions] `json:"-"`
	// Install CRDs from the chart's crds/ directory
	IncludeCRDs Val[bool] `json:"includeCRDs,omitzero"`
	// Skip test resources
	SkipTests Val[bool] `json:"skipTests,omitzero"`
	// Skip hook resources
	SkipHooks Val[bool] `json:"skipHooks,omitzero"`
	// Create namespace if it doesn't exist
	CreateNamespace Val[bool] `json:"createNamespace,omitzero"`
	// Rendering and wait timeout (Helm SDK uses one value for both)
	Timeout Val[string] `json:"timeout,omitzero"`
	// Revisions to keep (upgrade-only; ignored on first install)
	MaxHistory Val[int] `json:"maxHistory,omitzero"`
	// Rollback on failure
	Atomic Val[bool] `json:"atomic,omitzero"`
	// Wait for resources to become ready
	Wait Val[bool] `json:"wait,omitzero"`
	// Force resource updates
	Force Val[bool] `json:"force,omitzero"`
	// Recreate pods (upgrade-only; ignored on first install)
	RecreatePods Val[bool] `json:"recreatePods,omitzero"`
	// Cleanup on failure (upgrade-only; ignored on first install)
	CleanupOnFail Val[bool] `json:"cleanupOnFail,omitzero"`
	// Cache configuration
	Cache Val[HelmRenderParamsOptionsCache] `json:"cache,omitzero"`
	// Post-rendering configuration
	PostRender Val[HelmRenderParamsOptionsPostRender] `json:"postRender,omitzero"`
}

// HelmRenderParamsOptionsRef reads a HelmRenderParamsOptions through its fields.
type HelmRenderParamsOptionsRef struct{ Ref[HelmRenderParamsOptions] }

// HelmRenderParamsOptionsAt reads r through its fields.
func HelmRenderParamsOptionsAt(r Ref[HelmRenderParamsOptions]) HelmRenderParamsOptionsRef {
	return HelmRenderParamsOptionsRef{r}
}

func (r HelmRenderParamsOptionsRef) IncludeCRDs() Ref[bool] { return Child[bool](r.Ref, "includeCRDs") }

func (r HelmRenderParamsOptionsRef) SkipTests() Ref[bool] { return Child[bool](r.Ref, "skipTests") }

func (r HelmRenderParamsOptionsRef) SkipHooks() Ref[bool] { return Child[bool](r.Ref, "skipHooks") }

func (r HelmRenderParamsOptionsRef) CreateNamespace() Ref[bool] {
	return Child[bool](r.Ref, "createNamespace")
}

func (r HelmRenderParamsOptionsRef) Timeout() Ref[string] { return Child[string](r.Ref, "timeout") }

func (r HelmRenderParamsOptionsRef) MaxHistory() Ref[int] { return Child[int](r.Ref, "maxHistory") }

func (r HelmRenderParamsOptionsRef) Atomic() Ref[bool] { return Child[bool](r.Ref, "atomic") }

func (r HelmRenderParamsOptionsRef) Wait() Ref[bool] { return Child[bool](r.Ref, "wait") }

func (r HelmRenderParamsOptionsRef) Force() Ref[bool] { return Child[bool](r.Ref, "force") }

func (r HelmRenderParamsOptionsRef) RecreatePods() Ref[bool] {
	return Child[bool](r.Ref, "recreatePods")
}

func (r HelmRenderParamsOptionsRef) CleanupOnFail() Ref[bool] {
	return Child[bool](r.Ref, "cleanupOnFail")
}

func (r HelmRenderParamsOptionsRef) Cache() HelmRenderParamsOptionsCacheRef {
	return HelmRenderParamsOptionsCacheAt(Child[HelmRenderParamsOptionsCache](r.Ref, "cache"))
}

func (r HelmRenderParamsOptionsRef) PostRender() HelmRenderParamsOptionsPostRenderRef {
	return HelmRenderParamsOptionsPostRenderAt(Child[HelmRenderParamsOptionsPostRender](r.Ref, "postRender"))
}

// HelmRenderParams is what HelmRender takes.
type HelmRenderParams struct {
	ValOf[HelmRenderParams] `json:"-"`
	// Chart source configuration
	Chart Val[HelmRenderParamsChart] `json:"chart,omitzero"`
	// Release configuration
	Release Val[HelmRenderParamsRelease] `json:"release,omitzero"`
	// Inline values for the chart
	Values Val[map[string]any] `json:"values,omitzero"`
	// Value sources to merge
	ValuesFrom Val[[]HelmRenderParamsValuesFrom] `json:"valuesFrom,omitzero"`
	// KubeVela ownership context — injected as labels on every deployed resource
	Context Val[HelmRenderParamsContext] `json:"context,omitzero"`
	// Rendering options
	Options Val[HelmRenderParamsOptions] `json:"options,omitzero"`
}

// HelmRenderParamsRef reads a HelmRenderParams through its fields.
type HelmRenderParamsRef struct{ Ref[HelmRenderParams] }

// HelmRenderParamsAt reads r through its fields.
func HelmRenderParamsAt(r Ref[HelmRenderParams]) HelmRenderParamsRef { return HelmRenderParamsRef{r} }

func (r HelmRenderParamsRef) Chart() HelmRenderParamsChartRef {
	return HelmRenderParamsChartAt(Child[HelmRenderParamsChart](r.Ref, "chart"))
}

func (r HelmRenderParamsRef) Release() HelmRenderParamsReleaseRef {
	return HelmRenderParamsReleaseAt(Child[HelmRenderParamsRelease](r.Ref, "release"))
}

func (r HelmRenderParamsRef) Values() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "values")
}

func (r HelmRenderParamsRef) ValuesFrom() Ref[[]HelmRenderParamsValuesFrom] {
	return Child[[]HelmRenderParamsValuesFrom](r.Ref, "valuesFrom")
}

func (r HelmRenderParamsRef) Context() HelmRenderParamsContextRef {
	return HelmRenderParamsContextAt(Child[HelmRenderParamsContext](r.Ref, "context"))
}

func (r HelmRenderParamsRef) Options() HelmRenderParamsOptionsRef {
	return HelmRenderParamsOptionsAt(Child[HelmRenderParamsOptions](r.Ref, "options"))
}

// HelmRenderReturnsResources is generated.
type HelmRenderReturnsResources struct {
	ValOf[HelmRenderReturnsResources] `json:"-"`
	ApiVersion                        Val[string]         `json:"apiVersion,omitzero"`
	Kind                              Val[string]         `json:"kind,omitzero"`
	Metadata                          Val[map[string]any] `json:"metadata,omitzero"`
}

// HelmRenderReturnsResourcesRef reads a HelmRenderReturnsResources through its fields.
type HelmRenderReturnsResourcesRef struct {
	Ref[HelmRenderReturnsResources]
}

// HelmRenderReturnsResourcesAt reads r through its fields.
func HelmRenderReturnsResourcesAt(r Ref[HelmRenderReturnsResources]) HelmRenderReturnsResourcesRef {
	return HelmRenderReturnsResourcesRef{r}
}

func (r HelmRenderReturnsResourcesRef) ApiVersion() Ref[string] {
	return Child[string](r.Ref, "apiVersion")
}

func (r HelmRenderReturnsResourcesRef) Kind() Ref[string] { return Child[string](r.Ref, "kind") }

func (r HelmRenderReturnsResourcesRef) Metadata() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "metadata")
}

// HelmRenderReturns is what HelmRender returns.
type HelmRenderReturns struct {
	ValOf[HelmRenderReturns] `json:"-"`
	// Rendered Kubernetes resources
	Resources Val[[]HelmRenderReturnsResources] `json:"resources,omitzero"`
	// Chart notes
	Notes Val[string] `json:"notes,omitzero"`
}

// HelmRenderReturnsRef reads a HelmRenderReturns through its fields.
type HelmRenderReturnsRef struct{ Ref[HelmRenderReturns] }

// HelmRenderReturnsAt reads r through its fields.
func HelmRenderReturnsAt(r Ref[HelmRenderReturns]) HelmRenderReturnsRef {
	return HelmRenderReturnsRef{r}
}

func (r HelmRenderReturnsRef) Resources() Ref[[]HelmRenderReturnsResources] {
	return Child[[]HelmRenderReturnsResources](r.Ref, "resources")
}

func (r HelmRenderReturnsRef) Notes() Ref[string] { return Child[string](r.Ref, "notes") }

// HelmRender is the action helm.#Render of vela/helm.
var HelmRender = NewAction[HelmRenderParams, HelmRenderReturns]("vela/helm", "helm.#Render")

// HttpHTTPDoParamsRequestRatelimiter is generated.
type HttpHTTPDoParamsRequestRatelimiter struct {
	ValOf[HttpHTTPDoParamsRequestRatelimiter] `json:"-"`
	Limit                                     Val[int]    `json:"limit,omitzero"`
	Period                                    Val[string] `json:"period,omitzero"`
}

// HttpHTTPDoParamsRequestRatelimiterRef reads a HttpHTTPDoParamsRequestRatelimiter through its fields.
type HttpHTTPDoParamsRequestRatelimiterRef struct {
	Ref[HttpHTTPDoParamsRequestRatelimiter]
}

// HttpHTTPDoParamsRequestRatelimiterAt reads r through its fields.
func HttpHTTPDoParamsRequestRatelimiterAt(r Ref[HttpHTTPDoParamsRequestRatelimiter]) HttpHTTPDoParamsRequestRatelimiterRef {
	return HttpHTTPDoParamsRequestRatelimiterRef{r}
}

func (r HttpHTTPDoParamsRequestRatelimiterRef) Limit() Ref[int] { return Child[int](r.Ref, "limit") }

func (r HttpHTTPDoParamsRequestRatelimiterRef) Period() Ref[string] {
	return Child[string](r.Ref, "period")
}

// HttpHTTPDoParamsRequestHeadersFromSecret is generated.
type HttpHTTPDoParamsRequestHeadersFromSecret struct {
	ValOf[HttpHTTPDoParamsRequestHeadersFromSecret] `json:"-"`
	Header                                          Val[string] `json:"header,omitzero"`
	Secret                                          Val[string] `json:"secret,omitzero"`
	Key                                             Val[string] `json:"key,omitzero"`
}

// HttpHTTPDoParamsRequestHeadersFromSecretRef reads a HttpHTTPDoParamsRequestHeadersFromSecret through its fields.
type HttpHTTPDoParamsRequestHeadersFromSecretRef struct {
	Ref[HttpHTTPDoParamsRequestHeadersFromSecret]
}

// HttpHTTPDoParamsRequestHeadersFromSecretAt reads r through its fields.
func HttpHTTPDoParamsRequestHeadersFromSecretAt(r Ref[HttpHTTPDoParamsRequestHeadersFromSecret]) HttpHTTPDoParamsRequestHeadersFromSecretRef {
	return HttpHTTPDoParamsRequestHeadersFromSecretRef{r}
}

func (r HttpHTTPDoParamsRequestHeadersFromSecretRef) Header() Ref[string] {
	return Child[string](r.Ref, "header")
}

func (r HttpHTTPDoParamsRequestHeadersFromSecretRef) Secret() Ref[string] {
	return Child[string](r.Ref, "secret")
}

func (r HttpHTTPDoParamsRequestHeadersFromSecretRef) Key() Ref[string] {
	return Child[string](r.Ref, "key")
}

// HttpHTTPDoParamsRequest is generated.
type HttpHTTPDoParamsRequest struct {
	ValOf[HttpHTTPDoParamsRequest] `json:"-"`
	// The timeout of this request, greater than 0 and at most the controller's maximum (60s by default); 3s when unset, or the maximum when that is lower
	Timeout Val[string] `json:"timeout,omitzero"`
	// The request body
	Body Val[string] `json:"body,omitzero"`
	// The header of the request
	Header Val[map[string]string] `json:"header,omitzero"`
	// The trailer of the request
	Trailer Val[map[string]string] `json:"trailer,omitzero"`
	// The rate limiter of the request
	Ratelimiter Val[HttpHTTPDoParamsRequestRatelimiter] `json:"ratelimiter,omitzero"`
	// Headers whose values are resolved from Kubernetes Secrets
	HeadersFromSecret Val[[]HttpHTTPDoParamsRequestHeadersFromSecret] `json:"headersFromSecret,omitzero"`
}

// HttpHTTPDoParamsRequestRef reads a HttpHTTPDoParamsRequest through its fields.
type HttpHTTPDoParamsRequestRef struct{ Ref[HttpHTTPDoParamsRequest] }

// HttpHTTPDoParamsRequestAt reads r through its fields.
func HttpHTTPDoParamsRequestAt(r Ref[HttpHTTPDoParamsRequest]) HttpHTTPDoParamsRequestRef {
	return HttpHTTPDoParamsRequestRef{r}
}

func (r HttpHTTPDoParamsRequestRef) Timeout() Ref[string] { return Child[string](r.Ref, "timeout") }

func (r HttpHTTPDoParamsRequestRef) Body() Ref[string] { return Child[string](r.Ref, "body") }

func (r HttpHTTPDoParamsRequestRef) Header() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "header")
}

func (r HttpHTTPDoParamsRequestRef) Trailer() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "trailer")
}

func (r HttpHTTPDoParamsRequestRef) Ratelimiter() HttpHTTPDoParamsRequestRatelimiterRef {
	return HttpHTTPDoParamsRequestRatelimiterAt(Child[HttpHTTPDoParamsRequestRatelimiter](r.Ref, "ratelimiter"))
}

func (r HttpHTTPDoParamsRequestRef) HeadersFromSecret() Ref[[]HttpHTTPDoParamsRequestHeadersFromSecret] {
	return Child[[]HttpHTTPDoParamsRequestHeadersFromSecret](r.Ref, "headersFromSecret")
}

// HttpHTTPDoParamsTls_config is generated.
type HttpHTTPDoParamsTls_config struct {
	ValOf[HttpHTTPDoParamsTls_config] `json:"-"`
	Secret                            Val[string] `json:"secret,omitzero"`
	Namespace                         Val[string] `json:"namespace,omitzero"`
}

// HttpHTTPDoParamsTls_configRef reads a HttpHTTPDoParamsTls_config through its fields.
type HttpHTTPDoParamsTls_configRef struct {
	Ref[HttpHTTPDoParamsTls_config]
}

// HttpHTTPDoParamsTls_configAt reads r through its fields.
func HttpHTTPDoParamsTls_configAt(r Ref[HttpHTTPDoParamsTls_config]) HttpHTTPDoParamsTls_configRef {
	return HttpHTTPDoParamsTls_configRef{r}
}

func (r HttpHTTPDoParamsTls_configRef) Secret() Ref[string] { return Child[string](r.Ref, "secret") }

func (r HttpHTTPDoParamsTls_configRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

// HttpHTTPDoParams is what HttpHTTPDo takes.
type HttpHTTPDoParams struct {
	ValOf[HttpHTTPDoParams] `json:"-"`
	// The method of HTTP request
	Method Val[string] `json:"method,omitzero"`
	// The url to request
	Url Val[string] `json:"url,omitzero"`
	// The request config
	Request    Val[HttpHTTPDoParamsRequest]    `json:"request,omitzero"`
	Tls_config Val[HttpHTTPDoParamsTls_config] `json:"tls_config,omitzero"`
}

// HttpHTTPDoParamsRef reads a HttpHTTPDoParams through its fields.
type HttpHTTPDoParamsRef struct{ Ref[HttpHTTPDoParams] }

// HttpHTTPDoParamsAt reads r through its fields.
func HttpHTTPDoParamsAt(r Ref[HttpHTTPDoParams]) HttpHTTPDoParamsRef { return HttpHTTPDoParamsRef{r} }

func (r HttpHTTPDoParamsRef) Method() Ref[string] { return Child[string](r.Ref, "method") }

func (r HttpHTTPDoParamsRef) Url() Ref[string] { return Child[string](r.Ref, "url") }

func (r HttpHTTPDoParamsRef) Request() HttpHTTPDoParamsRequestRef {
	return HttpHTTPDoParamsRequestAt(Child[HttpHTTPDoParamsRequest](r.Ref, "request"))
}

func (r HttpHTTPDoParamsRef) Tls_config() HttpHTTPDoParamsTls_configRef {
	return HttpHTTPDoParamsTls_configAt(Child[HttpHTTPDoParamsTls_config](r.Ref, "tls_config"))
}

// HttpHTTPDoReturns is what HttpHTTPDo returns.
type HttpHTTPDoReturns struct {
	ValOf[HttpHTTPDoReturns] `json:"-"`
	// The body of the response
	Body Val[string] `json:"body,omitzero"`
	// The header of the response
	Header Val[map[string][]string] `json:"header,omitzero"`
	// The trailer of the response
	Trailer Val[map[string][]string] `json:"trailer,omitzero"`
	// The status code of the response
	StatusCode Val[int] `json:"statusCode,omitzero"`
}

// HttpHTTPDoReturnsRef reads a HttpHTTPDoReturns through its fields.
type HttpHTTPDoReturnsRef struct{ Ref[HttpHTTPDoReturns] }

// HttpHTTPDoReturnsAt reads r through its fields.
func HttpHTTPDoReturnsAt(r Ref[HttpHTTPDoReturns]) HttpHTTPDoReturnsRef {
	return HttpHTTPDoReturnsRef{r}
}

func (r HttpHTTPDoReturnsRef) Body() Ref[string] { return Child[string](r.Ref, "body") }

func (r HttpHTTPDoReturnsRef) Header() Ref[map[string][]string] {
	return Child[map[string][]string](r.Ref, "header")
}

func (r HttpHTTPDoReturnsRef) Trailer() Ref[map[string][]string] {
	return Child[map[string][]string](r.Ref, "trailer")
}

func (r HttpHTTPDoReturnsRef) StatusCode() Ref[int] { return Child[int](r.Ref, "statusCode") }

// HttpHTTPDo is the action http.#HTTPDo of vela/http.
var HttpHTTPDo = NewAction[HttpHTTPDoParams, HttpHTTPDoReturns]("vela/http", "http.#HTTPDo")

// KubeApplyParams is what KubeApply takes.
type KubeApplyParams struct {
	ValOf[KubeApplyParams] `json:"-"`
	// The cluster to use
	Cluster Val[string] `json:"cluster,omitzero"`
	// The resource to apply
	Value Val[map[string]any] `json:"value,omitzero"`
	// The patcher that will be applied to the resource, you can define the strategy of list merge through comments. Reference doc here: https://kubevela.io/docs/platform-engineers/traits/patch-trait#patch-in-workflow-step
	Patch Val[map[string]any] `json:"patch,omitzero"`
}

// KubeApplyParamsRef reads a KubeApplyParams through its fields.
type KubeApplyParamsRef struct{ Ref[KubeApplyParams] }

// KubeApplyParamsAt reads r through its fields.
func KubeApplyParamsAt(r Ref[KubeApplyParams]) KubeApplyParamsRef { return KubeApplyParamsRef{r} }

func (r KubeApplyParamsRef) Cluster() Ref[string] { return Child[string](r.Ref, "cluster") }

func (r KubeApplyParamsRef) Value() Ref[map[string]any] { return Child[map[string]any](r.Ref, "value") }

func (r KubeApplyParamsRef) Patch() Ref[map[string]any] { return Child[map[string]any](r.Ref, "patch") }

// KubeApplyReturns is what KubeApply returns.
type KubeApplyReturns struct {
	ValOf[KubeApplyReturns] `json:"-"`
	// The resource after applied will be filled in this field after the action is executed
	Value Val[map[string]any] `json:"value,omitzero"`
	// The error message if the action failed
	Err Val[string] `json:"err,omitzero"`
}

// KubeApplyReturnsRef reads a KubeApplyReturns through its fields.
type KubeApplyReturnsRef struct{ Ref[KubeApplyReturns] }

// KubeApplyReturnsAt reads r through its fields.
func KubeApplyReturnsAt(r Ref[KubeApplyReturns]) KubeApplyReturnsRef { return KubeApplyReturnsRef{r} }

func (r KubeApplyReturnsRef) Value() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "value")
}

func (r KubeApplyReturnsRef) Err() Ref[string] { return Child[string](r.Ref, "err") }

// KubeApply is the action kube.#Apply of vela/kube.
var KubeApply = NewAction[KubeApplyParams, KubeApplyReturns]("vela/kube", "kube.#Apply")

// KubePatchParams is what KubePatch takes.
type KubePatchParams struct {
	ValOf[KubePatchParams] `json:"-"`
	// The cluster to use
	Cluster Val[string] `json:"cluster,omitzero"`
	// The resource to patch, we'll first get the resource from the cluster, then apply the patcher to it
	Value Val[map[string]any] `json:"value,omitzero"`
	// The patcher that will be applied to the resource, you can define the strategy of list merge through comments. Reference doc here: https://kubevela.io/docs/platform-engineers/traits/patch-trait#patch-in-workflow-step
	Patch Val[map[string]any] `json:"patch,omitzero"`
}

// KubePatchParamsRef reads a KubePatchParams through its fields.
type KubePatchParamsRef struct{ Ref[KubePatchParams] }

// KubePatchParamsAt reads r through its fields.
func KubePatchParamsAt(r Ref[KubePatchParams]) KubePatchParamsRef { return KubePatchParamsRef{r} }

func (r KubePatchParamsRef) Cluster() Ref[string] { return Child[string](r.Ref, "cluster") }

func (r KubePatchParamsRef) Value() Ref[map[string]any] { return Child[map[string]any](r.Ref, "value") }

func (r KubePatchParamsRef) Patch() Ref[map[string]any] { return Child[map[string]any](r.Ref, "patch") }

// KubePatchReturns is what KubePatch returns.
type KubePatchReturns struct {
	ValOf[KubePatchReturns] `json:"-"`
	// The resource after patched will be filled in this field after the action is executed
	Result Val[map[string]any] `json:"result,omitzero"`
}

// KubePatchReturnsRef reads a KubePatchReturns through its fields.
type KubePatchReturnsRef struct{ Ref[KubePatchReturns] }

// KubePatchReturnsAt reads r through its fields.
func KubePatchReturnsAt(r Ref[KubePatchReturns]) KubePatchReturnsRef { return KubePatchReturnsRef{r} }

func (r KubePatchReturnsRef) Result() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "result")
}

// KubePatch is the action kube.#Patch of vela/kube.
var KubePatch = NewAction[KubePatchParams, KubePatchReturns]("vela/kube", "kube.#Patch")

// KubeApplyInParallelParams is what KubeApplyInParallel takes.
type KubeApplyInParallelParams struct {
	ValOf[KubeApplyInParallelParams] `json:"-"`
	// The cluster to use
	Cluster Val[string] `json:"cluster,omitzero"`
	// The resources to apply in parallel
	Value Val[[]map[string]any] `json:"value,omitzero"`
}

// KubeApplyInParallelParamsRef reads a KubeApplyInParallelParams through its fields.
type KubeApplyInParallelParamsRef struct{ Ref[KubeApplyInParallelParams] }

// KubeApplyInParallelParamsAt reads r through its fields.
func KubeApplyInParallelParamsAt(r Ref[KubeApplyInParallelParams]) KubeApplyInParallelParamsRef {
	return KubeApplyInParallelParamsRef{r}
}

func (r KubeApplyInParallelParamsRef) Cluster() Ref[string] { return Child[string](r.Ref, "cluster") }

func (r KubeApplyInParallelParamsRef) Value() Ref[[]map[string]any] {
	return Child[[]map[string]any](r.Ref, "value")
}

// KubeApplyInParallelReturns is what KubeApplyInParallel returns.
type KubeApplyInParallelReturns struct {
	ValOf[KubeApplyInParallelReturns] `json:"-"`
	// The resource after applied will be filled in this field after the action is executed
	Value Val[[]map[string]any] `json:"value,omitzero"`
}

// KubeApplyInParallelReturnsRef reads a KubeApplyInParallelReturns through its fields.
type KubeApplyInParallelReturnsRef struct {
	Ref[KubeApplyInParallelReturns]
}

// KubeApplyInParallelReturnsAt reads r through its fields.
func KubeApplyInParallelReturnsAt(r Ref[KubeApplyInParallelReturns]) KubeApplyInParallelReturnsRef {
	return KubeApplyInParallelReturnsRef{r}
}

func (r KubeApplyInParallelReturnsRef) Value() Ref[[]map[string]any] {
	return Child[[]map[string]any](r.Ref, "value")
}

// KubeApplyInParallel is the action kube.#ApplyInParallel of vela/kube.
var KubeApplyInParallel = NewAction[KubeApplyInParallelParams, KubeApplyInParallelReturns]("vela/kube", "kube.#ApplyInParallel")

// KubeReadParams is what KubeRead takes.
type KubeReadParams struct {
	ValOf[KubeReadParams] `json:"-"`
	// The cluster to use
	Cluster Val[string] `json:"cluster,omitzero"`
	// The resource to read, this field will be filled with the resource read from the cluster after the action is executed
	Value Val[map[string]any] `json:"value,omitzero"`
}

// KubeReadParamsRef reads a KubeReadParams through its fields.
type KubeReadParamsRef struct{ Ref[KubeReadParams] }

// KubeReadParamsAt reads r through its fields.
func KubeReadParamsAt(r Ref[KubeReadParams]) KubeReadParamsRef { return KubeReadParamsRef{r} }

func (r KubeReadParamsRef) Cluster() Ref[string] { return Child[string](r.Ref, "cluster") }

func (r KubeReadParamsRef) Value() Ref[map[string]any] { return Child[map[string]any](r.Ref, "value") }

// KubeReadReturns is what KubeRead returns.
type KubeReadReturns struct {
	ValOf[KubeReadReturns] `json:"-"`
	// The read resource will be filled in this field after the action is executed
	Value Val[map[string]any] `json:"value,omitzero"`
	// The error message if the action failed
	Err Val[string] `json:"err,omitzero"`
}

// KubeReadReturnsRef reads a KubeReadReturns through its fields.
type KubeReadReturnsRef struct{ Ref[KubeReadReturns] }

// KubeReadReturnsAt reads r through its fields.
func KubeReadReturnsAt(r Ref[KubeReadReturns]) KubeReadReturnsRef { return KubeReadReturnsRef{r} }

func (r KubeReadReturnsRef) Value() Ref[map[string]any] { return Child[map[string]any](r.Ref, "value") }

func (r KubeReadReturnsRef) Err() Ref[string] { return Child[string](r.Ref, "err") }

// KubeRead is the action kube.#Read of vela/kube.
var KubeRead = NewAction[KubeReadParams, KubeReadReturns]("vela/kube", "kube.#Read")

// KubeListParamsResource is generated.
type KubeListParamsResource struct {
	ValOf[KubeListParamsResource] `json:"-"`
	// The api version of the resource
	ApiVersion Val[string] `json:"apiVersion,omitzero"`
	// The kind of the resource
	Kind Val[string] `json:"kind,omitzero"`
}

// KubeListParamsResourceRef reads a KubeListParamsResource through its fields.
type KubeListParamsResourceRef struct{ Ref[KubeListParamsResource] }

// KubeListParamsResourceAt reads r through its fields.
func KubeListParamsResourceAt(r Ref[KubeListParamsResource]) KubeListParamsResourceRef {
	return KubeListParamsResourceRef{r}
}

func (r KubeListParamsResourceRef) ApiVersion() Ref[string] {
	return Child[string](r.Ref, "apiVersion")
}

func (r KubeListParamsResourceRef) Kind() Ref[string] { return Child[string](r.Ref, "kind") }

// KubeListParamsFilter is generated.
type KubeListParamsFilter struct {
	ValOf[KubeListParamsFilter] `json:"-"`
	// The namespace to list the resources
	Namespace Val[string] `json:"namespace,omitzero"`
	// The label selector to filter the resources
	MatchingLabels Val[map[string]any] `json:"matchingLabels,omitzero"`
}

// KubeListParamsFilterRef reads a KubeListParamsFilter through its fields.
type KubeListParamsFilterRef struct{ Ref[KubeListParamsFilter] }

// KubeListParamsFilterAt reads r through its fields.
func KubeListParamsFilterAt(r Ref[KubeListParamsFilter]) KubeListParamsFilterRef {
	return KubeListParamsFilterRef{r}
}

func (r KubeListParamsFilterRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

func (r KubeListParamsFilterRef) MatchingLabels() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "matchingLabels")
}

// KubeListParams is what KubeList takes.
type KubeListParams struct {
	ValOf[KubeListParams] `json:"-"`
	// The cluster to use
	Cluster Val[string] `json:"cluster,omitzero"`
	// The resource to list
	Resource Val[KubeListParamsResource] `json:"resource,omitzero"`
	// The filter to list the resources
	Filter Val[KubeListParamsFilter] `json:"filter,omitzero"`
}

// KubeListParamsRef reads a KubeListParams through its fields.
type KubeListParamsRef struct{ Ref[KubeListParams] }

// KubeListParamsAt reads r through its fields.
func KubeListParamsAt(r Ref[KubeListParams]) KubeListParamsRef { return KubeListParamsRef{r} }

func (r KubeListParamsRef) Cluster() Ref[string] { return Child[string](r.Ref, "cluster") }

func (r KubeListParamsRef) Resource() KubeListParamsResourceRef {
	return KubeListParamsResourceAt(Child[KubeListParamsResource](r.Ref, "resource"))
}

func (r KubeListParamsRef) Filter() KubeListParamsFilterRef {
	return KubeListParamsFilterAt(Child[KubeListParamsFilter](r.Ref, "filter"))
}

// KubeListReturns is what KubeList returns.
type KubeListReturns struct {
	ValOf[KubeListReturns] `json:"-"`
	// The listed resources will be filled in this field after the action is executed
	Values Val[map[string]any] `json:"values,omitzero"`
	// The error message if the action failed
	Err Val[string] `json:"err,omitzero"`
}

// KubeListReturnsRef reads a KubeListReturns through its fields.
type KubeListReturnsRef struct{ Ref[KubeListReturns] }

// KubeListReturnsAt reads r through its fields.
func KubeListReturnsAt(r Ref[KubeListReturns]) KubeListReturnsRef { return KubeListReturnsRef{r} }

func (r KubeListReturnsRef) Values() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "values")
}

func (r KubeListReturnsRef) Err() Ref[string] { return Child[string](r.Ref, "err") }

// KubeList is the action kube.#List of vela/kube.
var KubeList = NewAction[KubeListParams, KubeListReturns]("vela/kube", "kube.#List")

// KubeDeleteParamsValueMetadata is generated.
type KubeDeleteParamsValueMetadata struct {
	ValOf[KubeDeleteParamsValueMetadata] `json:"-"`
	// The name of the resource
	Name Val[string] `json:"name,omitzero"`
	// The namespace of the resource
	Namespace Val[string] `json:"namespace,omitzero"`
}

// KubeDeleteParamsValueMetadataRef reads a KubeDeleteParamsValueMetadata through its fields.
type KubeDeleteParamsValueMetadataRef struct {
	Ref[KubeDeleteParamsValueMetadata]
}

// KubeDeleteParamsValueMetadataAt reads r through its fields.
func KubeDeleteParamsValueMetadataAt(r Ref[KubeDeleteParamsValueMetadata]) KubeDeleteParamsValueMetadataRef {
	return KubeDeleteParamsValueMetadataRef{r}
}

func (r KubeDeleteParamsValueMetadataRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r KubeDeleteParamsValueMetadataRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

// KubeDeleteParamsValue is generated.
type KubeDeleteParamsValue struct {
	ValOf[KubeDeleteParamsValue] `json:"-"`
	// The api version of the resource
	ApiVersion Val[string] `json:"apiVersion,omitzero"`
	// The kind of the resource
	Kind Val[string] `json:"kind,omitzero"`
	// The metadata of the resource
	Metadata Val[KubeDeleteParamsValueMetadata] `json:"metadata,omitzero"`
}

// KubeDeleteParamsValueRef reads a KubeDeleteParamsValue through its fields.
type KubeDeleteParamsValueRef struct{ Ref[KubeDeleteParamsValue] }

// KubeDeleteParamsValueAt reads r through its fields.
func KubeDeleteParamsValueAt(r Ref[KubeDeleteParamsValue]) KubeDeleteParamsValueRef {
	return KubeDeleteParamsValueRef{r}
}

func (r KubeDeleteParamsValueRef) ApiVersion() Ref[string] { return Child[string](r.Ref, "apiVersion") }

func (r KubeDeleteParamsValueRef) Kind() Ref[string] { return Child[string](r.Ref, "kind") }

func (r KubeDeleteParamsValueRef) Metadata() KubeDeleteParamsValueMetadataRef {
	return KubeDeleteParamsValueMetadataAt(Child[KubeDeleteParamsValueMetadata](r.Ref, "metadata"))
}

// KubeDeleteParamsFilter is generated.
type KubeDeleteParamsFilter struct {
	ValOf[KubeDeleteParamsFilter] `json:"-"`
	// The namespace to list the resources
	Namespace Val[string] `json:"namespace,omitzero"`
	// The label selector to filter the resources
	MatchingLabels Val[map[string]any] `json:"matchingLabels,omitzero"`
}

// KubeDeleteParamsFilterRef reads a KubeDeleteParamsFilter through its fields.
type KubeDeleteParamsFilterRef struct{ Ref[KubeDeleteParamsFilter] }

// KubeDeleteParamsFilterAt reads r through its fields.
func KubeDeleteParamsFilterAt(r Ref[KubeDeleteParamsFilter]) KubeDeleteParamsFilterRef {
	return KubeDeleteParamsFilterRef{r}
}

func (r KubeDeleteParamsFilterRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

func (r KubeDeleteParamsFilterRef) MatchingLabels() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "matchingLabels")
}

// KubeDeleteParams is what KubeDelete takes.
type KubeDeleteParams struct {
	ValOf[KubeDeleteParams] `json:"-"`
	// The cluster to use
	Cluster Val[string] `json:"cluster,omitzero"`
	// The resource to delete
	Value Val[KubeDeleteParamsValue] `json:"value,omitzero"`
	// The filter to delete the resources
	Filter Val[KubeDeleteParamsFilter] `json:"filter,omitzero"`
}

// KubeDeleteParamsRef reads a KubeDeleteParams through its fields.
type KubeDeleteParamsRef struct{ Ref[KubeDeleteParams] }

// KubeDeleteParamsAt reads r through its fields.
func KubeDeleteParamsAt(r Ref[KubeDeleteParams]) KubeDeleteParamsRef { return KubeDeleteParamsRef{r} }

func (r KubeDeleteParamsRef) Cluster() Ref[string] { return Child[string](r.Ref, "cluster") }

func (r KubeDeleteParamsRef) Value() KubeDeleteParamsValueRef {
	return KubeDeleteParamsValueAt(Child[KubeDeleteParamsValue](r.Ref, "value"))
}

func (r KubeDeleteParamsRef) Filter() KubeDeleteParamsFilterRef {
	return KubeDeleteParamsFilterAt(Child[KubeDeleteParamsFilter](r.Ref, "filter"))
}

// KubeDeleteReturns is what KubeDelete returns.
type KubeDeleteReturns struct {
	ValOf[KubeDeleteReturns] `json:"-"`
	// The deleted resource will be filled in this field after the action is executed
	Value Val[map[string]any] `json:"value,omitzero"`
	// The error message if the action failed
	Err Val[string] `json:"err,omitzero"`
}

// KubeDeleteReturnsRef reads a KubeDeleteReturns through its fields.
type KubeDeleteReturnsRef struct{ Ref[KubeDeleteReturns] }

// KubeDeleteReturnsAt reads r through its fields.
func KubeDeleteReturnsAt(r Ref[KubeDeleteReturns]) KubeDeleteReturnsRef {
	return KubeDeleteReturnsRef{r}
}

func (r KubeDeleteReturnsRef) Value() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "value")
}

func (r KubeDeleteReturnsRef) Err() Ref[string] { return Child[string](r.Ref, "err") }

// KubeDelete is the action kube.#Delete of vela/kube.
var KubeDelete = NewAction[KubeDeleteParams, KubeDeleteReturns]("vela/kube", "kube.#Delete")

// MetricsPromCheckParams is what MetricsPromCheck takes.
type MetricsPromCheckParams struct {
	ValOf[MetricsPromCheckParams] `json:"-"`
	Query                         Val[string] `json:"query,omitzero"`
	MetricEndpoint                Val[string] `json:"metricEndpoint,omitzero"`
	Condition                     Val[string] `json:"condition,omitzero"`
	FailDuration                  Val[string] `json:"failDuration,omitzero"`
	Duration                      Val[string] `json:"duration,omitzero"`
}

// MetricsPromCheckParamsRef reads a MetricsPromCheckParams through its fields.
type MetricsPromCheckParamsRef struct{ Ref[MetricsPromCheckParams] }

// MetricsPromCheckParamsAt reads r through its fields.
func MetricsPromCheckParamsAt(r Ref[MetricsPromCheckParams]) MetricsPromCheckParamsRef {
	return MetricsPromCheckParamsRef{r}
}

func (r MetricsPromCheckParamsRef) Query() Ref[string] { return Child[string](r.Ref, "query") }

func (r MetricsPromCheckParamsRef) MetricEndpoint() Ref[string] {
	return Child[string](r.Ref, "metricEndpoint")
}

func (r MetricsPromCheckParamsRef) Condition() Ref[string] { return Child[string](r.Ref, "condition") }

func (r MetricsPromCheckParamsRef) FailDuration() Ref[string] {
	return Child[string](r.Ref, "failDuration")
}

func (r MetricsPromCheckParamsRef) Duration() Ref[string] { return Child[string](r.Ref, "duration") }

// MetricsPromCheckReturns is what MetricsPromCheck returns.
type MetricsPromCheckReturns struct {
	ValOf[MetricsPromCheckReturns] `json:"-"`
	Message                        Val[string] `json:"message,omitzero"`
	Failed                         Val[bool]   `json:"failed,omitzero"`
	Result                         Val[bool]   `json:"result,omitzero"`
}

// MetricsPromCheckReturnsRef reads a MetricsPromCheckReturns through its fields.
type MetricsPromCheckReturnsRef struct{ Ref[MetricsPromCheckReturns] }

// MetricsPromCheckReturnsAt reads r through its fields.
func MetricsPromCheckReturnsAt(r Ref[MetricsPromCheckReturns]) MetricsPromCheckReturnsRef {
	return MetricsPromCheckReturnsRef{r}
}

func (r MetricsPromCheckReturnsRef) Message() Ref[string] { return Child[string](r.Ref, "message") }

func (r MetricsPromCheckReturnsRef) Failed() Ref[bool] { return Child[bool](r.Ref, "failed") }

func (r MetricsPromCheckReturnsRef) Result() Ref[bool] { return Child[bool](r.Ref, "result") }

// MetricsPromCheck is the action metrics.#PromCheck of vela/metrics.
var MetricsPromCheck = NewAction[MetricsPromCheckParams, MetricsPromCheckReturns]("vela/metrics", "metrics.#PromCheck")

// ModuleRenderParamsPlacement is generated.
type ModuleRenderParamsPlacement struct {
	ValOf[ModuleRenderParamsPlacement] `json:"-"`
	Clusters                           Val[[]string]          `json:"clusters,omitzero"`
	ClusterLabelSelector               Val[map[string]string] `json:"clusterLabelSelector,omitzero"`
	AllowEmpty                         Val[bool]              `json:"allowEmpty,omitzero"`
}

// ModuleRenderParamsPlacementRef reads a ModuleRenderParamsPlacement through its fields.
type ModuleRenderParamsPlacementRef struct {
	Ref[ModuleRenderParamsPlacement]
}

// ModuleRenderParamsPlacementAt reads r through its fields.
func ModuleRenderParamsPlacementAt(r Ref[ModuleRenderParamsPlacement]) ModuleRenderParamsPlacementRef {
	return ModuleRenderParamsPlacementRef{r}
}

func (r ModuleRenderParamsPlacementRef) Clusters() Ref[[]string] {
	return Child[[]string](r.Ref, "clusters")
}

func (r ModuleRenderParamsPlacementRef) ClusterLabelSelector() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "clusterLabelSelector")
}

func (r ModuleRenderParamsPlacementRef) AllowEmpty() Ref[bool] {
	return Child[bool](r.Ref, "allowEmpty")
}

// ModuleRenderParams is what ModuleRender takes.
type ModuleRenderParams struct {
	ValOf[ModuleRenderParams] `json:"-"`
	Module                    Val[string]                      `json:"module,omitzero"`
	Registry                  Val[string]                      `json:"registry,omitzero"`
	Namespace                 Val[string]                      `json:"namespace,omitzero"`
	Version                   Val[string]                      `json:"version,omitzero"`
	Placement                 Val[ModuleRenderParamsPlacement] `json:"placement,omitzero"`
}

// ModuleRenderParamsRef reads a ModuleRenderParams through its fields.
type ModuleRenderParamsRef struct{ Ref[ModuleRenderParams] }

// ModuleRenderParamsAt reads r through its fields.
func ModuleRenderParamsAt(r Ref[ModuleRenderParams]) ModuleRenderParamsRef {
	return ModuleRenderParamsRef{r}
}

func (r ModuleRenderParamsRef) Module() Ref[string] { return Child[string](r.Ref, "module") }

func (r ModuleRenderParamsRef) Registry() Ref[string] { return Child[string](r.Ref, "registry") }

func (r ModuleRenderParamsRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

func (r ModuleRenderParamsRef) Version() Ref[string] { return Child[string](r.Ref, "version") }

func (r ModuleRenderParamsRef) Placement() ModuleRenderParamsPlacementRef {
	return ModuleRenderParamsPlacementAt(Child[ModuleRenderParamsPlacement](r.Ref, "placement"))
}

// ModuleRenderReturns is what ModuleRender returns.
type ModuleRenderReturns struct {
	ValOf[ModuleRenderReturns] `json:"-"`
	Application                Val[map[string]any] `json:"application,omitzero"`
}

// ModuleRenderReturnsRef reads a ModuleRenderReturns through its fields.
type ModuleRenderReturnsRef struct{ Ref[ModuleRenderReturns] }

// ModuleRenderReturnsAt reads r through its fields.
func ModuleRenderReturnsAt(r Ref[ModuleRenderReturns]) ModuleRenderReturnsRef {
	return ModuleRenderReturnsRef{r}
}

func (r ModuleRenderReturnsRef) Application() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "application")
}

// ModuleRender is the action module.#Render of vela/module.
var ModuleRender = NewAction[ModuleRenderParams, ModuleRenderReturns]("vela/module", "module.#Render")

// MulticlusterListClustersParams is what MulticlusterListClusters takes.
type MulticlusterListClustersParams struct {
	ValOf[MulticlusterListClustersParams] `json:"-"`
}

// MulticlusterListClustersParamsRef reads a MulticlusterListClustersParams through its fields.
type MulticlusterListClustersParamsRef struct {
	Ref[MulticlusterListClustersParams]
}

// MulticlusterListClustersParamsAt reads r through its fields.
func MulticlusterListClustersParamsAt(r Ref[MulticlusterListClustersParams]) MulticlusterListClustersParamsRef {
	return MulticlusterListClustersParamsRef{r}
}

// MulticlusterListClustersReturnsOutputs is generated.
type MulticlusterListClustersReturnsOutputs struct {
	ValOf[MulticlusterListClustersReturnsOutputs] `json:"-"`
	Clusters                                      Val[[]string] `json:"clusters,omitzero"`
}

// MulticlusterListClustersReturnsOutputsRef reads a MulticlusterListClustersReturnsOutputs through its fields.
type MulticlusterListClustersReturnsOutputsRef struct {
	Ref[MulticlusterListClustersReturnsOutputs]
}

// MulticlusterListClustersReturnsOutputsAt reads r through its fields.
func MulticlusterListClustersReturnsOutputsAt(r Ref[MulticlusterListClustersReturnsOutputs]) MulticlusterListClustersReturnsOutputsRef {
	return MulticlusterListClustersReturnsOutputsRef{r}
}

func (r MulticlusterListClustersReturnsOutputsRef) Clusters() Ref[[]string] {
	return Child[[]string](r.Ref, "clusters")
}

// MulticlusterListClustersReturns is what MulticlusterListClusters returns.
type MulticlusterListClustersReturns struct {
	ValOf[MulticlusterListClustersReturns] `json:"-"`
	Outputs                                Val[MulticlusterListClustersReturnsOutputs] `json:"outputs,omitzero"`
}

// MulticlusterListClustersReturnsRef reads a MulticlusterListClustersReturns through its fields.
type MulticlusterListClustersReturnsRef struct {
	Ref[MulticlusterListClustersReturns]
}

// MulticlusterListClustersReturnsAt reads r through its fields.
func MulticlusterListClustersReturnsAt(r Ref[MulticlusterListClustersReturns]) MulticlusterListClustersReturnsRef {
	return MulticlusterListClustersReturnsRef{r}
}

func (r MulticlusterListClustersReturnsRef) Outputs() MulticlusterListClustersReturnsOutputsRef {
	return MulticlusterListClustersReturnsOutputsAt(Child[MulticlusterListClustersReturnsOutputs](r.Ref, "outputs"))
}

// MulticlusterListClusters is the action multicluster.#ListClusters of vela/multicluster.
var MulticlusterListClusters = NewAction[MulticlusterListClustersParams, MulticlusterListClustersReturns]("vela/multicluster", "multicluster.#ListClusters")

// MulticlusterGetPlacementsFromTopologyPoliciesParams is what MulticlusterGetPlacementsFromTopologyPolicies takes.
type MulticlusterGetPlacementsFromTopologyPoliciesParams struct {
	ValOf[MulticlusterGetPlacementsFromTopologyPoliciesParams] `json:"-"`
	Policies                                                   Val[[]string] `json:"policies,omitzero"`
}

// MulticlusterGetPlacementsFromTopologyPoliciesParamsRef reads a MulticlusterGetPlacementsFromTopologyPoliciesParams through its fields.
type MulticlusterGetPlacementsFromTopologyPoliciesParamsRef struct {
	Ref[MulticlusterGetPlacementsFromTopologyPoliciesParams]
}

// MulticlusterGetPlacementsFromTopologyPoliciesParamsAt reads r through its fields.
func MulticlusterGetPlacementsFromTopologyPoliciesParamsAt(r Ref[MulticlusterGetPlacementsFromTopologyPoliciesParams]) MulticlusterGetPlacementsFromTopologyPoliciesParamsRef {
	return MulticlusterGetPlacementsFromTopologyPoliciesParamsRef{r}
}

func (r MulticlusterGetPlacementsFromTopologyPoliciesParamsRef) Policies() Ref[[]string] {
	return Child[[]string](r.Ref, "policies")
}

// MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacements is generated.
type MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacements struct {
	ValOf[MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacements] `json:"-"`
	Cluster                                                               Val[string] `json:"cluster,omitzero"`
	Namespace                                                             Val[string] `json:"namespace,omitzero"`
}

// MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacementsRef reads a MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacements through its fields.
type MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacementsRef struct {
	Ref[MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacements]
}

// MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacementsAt reads r through its fields.
func MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacementsAt(r Ref[MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacements]) MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacementsRef {
	return MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacementsRef{r}
}

func (r MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacementsRef) Cluster() Ref[string] {
	return Child[string](r.Ref, "cluster")
}

func (r MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacementsRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

// MulticlusterGetPlacementsFromTopologyPoliciesReturns is what MulticlusterGetPlacementsFromTopologyPolicies returns.
type MulticlusterGetPlacementsFromTopologyPoliciesReturns struct {
	ValOf[MulticlusterGetPlacementsFromTopologyPoliciesReturns] `json:"-"`
	Placements                                                  Val[[]MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacements] `json:"placements,omitzero"`
}

// MulticlusterGetPlacementsFromTopologyPoliciesReturnsRef reads a MulticlusterGetPlacementsFromTopologyPoliciesReturns through its fields.
type MulticlusterGetPlacementsFromTopologyPoliciesReturnsRef struct {
	Ref[MulticlusterGetPlacementsFromTopologyPoliciesReturns]
}

// MulticlusterGetPlacementsFromTopologyPoliciesReturnsAt reads r through its fields.
func MulticlusterGetPlacementsFromTopologyPoliciesReturnsAt(r Ref[MulticlusterGetPlacementsFromTopologyPoliciesReturns]) MulticlusterGetPlacementsFromTopologyPoliciesReturnsRef {
	return MulticlusterGetPlacementsFromTopologyPoliciesReturnsRef{r}
}

func (r MulticlusterGetPlacementsFromTopologyPoliciesReturnsRef) Placements() Ref[[]MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacements] {
	return Child[[]MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacements](r.Ref, "placements")
}

// MulticlusterGetPlacementsFromTopologyPolicies is the action multicluster.#GetPlacementsFromTopologyPolicies of vela/multicluster.
var MulticlusterGetPlacementsFromTopologyPolicies = NewAction[MulticlusterGetPlacementsFromTopologyPoliciesParams, MulticlusterGetPlacementsFromTopologyPoliciesReturns]("vela/multicluster", "multicluster.#GetPlacementsFromTopologyPolicies")

// MulticlusterDeployParams is what MulticlusterDeploy takes.
type MulticlusterDeployParams struct {
	ValOf[MulticlusterDeployParams] `json:"-"`
	Policies                        Val[[]string] `json:"policies,omitzero"`
	Parallelism                     Val[int]      `json:"parallelism,omitzero"`
	IgnoreTerraformComponent        Val[bool]     `json:"ignoreTerraformComponent,omitzero"`
	InlinePolicies                  Val[any]      `json:"inlinePolicies,omitzero"`
}

// MulticlusterDeployParamsRef reads a MulticlusterDeployParams through its fields.
type MulticlusterDeployParamsRef struct{ Ref[MulticlusterDeployParams] }

// MulticlusterDeployParamsAt reads r through its fields.
func MulticlusterDeployParamsAt(r Ref[MulticlusterDeployParams]) MulticlusterDeployParamsRef {
	return MulticlusterDeployParamsRef{r}
}

func (r MulticlusterDeployParamsRef) Policies() Ref[[]string] {
	return Child[[]string](r.Ref, "policies")
}

func (r MulticlusterDeployParamsRef) Parallelism() Ref[int] { return Child[int](r.Ref, "parallelism") }

func (r MulticlusterDeployParamsRef) IgnoreTerraformComponent() Ref[bool] {
	return Child[bool](r.Ref, "ignoreTerraformComponent")
}

func (r MulticlusterDeployParamsRef) InlinePolicies() Ref[any] {
	return Child[any](r.Ref, "inlinePolicies")
}

// MulticlusterDeployReturns is what MulticlusterDeploy returns.
type MulticlusterDeployReturns struct {
	ValOf[MulticlusterDeployReturns] `json:"-"`
}

// MulticlusterDeployReturnsRef reads a MulticlusterDeployReturns through its fields.
type MulticlusterDeployReturnsRef struct{ Ref[MulticlusterDeployReturns] }

// MulticlusterDeployReturnsAt reads r through its fields.
func MulticlusterDeployReturnsAt(r Ref[MulticlusterDeployReturns]) MulticlusterDeployReturnsRef {
	return MulticlusterDeployReturnsRef{r}
}

// MulticlusterDeploy is the action multicluster.#Deploy of vela/multicluster.
var MulticlusterDeploy = NewAction[MulticlusterDeployParams, MulticlusterDeployReturns]("vela/multicluster", "multicluster.#Deploy")

// OamApplyComponentParams is what OamApplyComponent takes.
type OamApplyComponentParams struct {
	ValOf[OamApplyComponentParams] `json:"-"`
	// The cluster to use
	Cluster Val[string] `json:"cluster,omitzero"`
	// The env to use
	Env Val[string] `json:"env,omitzero"`
	// The namespace to apply
	Namespace Val[string] `json:"namespace,omitzero"`
	// Whether to wait healthy of the applied component
	WaitHealthy Val[bool] `json:"waitHealthy,omitzero"`
	// The value of the component resource
	Value Val[map[string]any] `json:"value,omitzero"`
	// The patcher that will be applied to the resource, you can define the strategy of list merge through comments. Reference doc here: https://kubevela.io/docs/platform-engineers/traits/patch-trait#patch-in-workflow-step
	Patch Val[map[string]any] `json:"patch,omitzero"`
}

// OamApplyComponentParamsRef reads a OamApplyComponentParams through its fields.
type OamApplyComponentParamsRef struct{ Ref[OamApplyComponentParams] }

// OamApplyComponentParamsAt reads r through its fields.
func OamApplyComponentParamsAt(r Ref[OamApplyComponentParams]) OamApplyComponentParamsRef {
	return OamApplyComponentParamsRef{r}
}

func (r OamApplyComponentParamsRef) Cluster() Ref[string] { return Child[string](r.Ref, "cluster") }

func (r OamApplyComponentParamsRef) Env() Ref[string] { return Child[string](r.Ref, "env") }

func (r OamApplyComponentParamsRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

func (r OamApplyComponentParamsRef) WaitHealthy() Ref[bool] { return Child[bool](r.Ref, "waitHealthy") }

func (r OamApplyComponentParamsRef) Value() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "value")
}

func (r OamApplyComponentParamsRef) Patch() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "patch")
}

// OamApplyComponentReturns is what OamApplyComponent returns.
type OamApplyComponentReturns struct {
	ValOf[OamApplyComponentReturns] `json:"-"`
	Output                          Val[map[string]any] `json:"output,omitzero"`
	Outputs                         Val[map[string]any] `json:"outputs,omitzero"`
}

// OamApplyComponentReturnsRef reads a OamApplyComponentReturns through its fields.
type OamApplyComponentReturnsRef struct{ Ref[OamApplyComponentReturns] }

// OamApplyComponentReturnsAt reads r through its fields.
func OamApplyComponentReturnsAt(r Ref[OamApplyComponentReturns]) OamApplyComponentReturnsRef {
	return OamApplyComponentReturnsRef{r}
}

func (r OamApplyComponentReturnsRef) Output() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "output")
}

func (r OamApplyComponentReturnsRef) Outputs() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "outputs")
}

// OamApplyComponent is the action oam.#ApplyComponent of vela/oam.
var OamApplyComponent = NewAction[OamApplyComponentParams, OamApplyComponentReturns]("vela/oam", "oam.#ApplyComponent")

// OamRenderComponentParams is what OamRenderComponent takes.
type OamRenderComponentParams struct {
	ValOf[OamRenderComponentParams] `json:"-"`
	Cluster                         Val[string]         `json:"cluster,omitzero"`
	Env                             Val[string]         `json:"env,omitzero"`
	Namespace                       Val[string]         `json:"namespace,omitzero"`
	Value                           Val[map[string]any] `json:"value,omitzero"`
	Patch                           Val[map[string]any] `json:"patch,omitzero"`
}

// OamRenderComponentParamsRef reads a OamRenderComponentParams through its fields.
type OamRenderComponentParamsRef struct{ Ref[OamRenderComponentParams] }

// OamRenderComponentParamsAt reads r through its fields.
func OamRenderComponentParamsAt(r Ref[OamRenderComponentParams]) OamRenderComponentParamsRef {
	return OamRenderComponentParamsRef{r}
}

func (r OamRenderComponentParamsRef) Cluster() Ref[string] { return Child[string](r.Ref, "cluster") }

func (r OamRenderComponentParamsRef) Env() Ref[string] { return Child[string](r.Ref, "env") }

func (r OamRenderComponentParamsRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

func (r OamRenderComponentParamsRef) Value() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "value")
}

func (r OamRenderComponentParamsRef) Patch() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "patch")
}

// OamRenderComponentReturns is what OamRenderComponent returns.
type OamRenderComponentReturns struct {
	ValOf[OamRenderComponentReturns] `json:"-"`
	Output                           Val[map[string]any] `json:"output,omitzero"`
	Outputs                          Val[map[string]any] `json:"outputs,omitzero"`
}

// OamRenderComponentReturnsRef reads a OamRenderComponentReturns through its fields.
type OamRenderComponentReturnsRef struct{ Ref[OamRenderComponentReturns] }

// OamRenderComponentReturnsAt reads r through its fields.
func OamRenderComponentReturnsAt(r Ref[OamRenderComponentReturns]) OamRenderComponentReturnsRef {
	return OamRenderComponentReturnsRef{r}
}

func (r OamRenderComponentReturnsRef) Output() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "output")
}

func (r OamRenderComponentReturnsRef) Outputs() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "outputs")
}

// OamRenderComponent is the action oam.#RenderComponent of vela/oam.
var OamRenderComponent = NewAction[OamRenderComponentParams, OamRenderComponentReturns]("vela/oam", "oam.#RenderComponent")

// OamLoadComponetsParams is what OamLoadComponets takes.
type OamLoadComponetsParams struct {
	ValOf[OamLoadComponetsParams] `json:"-"`
	// If specify `app`, use specified application to load its component resources otherwise use current application
	App Val[string] `json:"app,omitzero"`
}

// OamLoadComponetsParamsRef reads a OamLoadComponetsParams through its fields.
type OamLoadComponetsParamsRef struct{ Ref[OamLoadComponetsParams] }

// OamLoadComponetsParamsAt reads r through its fields.
func OamLoadComponetsParamsAt(r Ref[OamLoadComponetsParams]) OamLoadComponetsParamsRef {
	return OamLoadComponetsParamsRef{r}
}

func (r OamLoadComponetsParamsRef) App() Ref[string] { return Child[string](r.Ref, "app") }

// OamLoadComponetsReturns is what OamLoadComponets returns.
type OamLoadComponetsReturns struct {
	ValOf[OamLoadComponetsReturns] `json:"-"`
	// The value of the components will be filled in this field after the action is executed, you can use value[componentName] to refer a specified component
	Value Val[map[string]any] `json:"value,omitzero"`
}

// OamLoadComponetsReturnsRef reads a OamLoadComponetsReturns through its fields.
type OamLoadComponetsReturnsRef struct{ Ref[OamLoadComponetsReturns] }

// OamLoadComponetsReturnsAt reads r through its fields.
func OamLoadComponetsReturnsAt(r Ref[OamLoadComponetsReturns]) OamLoadComponetsReturnsRef {
	return OamLoadComponetsReturnsRef{r}
}

func (r OamLoadComponetsReturnsRef) Value() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "value")
}

// OamLoadComponets is the action oam.#LoadComponets of vela/oam.
var OamLoadComponets = NewAction[OamLoadComponetsParams, OamLoadComponetsReturns]("vela/oam", "oam.#LoadComponets")

// OamLoadPoliciesParams is what OamLoadPolicies takes.
type OamLoadPoliciesParams struct {
	ValOf[OamLoadPoliciesParams] `json:"-"`
	// If specify `app`, use specified application to load its component resources otherwise use current application
	App Val[string] `json:"app,omitzero"`
}

// OamLoadPoliciesParamsRef reads a OamLoadPoliciesParams through its fields.
type OamLoadPoliciesParamsRef struct{ Ref[OamLoadPoliciesParams] }

// OamLoadPoliciesParamsAt reads r through its fields.
func OamLoadPoliciesParamsAt(r Ref[OamLoadPoliciesParams]) OamLoadPoliciesParamsRef {
	return OamLoadPoliciesParamsRef{r}
}

func (r OamLoadPoliciesParamsRef) App() Ref[string] { return Child[string](r.Ref, "app") }

// OamLoadPoliciesReturns is what OamLoadPolicies returns.
type OamLoadPoliciesReturns struct {
	ValOf[OamLoadPoliciesReturns] `json:"-"`
	// The value of the components will be filled in this field after the action is executed, you can use value[componentName] to refer a specified component
	Value Val[map[string]any] `json:"value,omitzero"`
}

// OamLoadPoliciesReturnsRef reads a OamLoadPoliciesReturns through its fields.
type OamLoadPoliciesReturnsRef struct{ Ref[OamLoadPoliciesReturns] }

// OamLoadPoliciesReturnsAt reads r through its fields.
func OamLoadPoliciesReturnsAt(r Ref[OamLoadPoliciesReturns]) OamLoadPoliciesReturnsRef {
	return OamLoadPoliciesReturnsRef{r}
}

func (r OamLoadPoliciesReturnsRef) Value() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "value")
}

// OamLoadPolicies is the action oam.#LoadPolicies of vela/oam.
var OamLoadPolicies = NewAction[OamLoadPoliciesParams, OamLoadPoliciesReturns]("vela/oam", "oam.#LoadPolicies")

// OamLoadComponetsInOrderParams is what OamLoadComponetsInOrder takes.
type OamLoadComponetsInOrderParams struct {
	ValOf[OamLoadComponetsInOrderParams] `json:"-"`
	// If specify `app`, use specified application to load its component resources otherwise use current application
	App Val[string] `json:"app,omitzero"`
}

// OamLoadComponetsInOrderParamsRef reads a OamLoadComponetsInOrderParams through its fields.
type OamLoadComponetsInOrderParamsRef struct {
	Ref[OamLoadComponetsInOrderParams]
}

// OamLoadComponetsInOrderParamsAt reads r through its fields.
func OamLoadComponetsInOrderParamsAt(r Ref[OamLoadComponetsInOrderParams]) OamLoadComponetsInOrderParamsRef {
	return OamLoadComponetsInOrderParamsRef{r}
}

func (r OamLoadComponetsInOrderParamsRef) App() Ref[string] { return Child[string](r.Ref, "app") }

// OamLoadComponetsInOrderReturns is what OamLoadComponetsInOrder returns.
type OamLoadComponetsInOrderReturns struct {
	ValOf[OamLoadComponetsInOrderReturns] `json:"-"`
	// The value of the components will be filled in this field after the action is executed, you can use value[componentName] to refer a specified component
	Value Val[[]any] `json:"value,omitzero"`
}

// OamLoadComponetsInOrderReturnsRef reads a OamLoadComponetsInOrderReturns through its fields.
type OamLoadComponetsInOrderReturnsRef struct {
	Ref[OamLoadComponetsInOrderReturns]
}

// OamLoadComponetsInOrderReturnsAt reads r through its fields.
func OamLoadComponetsInOrderReturnsAt(r Ref[OamLoadComponetsInOrderReturns]) OamLoadComponetsInOrderReturnsRef {
	return OamLoadComponetsInOrderReturnsRef{r}
}

func (r OamLoadComponetsInOrderReturnsRef) Value() Ref[[]any] { return Child[[]any](r.Ref, "value") }

// OamLoadComponetsInOrder is the action oam.#LoadComponetsInOrder of vela/oam.
var OamLoadComponetsInOrder = NewAction[OamLoadComponetsInOrderParams, OamLoadComponetsInOrderReturns]("vela/oam", "oam.#LoadComponetsInOrder")

// OpListClustersParams is what OpListClusters takes.
type OpListClustersParams struct {
	ValOf[OpListClustersParams] `json:"-"`
}

// OpListClustersParamsRef reads a OpListClustersParams through its fields.
type OpListClustersParamsRef struct{ Ref[OpListClustersParams] }

// OpListClustersParamsAt reads r through its fields.
func OpListClustersParamsAt(r Ref[OpListClustersParams]) OpListClustersParamsRef {
	return OpListClustersParamsRef{r}
}

// OpListClustersReturns is what OpListClusters returns.
type OpListClustersReturns struct {
	ValOf[OpListClustersReturns] `json:"-"`
}

// OpListClustersReturnsRef reads a OpListClustersReturns through its fields.
type OpListClustersReturnsRef struct{ Ref[OpListClustersReturns] }

// OpListClustersReturnsAt reads r through its fields.
func OpListClustersReturnsAt(r Ref[OpListClustersReturns]) OpListClustersReturnsRef {
	return OpListClustersReturnsRef{r}
}

// OpListClusters is the action op.#ListClusters of vela/op.
var OpListClusters = NewAction[OpListClustersParams, OpListClustersReturns]("vela/op", "op.#ListClusters")

// OpGetPlacementsFromTopologyPoliciesParams is what OpGetPlacementsFromTopologyPolicies takes.
type OpGetPlacementsFromTopologyPoliciesParams struct {
	ValOf[OpGetPlacementsFromTopologyPoliciesParams] `json:"-"`
}

// OpGetPlacementsFromTopologyPoliciesParamsRef reads a OpGetPlacementsFromTopologyPoliciesParams through its fields.
type OpGetPlacementsFromTopologyPoliciesParamsRef struct {
	Ref[OpGetPlacementsFromTopologyPoliciesParams]
}

// OpGetPlacementsFromTopologyPoliciesParamsAt reads r through its fields.
func OpGetPlacementsFromTopologyPoliciesParamsAt(r Ref[OpGetPlacementsFromTopologyPoliciesParams]) OpGetPlacementsFromTopologyPoliciesParamsRef {
	return OpGetPlacementsFromTopologyPoliciesParamsRef{r}
}

// OpGetPlacementsFromTopologyPoliciesReturns is what OpGetPlacementsFromTopologyPolicies returns.
type OpGetPlacementsFromTopologyPoliciesReturns struct {
	ValOf[OpGetPlacementsFromTopologyPoliciesReturns] `json:"-"`
}

// OpGetPlacementsFromTopologyPoliciesReturnsRef reads a OpGetPlacementsFromTopologyPoliciesReturns through its fields.
type OpGetPlacementsFromTopologyPoliciesReturnsRef struct {
	Ref[OpGetPlacementsFromTopologyPoliciesReturns]
}

// OpGetPlacementsFromTopologyPoliciesReturnsAt reads r through its fields.
func OpGetPlacementsFromTopologyPoliciesReturnsAt(r Ref[OpGetPlacementsFromTopologyPoliciesReturns]) OpGetPlacementsFromTopologyPoliciesReturnsRef {
	return OpGetPlacementsFromTopologyPoliciesReturnsRef{r}
}

// OpGetPlacementsFromTopologyPolicies is the action op.#GetPlacementsFromTopologyPolicies of vela/op.
var OpGetPlacementsFromTopologyPolicies = NewAction[OpGetPlacementsFromTopologyPoliciesParams, OpGetPlacementsFromTopologyPoliciesReturns]("vela/op", "op.#GetPlacementsFromTopologyPolicies")

// OpDeployParams is what OpDeploy takes.
type OpDeployParams struct {
	ValOf[OpDeployParams] `json:"-"`
}

// OpDeployParamsRef reads a OpDeployParams through its fields.
type OpDeployParamsRef struct{ Ref[OpDeployParams] }

// OpDeployParamsAt reads r through its fields.
func OpDeployParamsAt(r Ref[OpDeployParams]) OpDeployParamsRef { return OpDeployParamsRef{r} }

// OpDeployReturns is what OpDeploy returns.
type OpDeployReturns struct {
	ValOf[OpDeployReturns] `json:"-"`
}

// OpDeployReturnsRef reads a OpDeployReturns through its fields.
type OpDeployReturnsRef struct{ Ref[OpDeployReturns] }

// OpDeployReturnsAt reads r through its fields.
func OpDeployReturnsAt(r Ref[OpDeployReturns]) OpDeployReturnsRef { return OpDeployReturnsRef{r} }

// OpDeploy is the action op.#Deploy of vela/op.
var OpDeploy = NewAction[OpDeployParams, OpDeployReturns]("vela/op", "op.#Deploy")

// OpMakePlacementDecisionsParams is what OpMakePlacementDecisions takes.
type OpMakePlacementDecisionsParams struct {
	ValOf[OpMakePlacementDecisionsParams] `json:"-"`
}

// OpMakePlacementDecisionsParamsRef reads a OpMakePlacementDecisionsParams through its fields.
type OpMakePlacementDecisionsParamsRef struct {
	Ref[OpMakePlacementDecisionsParams]
}

// OpMakePlacementDecisionsParamsAt reads r through its fields.
func OpMakePlacementDecisionsParamsAt(r Ref[OpMakePlacementDecisionsParams]) OpMakePlacementDecisionsParamsRef {
	return OpMakePlacementDecisionsParamsRef{r}
}

// OpMakePlacementDecisionsReturns is what OpMakePlacementDecisions returns.
type OpMakePlacementDecisionsReturns struct {
	ValOf[OpMakePlacementDecisionsReturns] `json:"-"`
}

// OpMakePlacementDecisionsReturnsRef reads a OpMakePlacementDecisionsReturns through its fields.
type OpMakePlacementDecisionsReturnsRef struct {
	Ref[OpMakePlacementDecisionsReturns]
}

// OpMakePlacementDecisionsReturnsAt reads r through its fields.
func OpMakePlacementDecisionsReturnsAt(r Ref[OpMakePlacementDecisionsReturns]) OpMakePlacementDecisionsReturnsRef {
	return OpMakePlacementDecisionsReturnsRef{r}
}

// OpMakePlacementDecisions is the action op.#MakePlacementDecisions of vela/op.
var OpMakePlacementDecisions = NewAction[OpMakePlacementDecisionsParams, OpMakePlacementDecisionsReturns]("vela/op", "op.#MakePlacementDecisions")

// OpPatchApplicationParams is what OpPatchApplication takes.
type OpPatchApplicationParams struct {
	ValOf[OpPatchApplicationParams] `json:"-"`
}

// OpPatchApplicationParamsRef reads a OpPatchApplicationParams through its fields.
type OpPatchApplicationParamsRef struct{ Ref[OpPatchApplicationParams] }

// OpPatchApplicationParamsAt reads r through its fields.
func OpPatchApplicationParamsAt(r Ref[OpPatchApplicationParams]) OpPatchApplicationParamsRef {
	return OpPatchApplicationParamsRef{r}
}

// OpPatchApplicationReturns is what OpPatchApplication returns.
type OpPatchApplicationReturns struct {
	ValOf[OpPatchApplicationReturns] `json:"-"`
}

// OpPatchApplicationReturnsRef reads a OpPatchApplicationReturns through its fields.
type OpPatchApplicationReturnsRef struct{ Ref[OpPatchApplicationReturns] }

// OpPatchApplicationReturnsAt reads r through its fields.
func OpPatchApplicationReturnsAt(r Ref[OpPatchApplicationReturns]) OpPatchApplicationReturnsRef {
	return OpPatchApplicationReturnsRef{r}
}

// OpPatchApplication is the action op.#PatchApplication of vela/op.
var OpPatchApplication = NewAction[OpPatchApplicationParams, OpPatchApplicationReturns]("vela/op", "op.#PatchApplication")

// OpApplyComponentParams is what OpApplyComponent takes.
type OpApplyComponentParams struct {
	ValOf[OpApplyComponentParams] `json:"-"`
}

// OpApplyComponentParamsRef reads a OpApplyComponentParams through its fields.
type OpApplyComponentParamsRef struct{ Ref[OpApplyComponentParams] }

// OpApplyComponentParamsAt reads r through its fields.
func OpApplyComponentParamsAt(r Ref[OpApplyComponentParams]) OpApplyComponentParamsRef {
	return OpApplyComponentParamsRef{r}
}

// OpApplyComponentReturns is what OpApplyComponent returns.
type OpApplyComponentReturns struct {
	ValOf[OpApplyComponentReturns] `json:"-"`
}

// OpApplyComponentReturnsRef reads a OpApplyComponentReturns through its fields.
type OpApplyComponentReturnsRef struct{ Ref[OpApplyComponentReturns] }

// OpApplyComponentReturnsAt reads r through its fields.
func OpApplyComponentReturnsAt(r Ref[OpApplyComponentReturns]) OpApplyComponentReturnsRef {
	return OpApplyComponentReturnsRef{r}
}

// OpApplyComponent is the action op.#ApplyComponent of vela/op.
var OpApplyComponent = NewAction[OpApplyComponentParams, OpApplyComponentReturns]("vela/op", "op.#ApplyComponent")

// OpRenderComponentParams is what OpRenderComponent takes.
type OpRenderComponentParams struct {
	ValOf[OpRenderComponentParams] `json:"-"`
}

// OpRenderComponentParamsRef reads a OpRenderComponentParams through its fields.
type OpRenderComponentParamsRef struct{ Ref[OpRenderComponentParams] }

// OpRenderComponentParamsAt reads r through its fields.
func OpRenderComponentParamsAt(r Ref[OpRenderComponentParams]) OpRenderComponentParamsRef {
	return OpRenderComponentParamsRef{r}
}

// OpRenderComponentReturns is what OpRenderComponent returns.
type OpRenderComponentReturns struct {
	ValOf[OpRenderComponentReturns] `json:"-"`
}

// OpRenderComponentReturnsRef reads a OpRenderComponentReturns through its fields.
type OpRenderComponentReturnsRef struct{ Ref[OpRenderComponentReturns] }

// OpRenderComponentReturnsAt reads r through its fields.
func OpRenderComponentReturnsAt(r Ref[OpRenderComponentReturns]) OpRenderComponentReturnsRef {
	return OpRenderComponentReturnsRef{r}
}

// OpRenderComponent is the action op.#RenderComponent of vela/op.
var OpRenderComponent = NewAction[OpRenderComponentParams, OpRenderComponentReturns]("vela/op", "op.#RenderComponent")

// OpLoadComponetsParams is what OpLoadComponets takes.
type OpLoadComponetsParams struct {
	ValOf[OpLoadComponetsParams] `json:"-"`
}

// OpLoadComponetsParamsRef reads a OpLoadComponetsParams through its fields.
type OpLoadComponetsParamsRef struct{ Ref[OpLoadComponetsParams] }

// OpLoadComponetsParamsAt reads r through its fields.
func OpLoadComponetsParamsAt(r Ref[OpLoadComponetsParams]) OpLoadComponetsParamsRef {
	return OpLoadComponetsParamsRef{r}
}

// OpLoadComponetsReturns is what OpLoadComponets returns.
type OpLoadComponetsReturns struct {
	ValOf[OpLoadComponetsReturns] `json:"-"`
}

// OpLoadComponetsReturnsRef reads a OpLoadComponetsReturns through its fields.
type OpLoadComponetsReturnsRef struct{ Ref[OpLoadComponetsReturns] }

// OpLoadComponetsReturnsAt reads r through its fields.
func OpLoadComponetsReturnsAt(r Ref[OpLoadComponetsReturns]) OpLoadComponetsReturnsRef {
	return OpLoadComponetsReturnsRef{r}
}

// OpLoadComponets is the action op.#LoadComponets of vela/op.
var OpLoadComponets = NewAction[OpLoadComponetsParams, OpLoadComponetsReturns]("vela/op", "op.#LoadComponets")

// OpLoadPoliciesParams is what OpLoadPolicies takes.
type OpLoadPoliciesParams struct {
	ValOf[OpLoadPoliciesParams] `json:"-"`
}

// OpLoadPoliciesParamsRef reads a OpLoadPoliciesParams through its fields.
type OpLoadPoliciesParamsRef struct{ Ref[OpLoadPoliciesParams] }

// OpLoadPoliciesParamsAt reads r through its fields.
func OpLoadPoliciesParamsAt(r Ref[OpLoadPoliciesParams]) OpLoadPoliciesParamsRef {
	return OpLoadPoliciesParamsRef{r}
}

// OpLoadPoliciesReturns is what OpLoadPolicies returns.
type OpLoadPoliciesReturns struct {
	ValOf[OpLoadPoliciesReturns] `json:"-"`
}

// OpLoadPoliciesReturnsRef reads a OpLoadPoliciesReturns through its fields.
type OpLoadPoliciesReturnsRef struct{ Ref[OpLoadPoliciesReturns] }

// OpLoadPoliciesReturnsAt reads r through its fields.
func OpLoadPoliciesReturnsAt(r Ref[OpLoadPoliciesReturns]) OpLoadPoliciesReturnsRef {
	return OpLoadPoliciesReturnsRef{r}
}

// OpLoadPolicies is the action op.#LoadPolicies of vela/op.
var OpLoadPolicies = NewAction[OpLoadPoliciesParams, OpLoadPoliciesReturns]("vela/op", "op.#LoadPolicies")

// OpLoadComponetsInOrderParams is what OpLoadComponetsInOrder takes.
type OpLoadComponetsInOrderParams struct {
	ValOf[OpLoadComponetsInOrderParams] `json:"-"`
}

// OpLoadComponetsInOrderParamsRef reads a OpLoadComponetsInOrderParams through its fields.
type OpLoadComponetsInOrderParamsRef struct {
	Ref[OpLoadComponetsInOrderParams]
}

// OpLoadComponetsInOrderParamsAt reads r through its fields.
func OpLoadComponetsInOrderParamsAt(r Ref[OpLoadComponetsInOrderParams]) OpLoadComponetsInOrderParamsRef {
	return OpLoadComponetsInOrderParamsRef{r}
}

// OpLoadComponetsInOrderReturns is what OpLoadComponetsInOrder returns.
type OpLoadComponetsInOrderReturns struct {
	ValOf[OpLoadComponetsInOrderReturns] `json:"-"`
}

// OpLoadComponetsInOrderReturnsRef reads a OpLoadComponetsInOrderReturns through its fields.
type OpLoadComponetsInOrderReturnsRef struct {
	Ref[OpLoadComponetsInOrderReturns]
}

// OpLoadComponetsInOrderReturnsAt reads r through its fields.
func OpLoadComponetsInOrderReturnsAt(r Ref[OpLoadComponetsInOrderReturns]) OpLoadComponetsInOrderReturnsRef {
	return OpLoadComponetsInOrderReturnsRef{r}
}

// OpLoadComponetsInOrder is the action op.#LoadComponetsInOrder of vela/op.
var OpLoadComponetsInOrder = NewAction[OpLoadComponetsInOrderParams, OpLoadComponetsInOrderReturns]("vela/op", "op.#LoadComponetsInOrder")

// OpLoadTerraformComponentsParams is what OpLoadTerraformComponents takes.
type OpLoadTerraformComponentsParams struct {
	ValOf[OpLoadTerraformComponentsParams] `json:"-"`
}

// OpLoadTerraformComponentsParamsRef reads a OpLoadTerraformComponentsParams through its fields.
type OpLoadTerraformComponentsParamsRef struct {
	Ref[OpLoadTerraformComponentsParams]
}

// OpLoadTerraformComponentsParamsAt reads r through its fields.
func OpLoadTerraformComponentsParamsAt(r Ref[OpLoadTerraformComponentsParams]) OpLoadTerraformComponentsParamsRef {
	return OpLoadTerraformComponentsParamsRef{r}
}

// OpLoadTerraformComponentsReturns is what OpLoadTerraformComponents returns.
type OpLoadTerraformComponentsReturns struct {
	ValOf[OpLoadTerraformComponentsReturns] `json:"-"`
}

// OpLoadTerraformComponentsReturnsRef reads a OpLoadTerraformComponentsReturns through its fields.
type OpLoadTerraformComponentsReturnsRef struct {
	Ref[OpLoadTerraformComponentsReturns]
}

// OpLoadTerraformComponentsReturnsAt reads r through its fields.
func OpLoadTerraformComponentsReturnsAt(r Ref[OpLoadTerraformComponentsReturns]) OpLoadTerraformComponentsReturnsRef {
	return OpLoadTerraformComponentsReturnsRef{r}
}

// OpLoadTerraformComponents is the action op.#LoadTerraformComponents of vela/op.
var OpLoadTerraformComponents = NewAction[OpLoadTerraformComponentsParams, OpLoadTerraformComponentsReturns]("vela/op", "op.#LoadTerraformComponents")

// OpGetConnectionStatusParams is what OpGetConnectionStatus takes.
type OpGetConnectionStatusParams struct {
	ValOf[OpGetConnectionStatusParams] `json:"-"`
}

// OpGetConnectionStatusParamsRef reads a OpGetConnectionStatusParams through its fields.
type OpGetConnectionStatusParamsRef struct {
	Ref[OpGetConnectionStatusParams]
}

// OpGetConnectionStatusParamsAt reads r through its fields.
func OpGetConnectionStatusParamsAt(r Ref[OpGetConnectionStatusParams]) OpGetConnectionStatusParamsRef {
	return OpGetConnectionStatusParamsRef{r}
}

// OpGetConnectionStatusReturns is what OpGetConnectionStatus returns.
type OpGetConnectionStatusReturns struct {
	ValOf[OpGetConnectionStatusReturns] `json:"-"`
}

// OpGetConnectionStatusReturnsRef reads a OpGetConnectionStatusReturns through its fields.
type OpGetConnectionStatusReturnsRef struct {
	Ref[OpGetConnectionStatusReturns]
}

// OpGetConnectionStatusReturnsAt reads r through its fields.
func OpGetConnectionStatusReturnsAt(r Ref[OpGetConnectionStatusReturns]) OpGetConnectionStatusReturnsRef {
	return OpGetConnectionStatusReturnsRef{r}
}

// OpGetConnectionStatus is the action op.#GetConnectionStatus of vela/op.
var OpGetConnectionStatus = NewAction[OpGetConnectionStatusParams, OpGetConnectionStatusReturns]("vela/op", "op.#GetConnectionStatus")

// OpCreateConfigParams is what OpCreateConfig takes.
type OpCreateConfigParams struct {
	ValOf[OpCreateConfigParams] `json:"-"`
}

// OpCreateConfigParamsRef reads a OpCreateConfigParams through its fields.
type OpCreateConfigParamsRef struct{ Ref[OpCreateConfigParams] }

// OpCreateConfigParamsAt reads r through its fields.
func OpCreateConfigParamsAt(r Ref[OpCreateConfigParams]) OpCreateConfigParamsRef {
	return OpCreateConfigParamsRef{r}
}

// OpCreateConfigReturns is what OpCreateConfig returns.
type OpCreateConfigReturns struct {
	ValOf[OpCreateConfigReturns] `json:"-"`
}

// OpCreateConfigReturnsRef reads a OpCreateConfigReturns through its fields.
type OpCreateConfigReturnsRef struct{ Ref[OpCreateConfigReturns] }

// OpCreateConfigReturnsAt reads r through its fields.
func OpCreateConfigReturnsAt(r Ref[OpCreateConfigReturns]) OpCreateConfigReturnsRef {
	return OpCreateConfigReturnsRef{r}
}

// OpCreateConfig is the action op.#CreateConfig of vela/op.
var OpCreateConfig = NewAction[OpCreateConfigParams, OpCreateConfigReturns]("vela/op", "op.#CreateConfig")

// OpDeleteConfigParams is what OpDeleteConfig takes.
type OpDeleteConfigParams struct {
	ValOf[OpDeleteConfigParams] `json:"-"`
}

// OpDeleteConfigParamsRef reads a OpDeleteConfigParams through its fields.
type OpDeleteConfigParamsRef struct{ Ref[OpDeleteConfigParams] }

// OpDeleteConfigParamsAt reads r through its fields.
func OpDeleteConfigParamsAt(r Ref[OpDeleteConfigParams]) OpDeleteConfigParamsRef {
	return OpDeleteConfigParamsRef{r}
}

// OpDeleteConfigReturns is what OpDeleteConfig returns.
type OpDeleteConfigReturns struct {
	ValOf[OpDeleteConfigReturns] `json:"-"`
}

// OpDeleteConfigReturnsRef reads a OpDeleteConfigReturns through its fields.
type OpDeleteConfigReturnsRef struct{ Ref[OpDeleteConfigReturns] }

// OpDeleteConfigReturnsAt reads r through its fields.
func OpDeleteConfigReturnsAt(r Ref[OpDeleteConfigReturns]) OpDeleteConfigReturnsRef {
	return OpDeleteConfigReturnsRef{r}
}

// OpDeleteConfig is the action op.#DeleteConfig of vela/op.
var OpDeleteConfig = NewAction[OpDeleteConfigParams, OpDeleteConfigReturns]("vela/op", "op.#DeleteConfig")

// OpReadConfigParams is what OpReadConfig takes.
type OpReadConfigParams struct {
	ValOf[OpReadConfigParams] `json:"-"`
}

// OpReadConfigParamsRef reads a OpReadConfigParams through its fields.
type OpReadConfigParamsRef struct{ Ref[OpReadConfigParams] }

// OpReadConfigParamsAt reads r through its fields.
func OpReadConfigParamsAt(r Ref[OpReadConfigParams]) OpReadConfigParamsRef {
	return OpReadConfigParamsRef{r}
}

// OpReadConfigReturns is what OpReadConfig returns.
type OpReadConfigReturns struct {
	ValOf[OpReadConfigReturns] `json:"-"`
}

// OpReadConfigReturnsRef reads a OpReadConfigReturns through its fields.
type OpReadConfigReturnsRef struct{ Ref[OpReadConfigReturns] }

// OpReadConfigReturnsAt reads r through its fields.
func OpReadConfigReturnsAt(r Ref[OpReadConfigReturns]) OpReadConfigReturnsRef {
	return OpReadConfigReturnsRef{r}
}

// OpReadConfig is the action op.#ReadConfig of vela/op.
var OpReadConfig = NewAction[OpReadConfigParams, OpReadConfigReturns]("vela/op", "op.#ReadConfig")

// OpListConfigParams is what OpListConfig takes.
type OpListConfigParams struct {
	ValOf[OpListConfigParams] `json:"-"`
}

// OpListConfigParamsRef reads a OpListConfigParams through its fields.
type OpListConfigParamsRef struct{ Ref[OpListConfigParams] }

// OpListConfigParamsAt reads r through its fields.
func OpListConfigParamsAt(r Ref[OpListConfigParams]) OpListConfigParamsRef {
	return OpListConfigParamsRef{r}
}

// OpListConfigReturns is what OpListConfig returns.
type OpListConfigReturns struct {
	ValOf[OpListConfigReturns] `json:"-"`
}

// OpListConfigReturnsRef reads a OpListConfigReturns through its fields.
type OpListConfigReturnsRef struct{ Ref[OpListConfigReturns] }

// OpListConfigReturnsAt reads r through its fields.
func OpListConfigReturnsAt(r Ref[OpListConfigReturns]) OpListConfigReturnsRef {
	return OpListConfigReturnsRef{r}
}

// OpListConfig is the action op.#ListConfig of vela/op.
var OpListConfig = NewAction[OpListConfigParams, OpListConfigReturns]("vela/op", "op.#ListConfig")

// OpSendEmailParams is what OpSendEmail takes.
type OpSendEmailParams struct {
	ValOf[OpSendEmailParams] `json:"-"`
}

// OpSendEmailParamsRef reads a OpSendEmailParams through its fields.
type OpSendEmailParamsRef struct{ Ref[OpSendEmailParams] }

// OpSendEmailParamsAt reads r through its fields.
func OpSendEmailParamsAt(r Ref[OpSendEmailParams]) OpSendEmailParamsRef {
	return OpSendEmailParamsRef{r}
}

// OpSendEmailReturns is what OpSendEmail returns.
type OpSendEmailReturns struct {
	ValOf[OpSendEmailReturns] `json:"-"`
}

// OpSendEmailReturnsRef reads a OpSendEmailReturns through its fields.
type OpSendEmailReturnsRef struct{ Ref[OpSendEmailReturns] }

// OpSendEmailReturnsAt reads r through its fields.
func OpSendEmailReturnsAt(r Ref[OpSendEmailReturns]) OpSendEmailReturnsRef {
	return OpSendEmailReturnsRef{r}
}

// OpSendEmail is the action op.#SendEmail of vela/op.
var OpSendEmail = NewAction[OpSendEmailParams, OpSendEmailReturns]("vela/op", "op.#SendEmail")

// OpHTTPDoParams is what OpHTTPDo takes.
type OpHTTPDoParams struct {
	ValOf[OpHTTPDoParams] `json:"-"`
}

// OpHTTPDoParamsRef reads a OpHTTPDoParams through its fields.
type OpHTTPDoParamsRef struct{ Ref[OpHTTPDoParams] }

// OpHTTPDoParamsAt reads r through its fields.
func OpHTTPDoParamsAt(r Ref[OpHTTPDoParams]) OpHTTPDoParamsRef { return OpHTTPDoParamsRef{r} }

// OpHTTPDoReturns is what OpHTTPDo returns.
type OpHTTPDoReturns struct {
	ValOf[OpHTTPDoReturns] `json:"-"`
}

// OpHTTPDoReturnsRef reads a OpHTTPDoReturns through its fields.
type OpHTTPDoReturnsRef struct{ Ref[OpHTTPDoReturns] }

// OpHTTPDoReturnsAt reads r through its fields.
func OpHTTPDoReturnsAt(r Ref[OpHTTPDoReturns]) OpHTTPDoReturnsRef { return OpHTTPDoReturnsRef{r} }

// OpHTTPDo is the action op.#HTTPDo of vela/op.
var OpHTTPDo = NewAction[OpHTTPDoParams, OpHTTPDoReturns]("vela/op", "op.#HTTPDo")

// OpApplyParams is what OpApply takes.
type OpApplyParams struct {
	ValOf[OpApplyParams] `json:"-"`
}

// OpApplyParamsRef reads a OpApplyParams through its fields.
type OpApplyParamsRef struct{ Ref[OpApplyParams] }

// OpApplyParamsAt reads r through its fields.
func OpApplyParamsAt(r Ref[OpApplyParams]) OpApplyParamsRef { return OpApplyParamsRef{r} }

// OpApplyReturns is what OpApply returns.
type OpApplyReturns struct {
	ValOf[OpApplyReturns] `json:"-"`
}

// OpApplyReturnsRef reads a OpApplyReturns through its fields.
type OpApplyReturnsRef struct{ Ref[OpApplyReturns] }

// OpApplyReturnsAt reads r through its fields.
func OpApplyReturnsAt(r Ref[OpApplyReturns]) OpApplyReturnsRef { return OpApplyReturnsRef{r} }

// OpApply is the action op.#Apply of vela/op.
var OpApply = NewAction[OpApplyParams, OpApplyReturns]("vela/op", "op.#Apply")

// OpPatchParams is what OpPatch takes.
type OpPatchParams struct {
	ValOf[OpPatchParams] `json:"-"`
}

// OpPatchParamsRef reads a OpPatchParams through its fields.
type OpPatchParamsRef struct{ Ref[OpPatchParams] }

// OpPatchParamsAt reads r through its fields.
func OpPatchParamsAt(r Ref[OpPatchParams]) OpPatchParamsRef { return OpPatchParamsRef{r} }

// OpPatchReturns is what OpPatch returns.
type OpPatchReturns struct {
	ValOf[OpPatchReturns] `json:"-"`
}

// OpPatchReturnsRef reads a OpPatchReturns through its fields.
type OpPatchReturnsRef struct{ Ref[OpPatchReturns] }

// OpPatchReturnsAt reads r through its fields.
func OpPatchReturnsAt(r Ref[OpPatchReturns]) OpPatchReturnsRef { return OpPatchReturnsRef{r} }

// OpPatch is the action op.#Patch of vela/op.
var OpPatch = NewAction[OpPatchParams, OpPatchReturns]("vela/op", "op.#Patch")

// OpApplyInParallelParams is what OpApplyInParallel takes.
type OpApplyInParallelParams struct {
	ValOf[OpApplyInParallelParams] `json:"-"`
}

// OpApplyInParallelParamsRef reads a OpApplyInParallelParams through its fields.
type OpApplyInParallelParamsRef struct{ Ref[OpApplyInParallelParams] }

// OpApplyInParallelParamsAt reads r through its fields.
func OpApplyInParallelParamsAt(r Ref[OpApplyInParallelParams]) OpApplyInParallelParamsRef {
	return OpApplyInParallelParamsRef{r}
}

// OpApplyInParallelReturns is what OpApplyInParallel returns.
type OpApplyInParallelReturns struct {
	ValOf[OpApplyInParallelReturns] `json:"-"`
}

// OpApplyInParallelReturnsRef reads a OpApplyInParallelReturns through its fields.
type OpApplyInParallelReturnsRef struct{ Ref[OpApplyInParallelReturns] }

// OpApplyInParallelReturnsAt reads r through its fields.
func OpApplyInParallelReturnsAt(r Ref[OpApplyInParallelReturns]) OpApplyInParallelReturnsRef {
	return OpApplyInParallelReturnsRef{r}
}

// OpApplyInParallel is the action op.#ApplyInParallel of vela/op.
var OpApplyInParallel = NewAction[OpApplyInParallelParams, OpApplyInParallelReturns]("vela/op", "op.#ApplyInParallel")

// OpReadParams is what OpRead takes.
type OpReadParams struct {
	ValOf[OpReadParams] `json:"-"`
}

// OpReadParamsRef reads a OpReadParams through its fields.
type OpReadParamsRef struct{ Ref[OpReadParams] }

// OpReadParamsAt reads r through its fields.
func OpReadParamsAt(r Ref[OpReadParams]) OpReadParamsRef { return OpReadParamsRef{r} }

// OpReadReturns is what OpRead returns.
type OpReadReturns struct {
	ValOf[OpReadReturns] `json:"-"`
}

// OpReadReturnsRef reads a OpReadReturns through its fields.
type OpReadReturnsRef struct{ Ref[OpReadReturns] }

// OpReadReturnsAt reads r through its fields.
func OpReadReturnsAt(r Ref[OpReadReturns]) OpReadReturnsRef { return OpReadReturnsRef{r} }

// OpRead is the action op.#Read of vela/op.
var OpRead = NewAction[OpReadParams, OpReadReturns]("vela/op", "op.#Read")

// OpListParams is what OpList takes.
type OpListParams struct {
	ValOf[OpListParams] `json:"-"`
}

// OpListParamsRef reads a OpListParams through its fields.
type OpListParamsRef struct{ Ref[OpListParams] }

// OpListParamsAt reads r through its fields.
func OpListParamsAt(r Ref[OpListParams]) OpListParamsRef { return OpListParamsRef{r} }

// OpListReturns is what OpList returns.
type OpListReturns struct {
	ValOf[OpListReturns] `json:"-"`
}

// OpListReturnsRef reads a OpListReturns through its fields.
type OpListReturnsRef struct{ Ref[OpListReturns] }

// OpListReturnsAt reads r through its fields.
func OpListReturnsAt(r Ref[OpListReturns]) OpListReturnsRef { return OpListReturnsRef{r} }

// OpList is the action op.#List of vela/op.
var OpList = NewAction[OpListParams, OpListReturns]("vela/op", "op.#List")

// OpDeleteParams is what OpDelete takes.
type OpDeleteParams struct {
	ValOf[OpDeleteParams] `json:"-"`
}

// OpDeleteParamsRef reads a OpDeleteParams through its fields.
type OpDeleteParamsRef struct{ Ref[OpDeleteParams] }

// OpDeleteParamsAt reads r through its fields.
func OpDeleteParamsAt(r Ref[OpDeleteParams]) OpDeleteParamsRef { return OpDeleteParamsRef{r} }

// OpDeleteReturns is what OpDelete returns.
type OpDeleteReturns struct {
	ValOf[OpDeleteReturns] `json:"-"`
}

// OpDeleteReturnsRef reads a OpDeleteReturns through its fields.
type OpDeleteReturnsRef struct{ Ref[OpDeleteReturns] }

// OpDeleteReturnsAt reads r through its fields.
func OpDeleteReturnsAt(r Ref[OpDeleteReturns]) OpDeleteReturnsRef { return OpDeleteReturnsRef{r} }

// OpDelete is the action op.#Delete of vela/op.
var OpDelete = NewAction[OpDeleteParams, OpDeleteReturns]("vela/op", "op.#Delete")

// OpPromCheckParams is what OpPromCheck takes.
type OpPromCheckParams struct {
	ValOf[OpPromCheckParams] `json:"-"`
}

// OpPromCheckParamsRef reads a OpPromCheckParams through its fields.
type OpPromCheckParamsRef struct{ Ref[OpPromCheckParams] }

// OpPromCheckParamsAt reads r through its fields.
func OpPromCheckParamsAt(r Ref[OpPromCheckParams]) OpPromCheckParamsRef {
	return OpPromCheckParamsRef{r}
}

// OpPromCheckReturns is what OpPromCheck returns.
type OpPromCheckReturns struct {
	ValOf[OpPromCheckReturns] `json:"-"`
}

// OpPromCheckReturnsRef reads a OpPromCheckReturns through its fields.
type OpPromCheckReturnsRef struct{ Ref[OpPromCheckReturns] }

// OpPromCheckReturnsAt reads r through its fields.
func OpPromCheckReturnsAt(r Ref[OpPromCheckReturns]) OpPromCheckReturnsRef {
	return OpPromCheckReturnsRef{r}
}

// OpPromCheck is the action op.#PromCheck of vela/op.
var OpPromCheck = NewAction[OpPromCheckParams, OpPromCheckReturns]("vela/op", "op.#PromCheck")

// OpDateToTimestampParams is what OpDateToTimestamp takes.
type OpDateToTimestampParams struct {
	ValOf[OpDateToTimestampParams] `json:"-"`
}

// OpDateToTimestampParamsRef reads a OpDateToTimestampParams through its fields.
type OpDateToTimestampParamsRef struct{ Ref[OpDateToTimestampParams] }

// OpDateToTimestampParamsAt reads r through its fields.
func OpDateToTimestampParamsAt(r Ref[OpDateToTimestampParams]) OpDateToTimestampParamsRef {
	return OpDateToTimestampParamsRef{r}
}

// OpDateToTimestampReturns is what OpDateToTimestamp returns.
type OpDateToTimestampReturns struct {
	ValOf[OpDateToTimestampReturns] `json:"-"`
}

// OpDateToTimestampReturnsRef reads a OpDateToTimestampReturns through its fields.
type OpDateToTimestampReturnsRef struct{ Ref[OpDateToTimestampReturns] }

// OpDateToTimestampReturnsAt reads r through its fields.
func OpDateToTimestampReturnsAt(r Ref[OpDateToTimestampReturns]) OpDateToTimestampReturnsRef {
	return OpDateToTimestampReturnsRef{r}
}

// OpDateToTimestamp is the action op.#DateToTimestamp of vela/op.
var OpDateToTimestamp = NewAction[OpDateToTimestampParams, OpDateToTimestampReturns]("vela/op", "op.#DateToTimestamp")

// OpTimestampToDateParams is what OpTimestampToDate takes.
type OpTimestampToDateParams struct {
	ValOf[OpTimestampToDateParams] `json:"-"`
}

// OpTimestampToDateParamsRef reads a OpTimestampToDateParams through its fields.
type OpTimestampToDateParamsRef struct{ Ref[OpTimestampToDateParams] }

// OpTimestampToDateParamsAt reads r through its fields.
func OpTimestampToDateParamsAt(r Ref[OpTimestampToDateParams]) OpTimestampToDateParamsRef {
	return OpTimestampToDateParamsRef{r}
}

// OpTimestampToDateReturns is what OpTimestampToDate returns.
type OpTimestampToDateReturns struct {
	ValOf[OpTimestampToDateReturns] `json:"-"`
}

// OpTimestampToDateReturnsRef reads a OpTimestampToDateReturns through its fields.
type OpTimestampToDateReturnsRef struct{ Ref[OpTimestampToDateReturns] }

// OpTimestampToDateReturnsAt reads r through its fields.
func OpTimestampToDateReturnsAt(r Ref[OpTimestampToDateReturns]) OpTimestampToDateReturnsRef {
	return OpTimestampToDateReturnsRef{r}
}

// OpTimestampToDate is the action op.#TimestampToDate of vela/op.
var OpTimestampToDate = NewAction[OpTimestampToDateParams, OpTimestampToDateReturns]("vela/op", "op.#TimestampToDate")

// OpPatchK8sObjectParams is what OpPatchK8sObject takes.
type OpPatchK8sObjectParams struct {
	ValOf[OpPatchK8sObjectParams] `json:"-"`
}

// OpPatchK8sObjectParamsRef reads a OpPatchK8sObjectParams through its fields.
type OpPatchK8sObjectParamsRef struct{ Ref[OpPatchK8sObjectParams] }

// OpPatchK8sObjectParamsAt reads r through its fields.
func OpPatchK8sObjectParamsAt(r Ref[OpPatchK8sObjectParams]) OpPatchK8sObjectParamsRef {
	return OpPatchK8sObjectParamsRef{r}
}

// OpPatchK8sObjectReturns is what OpPatchK8sObject returns.
type OpPatchK8sObjectReturns struct {
	ValOf[OpPatchK8sObjectReturns] `json:"-"`
}

// OpPatchK8sObjectReturnsRef reads a OpPatchK8sObjectReturns through its fields.
type OpPatchK8sObjectReturnsRef struct{ Ref[OpPatchK8sObjectReturns] }

// OpPatchK8sObjectReturnsAt reads r through its fields.
func OpPatchK8sObjectReturnsAt(r Ref[OpPatchK8sObjectReturns]) OpPatchK8sObjectReturnsRef {
	return OpPatchK8sObjectReturnsRef{r}
}

// OpPatchK8sObject is the action op.#PatchK8sObject of vela/op.
var OpPatchK8sObject = NewAction[OpPatchK8sObjectParams, OpPatchK8sObjectReturns]("vela/op", "op.#PatchK8sObject")

// OpConvertStringParams is what OpConvertString takes.
type OpConvertStringParams struct {
	ValOf[OpConvertStringParams] `json:"-"`
}

// OpConvertStringParamsRef reads a OpConvertStringParams through its fields.
type OpConvertStringParamsRef struct{ Ref[OpConvertStringParams] }

// OpConvertStringParamsAt reads r through its fields.
func OpConvertStringParamsAt(r Ref[OpConvertStringParams]) OpConvertStringParamsRef {
	return OpConvertStringParamsRef{r}
}

// OpConvertStringReturns is what OpConvertString returns.
type OpConvertStringReturns struct {
	ValOf[OpConvertStringReturns] `json:"-"`
}

// OpConvertStringReturnsRef reads a OpConvertStringReturns through its fields.
type OpConvertStringReturnsRef struct{ Ref[OpConvertStringReturns] }

// OpConvertStringReturnsAt reads r through its fields.
func OpConvertStringReturnsAt(r Ref[OpConvertStringReturns]) OpConvertStringReturnsRef {
	return OpConvertStringReturnsRef{r}
}

// OpConvertString is the action op.#ConvertString of vela/op.
var OpConvertString = NewAction[OpConvertStringParams, OpConvertStringReturns]("vela/op", "op.#ConvertString")

// OpLogParams is what OpLog takes.
type OpLogParams struct {
	ValOf[OpLogParams] `json:"-"`
}

// OpLogParamsRef reads a OpLogParams through its fields.
type OpLogParamsRef struct{ Ref[OpLogParams] }

// OpLogParamsAt reads r through its fields.
func OpLogParamsAt(r Ref[OpLogParams]) OpLogParamsRef { return OpLogParamsRef{r} }

// OpLogReturns is what OpLog returns.
type OpLogReturns struct {
	ValOf[OpLogReturns] `json:"-"`
}

// OpLogReturnsRef reads a OpLogReturns through its fields.
type OpLogReturnsRef struct{ Ref[OpLogReturns] }

// OpLogReturnsAt reads r through its fields.
func OpLogReturnsAt(r Ref[OpLogReturns]) OpLogReturnsRef { return OpLogReturnsRef{r} }

// OpLog is the action op.#Log of vela/op.
var OpLog = NewAction[OpLogParams, OpLogReturns]("vela/op", "op.#Log")

// OpDoVarParams is what OpDoVar takes.
type OpDoVarParams struct {
	ValOf[OpDoVarParams] `json:"-"`
}

// OpDoVarParamsRef reads a OpDoVarParams through its fields.
type OpDoVarParamsRef struct{ Ref[OpDoVarParams] }

// OpDoVarParamsAt reads r through its fields.
func OpDoVarParamsAt(r Ref[OpDoVarParams]) OpDoVarParamsRef { return OpDoVarParamsRef{r} }

// OpDoVarReturns is what OpDoVar returns.
type OpDoVarReturns struct {
	ValOf[OpDoVarReturns] `json:"-"`
}

// OpDoVarReturnsRef reads a OpDoVarReturns through its fields.
type OpDoVarReturnsRef struct{ Ref[OpDoVarReturns] }

// OpDoVarReturnsAt reads r through its fields.
func OpDoVarReturnsAt(r Ref[OpDoVarReturns]) OpDoVarReturnsRef { return OpDoVarReturnsRef{r} }

// OpDoVar is the action op.#DoVar of vela/op.
var OpDoVar = NewAction[OpDoVarParams, OpDoVarReturns]("vela/op", "op.#DoVar")

// OpConditionalWaitParams is what OpConditionalWait takes.
type OpConditionalWaitParams struct {
	ValOf[OpConditionalWaitParams] `json:"-"`
}

// OpConditionalWaitParamsRef reads a OpConditionalWaitParams through its fields.
type OpConditionalWaitParamsRef struct{ Ref[OpConditionalWaitParams] }

// OpConditionalWaitParamsAt reads r through its fields.
func OpConditionalWaitParamsAt(r Ref[OpConditionalWaitParams]) OpConditionalWaitParamsRef {
	return OpConditionalWaitParamsRef{r}
}

// OpConditionalWaitReturns is what OpConditionalWait returns.
type OpConditionalWaitReturns struct {
	ValOf[OpConditionalWaitReturns] `json:"-"`
}

// OpConditionalWaitReturnsRef reads a OpConditionalWaitReturns through its fields.
type OpConditionalWaitReturnsRef struct{ Ref[OpConditionalWaitReturns] }

// OpConditionalWaitReturnsAt reads r through its fields.
func OpConditionalWaitReturnsAt(r Ref[OpConditionalWaitReturns]) OpConditionalWaitReturnsRef {
	return OpConditionalWaitReturnsRef{r}
}

// OpConditionalWait is the action op.#ConditionalWait of vela/op.
var OpConditionalWait = NewAction[OpConditionalWaitParams, OpConditionalWaitReturns]("vela/op", "op.#ConditionalWait")

// OpSuspendParams is what OpSuspend takes.
type OpSuspendParams struct {
	ValOf[OpSuspendParams] `json:"-"`
}

// OpSuspendParamsRef reads a OpSuspendParams through its fields.
type OpSuspendParamsRef struct{ Ref[OpSuspendParams] }

// OpSuspendParamsAt reads r through its fields.
func OpSuspendParamsAt(r Ref[OpSuspendParams]) OpSuspendParamsRef { return OpSuspendParamsRef{r} }

// OpSuspendReturns is what OpSuspend returns.
type OpSuspendReturns struct {
	ValOf[OpSuspendReturns] `json:"-"`
}

// OpSuspendReturnsRef reads a OpSuspendReturns through its fields.
type OpSuspendReturnsRef struct{ Ref[OpSuspendReturns] }

// OpSuspendReturnsAt reads r through its fields.
func OpSuspendReturnsAt(r Ref[OpSuspendReturns]) OpSuspendReturnsRef { return OpSuspendReturnsRef{r} }

// OpSuspend is the action op.#Suspend of vela/op.
var OpSuspend = NewAction[OpSuspendParams, OpSuspendReturns]("vela/op", "op.#Suspend")

// OpBreakParams is what OpBreak takes.
type OpBreakParams struct {
	ValOf[OpBreakParams] `json:"-"`
}

// OpBreakParamsRef reads a OpBreakParams through its fields.
type OpBreakParamsRef struct{ Ref[OpBreakParams] }

// OpBreakParamsAt reads r through its fields.
func OpBreakParamsAt(r Ref[OpBreakParams]) OpBreakParamsRef { return OpBreakParamsRef{r} }

// OpBreakReturns is what OpBreak returns.
type OpBreakReturns struct {
	ValOf[OpBreakReturns] `json:"-"`
}

// OpBreakReturnsRef reads a OpBreakReturns through its fields.
type OpBreakReturnsRef struct{ Ref[OpBreakReturns] }

// OpBreakReturnsAt reads r through its fields.
func OpBreakReturnsAt(r Ref[OpBreakReturns]) OpBreakReturnsRef { return OpBreakReturnsRef{r} }

// OpBreak is the action op.#Break of vela/op.
var OpBreak = NewAction[OpBreakParams, OpBreakReturns]("vela/op", "op.#Break")

// OpFailParams is what OpFail takes.
type OpFailParams struct {
	ValOf[OpFailParams] `json:"-"`
}

// OpFailParamsRef reads a OpFailParams through its fields.
type OpFailParamsRef struct{ Ref[OpFailParams] }

// OpFailParamsAt reads r through its fields.
func OpFailParamsAt(r Ref[OpFailParams]) OpFailParamsRef { return OpFailParamsRef{r} }

// OpFailReturns is what OpFail returns.
type OpFailReturns struct {
	ValOf[OpFailReturns] `json:"-"`
}

// OpFailReturnsRef reads a OpFailReturns through its fields.
type OpFailReturnsRef struct{ Ref[OpFailReturns] }

// OpFailReturnsAt reads r through its fields.
func OpFailReturnsAt(r Ref[OpFailReturns]) OpFailReturnsRef { return OpFailReturnsRef{r} }

// OpFail is the action op.#Fail of vela/op.
var OpFail = NewAction[OpFailParams, OpFailReturns]("vela/op", "op.#Fail")

// OpMessageParams is what OpMessage takes.
type OpMessageParams struct {
	ValOf[OpMessageParams] `json:"-"`
}

// OpMessageParamsRef reads a OpMessageParams through its fields.
type OpMessageParamsRef struct{ Ref[OpMessageParams] }

// OpMessageParamsAt reads r through its fields.
func OpMessageParamsAt(r Ref[OpMessageParams]) OpMessageParamsRef { return OpMessageParamsRef{r} }

// OpMessageReturns is what OpMessage returns.
type OpMessageReturns struct {
	ValOf[OpMessageReturns] `json:"-"`
}

// OpMessageReturnsRef reads a OpMessageReturns through its fields.
type OpMessageReturnsRef struct{ Ref[OpMessageReturns] }

// OpMessageReturnsAt reads r through its fields.
func OpMessageReturnsAt(r Ref[OpMessageReturns]) OpMessageReturnsRef { return OpMessageReturnsRef{r} }

// OpMessage is the action op.#Message of vela/op.
var OpMessage = NewAction[OpMessageParams, OpMessageReturns]("vela/op", "op.#Message")

// QlListResourcesInAppParams is what QlListResourcesInApp takes.
type QlListResourcesInAppParams struct {
	ValOf[QlListResourcesInAppParams] `json:"-"`
}

// QlListResourcesInAppParamsRef reads a QlListResourcesInAppParams through its fields.
type QlListResourcesInAppParamsRef struct {
	Ref[QlListResourcesInAppParams]
}

// QlListResourcesInAppParamsAt reads r through its fields.
func QlListResourcesInAppParamsAt(r Ref[QlListResourcesInAppParams]) QlListResourcesInAppParamsRef {
	return QlListResourcesInAppParamsRef{r}
}

// QlListResourcesInAppReturns is what QlListResourcesInApp returns.
type QlListResourcesInAppReturns struct {
	ValOf[QlListResourcesInAppReturns] `json:"-"`
}

// QlListResourcesInAppReturnsRef reads a QlListResourcesInAppReturns through its fields.
type QlListResourcesInAppReturnsRef struct {
	Ref[QlListResourcesInAppReturns]
}

// QlListResourcesInAppReturnsAt reads r through its fields.
func QlListResourcesInAppReturnsAt(r Ref[QlListResourcesInAppReturns]) QlListResourcesInAppReturnsRef {
	return QlListResourcesInAppReturnsRef{r}
}

// QlListResourcesInApp is the action ql.#ListResourcesInApp of vela/ql.
var QlListResourcesInApp = NewAction[QlListResourcesInAppParams, QlListResourcesInAppReturns]("vela/ql", "ql.#ListResourcesInApp")

// QlListAppliedResourcesParams is what QlListAppliedResources takes.
type QlListAppliedResourcesParams struct {
	ValOf[QlListAppliedResourcesParams] `json:"-"`
}

// QlListAppliedResourcesParamsRef reads a QlListAppliedResourcesParams through its fields.
type QlListAppliedResourcesParamsRef struct {
	Ref[QlListAppliedResourcesParams]
}

// QlListAppliedResourcesParamsAt reads r through its fields.
func QlListAppliedResourcesParamsAt(r Ref[QlListAppliedResourcesParams]) QlListAppliedResourcesParamsRef {
	return QlListAppliedResourcesParamsRef{r}
}

// QlListAppliedResourcesReturns is what QlListAppliedResources returns.
type QlListAppliedResourcesReturns struct {
	ValOf[QlListAppliedResourcesReturns] `json:"-"`
}

// QlListAppliedResourcesReturnsRef reads a QlListAppliedResourcesReturns through its fields.
type QlListAppliedResourcesReturnsRef struct {
	Ref[QlListAppliedResourcesReturns]
}

// QlListAppliedResourcesReturnsAt reads r through its fields.
func QlListAppliedResourcesReturnsAt(r Ref[QlListAppliedResourcesReturns]) QlListAppliedResourcesReturnsRef {
	return QlListAppliedResourcesReturnsRef{r}
}

// QlListAppliedResources is the action ql.#ListAppliedResources of vela/ql.
var QlListAppliedResources = NewAction[QlListAppliedResourcesParams, QlListAppliedResourcesReturns]("vela/ql", "ql.#ListAppliedResources")

// QlCollectPodsParams is what QlCollectPods takes.
type QlCollectPodsParams struct {
	ValOf[QlCollectPodsParams] `json:"-"`
}

// QlCollectPodsParamsRef reads a QlCollectPodsParams through its fields.
type QlCollectPodsParamsRef struct{ Ref[QlCollectPodsParams] }

// QlCollectPodsParamsAt reads r through its fields.
func QlCollectPodsParamsAt(r Ref[QlCollectPodsParams]) QlCollectPodsParamsRef {
	return QlCollectPodsParamsRef{r}
}

// QlCollectPodsReturns is what QlCollectPods returns.
type QlCollectPodsReturns struct {
	ValOf[QlCollectPodsReturns] `json:"-"`
}

// QlCollectPodsReturnsRef reads a QlCollectPodsReturns through its fields.
type QlCollectPodsReturnsRef struct{ Ref[QlCollectPodsReturns] }

// QlCollectPodsReturnsAt reads r through its fields.
func QlCollectPodsReturnsAt(r Ref[QlCollectPodsReturns]) QlCollectPodsReturnsRef {
	return QlCollectPodsReturnsRef{r}
}

// QlCollectPods is the action ql.#CollectPods of vela/ql.
var QlCollectPods = NewAction[QlCollectPodsParams, QlCollectPodsReturns]("vela/ql", "ql.#CollectPods")

// QlCollectServicesParams is what QlCollectServices takes.
type QlCollectServicesParams struct {
	ValOf[QlCollectServicesParams] `json:"-"`
}

// QlCollectServicesParamsRef reads a QlCollectServicesParams through its fields.
type QlCollectServicesParamsRef struct{ Ref[QlCollectServicesParams] }

// QlCollectServicesParamsAt reads r through its fields.
func QlCollectServicesParamsAt(r Ref[QlCollectServicesParams]) QlCollectServicesParamsRef {
	return QlCollectServicesParamsRef{r}
}

// QlCollectServicesReturns is what QlCollectServices returns.
type QlCollectServicesReturns struct {
	ValOf[QlCollectServicesReturns] `json:"-"`
}

// QlCollectServicesReturnsRef reads a QlCollectServicesReturns through its fields.
type QlCollectServicesReturnsRef struct{ Ref[QlCollectServicesReturns] }

// QlCollectServicesReturnsAt reads r through its fields.
func QlCollectServicesReturnsAt(r Ref[QlCollectServicesReturns]) QlCollectServicesReturnsRef {
	return QlCollectServicesReturnsRef{r}
}

// QlCollectServices is the action ql.#CollectServices of vela/ql.
var QlCollectServices = NewAction[QlCollectServicesParams, QlCollectServicesReturns]("vela/ql", "ql.#CollectServices")

// QlSearchEventsParams is what QlSearchEvents takes.
type QlSearchEventsParams struct {
	ValOf[QlSearchEventsParams] `json:"-"`
}

// QlSearchEventsParamsRef reads a QlSearchEventsParams through its fields.
type QlSearchEventsParamsRef struct{ Ref[QlSearchEventsParams] }

// QlSearchEventsParamsAt reads r through its fields.
func QlSearchEventsParamsAt(r Ref[QlSearchEventsParams]) QlSearchEventsParamsRef {
	return QlSearchEventsParamsRef{r}
}

// QlSearchEventsReturns is what QlSearchEvents returns.
type QlSearchEventsReturns struct {
	ValOf[QlSearchEventsReturns] `json:"-"`
}

// QlSearchEventsReturnsRef reads a QlSearchEventsReturns through its fields.
type QlSearchEventsReturnsRef struct{ Ref[QlSearchEventsReturns] }

// QlSearchEventsReturnsAt reads r through its fields.
func QlSearchEventsReturnsAt(r Ref[QlSearchEventsReturns]) QlSearchEventsReturnsRef {
	return QlSearchEventsReturnsRef{r}
}

// QlSearchEvents is the action ql.#SearchEvents of vela/ql.
var QlSearchEvents = NewAction[QlSearchEventsParams, QlSearchEventsReturns]("vela/ql", "ql.#SearchEvents")

// QlCollectLogsInPodParams is what QlCollectLogsInPod takes.
type QlCollectLogsInPodParams struct {
	ValOf[QlCollectLogsInPodParams] `json:"-"`
}

// QlCollectLogsInPodParamsRef reads a QlCollectLogsInPodParams through its fields.
type QlCollectLogsInPodParamsRef struct{ Ref[QlCollectLogsInPodParams] }

// QlCollectLogsInPodParamsAt reads r through its fields.
func QlCollectLogsInPodParamsAt(r Ref[QlCollectLogsInPodParams]) QlCollectLogsInPodParamsRef {
	return QlCollectLogsInPodParamsRef{r}
}

// QlCollectLogsInPodReturns is what QlCollectLogsInPod returns.
type QlCollectLogsInPodReturns struct {
	ValOf[QlCollectLogsInPodReturns] `json:"-"`
}

// QlCollectLogsInPodReturnsRef reads a QlCollectLogsInPodReturns through its fields.
type QlCollectLogsInPodReturnsRef struct{ Ref[QlCollectLogsInPodReturns] }

// QlCollectLogsInPodReturnsAt reads r through its fields.
func QlCollectLogsInPodReturnsAt(r Ref[QlCollectLogsInPodReturns]) QlCollectLogsInPodReturnsRef {
	return QlCollectLogsInPodReturnsRef{r}
}

// QlCollectLogsInPod is the action ql.#CollectLogsInPod of vela/ql.
var QlCollectLogsInPod = NewAction[QlCollectLogsInPodParams, QlCollectLogsInPodReturns]("vela/ql", "ql.#CollectLogsInPod")

// QlCollectServiceEndpointsParams is what QlCollectServiceEndpoints takes.
type QlCollectServiceEndpointsParams struct {
	ValOf[QlCollectServiceEndpointsParams] `json:"-"`
}

// QlCollectServiceEndpointsParamsRef reads a QlCollectServiceEndpointsParams through its fields.
type QlCollectServiceEndpointsParamsRef struct {
	Ref[QlCollectServiceEndpointsParams]
}

// QlCollectServiceEndpointsParamsAt reads r through its fields.
func QlCollectServiceEndpointsParamsAt(r Ref[QlCollectServiceEndpointsParams]) QlCollectServiceEndpointsParamsRef {
	return QlCollectServiceEndpointsParamsRef{r}
}

// QlCollectServiceEndpointsReturns is what QlCollectServiceEndpoints returns.
type QlCollectServiceEndpointsReturns struct {
	ValOf[QlCollectServiceEndpointsReturns] `json:"-"`
}

// QlCollectServiceEndpointsReturnsRef reads a QlCollectServiceEndpointsReturns through its fields.
type QlCollectServiceEndpointsReturnsRef struct {
	Ref[QlCollectServiceEndpointsReturns]
}

// QlCollectServiceEndpointsReturnsAt reads r through its fields.
func QlCollectServiceEndpointsReturnsAt(r Ref[QlCollectServiceEndpointsReturns]) QlCollectServiceEndpointsReturnsRef {
	return QlCollectServiceEndpointsReturnsRef{r}
}

// QlCollectServiceEndpoints is the action ql.#CollectServiceEndpoints of vela/ql.
var QlCollectServiceEndpoints = NewAction[QlCollectServiceEndpointsParams, QlCollectServiceEndpointsReturns]("vela/ql", "ql.#CollectServiceEndpoints")

// QlGetApplicationTreeParams is what QlGetApplicationTree takes.
type QlGetApplicationTreeParams struct {
	ValOf[QlGetApplicationTreeParams] `json:"-"`
}

// QlGetApplicationTreeParamsRef reads a QlGetApplicationTreeParams through its fields.
type QlGetApplicationTreeParamsRef struct {
	Ref[QlGetApplicationTreeParams]
}

// QlGetApplicationTreeParamsAt reads r through its fields.
func QlGetApplicationTreeParamsAt(r Ref[QlGetApplicationTreeParams]) QlGetApplicationTreeParamsRef {
	return QlGetApplicationTreeParamsRef{r}
}

// QlGetApplicationTreeReturns is what QlGetApplicationTree returns.
type QlGetApplicationTreeReturns struct {
	ValOf[QlGetApplicationTreeReturns] `json:"-"`
}

// QlGetApplicationTreeReturnsRef reads a QlGetApplicationTreeReturns through its fields.
type QlGetApplicationTreeReturnsRef struct {
	Ref[QlGetApplicationTreeReturns]
}

// QlGetApplicationTreeReturnsAt reads r through its fields.
func QlGetApplicationTreeReturnsAt(r Ref[QlGetApplicationTreeReturns]) QlGetApplicationTreeReturnsRef {
	return QlGetApplicationTreeReturnsRef{r}
}

// QlGetApplicationTree is the action ql.#GetApplicationTree of vela/ql.
var QlGetApplicationTree = NewAction[QlGetApplicationTreeParams, QlGetApplicationTreeReturns]("vela/ql", "ql.#GetApplicationTree")

// QlApplyParams is what QlApply takes.
type QlApplyParams struct {
	ValOf[QlApplyParams] `json:"-"`
}

// QlApplyParamsRef reads a QlApplyParams through its fields.
type QlApplyParamsRef struct{ Ref[QlApplyParams] }

// QlApplyParamsAt reads r through its fields.
func QlApplyParamsAt(r Ref[QlApplyParams]) QlApplyParamsRef { return QlApplyParamsRef{r} }

// QlApplyReturns is what QlApply returns.
type QlApplyReturns struct {
	ValOf[QlApplyReturns] `json:"-"`
}

// QlApplyReturnsRef reads a QlApplyReturns through its fields.
type QlApplyReturnsRef struct{ Ref[QlApplyReturns] }

// QlApplyReturnsAt reads r through its fields.
func QlApplyReturnsAt(r Ref[QlApplyReturns]) QlApplyReturnsRef { return QlApplyReturnsRef{r} }

// QlApply is the action ql.#Apply of vela/ql.
var QlApply = NewAction[QlApplyParams, QlApplyReturns]("vela/ql", "ql.#Apply")

// QlPatchParams is what QlPatch takes.
type QlPatchParams struct {
	ValOf[QlPatchParams] `json:"-"`
}

// QlPatchParamsRef reads a QlPatchParams through its fields.
type QlPatchParamsRef struct{ Ref[QlPatchParams] }

// QlPatchParamsAt reads r through its fields.
func QlPatchParamsAt(r Ref[QlPatchParams]) QlPatchParamsRef { return QlPatchParamsRef{r} }

// QlPatchReturns is what QlPatch returns.
type QlPatchReturns struct {
	ValOf[QlPatchReturns] `json:"-"`
}

// QlPatchReturnsRef reads a QlPatchReturns through its fields.
type QlPatchReturnsRef struct{ Ref[QlPatchReturns] }

// QlPatchReturnsAt reads r through its fields.
func QlPatchReturnsAt(r Ref[QlPatchReturns]) QlPatchReturnsRef { return QlPatchReturnsRef{r} }

// QlPatch is the action ql.#Patch of vela/ql.
var QlPatch = NewAction[QlPatchParams, QlPatchReturns]("vela/ql", "ql.#Patch")

// QlApplyInParallelParams is what QlApplyInParallel takes.
type QlApplyInParallelParams struct {
	ValOf[QlApplyInParallelParams] `json:"-"`
}

// QlApplyInParallelParamsRef reads a QlApplyInParallelParams through its fields.
type QlApplyInParallelParamsRef struct{ Ref[QlApplyInParallelParams] }

// QlApplyInParallelParamsAt reads r through its fields.
func QlApplyInParallelParamsAt(r Ref[QlApplyInParallelParams]) QlApplyInParallelParamsRef {
	return QlApplyInParallelParamsRef{r}
}

// QlApplyInParallelReturns is what QlApplyInParallel returns.
type QlApplyInParallelReturns struct {
	ValOf[QlApplyInParallelReturns] `json:"-"`
}

// QlApplyInParallelReturnsRef reads a QlApplyInParallelReturns through its fields.
type QlApplyInParallelReturnsRef struct{ Ref[QlApplyInParallelReturns] }

// QlApplyInParallelReturnsAt reads r through its fields.
func QlApplyInParallelReturnsAt(r Ref[QlApplyInParallelReturns]) QlApplyInParallelReturnsRef {
	return QlApplyInParallelReturnsRef{r}
}

// QlApplyInParallel is the action ql.#ApplyInParallel of vela/ql.
var QlApplyInParallel = NewAction[QlApplyInParallelParams, QlApplyInParallelReturns]("vela/ql", "ql.#ApplyInParallel")

// QlReadParams is what QlRead takes.
type QlReadParams struct {
	ValOf[QlReadParams] `json:"-"`
}

// QlReadParamsRef reads a QlReadParams through its fields.
type QlReadParamsRef struct{ Ref[QlReadParams] }

// QlReadParamsAt reads r through its fields.
func QlReadParamsAt(r Ref[QlReadParams]) QlReadParamsRef { return QlReadParamsRef{r} }

// QlReadReturns is what QlRead returns.
type QlReadReturns struct {
	ValOf[QlReadReturns] `json:"-"`
}

// QlReadReturnsRef reads a QlReadReturns through its fields.
type QlReadReturnsRef struct{ Ref[QlReadReturns] }

// QlReadReturnsAt reads r through its fields.
func QlReadReturnsAt(r Ref[QlReadReturns]) QlReadReturnsRef { return QlReadReturnsRef{r} }

// QlRead is the action ql.#Read of vela/ql.
var QlRead = NewAction[QlReadParams, QlReadReturns]("vela/ql", "ql.#Read")

// QlListParams is what QlList takes.
type QlListParams struct {
	ValOf[QlListParams] `json:"-"`
}

// QlListParamsRef reads a QlListParams through its fields.
type QlListParamsRef struct{ Ref[QlListParams] }

// QlListParamsAt reads r through its fields.
func QlListParamsAt(r Ref[QlListParams]) QlListParamsRef { return QlListParamsRef{r} }

// QlListReturns is what QlList returns.
type QlListReturns struct {
	ValOf[QlListReturns] `json:"-"`
}

// QlListReturnsRef reads a QlListReturns through its fields.
type QlListReturnsRef struct{ Ref[QlListReturns] }

// QlListReturnsAt reads r through its fields.
func QlListReturnsAt(r Ref[QlListReturns]) QlListReturnsRef { return QlListReturnsRef{r} }

// QlList is the action ql.#List of vela/ql.
var QlList = NewAction[QlListParams, QlListReturns]("vela/ql", "ql.#List")

// QlDeleteParams is what QlDelete takes.
type QlDeleteParams struct {
	ValOf[QlDeleteParams] `json:"-"`
}

// QlDeleteParamsRef reads a QlDeleteParams through its fields.
type QlDeleteParamsRef struct{ Ref[QlDeleteParams] }

// QlDeleteParamsAt reads r through its fields.
func QlDeleteParamsAt(r Ref[QlDeleteParams]) QlDeleteParamsRef { return QlDeleteParamsRef{r} }

// QlDeleteReturns is what QlDelete returns.
type QlDeleteReturns struct {
	ValOf[QlDeleteReturns] `json:"-"`
}

// QlDeleteReturnsRef reads a QlDeleteReturns through its fields.
type QlDeleteReturnsRef struct{ Ref[QlDeleteReturns] }

// QlDeleteReturnsAt reads r through its fields.
func QlDeleteReturnsAt(r Ref[QlDeleteReturns]) QlDeleteReturnsRef { return QlDeleteReturnsRef{r} }

// QlDelete is the action ql.#Delete of vela/ql.
var QlDelete = NewAction[QlDeleteParams, QlDeleteReturns]("vela/ql", "ql.#Delete")

// QueryListResourcesInAppParamsAppFilter is generated.
type QueryListResourcesInAppParamsAppFilter struct {
	ValOf[QueryListResourcesInAppParamsAppFilter] `json:"-"`
	Cluster                                       Val[string]   `json:"cluster,omitzero"`
	ClusterNamespace                              Val[string]   `json:"clusterNamespace,omitzero"`
	Components                                    Val[[]string] `json:"components,omitzero"`
	Kind                                          Val[string]   `json:"kind,omitzero"`
	ApiVersion                                    Val[string]   `json:"apiVersion,omitzero"`
}

// QueryListResourcesInAppParamsAppFilterRef reads a QueryListResourcesInAppParamsAppFilter through its fields.
type QueryListResourcesInAppParamsAppFilterRef struct {
	Ref[QueryListResourcesInAppParamsAppFilter]
}

// QueryListResourcesInAppParamsAppFilterAt reads r through its fields.
func QueryListResourcesInAppParamsAppFilterAt(r Ref[QueryListResourcesInAppParamsAppFilter]) QueryListResourcesInAppParamsAppFilterRef {
	return QueryListResourcesInAppParamsAppFilterRef{r}
}

func (r QueryListResourcesInAppParamsAppFilterRef) Cluster() Ref[string] {
	return Child[string](r.Ref, "cluster")
}

func (r QueryListResourcesInAppParamsAppFilterRef) ClusterNamespace() Ref[string] {
	return Child[string](r.Ref, "clusterNamespace")
}

func (r QueryListResourcesInAppParamsAppFilterRef) Components() Ref[[]string] {
	return Child[[]string](r.Ref, "components")
}

func (r QueryListResourcesInAppParamsAppFilterRef) Kind() Ref[string] {
	return Child[string](r.Ref, "kind")
}

func (r QueryListResourcesInAppParamsAppFilterRef) ApiVersion() Ref[string] {
	return Child[string](r.Ref, "apiVersion")
}

// QueryListResourcesInAppParamsApp is generated.
type QueryListResourcesInAppParamsApp struct {
	ValOf[QueryListResourcesInAppParamsApp] `json:"-"`
	Name                                    Val[string]                                 `json:"name,omitzero"`
	Namespace                               Val[string]                                 `json:"namespace,omitzero"`
	Filter                                  Val[QueryListResourcesInAppParamsAppFilter] `json:"filter,omitzero"`
	WithStatus                              Val[bool]                                   `json:"withStatus,omitzero"`
}

// QueryListResourcesInAppParamsAppRef reads a QueryListResourcesInAppParamsApp through its fields.
type QueryListResourcesInAppParamsAppRef struct {
	Ref[QueryListResourcesInAppParamsApp]
}

// QueryListResourcesInAppParamsAppAt reads r through its fields.
func QueryListResourcesInAppParamsAppAt(r Ref[QueryListResourcesInAppParamsApp]) QueryListResourcesInAppParamsAppRef {
	return QueryListResourcesInAppParamsAppRef{r}
}

func (r QueryListResourcesInAppParamsAppRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r QueryListResourcesInAppParamsAppRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

func (r QueryListResourcesInAppParamsAppRef) Filter() QueryListResourcesInAppParamsAppFilterRef {
	return QueryListResourcesInAppParamsAppFilterAt(Child[QueryListResourcesInAppParamsAppFilter](r.Ref, "filter"))
}

func (r QueryListResourcesInAppParamsAppRef) WithStatus() Ref[bool] {
	return Child[bool](r.Ref, "withStatus")
}

// QueryListResourcesInAppParams is what QueryListResourcesInApp takes.
type QueryListResourcesInAppParams struct {
	ValOf[QueryListResourcesInAppParams] `json:"-"`
	App                                  Val[QueryListResourcesInAppParamsApp] `json:"app,omitzero"`
}

// QueryListResourcesInAppParamsRef reads a QueryListResourcesInAppParams through its fields.
type QueryListResourcesInAppParamsRef struct {
	Ref[QueryListResourcesInAppParams]
}

// QueryListResourcesInAppParamsAt reads r through its fields.
func QueryListResourcesInAppParamsAt(r Ref[QueryListResourcesInAppParams]) QueryListResourcesInAppParamsRef {
	return QueryListResourcesInAppParamsRef{r}
}

func (r QueryListResourcesInAppParamsRef) App() QueryListResourcesInAppParamsAppRef {
	return QueryListResourcesInAppParamsAppAt(Child[QueryListResourcesInAppParamsApp](r.Ref, "app"))
}

// QueryListResourcesInAppReturnsList is generated.
type QueryListResourcesInAppReturnsList struct {
	ValOf[QueryListResourcesInAppReturnsList] `json:"-"`
	Cluster                                   Val[string]         `json:"cluster,omitzero"`
	Component                                 Val[string]         `json:"component,omitzero"`
	Revision                                  Val[string]         `json:"revision,omitzero"`
	Object                                    Val[map[string]any] `json:"object,omitzero"`
}

// QueryListResourcesInAppReturnsListRef reads a QueryListResourcesInAppReturnsList through its fields.
type QueryListResourcesInAppReturnsListRef struct {
	Ref[QueryListResourcesInAppReturnsList]
}

// QueryListResourcesInAppReturnsListAt reads r through its fields.
func QueryListResourcesInAppReturnsListAt(r Ref[QueryListResourcesInAppReturnsList]) QueryListResourcesInAppReturnsListRef {
	return QueryListResourcesInAppReturnsListRef{r}
}

func (r QueryListResourcesInAppReturnsListRef) Cluster() Ref[string] {
	return Child[string](r.Ref, "cluster")
}

func (r QueryListResourcesInAppReturnsListRef) Component() Ref[string] {
	return Child[string](r.Ref, "component")
}

func (r QueryListResourcesInAppReturnsListRef) Revision() Ref[string] {
	return Child[string](r.Ref, "revision")
}

func (r QueryListResourcesInAppReturnsListRef) Object() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "object")
}

// QueryListResourcesInAppReturns is what QueryListResourcesInApp returns.
type QueryListResourcesInAppReturns struct {
	ValOf[QueryListResourcesInAppReturns] `json:"-"`
	List                                  Val[[]QueryListResourcesInAppReturnsList] `json:"list,omitzero"`
}

// QueryListResourcesInAppReturnsRef reads a QueryListResourcesInAppReturns through its fields.
type QueryListResourcesInAppReturnsRef struct {
	Ref[QueryListResourcesInAppReturns]
}

// QueryListResourcesInAppReturnsAt reads r through its fields.
func QueryListResourcesInAppReturnsAt(r Ref[QueryListResourcesInAppReturns]) QueryListResourcesInAppReturnsRef {
	return QueryListResourcesInAppReturnsRef{r}
}

func (r QueryListResourcesInAppReturnsRef) List() Ref[[]QueryListResourcesInAppReturnsList] {
	return Child[[]QueryListResourcesInAppReturnsList](r.Ref, "list")
}

// QueryListResourcesInApp is the action query.#ListResourcesInApp of vela/query.
var QueryListResourcesInApp = NewAction[QueryListResourcesInAppParams, QueryListResourcesInAppReturns]("vela/query", "query.#ListResourcesInApp")

// QueryListAppliedResourcesParamsAppFilter is generated.
type QueryListAppliedResourcesParamsAppFilter struct {
	ValOf[QueryListAppliedResourcesParamsAppFilter] `json:"-"`
	Cluster                                         Val[string]   `json:"cluster,omitzero"`
	ClusterNamespace                                Val[string]   `json:"clusterNamespace,omitzero"`
	Components                                      Val[[]string] `json:"components,omitzero"`
	Kind                                            Val[string]   `json:"kind,omitzero"`
	ApiVersion                                      Val[string]   `json:"apiVersion,omitzero"`
}

// QueryListAppliedResourcesParamsAppFilterRef reads a QueryListAppliedResourcesParamsAppFilter through its fields.
type QueryListAppliedResourcesParamsAppFilterRef struct {
	Ref[QueryListAppliedResourcesParamsAppFilter]
}

// QueryListAppliedResourcesParamsAppFilterAt reads r through its fields.
func QueryListAppliedResourcesParamsAppFilterAt(r Ref[QueryListAppliedResourcesParamsAppFilter]) QueryListAppliedResourcesParamsAppFilterRef {
	return QueryListAppliedResourcesParamsAppFilterRef{r}
}

func (r QueryListAppliedResourcesParamsAppFilterRef) Cluster() Ref[string] {
	return Child[string](r.Ref, "cluster")
}

func (r QueryListAppliedResourcesParamsAppFilterRef) ClusterNamespace() Ref[string] {
	return Child[string](r.Ref, "clusterNamespace")
}

func (r QueryListAppliedResourcesParamsAppFilterRef) Components() Ref[[]string] {
	return Child[[]string](r.Ref, "components")
}

func (r QueryListAppliedResourcesParamsAppFilterRef) Kind() Ref[string] {
	return Child[string](r.Ref, "kind")
}

func (r QueryListAppliedResourcesParamsAppFilterRef) ApiVersion() Ref[string] {
	return Child[string](r.Ref, "apiVersion")
}

// QueryListAppliedResourcesParamsApp is generated.
type QueryListAppliedResourcesParamsApp struct {
	ValOf[QueryListAppliedResourcesParamsApp] `json:"-"`
	Name                                      Val[string]                                   `json:"name,omitzero"`
	Namespace                                 Val[string]                                   `json:"namespace,omitzero"`
	Filter                                    Val[QueryListAppliedResourcesParamsAppFilter] `json:"filter,omitzero"`
}

// QueryListAppliedResourcesParamsAppRef reads a QueryListAppliedResourcesParamsApp through its fields.
type QueryListAppliedResourcesParamsAppRef struct {
	Ref[QueryListAppliedResourcesParamsApp]
}

// QueryListAppliedResourcesParamsAppAt reads r through its fields.
func QueryListAppliedResourcesParamsAppAt(r Ref[QueryListAppliedResourcesParamsApp]) QueryListAppliedResourcesParamsAppRef {
	return QueryListAppliedResourcesParamsAppRef{r}
}

func (r QueryListAppliedResourcesParamsAppRef) Name() Ref[string] {
	return Child[string](r.Ref, "name")
}

func (r QueryListAppliedResourcesParamsAppRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

func (r QueryListAppliedResourcesParamsAppRef) Filter() QueryListAppliedResourcesParamsAppFilterRef {
	return QueryListAppliedResourcesParamsAppFilterAt(Child[QueryListAppliedResourcesParamsAppFilter](r.Ref, "filter"))
}

// QueryListAppliedResourcesParams is what QueryListAppliedResources takes.
type QueryListAppliedResourcesParams struct {
	ValOf[QueryListAppliedResourcesParams] `json:"-"`
	App                                    Val[QueryListAppliedResourcesParamsApp] `json:"app,omitzero"`
}

// QueryListAppliedResourcesParamsRef reads a QueryListAppliedResourcesParams through its fields.
type QueryListAppliedResourcesParamsRef struct {
	Ref[QueryListAppliedResourcesParams]
}

// QueryListAppliedResourcesParamsAt reads r through its fields.
func QueryListAppliedResourcesParamsAt(r Ref[QueryListAppliedResourcesParams]) QueryListAppliedResourcesParamsRef {
	return QueryListAppliedResourcesParamsRef{r}
}

func (r QueryListAppliedResourcesParamsRef) App() QueryListAppliedResourcesParamsAppRef {
	return QueryListAppliedResourcesParamsAppAt(Child[QueryListAppliedResourcesParamsApp](r.Ref, "app"))
}

// QueryListAppliedResourcesReturnsList is generated.
type QueryListAppliedResourcesReturnsList struct {
	ValOf[QueryListAppliedResourcesReturnsList] `json:"-"`
	Name                                        Val[string]         `json:"name,omitzero"`
	Namespace                                   Val[string]         `json:"namespace,omitzero"`
	Cluster                                     Val[string]         `json:"cluster,omitzero"`
	Component                                   Val[string]         `json:"component,omitzero"`
	Trait                                       Val[string]         `json:"trait,omitzero"`
	Kind                                        Val[string]         `json:"kind,omitzero"`
	Uid                                         Val[string]         `json:"uid,omitzero"`
	ApiVersion                                  Val[string]         `json:"apiVersion,omitzero"`
	ResourceVersion                             Val[string]         `json:"resourceVersion,omitzero"`
	PublishVersion                              Val[string]         `json:"publishVersion,omitzero"`
	DeployVersion                               Val[string]         `json:"deployVersion,omitzero"`
	Revision                                    Val[string]         `json:"revision,omitzero"`
	Latest                                      Val[bool]           `json:"latest,omitzero"`
	ResourceTree                                Val[map[string]any] `json:"resourceTree,omitzero"`
}

// QueryListAppliedResourcesReturnsListRef reads a QueryListAppliedResourcesReturnsList through its fields.
type QueryListAppliedResourcesReturnsListRef struct {
	Ref[QueryListAppliedResourcesReturnsList]
}

// QueryListAppliedResourcesReturnsListAt reads r through its fields.
func QueryListAppliedResourcesReturnsListAt(r Ref[QueryListAppliedResourcesReturnsList]) QueryListAppliedResourcesReturnsListRef {
	return QueryListAppliedResourcesReturnsListRef{r}
}

func (r QueryListAppliedResourcesReturnsListRef) Name() Ref[string] {
	return Child[string](r.Ref, "name")
}

func (r QueryListAppliedResourcesReturnsListRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

func (r QueryListAppliedResourcesReturnsListRef) Cluster() Ref[string] {
	return Child[string](r.Ref, "cluster")
}

func (r QueryListAppliedResourcesReturnsListRef) Component() Ref[string] {
	return Child[string](r.Ref, "component")
}

func (r QueryListAppliedResourcesReturnsListRef) Trait() Ref[string] {
	return Child[string](r.Ref, "trait")
}

func (r QueryListAppliedResourcesReturnsListRef) Kind() Ref[string] {
	return Child[string](r.Ref, "kind")
}

func (r QueryListAppliedResourcesReturnsListRef) Uid() Ref[string] {
	return Child[string](r.Ref, "uid")
}

func (r QueryListAppliedResourcesReturnsListRef) ApiVersion() Ref[string] {
	return Child[string](r.Ref, "apiVersion")
}

func (r QueryListAppliedResourcesReturnsListRef) ResourceVersion() Ref[string] {
	return Child[string](r.Ref, "resourceVersion")
}

func (r QueryListAppliedResourcesReturnsListRef) PublishVersion() Ref[string] {
	return Child[string](r.Ref, "publishVersion")
}

func (r QueryListAppliedResourcesReturnsListRef) DeployVersion() Ref[string] {
	return Child[string](r.Ref, "deployVersion")
}

func (r QueryListAppliedResourcesReturnsListRef) Revision() Ref[string] {
	return Child[string](r.Ref, "revision")
}

func (r QueryListAppliedResourcesReturnsListRef) Latest() Ref[bool] {
	return Child[bool](r.Ref, "latest")
}

func (r QueryListAppliedResourcesReturnsListRef) ResourceTree() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "resourceTree")
}

// QueryListAppliedResourcesReturns is what QueryListAppliedResources returns.
type QueryListAppliedResourcesReturns struct {
	ValOf[QueryListAppliedResourcesReturns] `json:"-"`
	List                                    Val[[]QueryListAppliedResourcesReturnsList] `json:"list,omitzero"`
}

// QueryListAppliedResourcesReturnsRef reads a QueryListAppliedResourcesReturns through its fields.
type QueryListAppliedResourcesReturnsRef struct {
	Ref[QueryListAppliedResourcesReturns]
}

// QueryListAppliedResourcesReturnsAt reads r through its fields.
func QueryListAppliedResourcesReturnsAt(r Ref[QueryListAppliedResourcesReturns]) QueryListAppliedResourcesReturnsRef {
	return QueryListAppliedResourcesReturnsRef{r}
}

func (r QueryListAppliedResourcesReturnsRef) List() Ref[[]QueryListAppliedResourcesReturnsList] {
	return Child[[]QueryListAppliedResourcesReturnsList](r.Ref, "list")
}

// QueryListAppliedResources is the action query.#ListAppliedResources of vela/query.
var QueryListAppliedResources = NewAction[QueryListAppliedResourcesParams, QueryListAppliedResourcesReturns]("vela/query", "query.#ListAppliedResources")

// QueryCollectPodsParamsAppFilter is generated.
type QueryCollectPodsParamsAppFilter struct {
	ValOf[QueryCollectPodsParamsAppFilter] `json:"-"`
	Cluster                                Val[string]   `json:"cluster,omitzero"`
	ClusterNamespace                       Val[string]   `json:"clusterNamespace,omitzero"`
	Components                             Val[[]string] `json:"components,omitzero"`
	Kind                                   Val[string]   `json:"kind,omitzero"`
	ApiVersion                             Val[string]   `json:"apiVersion,omitzero"`
}

// QueryCollectPodsParamsAppFilterRef reads a QueryCollectPodsParamsAppFilter through its fields.
type QueryCollectPodsParamsAppFilterRef struct {
	Ref[QueryCollectPodsParamsAppFilter]
}

// QueryCollectPodsParamsAppFilterAt reads r through its fields.
func QueryCollectPodsParamsAppFilterAt(r Ref[QueryCollectPodsParamsAppFilter]) QueryCollectPodsParamsAppFilterRef {
	return QueryCollectPodsParamsAppFilterRef{r}
}

func (r QueryCollectPodsParamsAppFilterRef) Cluster() Ref[string] {
	return Child[string](r.Ref, "cluster")
}

func (r QueryCollectPodsParamsAppFilterRef) ClusterNamespace() Ref[string] {
	return Child[string](r.Ref, "clusterNamespace")
}

func (r QueryCollectPodsParamsAppFilterRef) Components() Ref[[]string] {
	return Child[[]string](r.Ref, "components")
}

func (r QueryCollectPodsParamsAppFilterRef) Kind() Ref[string] { return Child[string](r.Ref, "kind") }

func (r QueryCollectPodsParamsAppFilterRef) ApiVersion() Ref[string] {
	return Child[string](r.Ref, "apiVersion")
}

// QueryCollectPodsParamsApp is generated.
type QueryCollectPodsParamsApp struct {
	ValOf[QueryCollectPodsParamsApp] `json:"-"`
	Name                             Val[string]                          `json:"name,omitzero"`
	Namespace                        Val[string]                          `json:"namespace,omitzero"`
	Filter                           Val[QueryCollectPodsParamsAppFilter] `json:"filter,omitzero"`
	WithTree                         Val[bool]                            `json:"withTree,omitzero"`
}

// QueryCollectPodsParamsAppRef reads a QueryCollectPodsParamsApp through its fields.
type QueryCollectPodsParamsAppRef struct{ Ref[QueryCollectPodsParamsApp] }

// QueryCollectPodsParamsAppAt reads r through its fields.
func QueryCollectPodsParamsAppAt(r Ref[QueryCollectPodsParamsApp]) QueryCollectPodsParamsAppRef {
	return QueryCollectPodsParamsAppRef{r}
}

func (r QueryCollectPodsParamsAppRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r QueryCollectPodsParamsAppRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

func (r QueryCollectPodsParamsAppRef) Filter() QueryCollectPodsParamsAppFilterRef {
	return QueryCollectPodsParamsAppFilterAt(Child[QueryCollectPodsParamsAppFilter](r.Ref, "filter"))
}

func (r QueryCollectPodsParamsAppRef) WithTree() Ref[bool] { return Child[bool](r.Ref, "withTree") }

// QueryCollectPodsParams is what QueryCollectPods takes.
type QueryCollectPodsParams struct {
	ValOf[QueryCollectPodsParams] `json:"-"`
	App                           Val[QueryCollectPodsParamsApp] `json:"app,omitzero"`
}

// QueryCollectPodsParamsRef reads a QueryCollectPodsParams through its fields.
type QueryCollectPodsParamsRef struct{ Ref[QueryCollectPodsParams] }

// QueryCollectPodsParamsAt reads r through its fields.
func QueryCollectPodsParamsAt(r Ref[QueryCollectPodsParams]) QueryCollectPodsParamsRef {
	return QueryCollectPodsParamsRef{r}
}

func (r QueryCollectPodsParamsRef) App() QueryCollectPodsParamsAppRef {
	return QueryCollectPodsParamsAppAt(Child[QueryCollectPodsParamsApp](r.Ref, "app"))
}

// QueryCollectPodsReturns is what QueryCollectPods returns.
type QueryCollectPodsReturns struct {
	ValOf[QueryCollectPodsReturns] `json:"-"`
	List                           Val[[]map[string]any] `json:"list,omitzero"`
}

// QueryCollectPodsReturnsRef reads a QueryCollectPodsReturns through its fields.
type QueryCollectPodsReturnsRef struct{ Ref[QueryCollectPodsReturns] }

// QueryCollectPodsReturnsAt reads r through its fields.
func QueryCollectPodsReturnsAt(r Ref[QueryCollectPodsReturns]) QueryCollectPodsReturnsRef {
	return QueryCollectPodsReturnsRef{r}
}

func (r QueryCollectPodsReturnsRef) List() Ref[[]map[string]any] {
	return Child[[]map[string]any](r.Ref, "list")
}

// QueryCollectPods is the action query.#CollectPods of vela/query.
var QueryCollectPods = NewAction[QueryCollectPodsParams, QueryCollectPodsReturns]("vela/query", "query.#CollectPods")

// QueryCollectServicesParamsAppFilter is generated.
type QueryCollectServicesParamsAppFilter struct {
	ValOf[QueryCollectServicesParamsAppFilter] `json:"-"`
	Cluster                                    Val[string]   `json:"cluster,omitzero"`
	ClusterNamespace                           Val[string]   `json:"clusterNamespace,omitzero"`
	Components                                 Val[[]string] `json:"components,omitzero"`
	Kind                                       Val[string]   `json:"kind,omitzero"`
	ApiVersion                                 Val[string]   `json:"apiVersion,omitzero"`
}

// QueryCollectServicesParamsAppFilterRef reads a QueryCollectServicesParamsAppFilter through its fields.
type QueryCollectServicesParamsAppFilterRef struct {
	Ref[QueryCollectServicesParamsAppFilter]
}

// QueryCollectServicesParamsAppFilterAt reads r through its fields.
func QueryCollectServicesParamsAppFilterAt(r Ref[QueryCollectServicesParamsAppFilter]) QueryCollectServicesParamsAppFilterRef {
	return QueryCollectServicesParamsAppFilterRef{r}
}

func (r QueryCollectServicesParamsAppFilterRef) Cluster() Ref[string] {
	return Child[string](r.Ref, "cluster")
}

func (r QueryCollectServicesParamsAppFilterRef) ClusterNamespace() Ref[string] {
	return Child[string](r.Ref, "clusterNamespace")
}

func (r QueryCollectServicesParamsAppFilterRef) Components() Ref[[]string] {
	return Child[[]string](r.Ref, "components")
}

func (r QueryCollectServicesParamsAppFilterRef) Kind() Ref[string] {
	return Child[string](r.Ref, "kind")
}

func (r QueryCollectServicesParamsAppFilterRef) ApiVersion() Ref[string] {
	return Child[string](r.Ref, "apiVersion")
}

// QueryCollectServicesParamsApp is generated.
type QueryCollectServicesParamsApp struct {
	ValOf[QueryCollectServicesParamsApp] `json:"-"`
	Name                                 Val[string]                              `json:"name,omitzero"`
	Namespace                            Val[string]                              `json:"namespace,omitzero"`
	Filter                               Val[QueryCollectServicesParamsAppFilter] `json:"filter,omitzero"`
	WithTree                             Val[bool]                                `json:"withTree,omitzero"`
}

// QueryCollectServicesParamsAppRef reads a QueryCollectServicesParamsApp through its fields.
type QueryCollectServicesParamsAppRef struct {
	Ref[QueryCollectServicesParamsApp]
}

// QueryCollectServicesParamsAppAt reads r through its fields.
func QueryCollectServicesParamsAppAt(r Ref[QueryCollectServicesParamsApp]) QueryCollectServicesParamsAppRef {
	return QueryCollectServicesParamsAppRef{r}
}

func (r QueryCollectServicesParamsAppRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r QueryCollectServicesParamsAppRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

func (r QueryCollectServicesParamsAppRef) Filter() QueryCollectServicesParamsAppFilterRef {
	return QueryCollectServicesParamsAppFilterAt(Child[QueryCollectServicesParamsAppFilter](r.Ref, "filter"))
}

func (r QueryCollectServicesParamsAppRef) WithTree() Ref[bool] { return Child[bool](r.Ref, "withTree") }

// QueryCollectServicesParams is what QueryCollectServices takes.
type QueryCollectServicesParams struct {
	ValOf[QueryCollectServicesParams] `json:"-"`
	App                               Val[QueryCollectServicesParamsApp] `json:"app,omitzero"`
}

// QueryCollectServicesParamsRef reads a QueryCollectServicesParams through its fields.
type QueryCollectServicesParamsRef struct {
	Ref[QueryCollectServicesParams]
}

// QueryCollectServicesParamsAt reads r through its fields.
func QueryCollectServicesParamsAt(r Ref[QueryCollectServicesParams]) QueryCollectServicesParamsRef {
	return QueryCollectServicesParamsRef{r}
}

func (r QueryCollectServicesParamsRef) App() QueryCollectServicesParamsAppRef {
	return QueryCollectServicesParamsAppAt(Child[QueryCollectServicesParamsApp](r.Ref, "app"))
}

// QueryCollectServicesReturns is what QueryCollectServices returns.
type QueryCollectServicesReturns struct {
	ValOf[QueryCollectServicesReturns] `json:"-"`
	List                               Val[[]map[string]any] `json:"list,omitzero"`
}

// QueryCollectServicesReturnsRef reads a QueryCollectServicesReturns through its fields.
type QueryCollectServicesReturnsRef struct {
	Ref[QueryCollectServicesReturns]
}

// QueryCollectServicesReturnsAt reads r through its fields.
func QueryCollectServicesReturnsAt(r Ref[QueryCollectServicesReturns]) QueryCollectServicesReturnsRef {
	return QueryCollectServicesReturnsRef{r}
}

func (r QueryCollectServicesReturnsRef) List() Ref[[]map[string]any] {
	return Child[[]map[string]any](r.Ref, "list")
}

// QueryCollectServices is the action query.#CollectServices of vela/query.
var QueryCollectServices = NewAction[QueryCollectServicesParams, QueryCollectServicesReturns]("vela/query", "query.#CollectServices")

// QuerySearchEventsParams is what QuerySearchEvents takes.
type QuerySearchEventsParams struct {
	ValOf[QuerySearchEventsParams] `json:"-"`
	Value                          Val[map[string]any] `json:"value,omitzero"`
	Cluster                        Val[string]         `json:"cluster,omitzero"`
}

// QuerySearchEventsParamsRef reads a QuerySearchEventsParams through its fields.
type QuerySearchEventsParamsRef struct{ Ref[QuerySearchEventsParams] }

// QuerySearchEventsParamsAt reads r through its fields.
func QuerySearchEventsParamsAt(r Ref[QuerySearchEventsParams]) QuerySearchEventsParamsRef {
	return QuerySearchEventsParamsRef{r}
}

func (r QuerySearchEventsParamsRef) Value() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "value")
}

func (r QuerySearchEventsParamsRef) Cluster() Ref[string] { return Child[string](r.Ref, "cluster") }

// QuerySearchEventsReturns is what QuerySearchEvents returns.
type QuerySearchEventsReturns struct {
	ValOf[QuerySearchEventsReturns] `json:"-"`
	List                            Val[[]map[string]any] `json:"list,omitzero"`
}

// QuerySearchEventsReturnsRef reads a QuerySearchEventsReturns through its fields.
type QuerySearchEventsReturnsRef struct{ Ref[QuerySearchEventsReturns] }

// QuerySearchEventsReturnsAt reads r through its fields.
func QuerySearchEventsReturnsAt(r Ref[QuerySearchEventsReturns]) QuerySearchEventsReturnsRef {
	return QuerySearchEventsReturnsRef{r}
}

func (r QuerySearchEventsReturnsRef) List() Ref[[]map[string]any] {
	return Child[[]map[string]any](r.Ref, "list")
}

// QuerySearchEvents is the action query.#SearchEvents of vela/query.
var QuerySearchEvents = NewAction[QuerySearchEventsParams, QuerySearchEventsReturns]("vela/query", "query.#SearchEvents")

// QueryCollectLogsInPodParamsOptions is generated.
type QueryCollectLogsInPodParamsOptions struct {
	ValOf[QueryCollectLogsInPodParamsOptions] `json:"-"`
	Container                                 Val[string] `json:"container,omitzero"`
	Previous                                  Val[bool]   `json:"previous,omitzero"`
	SinceSeconds                              Val[any]    `json:"sinceSeconds,omitzero"`
	SinceTime                                 Val[any]    `json:"sinceTime,omitzero"`
	Timestamps                                Val[bool]   `json:"timestamps,omitzero"`
	TailLines                                 Val[any]    `json:"tailLines,omitzero"`
	LimitBytes                                Val[any]    `json:"limitBytes,omitzero"`
}

// QueryCollectLogsInPodParamsOptionsRef reads a QueryCollectLogsInPodParamsOptions through its fields.
type QueryCollectLogsInPodParamsOptionsRef struct {
	Ref[QueryCollectLogsInPodParamsOptions]
}

// QueryCollectLogsInPodParamsOptionsAt reads r through its fields.
func QueryCollectLogsInPodParamsOptionsAt(r Ref[QueryCollectLogsInPodParamsOptions]) QueryCollectLogsInPodParamsOptionsRef {
	return QueryCollectLogsInPodParamsOptionsRef{r}
}

func (r QueryCollectLogsInPodParamsOptionsRef) Container() Ref[string] {
	return Child[string](r.Ref, "container")
}

func (r QueryCollectLogsInPodParamsOptionsRef) Previous() Ref[bool] {
	return Child[bool](r.Ref, "previous")
}

func (r QueryCollectLogsInPodParamsOptionsRef) SinceSeconds() Ref[any] {
	return Child[any](r.Ref, "sinceSeconds")
}

func (r QueryCollectLogsInPodParamsOptionsRef) SinceTime() Ref[any] {
	return Child[any](r.Ref, "sinceTime")
}

func (r QueryCollectLogsInPodParamsOptionsRef) Timestamps() Ref[bool] {
	return Child[bool](r.Ref, "timestamps")
}

func (r QueryCollectLogsInPodParamsOptionsRef) TailLines() Ref[any] {
	return Child[any](r.Ref, "tailLines")
}

func (r QueryCollectLogsInPodParamsOptionsRef) LimitBytes() Ref[any] {
	return Child[any](r.Ref, "limitBytes")
}

// QueryCollectLogsInPodParams is what QueryCollectLogsInPod takes.
type QueryCollectLogsInPodParams struct {
	ValOf[QueryCollectLogsInPodParams] `json:"-"`
	Cluster                            Val[string]                             `json:"cluster,omitzero"`
	Namespace                          Val[string]                             `json:"namespace,omitzero"`
	Pod                                Val[string]                             `json:"pod,omitzero"`
	Options                            Val[QueryCollectLogsInPodParamsOptions] `json:"options,omitzero"`
}

// QueryCollectLogsInPodParamsRef reads a QueryCollectLogsInPodParams through its fields.
type QueryCollectLogsInPodParamsRef struct {
	Ref[QueryCollectLogsInPodParams]
}

// QueryCollectLogsInPodParamsAt reads r through its fields.
func QueryCollectLogsInPodParamsAt(r Ref[QueryCollectLogsInPodParams]) QueryCollectLogsInPodParamsRef {
	return QueryCollectLogsInPodParamsRef{r}
}

func (r QueryCollectLogsInPodParamsRef) Cluster() Ref[string] { return Child[string](r.Ref, "cluster") }

func (r QueryCollectLogsInPodParamsRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

func (r QueryCollectLogsInPodParamsRef) Pod() Ref[string] { return Child[string](r.Ref, "pod") }

func (r QueryCollectLogsInPodParamsRef) Options() QueryCollectLogsInPodParamsOptionsRef {
	return QueryCollectLogsInPodParamsOptionsAt(Child[QueryCollectLogsInPodParamsOptions](r.Ref, "options"))
}

// QueryCollectLogsInPodReturnsOutputsInfo is generated.
type QueryCollectLogsInPodReturnsOutputsInfo struct {
	ValOf[QueryCollectLogsInPodReturnsOutputsInfo] `json:"-"`
	FromDate                                       Val[string] `json:"fromDate,omitzero"`
	ToDate                                         Val[string] `json:"toDate,omitzero"`
}

// QueryCollectLogsInPodReturnsOutputsInfoRef reads a QueryCollectLogsInPodReturnsOutputsInfo through its fields.
type QueryCollectLogsInPodReturnsOutputsInfoRef struct {
	Ref[QueryCollectLogsInPodReturnsOutputsInfo]
}

// QueryCollectLogsInPodReturnsOutputsInfoAt reads r through its fields.
func QueryCollectLogsInPodReturnsOutputsInfoAt(r Ref[QueryCollectLogsInPodReturnsOutputsInfo]) QueryCollectLogsInPodReturnsOutputsInfoRef {
	return QueryCollectLogsInPodReturnsOutputsInfoRef{r}
}

func (r QueryCollectLogsInPodReturnsOutputsInfoRef) FromDate() Ref[string] {
	return Child[string](r.Ref, "fromDate")
}

func (r QueryCollectLogsInPodReturnsOutputsInfoRef) ToDate() Ref[string] {
	return Child[string](r.Ref, "toDate")
}

// QueryCollectLogsInPodReturnsOutputs is generated.
type QueryCollectLogsInPodReturnsOutputs struct {
	ValOf[QueryCollectLogsInPodReturnsOutputs] `json:"-"`
	Logs                                       Val[string]                                  `json:"logs,omitzero"`
	Err                                        Val[string]                                  `json:"err,omitzero"`
	Info                                       Val[QueryCollectLogsInPodReturnsOutputsInfo] `json:"info,omitzero"`
}

// QueryCollectLogsInPodReturnsOutputsRef reads a QueryCollectLogsInPodReturnsOutputs through its fields.
type QueryCollectLogsInPodReturnsOutputsRef struct {
	Ref[QueryCollectLogsInPodReturnsOutputs]
}

// QueryCollectLogsInPodReturnsOutputsAt reads r through its fields.
func QueryCollectLogsInPodReturnsOutputsAt(r Ref[QueryCollectLogsInPodReturnsOutputs]) QueryCollectLogsInPodReturnsOutputsRef {
	return QueryCollectLogsInPodReturnsOutputsRef{r}
}

func (r QueryCollectLogsInPodReturnsOutputsRef) Logs() Ref[string] {
	return Child[string](r.Ref, "logs")
}

func (r QueryCollectLogsInPodReturnsOutputsRef) Err() Ref[string] { return Child[string](r.Ref, "err") }

func (r QueryCollectLogsInPodReturnsOutputsRef) Info() QueryCollectLogsInPodReturnsOutputsInfoRef {
	return QueryCollectLogsInPodReturnsOutputsInfoAt(Child[QueryCollectLogsInPodReturnsOutputsInfo](r.Ref, "info"))
}

// QueryCollectLogsInPodReturns is what QueryCollectLogsInPod returns.
type QueryCollectLogsInPodReturns struct {
	ValOf[QueryCollectLogsInPodReturns] `json:"-"`
	Outputs                             Val[QueryCollectLogsInPodReturnsOutputs] `json:"outputs,omitzero"`
}

// QueryCollectLogsInPodReturnsRef reads a QueryCollectLogsInPodReturns through its fields.
type QueryCollectLogsInPodReturnsRef struct {
	Ref[QueryCollectLogsInPodReturns]
}

// QueryCollectLogsInPodReturnsAt reads r through its fields.
func QueryCollectLogsInPodReturnsAt(r Ref[QueryCollectLogsInPodReturns]) QueryCollectLogsInPodReturnsRef {
	return QueryCollectLogsInPodReturnsRef{r}
}

func (r QueryCollectLogsInPodReturnsRef) Outputs() QueryCollectLogsInPodReturnsOutputsRef {
	return QueryCollectLogsInPodReturnsOutputsAt(Child[QueryCollectLogsInPodReturnsOutputs](r.Ref, "outputs"))
}

// QueryCollectLogsInPod is the action query.#CollectLogsInPod of vela/query.
var QueryCollectLogsInPod = NewAction[QueryCollectLogsInPodParams, QueryCollectLogsInPodReturns]("vela/query", "query.#CollectLogsInPod")

// QueryCollectServiceEndpointsParamsAppFilter is generated.
type QueryCollectServiceEndpointsParamsAppFilter struct {
	ValOf[QueryCollectServiceEndpointsParamsAppFilter] `json:"-"`
	Cluster                                            Val[string]   `json:"cluster,omitzero"`
	ClusterNamespace                                   Val[string]   `json:"clusterNamespace,omitzero"`
	Components                                         Val[[]string] `json:"components,omitzero"`
}

// QueryCollectServiceEndpointsParamsAppFilterRef reads a QueryCollectServiceEndpointsParamsAppFilter through its fields.
type QueryCollectServiceEndpointsParamsAppFilterRef struct {
	Ref[QueryCollectServiceEndpointsParamsAppFilter]
}

// QueryCollectServiceEndpointsParamsAppFilterAt reads r through its fields.
func QueryCollectServiceEndpointsParamsAppFilterAt(r Ref[QueryCollectServiceEndpointsParamsAppFilter]) QueryCollectServiceEndpointsParamsAppFilterRef {
	return QueryCollectServiceEndpointsParamsAppFilterRef{r}
}

func (r QueryCollectServiceEndpointsParamsAppFilterRef) Cluster() Ref[string] {
	return Child[string](r.Ref, "cluster")
}

func (r QueryCollectServiceEndpointsParamsAppFilterRef) ClusterNamespace() Ref[string] {
	return Child[string](r.Ref, "clusterNamespace")
}

func (r QueryCollectServiceEndpointsParamsAppFilterRef) Components() Ref[[]string] {
	return Child[[]string](r.Ref, "components")
}

// QueryCollectServiceEndpointsParamsApp is generated.
type QueryCollectServiceEndpointsParamsApp struct {
	ValOf[QueryCollectServiceEndpointsParamsApp] `json:"-"`
	Name                                         Val[string]                                      `json:"name,omitzero"`
	Namespace                                    Val[string]                                      `json:"namespace,omitzero"`
	Filter                                       Val[QueryCollectServiceEndpointsParamsAppFilter] `json:"filter,omitzero"`
	WithTree                                     Val[bool]                                        `json:"withTree,omitzero"`
}

// QueryCollectServiceEndpointsParamsAppRef reads a QueryCollectServiceEndpointsParamsApp through its fields.
type QueryCollectServiceEndpointsParamsAppRef struct {
	Ref[QueryCollectServiceEndpointsParamsApp]
}

// QueryCollectServiceEndpointsParamsAppAt reads r through its fields.
func QueryCollectServiceEndpointsParamsAppAt(r Ref[QueryCollectServiceEndpointsParamsApp]) QueryCollectServiceEndpointsParamsAppRef {
	return QueryCollectServiceEndpointsParamsAppRef{r}
}

func (r QueryCollectServiceEndpointsParamsAppRef) Name() Ref[string] {
	return Child[string](r.Ref, "name")
}

func (r QueryCollectServiceEndpointsParamsAppRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

func (r QueryCollectServiceEndpointsParamsAppRef) Filter() QueryCollectServiceEndpointsParamsAppFilterRef {
	return QueryCollectServiceEndpointsParamsAppFilterAt(Child[QueryCollectServiceEndpointsParamsAppFilter](r.Ref, "filter"))
}

func (r QueryCollectServiceEndpointsParamsAppRef) WithTree() Ref[bool] {
	return Child[bool](r.Ref, "withTree")
}

// QueryCollectServiceEndpointsParams is what QueryCollectServiceEndpoints takes.
type QueryCollectServiceEndpointsParams struct {
	ValOf[QueryCollectServiceEndpointsParams] `json:"-"`
	App                                       Val[QueryCollectServiceEndpointsParamsApp] `json:"app,omitzero"`
}

// QueryCollectServiceEndpointsParamsRef reads a QueryCollectServiceEndpointsParams through its fields.
type QueryCollectServiceEndpointsParamsRef struct {
	Ref[QueryCollectServiceEndpointsParams]
}

// QueryCollectServiceEndpointsParamsAt reads r through its fields.
func QueryCollectServiceEndpointsParamsAt(r Ref[QueryCollectServiceEndpointsParams]) QueryCollectServiceEndpointsParamsRef {
	return QueryCollectServiceEndpointsParamsRef{r}
}

func (r QueryCollectServiceEndpointsParamsRef) App() QueryCollectServiceEndpointsParamsAppRef {
	return QueryCollectServiceEndpointsParamsAppAt(Child[QueryCollectServiceEndpointsParamsApp](r.Ref, "app"))
}

// QueryCollectServiceEndpointsReturnsListEndpoint is generated.
type QueryCollectServiceEndpointsReturnsListEndpoint struct {
	ValOf[QueryCollectServiceEndpointsReturnsListEndpoint] `json:"-"`
	Protocol                                               Val[string] `json:"protocol,omitzero"`
	AppProtocol                                            Val[string] `json:"appProtocol,omitzero"`
	Host                                                   Val[string] `json:"host,omitzero"`
	Port                                                   Val[int]    `json:"port,omitzero"`
	PortName                                               Val[string] `json:"portName,omitzero"`
	Path                                                   Val[string] `json:"path,omitzero"`
	Inner                                                  Val[bool]   `json:"inner,omitzero"`
}

// QueryCollectServiceEndpointsReturnsListEndpointRef reads a QueryCollectServiceEndpointsReturnsListEndpoint through its fields.
type QueryCollectServiceEndpointsReturnsListEndpointRef struct {
	Ref[QueryCollectServiceEndpointsReturnsListEndpoint]
}

// QueryCollectServiceEndpointsReturnsListEndpointAt reads r through its fields.
func QueryCollectServiceEndpointsReturnsListEndpointAt(r Ref[QueryCollectServiceEndpointsReturnsListEndpoint]) QueryCollectServiceEndpointsReturnsListEndpointRef {
	return QueryCollectServiceEndpointsReturnsListEndpointRef{r}
}

func (r QueryCollectServiceEndpointsReturnsListEndpointRef) Protocol() Ref[string] {
	return Child[string](r.Ref, "protocol")
}

func (r QueryCollectServiceEndpointsReturnsListEndpointRef) AppProtocol() Ref[string] {
	return Child[string](r.Ref, "appProtocol")
}

func (r QueryCollectServiceEndpointsReturnsListEndpointRef) Host() Ref[string] {
	return Child[string](r.Ref, "host")
}

func (r QueryCollectServiceEndpointsReturnsListEndpointRef) Port() Ref[int] {
	return Child[int](r.Ref, "port")
}

func (r QueryCollectServiceEndpointsReturnsListEndpointRef) PortName() Ref[string] {
	return Child[string](r.Ref, "portName")
}

func (r QueryCollectServiceEndpointsReturnsListEndpointRef) Path() Ref[string] {
	return Child[string](r.Ref, "path")
}

func (r QueryCollectServiceEndpointsReturnsListEndpointRef) Inner() Ref[bool] {
	return Child[bool](r.Ref, "inner")
}

// QueryCollectServiceEndpointsReturnsList is generated.
type QueryCollectServiceEndpointsReturnsList struct {
	ValOf[QueryCollectServiceEndpointsReturnsList] `json:"-"`
	Endpoint                                       Val[QueryCollectServiceEndpointsReturnsListEndpoint] `json:"endpoint,omitzero"`
	Ref                                            Val[map[string]any]                                  `json:"ref,omitzero"`
	Cluster                                        Val[string]                                          `json:"cluster,omitzero"`
	Component                                      Val[string]                                          `json:"component,omitzero"`
}

// QueryCollectServiceEndpointsReturnsListRef reads a QueryCollectServiceEndpointsReturnsList through its fields.
type QueryCollectServiceEndpointsReturnsListRef struct {
	Ref[QueryCollectServiceEndpointsReturnsList]
}

// QueryCollectServiceEndpointsReturnsListAt reads r through its fields.
func QueryCollectServiceEndpointsReturnsListAt(r Ref[QueryCollectServiceEndpointsReturnsList]) QueryCollectServiceEndpointsReturnsListRef {
	return QueryCollectServiceEndpointsReturnsListRef{r}
}

func (r QueryCollectServiceEndpointsReturnsListRef) Endpoint() QueryCollectServiceEndpointsReturnsListEndpointRef {
	return QueryCollectServiceEndpointsReturnsListEndpointAt(Child[QueryCollectServiceEndpointsReturnsListEndpoint](r.Ref, "endpoint"))
}

func (r QueryCollectServiceEndpointsReturnsListRef) Ref_() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "ref")
}

func (r QueryCollectServiceEndpointsReturnsListRef) Cluster() Ref[string] {
	return Child[string](r.Ref, "cluster")
}

func (r QueryCollectServiceEndpointsReturnsListRef) Component() Ref[string] {
	return Child[string](r.Ref, "component")
}

// QueryCollectServiceEndpointsReturns is what QueryCollectServiceEndpoints returns.
type QueryCollectServiceEndpointsReturns struct {
	ValOf[QueryCollectServiceEndpointsReturns] `json:"-"`
	List                                       Val[[]QueryCollectServiceEndpointsReturnsList] `json:"list,omitzero"`
}

// QueryCollectServiceEndpointsReturnsRef reads a QueryCollectServiceEndpointsReturns through its fields.
type QueryCollectServiceEndpointsReturnsRef struct {
	Ref[QueryCollectServiceEndpointsReturns]
}

// QueryCollectServiceEndpointsReturnsAt reads r through its fields.
func QueryCollectServiceEndpointsReturnsAt(r Ref[QueryCollectServiceEndpointsReturns]) QueryCollectServiceEndpointsReturnsRef {
	return QueryCollectServiceEndpointsReturnsRef{r}
}

func (r QueryCollectServiceEndpointsReturnsRef) List() Ref[[]QueryCollectServiceEndpointsReturnsList] {
	return Child[[]QueryCollectServiceEndpointsReturnsList](r.Ref, "list")
}

// QueryCollectServiceEndpoints is the action query.#CollectServiceEndpoints of vela/query.
var QueryCollectServiceEndpoints = NewAction[QueryCollectServiceEndpointsParams, QueryCollectServiceEndpointsReturns]("vela/query", "query.#CollectServiceEndpoints")

// QueryGetApplicationTreeParams is what QueryGetApplicationTree takes.
type QueryGetApplicationTreeParams struct {
	ValOf[QueryGetApplicationTreeParams] `json:"-"`
}

// QueryGetApplicationTreeParamsRef reads a QueryGetApplicationTreeParams through its fields.
type QueryGetApplicationTreeParamsRef struct {
	Ref[QueryGetApplicationTreeParams]
}

// QueryGetApplicationTreeParamsAt reads r through its fields.
func QueryGetApplicationTreeParamsAt(r Ref[QueryGetApplicationTreeParams]) QueryGetApplicationTreeParamsRef {
	return QueryGetApplicationTreeParamsRef{r}
}

// QueryGetApplicationTreeReturns is what QueryGetApplicationTree returns.
type QueryGetApplicationTreeReturns struct {
	ValOf[QueryGetApplicationTreeReturns] `json:"-"`
}

// QueryGetApplicationTreeReturnsRef reads a QueryGetApplicationTreeReturns through its fields.
type QueryGetApplicationTreeReturnsRef struct {
	Ref[QueryGetApplicationTreeReturns]
}

// QueryGetApplicationTreeReturnsAt reads r through its fields.
func QueryGetApplicationTreeReturnsAt(r Ref[QueryGetApplicationTreeReturns]) QueryGetApplicationTreeReturnsRef {
	return QueryGetApplicationTreeReturnsRef{r}
}

// QueryGetApplicationTree is the action query.#GetApplicationTree of vela/query.
var QueryGetApplicationTree = NewAction[QueryGetApplicationTreeParams, QueryGetApplicationTreeReturns]("vela/query", "query.#GetApplicationTree")

// QueryApplyParams is what QueryApply takes.
type QueryApplyParams struct {
	ValOf[QueryApplyParams] `json:"-"`
}

// QueryApplyParamsRef reads a QueryApplyParams through its fields.
type QueryApplyParamsRef struct{ Ref[QueryApplyParams] }

// QueryApplyParamsAt reads r through its fields.
func QueryApplyParamsAt(r Ref[QueryApplyParams]) QueryApplyParamsRef { return QueryApplyParamsRef{r} }

// QueryApplyReturns is what QueryApply returns.
type QueryApplyReturns struct {
	ValOf[QueryApplyReturns] `json:"-"`
}

// QueryApplyReturnsRef reads a QueryApplyReturns through its fields.
type QueryApplyReturnsRef struct{ Ref[QueryApplyReturns] }

// QueryApplyReturnsAt reads r through its fields.
func QueryApplyReturnsAt(r Ref[QueryApplyReturns]) QueryApplyReturnsRef {
	return QueryApplyReturnsRef{r}
}

// QueryApply is the action query.#Apply of vela/query.
var QueryApply = NewAction[QueryApplyParams, QueryApplyReturns]("vela/query", "query.#Apply")

// QueryPatchParams is what QueryPatch takes.
type QueryPatchParams struct {
	ValOf[QueryPatchParams] `json:"-"`
}

// QueryPatchParamsRef reads a QueryPatchParams through its fields.
type QueryPatchParamsRef struct{ Ref[QueryPatchParams] }

// QueryPatchParamsAt reads r through its fields.
func QueryPatchParamsAt(r Ref[QueryPatchParams]) QueryPatchParamsRef { return QueryPatchParamsRef{r} }

// QueryPatchReturns is what QueryPatch returns.
type QueryPatchReturns struct {
	ValOf[QueryPatchReturns] `json:"-"`
}

// QueryPatchReturnsRef reads a QueryPatchReturns through its fields.
type QueryPatchReturnsRef struct{ Ref[QueryPatchReturns] }

// QueryPatchReturnsAt reads r through its fields.
func QueryPatchReturnsAt(r Ref[QueryPatchReturns]) QueryPatchReturnsRef {
	return QueryPatchReturnsRef{r}
}

// QueryPatch is the action query.#Patch of vela/query.
var QueryPatch = NewAction[QueryPatchParams, QueryPatchReturns]("vela/query", "query.#Patch")

// QueryApplyInParallelParams is what QueryApplyInParallel takes.
type QueryApplyInParallelParams struct {
	ValOf[QueryApplyInParallelParams] `json:"-"`
}

// QueryApplyInParallelParamsRef reads a QueryApplyInParallelParams through its fields.
type QueryApplyInParallelParamsRef struct {
	Ref[QueryApplyInParallelParams]
}

// QueryApplyInParallelParamsAt reads r through its fields.
func QueryApplyInParallelParamsAt(r Ref[QueryApplyInParallelParams]) QueryApplyInParallelParamsRef {
	return QueryApplyInParallelParamsRef{r}
}

// QueryApplyInParallelReturns is what QueryApplyInParallel returns.
type QueryApplyInParallelReturns struct {
	ValOf[QueryApplyInParallelReturns] `json:"-"`
}

// QueryApplyInParallelReturnsRef reads a QueryApplyInParallelReturns through its fields.
type QueryApplyInParallelReturnsRef struct {
	Ref[QueryApplyInParallelReturns]
}

// QueryApplyInParallelReturnsAt reads r through its fields.
func QueryApplyInParallelReturnsAt(r Ref[QueryApplyInParallelReturns]) QueryApplyInParallelReturnsRef {
	return QueryApplyInParallelReturnsRef{r}
}

// QueryApplyInParallel is the action query.#ApplyInParallel of vela/query.
var QueryApplyInParallel = NewAction[QueryApplyInParallelParams, QueryApplyInParallelReturns]("vela/query", "query.#ApplyInParallel")

// QueryReadParams is what QueryRead takes.
type QueryReadParams struct {
	ValOf[QueryReadParams] `json:"-"`
}

// QueryReadParamsRef reads a QueryReadParams through its fields.
type QueryReadParamsRef struct{ Ref[QueryReadParams] }

// QueryReadParamsAt reads r through its fields.
func QueryReadParamsAt(r Ref[QueryReadParams]) QueryReadParamsRef { return QueryReadParamsRef{r} }

// QueryReadReturns is what QueryRead returns.
type QueryReadReturns struct {
	ValOf[QueryReadReturns] `json:"-"`
}

// QueryReadReturnsRef reads a QueryReadReturns through its fields.
type QueryReadReturnsRef struct{ Ref[QueryReadReturns] }

// QueryReadReturnsAt reads r through its fields.
func QueryReadReturnsAt(r Ref[QueryReadReturns]) QueryReadReturnsRef { return QueryReadReturnsRef{r} }

// QueryRead is the action query.#Read of vela/query.
var QueryRead = NewAction[QueryReadParams, QueryReadReturns]("vela/query", "query.#Read")

// QueryListParams is what QueryList takes.
type QueryListParams struct {
	ValOf[QueryListParams] `json:"-"`
}

// QueryListParamsRef reads a QueryListParams through its fields.
type QueryListParamsRef struct{ Ref[QueryListParams] }

// QueryListParamsAt reads r through its fields.
func QueryListParamsAt(r Ref[QueryListParams]) QueryListParamsRef { return QueryListParamsRef{r} }

// QueryListReturns is what QueryList returns.
type QueryListReturns struct {
	ValOf[QueryListReturns] `json:"-"`
}

// QueryListReturnsRef reads a QueryListReturns through its fields.
type QueryListReturnsRef struct{ Ref[QueryListReturns] }

// QueryListReturnsAt reads r through its fields.
func QueryListReturnsAt(r Ref[QueryListReturns]) QueryListReturnsRef { return QueryListReturnsRef{r} }

// QueryList is the action query.#List of vela/query.
var QueryList = NewAction[QueryListParams, QueryListReturns]("vela/query", "query.#List")

// QueryDeleteParams is what QueryDelete takes.
type QueryDeleteParams struct {
	ValOf[QueryDeleteParams] `json:"-"`
}

// QueryDeleteParamsRef reads a QueryDeleteParams through its fields.
type QueryDeleteParamsRef struct{ Ref[QueryDeleteParams] }

// QueryDeleteParamsAt reads r through its fields.
func QueryDeleteParamsAt(r Ref[QueryDeleteParams]) QueryDeleteParamsRef {
	return QueryDeleteParamsRef{r}
}

// QueryDeleteReturns is what QueryDelete returns.
type QueryDeleteReturns struct {
	ValOf[QueryDeleteReturns] `json:"-"`
}

// QueryDeleteReturnsRef reads a QueryDeleteReturns through its fields.
type QueryDeleteReturnsRef struct{ Ref[QueryDeleteReturns] }

// QueryDeleteReturnsAt reads r through its fields.
func QueryDeleteReturnsAt(r Ref[QueryDeleteReturns]) QueryDeleteReturnsRef {
	return QueryDeleteReturnsRef{r}
}

// QueryDelete is the action query.#Delete of vela/query.
var QueryDelete = NewAction[QueryDeleteParams, QueryDeleteReturns]("vela/query", "query.#Delete")

// RegistryReadFileParams is what RegistryReadFile takes.
type RegistryReadFileParams struct {
	ValOf[RegistryReadFileParams] `json:"-"`
	// Name of a registry configured in this cluster, as listed by `vela registry ls`
	Registry Val[string] `json:"registry,omitzero"`
	// Path of the file within the registry, relative to the registry's own root path
	Path Val[string] `json:"path,omitzero"`
	// Branch, tag or commit to read at. Defaults to whatever the registry's URL pinned.
	Ref Val[string] `json:"ref,omitzero"`
}

// RegistryReadFileParamsRef reads a RegistryReadFileParams through its fields.
type RegistryReadFileParamsRef struct{ Ref[RegistryReadFileParams] }

// RegistryReadFileParamsAt reads r through its fields.
func RegistryReadFileParamsAt(r Ref[RegistryReadFileParams]) RegistryReadFileParamsRef {
	return RegistryReadFileParamsRef{r}
}

func (r RegistryReadFileParamsRef) Registry() Ref[string] { return Child[string](r.Ref, "registry") }

func (r RegistryReadFileParamsRef) Path() Ref[string] { return Child[string](r.Ref, "path") }

func (r RegistryReadFileParamsRef) Ref_() Ref[string] { return Child[string](r.Ref, "ref") }

// RegistryReadFileReturns is what RegistryReadFile returns.
type RegistryReadFileReturns struct {
	ValOf[RegistryReadFileReturns] `json:"-"`
	// The file contents, verbatim. Empty when found is false.
	Content Val[string] `json:"content,omitzero"`
	// Whether the registry had the file. A missing file is reported here rather than as an error, so an optional file can be read and fallen back on.
	Found Val[bool] `json:"found,omitzero"`
}

// RegistryReadFileReturnsRef reads a RegistryReadFileReturns through its fields.
type RegistryReadFileReturnsRef struct{ Ref[RegistryReadFileReturns] }

// RegistryReadFileReturnsAt reads r through its fields.
func RegistryReadFileReturnsAt(r Ref[RegistryReadFileReturns]) RegistryReadFileReturnsRef {
	return RegistryReadFileReturnsRef{r}
}

func (r RegistryReadFileReturnsRef) Content() Ref[string] { return Child[string](r.Ref, "content") }

func (r RegistryReadFileReturnsRef) Found() Ref[bool] { return Child[bool](r.Ref, "found") }

// RegistryReadFile is the action registry.#ReadFile of vela/registry.
var RegistryReadFile = NewAction[RegistryReadFileParams, RegistryReadFileReturns]("vela/registry", "registry.#ReadFile")

// TerraformLoadTerraformComponentsParams is what TerraformLoadTerraformComponents takes.
type TerraformLoadTerraformComponentsParams struct {
	ValOf[TerraformLoadTerraformComponentsParams] `json:"-"`
}

// TerraformLoadTerraformComponentsParamsRef reads a TerraformLoadTerraformComponentsParams through its fields.
type TerraformLoadTerraformComponentsParamsRef struct {
	Ref[TerraformLoadTerraformComponentsParams]
}

// TerraformLoadTerraformComponentsParamsAt reads r through its fields.
func TerraformLoadTerraformComponentsParamsAt(r Ref[TerraformLoadTerraformComponentsParams]) TerraformLoadTerraformComponentsParamsRef {
	return TerraformLoadTerraformComponentsParamsRef{r}
}

// TerraformLoadTerraformComponentsReturnsOutputs is generated.
type TerraformLoadTerraformComponentsReturnsOutputs struct {
	ValOf[TerraformLoadTerraformComponentsReturnsOutputs] `json:"-"`
	Components                                            Val[[]any] `json:"components,omitzero"`
}

// TerraformLoadTerraformComponentsReturnsOutputsRef reads a TerraformLoadTerraformComponentsReturnsOutputs through its fields.
type TerraformLoadTerraformComponentsReturnsOutputsRef struct {
	Ref[TerraformLoadTerraformComponentsReturnsOutputs]
}

// TerraformLoadTerraformComponentsReturnsOutputsAt reads r through its fields.
func TerraformLoadTerraformComponentsReturnsOutputsAt(r Ref[TerraformLoadTerraformComponentsReturnsOutputs]) TerraformLoadTerraformComponentsReturnsOutputsRef {
	return TerraformLoadTerraformComponentsReturnsOutputsRef{r}
}

func (r TerraformLoadTerraformComponentsReturnsOutputsRef) Components() Ref[[]any] {
	return Child[[]any](r.Ref, "components")
}

// TerraformLoadTerraformComponentsReturns is what TerraformLoadTerraformComponents returns.
type TerraformLoadTerraformComponentsReturns struct {
	ValOf[TerraformLoadTerraformComponentsReturns] `json:"-"`
	Outputs                                        Val[TerraformLoadTerraformComponentsReturnsOutputs] `json:"outputs,omitzero"`
}

// TerraformLoadTerraformComponentsReturnsRef reads a TerraformLoadTerraformComponentsReturns through its fields.
type TerraformLoadTerraformComponentsReturnsRef struct {
	Ref[TerraformLoadTerraformComponentsReturns]
}

// TerraformLoadTerraformComponentsReturnsAt reads r through its fields.
func TerraformLoadTerraformComponentsReturnsAt(r Ref[TerraformLoadTerraformComponentsReturns]) TerraformLoadTerraformComponentsReturnsRef {
	return TerraformLoadTerraformComponentsReturnsRef{r}
}

func (r TerraformLoadTerraformComponentsReturnsRef) Outputs() TerraformLoadTerraformComponentsReturnsOutputsRef {
	return TerraformLoadTerraformComponentsReturnsOutputsAt(Child[TerraformLoadTerraformComponentsReturnsOutputs](r.Ref, "outputs"))
}

// TerraformLoadTerraformComponents is the action terraform.#LoadTerraformComponents of vela/terraform.
var TerraformLoadTerraformComponents = NewAction[TerraformLoadTerraformComponentsParams, TerraformLoadTerraformComponentsReturns]("vela/terraform", "terraform.#LoadTerraformComponents")

// TerraformGetConnectionStatusParamsInputs is generated.
type TerraformGetConnectionStatusParamsInputs struct {
	ValOf[TerraformGetConnectionStatusParamsInputs] `json:"-"`
	ComponentName                                   Val[string] `json:"componentName,omitzero"`
}

// TerraformGetConnectionStatusParamsInputsRef reads a TerraformGetConnectionStatusParamsInputs through its fields.
type TerraformGetConnectionStatusParamsInputsRef struct {
	Ref[TerraformGetConnectionStatusParamsInputs]
}

// TerraformGetConnectionStatusParamsInputsAt reads r through its fields.
func TerraformGetConnectionStatusParamsInputsAt(r Ref[TerraformGetConnectionStatusParamsInputs]) TerraformGetConnectionStatusParamsInputsRef {
	return TerraformGetConnectionStatusParamsInputsRef{r}
}

func (r TerraformGetConnectionStatusParamsInputsRef) ComponentName() Ref[string] {
	return Child[string](r.Ref, "componentName")
}

// TerraformGetConnectionStatusParams is what TerraformGetConnectionStatus takes.
type TerraformGetConnectionStatusParams struct {
	ValOf[TerraformGetConnectionStatusParams] `json:"-"`
	Inputs                                    Val[TerraformGetConnectionStatusParamsInputs] `json:"inputs,omitzero"`
}

// TerraformGetConnectionStatusParamsRef reads a TerraformGetConnectionStatusParams through its fields.
type TerraformGetConnectionStatusParamsRef struct {
	Ref[TerraformGetConnectionStatusParams]
}

// TerraformGetConnectionStatusParamsAt reads r through its fields.
func TerraformGetConnectionStatusParamsAt(r Ref[TerraformGetConnectionStatusParams]) TerraformGetConnectionStatusParamsRef {
	return TerraformGetConnectionStatusParamsRef{r}
}

func (r TerraformGetConnectionStatusParamsRef) Inputs() TerraformGetConnectionStatusParamsInputsRef {
	return TerraformGetConnectionStatusParamsInputsAt(Child[TerraformGetConnectionStatusParamsInputs](r.Ref, "inputs"))
}

// TerraformGetConnectionStatusReturnsOutputs is generated.
type TerraformGetConnectionStatusReturnsOutputs struct {
	ValOf[TerraformGetConnectionStatusReturnsOutputs] `json:"-"`
	Healthy                                           Val[bool] `json:"healthy,omitzero"`
}

// TerraformGetConnectionStatusReturnsOutputsRef reads a TerraformGetConnectionStatusReturnsOutputs through its fields.
type TerraformGetConnectionStatusReturnsOutputsRef struct {
	Ref[TerraformGetConnectionStatusReturnsOutputs]
}

// TerraformGetConnectionStatusReturnsOutputsAt reads r through its fields.
func TerraformGetConnectionStatusReturnsOutputsAt(r Ref[TerraformGetConnectionStatusReturnsOutputs]) TerraformGetConnectionStatusReturnsOutputsRef {
	return TerraformGetConnectionStatusReturnsOutputsRef{r}
}

func (r TerraformGetConnectionStatusReturnsOutputsRef) Healthy() Ref[bool] {
	return Child[bool](r.Ref, "healthy")
}

// TerraformGetConnectionStatusReturns is what TerraformGetConnectionStatus returns.
type TerraformGetConnectionStatusReturns struct {
	ValOf[TerraformGetConnectionStatusReturns] `json:"-"`
	Outputs                                    Val[TerraformGetConnectionStatusReturnsOutputs] `json:"outputs,omitzero"`
}

// TerraformGetConnectionStatusReturnsRef reads a TerraformGetConnectionStatusReturns through its fields.
type TerraformGetConnectionStatusReturnsRef struct {
	Ref[TerraformGetConnectionStatusReturns]
}

// TerraformGetConnectionStatusReturnsAt reads r through its fields.
func TerraformGetConnectionStatusReturnsAt(r Ref[TerraformGetConnectionStatusReturns]) TerraformGetConnectionStatusReturnsRef {
	return TerraformGetConnectionStatusReturnsRef{r}
}

func (r TerraformGetConnectionStatusReturnsRef) Outputs() TerraformGetConnectionStatusReturnsOutputsRef {
	return TerraformGetConnectionStatusReturnsOutputsAt(Child[TerraformGetConnectionStatusReturnsOutputs](r.Ref, "outputs"))
}

// TerraformGetConnectionStatus is the action terraform.#GetConnectionStatus of vela/terraform.
var TerraformGetConnectionStatus = NewAction[TerraformGetConnectionStatusParams, TerraformGetConnectionStatusReturns]("vela/terraform", "terraform.#GetConnectionStatus")

// TimeDateToTimestampParams is what TimeDateToTimestamp takes.
type TimeDateToTimestampParams struct {
	ValOf[TimeDateToTimestampParams] `json:"-"`
	Date                             Val[string] `json:"date,omitzero"`
	Layout                           Val[string] `json:"layout,omitzero"`
}

// TimeDateToTimestampParamsRef reads a TimeDateToTimestampParams through its fields.
type TimeDateToTimestampParamsRef struct{ Ref[TimeDateToTimestampParams] }

// TimeDateToTimestampParamsAt reads r through its fields.
func TimeDateToTimestampParamsAt(r Ref[TimeDateToTimestampParams]) TimeDateToTimestampParamsRef {
	return TimeDateToTimestampParamsRef{r}
}

func (r TimeDateToTimestampParamsRef) Date() Ref[string] { return Child[string](r.Ref, "date") }

func (r TimeDateToTimestampParamsRef) Layout() Ref[string] { return Child[string](r.Ref, "layout") }

// TimeDateToTimestampReturns is what TimeDateToTimestamp returns.
type TimeDateToTimestampReturns struct {
	ValOf[TimeDateToTimestampReturns] `json:"-"`
	Timestamp                         Val[any] `json:"timestamp,omitzero"`
}

// TimeDateToTimestampReturnsRef reads a TimeDateToTimestampReturns through its fields.
type TimeDateToTimestampReturnsRef struct {
	Ref[TimeDateToTimestampReturns]
}

// TimeDateToTimestampReturnsAt reads r through its fields.
func TimeDateToTimestampReturnsAt(r Ref[TimeDateToTimestampReturns]) TimeDateToTimestampReturnsRef {
	return TimeDateToTimestampReturnsRef{r}
}

func (r TimeDateToTimestampReturnsRef) Timestamp() Ref[any] { return Child[any](r.Ref, "timestamp") }

// TimeDateToTimestamp is the action time.#DateToTimestamp of vela/time.
var TimeDateToTimestamp = NewAction[TimeDateToTimestampParams, TimeDateToTimestampReturns]("vela/time", "time.#DateToTimestamp")

// TimeTimestampToDateParams is what TimeTimestampToDate takes.
type TimeTimestampToDateParams struct {
	ValOf[TimeTimestampToDateParams] `json:"-"`
	Timestamp                        Val[any]    `json:"timestamp,omitzero"`
	Layout                           Val[string] `json:"layout,omitzero"`
}

// TimeTimestampToDateParamsRef reads a TimeTimestampToDateParams through its fields.
type TimeTimestampToDateParamsRef struct{ Ref[TimeTimestampToDateParams] }

// TimeTimestampToDateParamsAt reads r through its fields.
func TimeTimestampToDateParamsAt(r Ref[TimeTimestampToDateParams]) TimeTimestampToDateParamsRef {
	return TimeTimestampToDateParamsRef{r}
}

func (r TimeTimestampToDateParamsRef) Timestamp() Ref[any] { return Child[any](r.Ref, "timestamp") }

func (r TimeTimestampToDateParamsRef) Layout() Ref[string] { return Child[string](r.Ref, "layout") }

// TimeTimestampToDateReturns is what TimeTimestampToDate returns.
type TimeTimestampToDateReturns struct {
	ValOf[TimeTimestampToDateReturns] `json:"-"`
	Date                              Val[string] `json:"date,omitzero"`
}

// TimeTimestampToDateReturnsRef reads a TimeTimestampToDateReturns through its fields.
type TimeTimestampToDateReturnsRef struct {
	Ref[TimeTimestampToDateReturns]
}

// TimeTimestampToDateReturnsAt reads r through its fields.
func TimeTimestampToDateReturnsAt(r Ref[TimeTimestampToDateReturns]) TimeTimestampToDateReturnsRef {
	return TimeTimestampToDateReturnsRef{r}
}

func (r TimeTimestampToDateReturnsRef) Date() Ref[string] { return Child[string](r.Ref, "date") }

// TimeTimestampToDate is the action time.#TimestampToDate of vela/time.
var TimeTimestampToDate = NewAction[TimeTimestampToDateParams, TimeTimestampToDateReturns]("vela/time", "time.#TimestampToDate")

// UtilPatchK8sObjectParams is what UtilPatchK8sObject takes.
type UtilPatchK8sObjectParams struct {
	ValOf[UtilPatchK8sObjectParams] `json:"-"`
	Value                           Val[map[string]any] `json:"value,omitzero"`
	Patch                           Val[map[string]any] `json:"patch,omitzero"`
}

// UtilPatchK8sObjectParamsRef reads a UtilPatchK8sObjectParams through its fields.
type UtilPatchK8sObjectParamsRef struct{ Ref[UtilPatchK8sObjectParams] }

// UtilPatchK8sObjectParamsAt reads r through its fields.
func UtilPatchK8sObjectParamsAt(r Ref[UtilPatchK8sObjectParams]) UtilPatchK8sObjectParamsRef {
	return UtilPatchK8sObjectParamsRef{r}
}

func (r UtilPatchK8sObjectParamsRef) Value() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "value")
}

func (r UtilPatchK8sObjectParamsRef) Patch() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "patch")
}

// UtilPatchK8sObjectReturns is what UtilPatchK8sObject returns.
type UtilPatchK8sObjectReturns struct {
	ValOf[UtilPatchK8sObjectReturns] `json:"-"`
	Result                           Val[map[string]any] `json:"result,omitzero"`
}

// UtilPatchK8sObjectReturnsRef reads a UtilPatchK8sObjectReturns through its fields.
type UtilPatchK8sObjectReturnsRef struct{ Ref[UtilPatchK8sObjectReturns] }

// UtilPatchK8sObjectReturnsAt reads r through its fields.
func UtilPatchK8sObjectReturnsAt(r Ref[UtilPatchK8sObjectReturns]) UtilPatchK8sObjectReturnsRef {
	return UtilPatchK8sObjectReturnsRef{r}
}

func (r UtilPatchK8sObjectReturnsRef) Result() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "result")
}

// UtilPatchK8sObject is the action util.#PatchK8sObject of vela/util.
var UtilPatchK8sObject = NewAction[UtilPatchK8sObjectParams, UtilPatchK8sObjectReturns]("vela/util", "util.#PatchK8sObject")

// UtilConvertStringParams is what UtilConvertString takes.
type UtilConvertStringParams struct {
	ValOf[UtilConvertStringParams] `json:"-"`
	Bt                             Val[any] `json:"bt,omitzero"`
}

// UtilConvertStringParamsRef reads a UtilConvertStringParams through its fields.
type UtilConvertStringParamsRef struct{ Ref[UtilConvertStringParams] }

// UtilConvertStringParamsAt reads r through its fields.
func UtilConvertStringParamsAt(r Ref[UtilConvertStringParams]) UtilConvertStringParamsRef {
	return UtilConvertStringParamsRef{r}
}

func (r UtilConvertStringParamsRef) Bt() Ref[any] { return Child[any](r.Ref, "bt") }

// UtilConvertStringReturns is what UtilConvertString returns.
type UtilConvertStringReturns struct {
	ValOf[UtilConvertStringReturns] `json:"-"`
	Str                             Val[string] `json:"str,omitzero"`
}

// UtilConvertStringReturnsRef reads a UtilConvertStringReturns through its fields.
type UtilConvertStringReturnsRef struct{ Ref[UtilConvertStringReturns] }

// UtilConvertStringReturnsAt reads r through its fields.
func UtilConvertStringReturnsAt(r Ref[UtilConvertStringReturns]) UtilConvertStringReturnsRef {
	return UtilConvertStringReturnsRef{r}
}

func (r UtilConvertStringReturnsRef) Str() Ref[string] { return Child[string](r.Ref, "str") }

// UtilConvertString is the action util.#ConvertString of vela/util.
var UtilConvertString = NewAction[UtilConvertStringParams, UtilConvertStringReturns]("vela/util", "util.#ConvertString")

// UtilLogParams is what UtilLog takes.
type UtilLogParams struct {
	ValOf[UtilLogParams] `json:"-"`
	// The data to print in the controller logs
	Data Val[any] `json:"data,omitzero"`
	// The log level of the data
	Level Val[int] `json:"level,omitzero"`
	// The log source of this step. You can specify it from a url or resources. Note that if you set source in multiple util.#Log, only the latest one will work
	Source Val[any] `json:"source,omitzero"`
}

// UtilLogParamsRef reads a UtilLogParams through its fields.
type UtilLogParamsRef struct{ Ref[UtilLogParams] }

// UtilLogParamsAt reads r through its fields.
func UtilLogParamsAt(r Ref[UtilLogParams]) UtilLogParamsRef { return UtilLogParamsRef{r} }

func (r UtilLogParamsRef) Data() Ref[any] { return Child[any](r.Ref, "data") }

func (r UtilLogParamsRef) Level() Ref[int] { return Child[int](r.Ref, "level") }

func (r UtilLogParamsRef) Source() Ref[any] { return Child[any](r.Ref, "source") }

// UtilLogReturns is what UtilLog returns.
type UtilLogReturns struct {
	ValOf[UtilLogReturns] `json:"-"`
}

// UtilLogReturnsRef reads a UtilLogReturns through its fields.
type UtilLogReturnsRef struct{ Ref[UtilLogReturns] }

// UtilLogReturnsAt reads r through its fields.
func UtilLogReturnsAt(r Ref[UtilLogReturns]) UtilLogReturnsRef { return UtilLogReturnsRef{r} }

// UtilLog is the action util.#Log of vela/util.
var UtilLog = NewAction[UtilLogParams, UtilLogReturns]("vela/util", "util.#Log")

// VelaconfigReadParams is what VelaconfigRead takes.
type VelaconfigReadParams struct {
	ValOf[VelaconfigReadParams] `json:"-"`
	// Name of the Config
	Name Val[string] `json:"name,omitzero"`
	// Namespace it lives in. Defaults to vela-system.
	Namespace Val[string] `json:"namespace,omitzero"`
}

// VelaconfigReadParamsRef reads a VelaconfigReadParams through its fields.
type VelaconfigReadParamsRef struct{ Ref[VelaconfigReadParams] }

// VelaconfigReadParamsAt reads r through its fields.
func VelaconfigReadParamsAt(r Ref[VelaconfigReadParams]) VelaconfigReadParamsRef {
	return VelaconfigReadParamsRef{r}
}

func (r VelaconfigReadParamsRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r VelaconfigReadParamsRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

// VelaconfigReadReturnsTemplate is generated.
type VelaconfigReadReturnsTemplate struct {
	ValOf[VelaconfigReadReturnsTemplate] `json:"-"`
	Name                                 Val[string] `json:"name,omitzero"`
	Namespace                            Val[string] `json:"namespace,omitzero"`
}

// VelaconfigReadReturnsTemplateRef reads a VelaconfigReadReturnsTemplate through its fields.
type VelaconfigReadReturnsTemplateRef struct {
	Ref[VelaconfigReadReturnsTemplate]
}

// VelaconfigReadReturnsTemplateAt reads r through its fields.
func VelaconfigReadReturnsTemplateAt(r Ref[VelaconfigReadReturnsTemplate]) VelaconfigReadReturnsTemplateRef {
	return VelaconfigReadReturnsTemplateRef{r}
}

func (r VelaconfigReadReturnsTemplateRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r VelaconfigReadReturnsTemplateRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

// VelaconfigReadReturns is what VelaconfigRead returns.
type VelaconfigReadReturns struct {
	ValOf[VelaconfigReadReturns] `json:"-"`
	// The properties the Config was created with
	Properties Val[map[string]any] `json:"properties,omitzero"`
	// The ConfigTemplate it was rendered from
	Template Val[VelaconfigReadReturnsTemplate] `json:"template,omitzero"`
	// Reference to the Secret the template's `output` rendered into
	Output Val[any] `json:"output,omitzero"`
	// References to the template's `outputs`, under the names it gave them
	Outputs Val[map[string]any] `json:"outputs,omitzero"`
}

// VelaconfigReadReturnsRef reads a VelaconfigReadReturns through its fields.
type VelaconfigReadReturnsRef struct{ Ref[VelaconfigReadReturns] }

// VelaconfigReadReturnsAt reads r through its fields.
func VelaconfigReadReturnsAt(r Ref[VelaconfigReadReturns]) VelaconfigReadReturnsRef {
	return VelaconfigReadReturnsRef{r}
}

func (r VelaconfigReadReturnsRef) Properties() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "properties")
}

func (r VelaconfigReadReturnsRef) Template() VelaconfigReadReturnsTemplateRef {
	return VelaconfigReadReturnsTemplateAt(Child[VelaconfigReadReturnsTemplate](r.Ref, "template"))
}

func (r VelaconfigReadReturnsRef) Output() Ref[any] { return Child[any](r.Ref, "output") }

func (r VelaconfigReadReturnsRef) Outputs() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "outputs")
}

// VelaconfigRead is the action velaconfig.#Read of vela/velaconfig.
var VelaconfigRead = NewAction[VelaconfigReadParams, VelaconfigReadReturns]("vela/velaconfig", "velaconfig.#Read")
