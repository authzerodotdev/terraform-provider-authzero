package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"authzero.dev/terraform-provider-authzero/internal/api"
)

const tenantDomainForm = "APPLICATION/TENANT_ID/DOMAIN"

type tenantDomain struct{ connected }

func newTenantDomain() resource.Resource { return &tenantDomain{} }

type tenantDomainModel struct {
	Application types.String `tfsdk:"application"`
	TenantID    types.String `tfsdk:"tenant_id"`
	Domain      types.String `tfsdk:"domain"`
	RecordName  types.String `tfsdk:"record_name"`
	RecordValue types.String `tfsdk:"record_value"`
	State       types.String `tfsdk:"state"`
}

func (*tenantDomain) Metadata(_ context.Context, _ resource.MetadataRequest, res *resource.MetadataResponse) {
	res.TypeName = "authzero_tenant_domain"
}

func (*tenantDomain) Schema(_ context.Context, _ resource.SchemaRequest, res *resource.SchemaResponse) {
	res.Schema = schema.Schema{
		MarkdownDescription: "An email domain of a tenant. By itself it changes nothing for anybody. The tenant publishes the TXT record from the outputs, `authzero_tenant_domain_verification` proves it, and `authzero_tenant_domain_policy` says what it does.",
		Attributes: map[string]schema.Attribute{
			"application":  applicationAttribute(),
			"tenant_id":    fixedName("The ID of the tenant, best as a reference to `authzero_tenant`."),
			"domain":       fixedDomain("The domain of the email addresses, such as `example.com`. Services where anybody can get an address are refused. A change replaces the domain. People stay members."),
			"record_name":  givenOut("The name of the TXT record that proves the domain."),
			"record_value": givenOut("The value of that TXT record."),
			"state":        givenOut("`pending_verification`, `verified`, or `lapsed` after the TXT record was missing for a week. A lapsed domain does nothing until the record is back."),
		},
	}
}

func (d *tenantDomain) Create(ctx context.Context, req resource.CreateRequest, res *resource.CreateResponse) {
	var plan tenantDomainModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if res.Diagnostics.HasError() {
		return
	}
	made, err := d.client.AddTenantDomain(ctx, plan.Application.ValueString(), plan.TenantID.ValueString(), plan.Domain.ValueString())
	if api.HasCode(err, "domain_exists") {
		res.Diagnostics.AddAttributeError(path.Root("domain"), "The tenant has this domain already", "To manage it here, import it with "+tenantDomainForm+".")
		return
	}
	if err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	res.Diagnostics.Append(res.State.Set(ctx, plan.with(made))...)
}

func (d *tenantDomain) Read(ctx context.Context, req resource.ReadRequest, res *resource.ReadResponse) {
	var state tenantDomainModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}
	now, found, err := d.client.TenantDomain(ctx, state.Application.ValueString(), state.TenantID.ValueString(), state.Domain.ValueString())
	switch {
	case err != nil:
		res.Diagnostics.AddError(failed, err.Error())
	case !found:
		res.State.RemoveResource(ctx)
	default:
		res.Diagnostics.Append(res.State.Set(ctx, state.with(now))...)
	}
}

func (*tenantDomain) Update(context.Context, resource.UpdateRequest, *resource.UpdateResponse) {
}

func (d *tenantDomain) Delete(ctx context.Context, req resource.DeleteRequest, res *resource.DeleteResponse) {
	var state tenantDomainModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}
	if err := d.client.RemoveTenantDomain(ctx, state.Application.ValueString(), state.TenantID.ValueString(), state.Domain.ValueString()); err != nil {
		res.Diagnostics.AddError(failed, err.Error())
	}
}

func (*tenantDomain) ImportState(ctx context.Context, req resource.ImportStateRequest, res *resource.ImportStateResponse) {
	importPair(ctx, part{"tenant_id", uuid}, part{"domain", hostName}, tenantDomainForm, req, res)
}

func (m tenantDomainModel) with(d api.TenantDomain) tenantDomainModel {
	m.Domain, m.State = types.StringValue(d.Domain), types.StringValue(d.State)
	m.RecordName, m.RecordValue = types.StringValue(d.RecordName), types.StringValue(d.RecordValue)
	return m
}
