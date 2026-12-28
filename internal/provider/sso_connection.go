package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"authzero.dev/terraform-provider-authzero/internal/api"
)

const (
	openID = "oidc"
	saml   = "saml"
)

var recordTypes = map[string]attr.Type{"record_name": types.StringType, "record_value": types.StringType}

type ssoConnection struct{ connected }

func newSSOConnection() resource.Resource { return &ssoConnection{} }

type ssoConnectionModel struct {
	Tenant            types.String `tfsdk:"tenant"`
	ID                types.String `tfsdk:"id"`
	Name              types.String `tfsdk:"name"`
	Protocol          types.String `tfsdk:"protocol"`
	Issuer            issuer       `tfsdk:"issuer"`
	ClientID          types.String `tfsdk:"client_id"`
	ClientSecret      types.String `tfsdk:"client_secret"`
	SecretVersion     types.String `tfsdk:"client_secret_version"`
	MetadataURL       types.String `tfsdk:"metadata_url"`
	Metadata          types.String `tfsdk:"metadata"`
	OrganizationID    types.String `tfsdk:"organization_id"`
	Domains           types.Set    `tfsdk:"domains"`
	Required          types.Bool   `tfsdk:"required"`
	CreateUsers       types.Bool   `tfsdk:"create_users"`
	AcceptsAssertions types.Bool   `tfsdk:"accepts_assertions"`
	RedirectURI       types.String `tfsdk:"redirect_uri"`
	EntityID          types.String `tfsdk:"entity_id"`
	DomainRecords     types.Map    `tfsdk:"domain_records"`
	State             types.String `tfsdk:"state"`
}

func (*ssoConnection) Metadata(_ context.Context, _ resource.MetadataRequest, res *resource.MetadataResponse) {
	res.TypeName = "authzero_sso_connection"
}

func flag(standard bool, description string) schema.BoolAttribute {
	return schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(standard), MarkdownDescription: description}
}

func (*ssoConnection) Schema(_ context.Context, _ resource.SchemaRequest, res *resource.SchemaResponse) {
	domains := listAttribute("The email domains of the company, such as `example.com`. A domain belongs to one connection. Each one has to be proven with the record in `domain_records`, except in a development tenant.")
	domains.Validators = []validator.Set{setvalidator.ValueStringsAre(canonicalDomain{})}
	clientID := optionalText("The client ID that the provider gave out. OpenID Connect only. After a change AuthZero matches people by their address again.")
	clientID.Validators = append(clientID.Validators, stringvalidator.RegexMatches(trimmed, "must have no spaces around it"))
	res.Schema = schema.Schema{
		MarkdownDescription: "A connection through which the people of a company sign in with the provider of that company, with OpenID Connect or SAML. " +
			"User sync is turned on in the console, because its token is shown only once and Terraform would keep it in its state.",
		Attributes: map[string]schema.Attribute{
			"tenant": tenantAttribute(),
			"id":     givenOut("The ID that AuthZero chose."),
			"name": schema.StringAttribute{
				Required: true, MarkdownDescription: "The name that people see on the sign-in page.",
				Validators: []validator.String{stringvalidator.UTF8LengthBetween(1, 60), stringvalidator.RegexMatches(trimmed, "must have no spaces around it")},
			},
			"protocol": schema.StringAttribute{
				Optional: true, Computed: true, Default: stringdefault.StaticString(openID),
				MarkdownDescription: "`oidc` for OpenID Connect or `saml` for SAML 2.0. The default is `oidc`. A change replaces the connection.",
				Validators:          []validator.String{stringvalidator.OneOf(openID, saml)},
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"issuer": schema.StringAttribute{
				CustomType: issuerType{}, Optional: true, Computed: true,
				MarkdownDescription: "The address of the provider. OpenID Connect only, and needed there. With SAML it is an output: the entity ID in the metadata of the provider. After a change AuthZero matches people by their address again.",
			},
			"client_id": clientID,
			"client_secret": schema.StringAttribute{
				Optional: true, WriteOnly: true, Sensitive: true,
				MarkdownDescription: "The client secret that the provider gave out. OpenID Connect only. Terraform does not store it, so it needs Terraform 1.11 or OpenTofu 1.11, or a later one. It is sent when `client_secret_version`, `issuer` or `client_id` changes.",
				Validators:          []validator.String{stringvalidator.LengthAtLeast(1), stringvalidator.AlsoRequires(path.MatchRoot("client_secret_version"))},
			},
			"client_secret_version": optionalText("Any text, such as `1`. Change it to send a new `client_secret`, because Terraform cannot see that the secret itself changed."),
			"metadata_url":          optionalText("The address of the metadata of the provider. SAML only. AuthZero reads new certificates from there."),
			"metadata":              optionalText("The metadata of the provider as XML, if it has no address. SAML only."),
			"organization_id":       optionalText("The ID of the organization that people join when they sign in for the first time."),
			"domains":               domains,
			"required":              flag(false, "Whether people with an address in a proven domain can sign in only through this connection. The default is `false`."),
			"create_users":          flag(true, "Whether a person who is new becomes a user at the first sign-in. The default is `true`."),
			"accepts_assertions":    flag(false, "Whether applications get access tokens for people of this provider with an identity assertion that it signed (ID-JAG). OpenID Connect only. The default is `false`."),
			"redirect_uri":          givenOut("Register this address at the provider. SAML calls it assertion consumer service."),
			"entity_id":             givenOut("The entity ID of AuthZero for the provider, and the address of its metadata. SAML only."),
			"domain_records": schema.MapNestedAttribute{
				Computed: true, MarkdownDescription: "For each domain the TXT record that proves it. Its keys are known in the plan, so `for_each` can create the records.",
				NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
					"record_name":  schema.StringAttribute{Computed: true, MarkdownDescription: "The name of the TXT record."},
					"record_value": schema.StringAttribute{Computed: true, MarkdownDescription: "The value of the TXT record."},
				}},
			},
			"state": schema.StringAttribute{Computed: true, MarkdownDescription: "`active`, `incomplete` while a proven domain or something of the provider is missing, or `paused`. Connections are paused in the console, and Terraform leaves that as it is."},
		},
	}
}

func (*ssoConnection) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, res *resource.ValidateConfigResponse) {
	var c ssoConnectionModel
	res.Diagnostics.Append(req.Config.Get(ctx, &c)...)
	if res.Diagnostics.HasError() || c.Protocol.IsUnknown() {
		return
	}
	ofOpenID := map[string]attr.Value{"issuer": c.Issuer, "client_id": c.ClientID, "client_secret": c.ClientSecret, "client_secret_version": c.SecretVersion}
	ofSAML := map[string]attr.Value{"metadata_url": c.MetadataURL, "metadata": c.Metadata}
	foreign, other := ofSAML, "SAML"
	if c.Protocol.ValueString() == saml {
		foreign, other = ofOpenID, "OpenID Connect"
		if c.AcceptsAssertions.ValueBool() {
			foreign["accepts_assertions"] = c.AcceptsAssertions
		}
	} else if c.Issuer.IsNull() {
		res.Diagnostics.AddAttributeError(path.Root("issuer"), "The issuer is missing", "A connection with OpenID Connect needs the issuer, the address of the provider.")
	}
	for name, v := range foreign {
		if !v.IsNull() {
			res.Diagnostics.AddAttributeError(path.Root(name), "This belongs to the other protocol", name+" belongs to connections with "+other+".")
		}
	}
	if !c.MetadataURL.IsNull() && !c.Metadata.IsNull() {
		res.Diagnostics.AddAttributeError(path.Root("metadata"), "The metadata is there twice", "Use metadata_url or metadata, not both.")
	}
}

func (*ssoConnection) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, res *resource.ModifyPlanResponse) {
	var state, plan ssoConnectionModel
	if !req.State.Raw.IsNull() {
		res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	}
	if ends(ctx, req, res, "protocol") {
		res.Diagnostics.AddWarning("A connection is deleted for good", "People of "+state.Name.ValueString()+" sign in with a code by email from then on. The user sync of the connection ends too. The people themselves stay.")
	}
	if req.Plan.Raw.IsNull() {
		return
	}
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if res.Diagnostics.HasError() {
		return
	}
	var secret types.String
	res.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("client_secret"), &secret)...)
	if needsSecret(plan.SecretVersion, state.SecretVersion, secret, &res.Diagnostics); res.Diagnostics.HasError() {
		return
	}
	plan.DomainRecords = plannedRecords(plan.Domains, state.DomainRecords)
	if !req.State.Raw.IsNull() && plan.Protocol.Equal(state.Protocol) {
		plan.follow(state, &res.Diagnostics)
	}
	res.Diagnostics.Append(res.Plan.Set(ctx, plan)...)
	if !req.State.Raw.IsNull() {
		nothingNew(ctx, resource.ModifyPlanRequest{Plan: res.Plan, State: req.State}, res)
	}
}

func (m *ssoConnectionModel) follow(before ssoConnectionModel, diags *diag.Diagnostics) {
	sameMetadata := m.MetadataURL.Equal(before.MetadataURL) && m.Metadata.Equal(before.Metadata)
	if m.Protocol.ValueString() == saml {
		if sameMetadata {
			m.Issuer = before.Issuer
		}
		switch {
		case sameMetadata || before.Issuer.IsNull():
		case m.MetadataURL.IsNull() && m.Metadata.IsNull():
			diags.AddAttributeError(path.Root("metadata"), "The metadata cannot be taken away", "A connection keeps the metadata that it has. Give it other metadata, or pause it in the console.")
		default:
			diags.AddWarning("The metadata changes", "If it is another provider, AuthZero forgets which account at the provider belongs to which user of "+before.Name.ValueString()+". People are then matched by their address at the next sign-in.")
		}
		return
	}
	if m.Issuer.same(before.Issuer) {
		m.Issuer = before.Issuer
	}
	if !m.Issuer.Equal(before.Issuer) || (!before.ClientID.IsNull() && !m.ClientID.Equal(before.ClientID)) {
		diags.AddWarning("The accounts at the provider are forgotten", "AuthZero no longer knows which account at the provider belongs to which user of "+before.Name.ValueString()+". People are matched by their address at the next sign-in.")
	}
}

func needsSecret(version, before, secret types.String, diags *diag.Diagnostics) {
	if !version.IsNull() && !version.Equal(before) && secret.IsNull() {
		diags.AddAttributeError(path.Root("client_secret"), "The client secret is missing", "client_secret_version changes, so client_secret has to be there, in the plan and when it is applied. Without it the connection would lose the secret that it has.")
	}
}

func plannedRecords(domains types.Set, before types.Map) types.Map {
	kind := types.ObjectType{AttrTypes: recordTypes}
	if domains.IsUnknown() {
		return types.MapUnknown(kind)
	}
	records := map[string]attr.Value{}
	for _, v := range domains.Elements() {
		name, ok := v.(types.String)
		if !ok || name.IsUnknown() {
			return types.MapUnknown(kind)
		}
		known, ok := before.Elements()[name.ValueString()]
		if !ok {
			known = types.ObjectUnknown(recordTypes)
		}
		records[name.ValueString()] = known
	}
	return types.MapValueMust(kind, records)
}

func (s *ssoConnection) Create(ctx context.Context, req resource.CreateRequest, res *resource.CreateResponse) {
	var config, plan ssoConnectionModel
	res.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	needsSecret(plan.SecretVersion, types.StringNull(), config.ClientSecret, &res.Diagnostics)
	domains := listOf(ctx, plan.Domains, &res.Diagnostics)
	in := api.ConnectionChanges{
		Name: plan.Name.ValueStringPointer(), Protocol: plan.Protocol.ValueStringPointer(), ClientID: plan.ClientID.ValueStringPointer(), ClientSecret: config.ClientSecret.ValueStringPointer(),
		MetadataURL: plan.MetadataURL.ValueStringPointer(), Metadata: plan.Metadata.ValueStringPointer(), OrganizationID: plan.OrganizationID.ValueStringPointer(), Domains: &domains,
		Required: plan.Required.ValueBoolPointer(), CreateUsers: plan.CreateUsers.ValueBoolPointer(), AcceptsAssertions: plan.AcceptsAssertions.ValueBoolPointer(),
	}
	if !plan.Issuer.IsUnknown() {
		in.Issuer = plan.Issuer.ValueStringPointer()
	}
	if res.Diagnostics.HasError() {
		return
	}
	made, err := s.client.CreateConnection(ctx, plan.Tenant.ValueString(), in)
	if err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	res.Diagnostics.Append(res.State.Set(ctx, plan.now(made))...)
}

func (s *ssoConnection) Read(ctx context.Context, req resource.ReadRequest, res *resource.ReadResponse) {
	var state ssoConnectionModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}
	now, found, err := s.client.Connection(ctx, state.Tenant.ValueString(), state.ID.ValueString())
	switch {
	case err != nil:
		res.Diagnostics.AddError(failed, err.Error())
	case !found:
		res.State.RemoveResource(ctx)
	default:
		if !now.HasClientSecret {
			state.SecretVersion = types.StringNull()
		}
		if now.MetadataURL != "" {
			state.Metadata = types.StringNull()
		}
		res.Diagnostics.Append(res.State.Set(ctx, state.now(now))...)
	}
}

func (s *ssoConnection) Update(ctx context.Context, req resource.UpdateRequest, res *resource.UpdateResponse) {
	var config, state, plan ssoConnectionModel
	res.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	needsSecret(plan.SecretVersion, state.SecretVersion, config.ClientSecret, &res.Diagnostics)
	in := api.ConnectionChanges{
		Name: changedText(state.Name, plan.Name), ClientID: changedOrCleared(state.ClientID, plan.ClientID), OrganizationID: changedOrCleared(state.OrganizationID, plan.OrganizationID),
		MetadataURL: changedText(state.MetadataURL, plan.MetadataURL), Metadata: changedText(state.Metadata, plan.Metadata), Domains: changedList(ctx, state.Domains, plan.Domains, &res.Diagnostics),
		Required: changedFlag(state.Required, plan.Required), CreateUsers: changedFlag(state.CreateUsers, plan.CreateUsers), AcceptsAssertions: changedFlag(state.AcceptsAssertions, plan.AcceptsAssertions),
	}
	if plan.Protocol.ValueString() == openID {
		in.Issuer = changedText(state.Issuer.StringValue, plan.Issuer.StringValue)
	}
	secret, versioned := config.ClientSecret.ValueString(), !plan.SecretVersion.Equal(state.SecretVersion)
	if versioned || (secret != "" && (in.Issuer != nil || in.ClientID != nil)) {
		in.ClientSecret = &secret
	}
	if res.Diagnostics.HasError() {
		return
	}
	now, err := s.client.ChangeConnection(ctx, plan.Tenant.ValueString(), plan.ID.ValueString(), in)
	if err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	after := plan.now(now)
	after.RedirectURI, after.EntityID = known(plan.RedirectURI, after.RedirectURI), known(plan.EntityID, after.EntityID)
	res.Diagnostics.Append(res.State.Set(ctx, after)...)
}

func (s *ssoConnection) Delete(ctx context.Context, req resource.DeleteRequest, res *resource.DeleteResponse) {
	var state ssoConnectionModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}
	if err := s.client.DeleteConnection(ctx, state.Tenant.ValueString(), state.ID.ValueString()); err != nil {
		res.Diagnostics.AddError(failed, err.Error())
	}
}

func (*ssoConnection) ImportState(ctx context.Context, req resource.ImportStateRequest, res *resource.ImportStateResponse) {
	importInto(ctx, "id", "TENANT/ID", uuid, req, res)
}

func (m ssoConnectionModel) now(c api.Connection) ssoConnectionModel {
	domains, records := make([]string, len(c.Domains)), map[string]attr.Value{}
	for i, d := range c.Domains {
		domains[i] = d.Domain
		records[d.Domain] = types.ObjectValueMust(recordTypes, map[string]attr.Value{"record_name": types.StringValue(d.RecordName), "record_value": types.StringValue(d.RecordValue)})
	}
	return ssoConnectionModel{
		Tenant: m.Tenant, ID: types.StringValue(c.ID), Name: types.StringValue(c.Name), Protocol: types.StringValue(c.Protocol), Issuer: issuer{textOrNull(c.Issuer)},
		ClientID: textOrNull(c.ClientID), SecretVersion: m.SecretVersion, MetadataURL: textOrNull(c.MetadataURL), Metadata: m.Metadata, OrganizationID: textOrNull(c.OrganizationID),
		Domains: setOf(domains), Required: types.BoolValue(c.Required), CreateUsers: types.BoolValue(c.CreateUsers), AcceptsAssertions: types.BoolValue(c.AcceptsAssertions),
		RedirectURI: types.StringValue(c.RedirectURI), EntityID: textOrNull(c.EntityID), DomainRecords: types.MapValueMust(types.ObjectType{AttrTypes: recordTypes}, records), State: types.StringValue(c.State),
	}
}
