package provider

import (
	"context"
	"net/textproto"
	"regexp"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"authzero.dev/terraform-provider-authzero/internal/api"
)

var (
	secretName  = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,127}$`)
	attachments = []string{"bearer", "header", "basic", "aws_v4"}
)

type vaultSecret struct{ connected }

func newVaultSecret() resource.Resource { return &vaultSecret{} }

type vaultSecretModel struct {
	Application  types.String `tfsdk:"application"`
	Collection   types.String `tfsdk:"collection"`
	Name         types.String `tfsdk:"name"`
	TenantID     types.String `tfsdk:"tenant_id"`
	Value        types.String `tfsdk:"value"`
	ValueVersion types.String `tfsdk:"value_version"`
	ExpiresAt    types.String `tfsdk:"expires_at"`
	Relay        *relayUse    `tfsdk:"relay"`
}

type relayUse struct {
	Server   types.String `tfsdk:"server"`
	Attach   types.String `tfsdk:"attach"`
	Header   types.String `tfsdk:"header"`
	Prefix   types.String `tfsdk:"prefix"`
	Username types.String `tfsdk:"username"`
	KeyID    types.String `tfsdk:"key_id"`
	Region   types.String `tfsdk:"region"`
	Service  types.String `tfsdk:"service"`
}

func (*vaultSecret) Metadata(_ context.Context, _ resource.MetadataRequest, res *resource.MetadataResponse) {
	res.TypeName = "authzero_vault_secret"
}

func (*vaultSecret) Schema(_ context.Context, _ resource.SchemaRequest, res *resource.SchemaResponse) {
	tenant := optionalText("The ID of the tenant that the secret belongs to. Without it, the secret belongs to the application. A change replaces the secret.")
	tenant.PlanModifiers = []planmodifier.String{stringplanmodifier.RequiresReplace()}
	expires := optionalText("When the value stops working, in UTC, such as `2027-01-31T00:00:00Z`. Services do not get it after that.")
	expires.Validators = []validator.String{canonicalTime{}}
	header := optionalText("The name of the header, such as `X-Api-Key`. Only with `header`.")
	header.Validators = append(header.Validators, canonicalHeader{})
	res.Schema = schema.Schema{
		MarkdownDescription: "A secret in the Vault that belongs to the application or to a tenant. Secrets of people are not in a file. " +
			"Terraform does not read the value back: if somebody replaces it in the console, the new value stays until `value_version` changes.",
		Attributes: map[string]schema.Attribute{
			"application": applicationAttribute(),
			"collection":  fixedName("The name of the collection. A change replaces the secret."),
			"name":        fixedName("The name of the secret, such as `github-token`: lowercase letters, digits, hyphens, dots and underscores. Names are not encrypted. A change replaces the secret."),
			"tenant_id":   tenant,
			"value": schema.StringAttribute{
				Optional: true, WriteOnly: true, Sensitive: true,
				MarkdownDescription: "The secret itself. Terraform does not store it, so it needs Terraform 1.11 or OpenTofu 1.11, or a later one. It is needed when the secret is created and whenever something about it changes, because AuthZero saves them together.",
				Validators:          []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"value_version": schema.StringAttribute{
				Required: true, MarkdownDescription: "Any text, such as `1`. Change it to send a new `value`, because Terraform cannot see that the value itself changed.",
				Validators: []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"expires_at": expires,
			"relay": schema.SingleNestedAttribute{
				Optional: true, MarkdownDescription: "Makes the secret for Relay only. No service can read it then, and Relay sends it to one server. Taking `relay` away replaces the secret.",
				PlanModifiers: []planmodifier.Object{objectplanmodifier.RequiresReplaceIf(takesRelayAway, "Taking relay away replaces the secret.", "Taking `relay` away replaces the secret.")},
				Attributes: map[string]schema.Attribute{
					"server": schema.StringAttribute{
						Required: true, MarkdownDescription: "The only server that gets the secret, such as `https://api.github.com`, without a path.",
						Validators: []validator.String{canonicalServer{}},
					},
					"attach": schema.StringAttribute{
						Optional: true, Computed: true, Default: stringdefault.StaticString(attachments[0]),
						MarkdownDescription: "How the secret is sent: `bearer` as a bearer token, `header` in a header of your choice, or `basic` as a password. With `aws_v4` it is not sent: Relay signs each request with it (AWS Signature Version 4). The default is `bearer`.",
						Validators:          []validator.String{stringvalidator.OneOf(attachments...)},
					},
					"header":   header,
					"prefix":   optionalText("A word before the secret, such as `Token`. Only with `header`."),
					"username": optionalText("The user name. Only with `basic`."),
					"key_id":   optionalText("The ID of the access key. The secret is the secret access key. Only with `aws_v4`."),
					"region":   optionalText("The region of the service, such as `eu-central-1`. Only with `aws_v4`."),
					"service":  optionalText("The name of the service in the signature, such as `s3`. Only with `aws_v4`."),
				},
			},
		},
	}
}

func takesRelayAway(_ context.Context, req planmodifier.ObjectRequest, res *objectplanmodifier.RequiresReplaceIfFuncResponse) {
	res.RequiresReplace = !req.StateValue.IsNull() && req.PlanValue.IsNull()
}

func (*vaultSecret) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, res *resource.ModifyPlanResponse) {
	creates, deletes := req.State.Raw.IsNull(), req.Plan.Raw.IsNull()
	var before, after types.Object
	if !creates && !deletes {
		res.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("relay"), &before)...)
		res.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("relay"), &after)...)
	}
	ending := ends(ctx, req, res, "collection", "name", "tenant_id") || (!before.IsNull() && after.IsNull())
	if ending {
		var name types.String
		res.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("name"), &name)...)
		res.Diagnostics.AddWarning("A secret is deleted for good", "Every version of "+name.ValueString()+" goes. Services and Relay routes that use it stop working until it is there again.")
	}
	if deletes || (!creates && req.Plan.Raw.Equal(req.State.Raw)) {
		return
	}
	var value, version, was types.String
	res.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("value"), &value)...)
	res.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("value_version"), &version)...)
	valueIsThere(value, &res.Diagnostics)
	if creates || ending {
		return
	}
	res.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("value_version"), &was)...)
	if version.Equal(was) {
		res.Diagnostics.AddWarning("The value of the file is sent again", "AuthZero saves the value together with expires_at and relay. If somebody replaced the value in the console, the value of the file takes its place.")
	}
}

func valueIsThere(value types.String, diags *diag.Diagnostics) {
	if value.IsNull() {
		diags.AddAttributeError(path.Root("value"), "The value is missing", "The secret is new or changes, so value has to be there, in the plan and when it is applied.")
	}
}

func (m vaultSecretModel) ref() api.SecretRef {
	return api.SecretRef{Collection: m.Collection.ValueString(), Name: m.Name.ValueString(), TenantID: m.TenantID.ValueString()}
}

func (m vaultSecretModel) with(value types.String) api.NewValue {
	in := api.NewValue{Value: value.ValueString(), ExpiresAt: m.ExpiresAt.ValueStringPointer()}
	if r := m.Relay; r != nil {
		in.Relay = &api.RelayUse{Server: r.Server.ValueString(), Attach: r.Attach.ValueString(), Header: r.Header.ValueString(), Prefix: r.Prefix.ValueString(), Username: r.Username.ValueString(), KeyID: r.KeyID.ValueString(), Region: r.Region.ValueString(), Service: r.Service.ValueString()}
	}
	return in
}

func (v *vaultSecret) Create(ctx context.Context, req resource.CreateRequest, res *resource.CreateResponse) {
	var plan vaultSecretModel
	var value types.String
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	res.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("value"), &value)...)
	if valueIsThere(value, &res.Diagnostics); res.Diagnostics.HasError() {
		return
	}
	_, err := v.client.CreateSecret(ctx, plan.Application.ValueString(), plan.ref(), plan.with(value))
	if api.HasCode(err, "version_mismatch") {
		res.Diagnostics.AddAttributeError(path.Root("name"), "The collection has this secret already", "To manage it here, import it with "+secretForm+".")
		return
	}
	if err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	res.Diagnostics.Append(res.State.Set(ctx, plan)...)
}

func (v *vaultSecret) Read(ctx context.Context, req resource.ReadRequest, res *resource.ReadResponse) {
	var state vaultSecretModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}
	now, found, err := v.client.Secret(ctx, state.Application.ValueString(), state.ref())
	switch {
	case err != nil:
		res.Diagnostics.AddError(failed, err.Error())
	case !found:
		res.State.RemoveResource(ctx)
	default:
		state.ExpiresAt, state.Relay = textOrNull(inUTC(now.ExpiresAt)), nil
		if r := now.Relay; r != nil {
			state.Relay = &relayUse{Server: types.StringValue(r.Server), Attach: types.StringValue(r.Attach), Header: textOrNull(r.Header), Prefix: textOrNull(r.Prefix), Username: textOrNull(r.Username), KeyID: textOrNull(r.KeyID), Region: textOrNull(r.Region), Service: textOrNull(r.Service)}
		}
		res.Diagnostics.Append(res.State.Set(ctx, state)...)
	}
}

func (v *vaultSecret) Update(ctx context.Context, req resource.UpdateRequest, res *resource.UpdateResponse) {
	var plan vaultSecretModel
	var value types.String
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	res.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("value"), &value)...)
	if valueIsThere(value, &res.Diagnostics); res.Diagnostics.HasError() {
		return
	}
	if _, err := v.client.ReplaceSecret(ctx, plan.Application.ValueString(), plan.ref(), plan.with(value)); err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	res.Diagnostics.Append(res.State.Set(ctx, plan)...)
}

func (v *vaultSecret) Delete(ctx context.Context, req resource.DeleteRequest, res *resource.DeleteResponse) {
	var state vaultSecretModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}
	if err := v.client.DeleteSecret(ctx, state.Application.ValueString(), state.ref()); err != nil {
		res.Diagnostics.AddError(failed, err.Error())
	}
}

const secretForm = "APPLICATION/COLLECTION/NAME, or APPLICATION/COLLECTION/NAME/TENANT_ID"

func (*vaultSecret) ImportState(ctx context.Context, req resource.ImportStateRequest, res *resource.ImportStateResponse) {
	id := req.ID
	if parts := strings.Split(id, "/"); len(parts) == 4 && uuid.MatchString(parts[3]) {
		id = strings.Join(parts[:3], "/")
		res.Diagnostics.Append(res.State.SetAttribute(ctx, path.Root("tenant_id"), parts[3])...)
	}
	importPair(ctx, part{"collection", collectionName}, part{"name", secretName}, secretForm, resource.ImportStateRequest{ID: id}, res)
}

type canonicalTime struct{}

func (canonicalTime) Description(context.Context) string { return "must be a time in UTC" }

func (v canonicalTime) MarkdownDescription(ctx context.Context) string { return v.Description(ctx) }

func (canonicalTime) ValidateString(_ context.Context, req validator.StringRequest, res *validator.StringResponse) {
	given := req.ConfigValue.ValueString()
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	switch written := inUTC(given); written {
	case given:
	case "":
		res.Diagnostics.AddAttributeError(req.Path, "This is not a time", "Write it like 2027-01-31T00:00:00Z.")
	default:
		res.Diagnostics.AddAttributeError(req.Path, "The time is not in UTC", "Write it as "+written+".")
	}
}

func inUTC(text string) string {
	at, err := time.Parse(time.RFC3339Nano, text)
	if err != nil {
		return ""
	}
	return at.UTC().Format(time.RFC3339Nano)
}

type canonicalHeader struct{}

func (canonicalHeader) Description(context.Context) string {
	return "must be written the way AuthZero keeps it"
}

func (v canonicalHeader) MarkdownDescription(ctx context.Context) string { return v.Description(ctx) }

func (canonicalHeader) ValidateString(_ context.Context, req validator.StringRequest, res *validator.StringResponse) {
	given := req.ConfigValue.ValueString()
	if written := textproto.CanonicalMIMEHeaderKey(given); written != given {
		res.Diagnostics.AddAttributeError(req.Path, "The header is not written the way AuthZero keeps it", "Write it as "+written+".")
	}
}

type canonicalServer struct{}

func (canonicalServer) Description(context.Context) string {
	return "must be written the way AuthZero keeps it"
}

func (v canonicalServer) MarkdownDescription(ctx context.Context) string { return v.Description(ctx) }

func (canonicalServer) ValidateString(_ context.Context, req validator.StringRequest, res *validator.StringResponse) {
	written, below, ok := origin(req.ConfigValue)
	if written += strings.TrimSuffix(below, "/"); ok && written != req.ConfigValue.ValueString() {
		res.Diagnostics.AddAttributeError(req.Path, "The address is not written the way AuthZero keeps it", "Write it as "+written+".")
	}
}
