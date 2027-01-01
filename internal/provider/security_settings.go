package provider

import (
	"context"
	"iter"
	"maps"
	"net/url"
	"slices"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"authzero.dev/terraform-provider-authzero/internal/api"
)

var (
	modes     = []string{"off", "observe", "block"}
	actions   = []string{"allow", "redact", "block"}
	detectors = map[string]string{
		"payment_card": "numbers of payment cards",
		"iban":         "numbers of bank accounts",
		"private_key":  "private keys",
		"api_key":      "API keys",
		"jwt":          "signed tokens",
		"email":        "email addresses",
		"phone":        "phone numbers",
	}
	readByModel = map[string]string{
		"person_name":    "names of people",
		"postal_address": "postal addresses",
	}
	unreadFiles = map[string]string{
		"partly_read": "a file that was read only in part",
		"not_read":    "a file that was not read, such as a locked one",
	}
	everyDetector = slices.Concat(slices.Collect(maps.Keys(detectors)), slices.Collect(maps.Keys(readByModel)))
)

type securitySettings struct{ connected }

func newSecuritySettings() resource.Resource { return &securitySettings{} }

type securitySettingsModel struct {
	Application    types.String `tfsdk:"application"`
	AttackMode     types.String `tfsdk:"attack_mode"`
	BotProtection  types.String `tfsdk:"bot_protection"`
	SecondDetector types.String `tfsdk:"second_detector"`
	DLP            types.Object `tfsdk:"dlp"`
	WebOrigins     types.Set    `tfsdk:"web_origins"`
	ReadImages     types.Bool   `tfsdk:"read_images"`
	ReadFiles      types.Bool   `tfsdk:"read_files"`
	UnreadFiles    types.Object `tfsdk:"unread_files"`
}

func (*securitySettings) Metadata(_ context.Context, _ resource.MetadataRequest, res *resource.MetadataResponse) {
	res.TypeName = "authzero_security_settings"
}

const outside = "A model looks for them, and it may belong to an outside AI service that then receives your texts. With `allow` it receives nothing."

func choice(description string, values ...string) schema.StringAttribute {
	return schema.StringAttribute{
		Optional: true, Computed: true, MarkdownDescription: description,
		Validators:    []validator.String{stringvalidator.OneOf(values...)},
		PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
	}
}

func (*securitySettings) Schema(_ context.Context, _ resource.SchemaRequest, res *resource.SchemaResponse) {
	protected := map[string]schema.Attribute{}
	for name, what := range detectors {
		protected[name] = choice("What happens to "+what+": `allow`, `redact` or `block`.", actions...)
	}
	for name, what := range readByModel {
		protected[name] = choice("What happens to "+what+": `allow`, `redact` or `block`. "+outside, actions...)
	}
	unread := map[string]schema.Attribute{}
	for name, what := range unreadFiles {
		unread[name] = choice("What happens to "+what+": `allow` or `block`.", "allow", "block")
	}
	res.Schema = schema.Schema{
		MarkdownDescription: "The security settings of an application. They always exist, so there is one resource for each application. It manages only the settings that the file names. The others stay as they are in the console, and destroying the resource changes nothing.",
		Attributes: map[string]schema.Attribute{
			"application":     applicationAttribute(),
			"attack_mode":     choice("What happens to requests that look like an attack: `off`, `observe` or `block`.", modes...),
			"bot_protection":  choice("What happens when a program fills in a form that sends an email: `off`, `observe` or `block`. A sign-in page of your own has to send the check before you choose `block`.", modes...),
			"second_detector": choice("Whether a second detector also judges requests: `off` or `observe`. It never blocks one.", modes[:2]...),
			"dlp": schema.SingleNestedAttribute{
				Optional: true, Computed: true, MarkdownDescription: "Data protection: what happens to each kind of sensitive data. Only the kinds that you name are managed.",
				Attributes: protected, PlanModifiers: []planmodifier.Object{objectplanmodifier.UseStateForUnknown()},
			},
			"read_images": schema.BoolAttribute{
				Optional: true, Computed: true, PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
				MarkdownDescription: "Whether images may be checked for sensitive data. A model reads them, and it may belong to an outside AI service that then receives them.",
			},
			"read_files": schema.BoolAttribute{
				Optional: true, Computed: true, PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
				MarkdownDescription: "Whether files inside calls and answers of Relay are read, on routes with data protection.",
			},
			"unread_files": schema.SingleNestedAttribute{
				Optional: true, Computed: true, MarkdownDescription: "What happens to files that were not read in full. Only what you name is managed.",
				Attributes: unread, PlanModifiers: []planmodifier.Object{objectplanmodifier.UseStateForUnknown()},
			},
			"web_origins": schema.SetAttribute{
				ElementType: types.StringType, Optional: true, Computed: true,
				MarkdownDescription: "The sites whose pages may report browser signals by themselves, such as `https://app.example.com`. An empty list refuses every page.",
				Validators:          []validator.Set{setvalidator.ValueStringsAre(canonicalOrigin{})},
				PlanModifiers:       []planmodifier.Set{setplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func (*securitySettings) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, res *resource.ModifyPlanResponse) {
	if ends(ctx, req, res) {
		res.Diagnostics.AddWarning("The security settings stay as they are", "An application always has them. Terraform only stops managing them.")
	}
}

func (s *securitySettings) Create(ctx context.Context, req resource.CreateRequest, res *resource.CreateResponse) {
	var config, plan securitySettingsModel
	res.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if made := s.change(ctx, config, plan, &res.Diagnostics); !res.Diagnostics.HasError() {
		res.Diagnostics.Append(res.State.Set(ctx, made)...)
	}
}

func (s *securitySettings) Update(ctx context.Context, req resource.UpdateRequest, res *resource.UpdateResponse) {
	var config, plan securitySettingsModel
	res.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if now := s.change(ctx, config, plan, &res.Diagnostics); !res.Diagnostics.HasError() {
		res.Diagnostics.Append(res.State.Set(ctx, now)...)
	}
}

func (s *securitySettings) change(ctx context.Context, config, plan securitySettingsModel, diags *diag.Diagnostics) securitySettingsModel {
	in := api.SecuritySettings{
		AttackMode: config.AttackMode.ValueString(), BotProtection: config.BotProtection.ValueString(), SecondDetector: config.SecondDetector.ValueString(),
		DLP: named(config.DLP), ReadImages: config.ReadImages.ValueBoolPointer(), ReadFiles: config.ReadFiles.ValueBoolPointer(), UnreadFiles: named(config.UnreadFiles),
	}
	if !config.WebOrigins.IsNull() {
		list := listOf(ctx, config.WebOrigins, diags)
		in.WebOrigins = &list
	}
	if diags.HasError() {
		return plan
	}
	now, err := s.client.ChangeSecuritySettings(ctx, plan.Application.ValueString(), in)
	if err != nil {
		diags.AddError(failed, err.Error())
		return plan
	}
	return promised(plan, securityState(plan.Application, now))
}

func (s *securitySettings) Read(ctx context.Context, req resource.ReadRequest, res *resource.ReadResponse) {
	var application types.String
	res.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("application"), &application)...)
	if res.Diagnostics.HasError() {
		return
	}
	now, err := s.client.SecuritySettings(ctx, application.ValueString())
	if err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	res.Diagnostics.Append(res.State.Set(ctx, securityState(application, now))...)
}

func (*securitySettings) Delete(context.Context, resource.DeleteRequest, *resource.DeleteResponse) {}

func (*securitySettings) ImportState(ctx context.Context, req resource.ImportStateRequest, res *resource.ImportStateResponse) {
	importApplication(ctx, req, res)
}

func importApplication(ctx context.Context, req resource.ImportStateRequest, res *resource.ImportStateResponse) {
	if !applicationName.MatchString(req.ID) {
		res.Diagnostics.AddError("The import needs APPLICATION", "Got "+req.ID+".")
		return
	}
	res.Diagnostics.Append(res.State.SetAttribute(ctx, path.Root("application"), req.ID)...)
}

func named(o types.Object) map[string]string {
	out := map[string]string{}
	for name, v := range o.Attributes() {
		if text, ok := v.(types.String); ok && !text.IsNull() {
			out[name] = text.ValueString()
		}
	}
	return out
}

func texts(values map[string]attr.Value) types.Object {
	kinds := map[string]attr.Type{}
	for name := range values {
		kinds[name] = types.StringType
	}
	return types.ObjectValueMust(kinds, values)
}

func chosen(names iter.Seq[string], values map[string]string) types.Object {
	out := map[string]attr.Value{}
	for name := range names {
		out[name] = types.StringNull()
		if value, ok := values[name]; ok {
			out[name] = types.StringValue(value)
		}
	}
	return texts(out)
}

func kept(plan, now types.Object) types.Object {
	out := maps.Clone(now.Attributes())
	for name, v := range plan.Attributes() {
		out[name] = known(v, out[name])
	}
	return texts(out)
}

func securityState(application types.String, s api.SecuritySettings) securitySettingsModel {
	origins := []string{}
	if s.WebOrigins != nil {
		origins = *s.WebOrigins
	}
	return securitySettingsModel{
		Application: application, AttackMode: types.StringValue(s.AttackMode), BotProtection: types.StringValue(s.BotProtection), SecondDetector: types.StringValue(s.SecondDetector),
		DLP: chosen(slices.Values(everyDetector), s.DLP), WebOrigins: setOf(origins), ReadImages: types.BoolPointerValue(s.ReadImages),
		ReadFiles: types.BoolPointerValue(s.ReadFiles), UnreadFiles: chosen(maps.Keys(unreadFiles), s.UnreadFiles),
	}
}

func promised(plan, now securitySettingsModel) securitySettingsModel {
	now.AttackMode, now.BotProtection = known(plan.AttackMode, now.AttackMode), known(plan.BotProtection, now.BotProtection)
	now.SecondDetector, now.WebOrigins = known(plan.SecondDetector, now.SecondDetector), known(plan.WebOrigins, now.WebOrigins)
	now.ReadImages, now.ReadFiles = known(plan.ReadImages, now.ReadImages), known(plan.ReadFiles, now.ReadFiles)
	now.DLP, now.UnreadFiles = kept(plan.DLP, now.DLP), kept(plan.UnreadFiles, now.UnreadFiles)
	return now
}

func known[T attr.Value](plan, now T) T {
	if plan.IsUnknown() {
		return now
	}
	return plan
}

type canonicalOrigin struct{}

func (canonicalOrigin) Description(context.Context) string {
	return "must be written the way a browser sends it"
}

func (v canonicalOrigin) MarkdownDescription(ctx context.Context) string { return v.Description(ctx) }

func (canonicalOrigin) ValidateString(_ context.Context, req validator.StringRequest, res *validator.StringResponse) {
	written, path, ok := origin(req.ConfigValue)
	if ok && strings.Trim(path, "/") == "" && written != req.ConfigValue.ValueString() {
		res.Diagnostics.AddAttributeError(req.Path, "The web origin is not written the way a browser sends it", "Write it as "+written+".")
	}
}

func origin(v types.String) (written, path string, ok bool) {
	u, err := url.Parse(strings.TrimSpace(v.ValueString()))
	if v.IsNull() || v.IsUnknown() || err != nil {
		return "", "", false
	}
	port := map[string]string{"https": ":443", "http": ":80"}[u.Scheme]
	return u.Scheme + "://" + strings.TrimSuffix(strings.ToLower(u.Host), port), u.EscapedPath(), u.Host != "" && port != ""
}
