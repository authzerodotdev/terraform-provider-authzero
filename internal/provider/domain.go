package provider

import (
	"context"
	"regexp"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"authzero.dev/terraform-provider-authzero/internal/api"
)

var hostName = regexp.MustCompile(`^[a-z0-9-]+(\.[a-z0-9-]+)+$`)

type domain struct{ connected }

func newDomain() resource.Resource { return &domain{} }

type domainModel struct {
	Application types.String `tfsdk:"application"`
	Domain      types.String `tfsdk:"domain"`
	RecordName  types.String `tfsdk:"record_name"`
	RecordValue types.String `tfsdk:"record_value"`
	Target      types.String `tfsdk:"target"`
	State       types.String `tfsdk:"state"`
}

func (*domain) Metadata(_ context.Context, _ resource.MetadataRequest, res *resource.MetadataResponse) {
	res.TypeName = "authzero_domain"
}

func fixedDomain(description string) schema.StringAttribute {
	a := fixedName(description)
	a.Validators = []validator.String{canonicalDomain{}}
	return a
}

func (*domain) Schema(_ context.Context, _ resource.SchemaRequest, res *resource.SchemaResponse) {
	res.Schema = schema.Schema{
		MarkdownDescription: "A domain of your own for an application. Create the two DNS records from its outputs, prove it with `authzero_domain_verification`, and use it with `authzero_application_address`. The service client needs the role `application_owner`.",
		Attributes: map[string]schema.Attribute{
			"application":  applicationAttribute(),
			"domain":       fixedDomain("The host name, such as `auth.example.com`. A change replaces the domain."),
			"record_name":  givenOut("The name of the TXT record that proves the domain."),
			"record_value": givenOut("The value of that TXT record."),
			"target":       givenOut("Point the domain here with a CNAME record."),
			"state":        givenOut("`pending_verification`, `verified`, or `suspended` after the TXT record was missing for a week."),
		},
	}
}

func (d *domain) Create(ctx context.Context, req resource.CreateRequest, res *resource.CreateResponse) {
	var plan domainModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if res.Diagnostics.HasError() {
		return
	}
	made, err := d.client.AddDomain(ctx, plan.Application.ValueString(), plan.Domain.ValueString())
	if api.HasCode(err, "domain_exists") {
		res.Diagnostics.AddAttributeError(path.Root("domain"), "The application has this domain already", "To manage it here, import it with APPLICATION/DOMAIN.")
		return
	}
	if err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	res.Diagnostics.Append(res.State.Set(ctx, domainState(plan.Application, made))...)
}

func (d *domain) Read(ctx context.Context, req resource.ReadRequest, res *resource.ReadResponse) {
	var state domainModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}
	now, found, err := d.client.Domain(ctx, state.Application.ValueString(), state.Domain.ValueString())
	switch {
	case err != nil:
		res.Diagnostics.AddError(failed, err.Error())
	case !found:
		res.State.RemoveResource(ctx)
	default:
		res.Diagnostics.Append(res.State.Set(ctx, domainState(state.Application, now))...)
	}
}

func (*domain) Update(context.Context, resource.UpdateRequest, *resource.UpdateResponse) {}

func (d *domain) Delete(ctx context.Context, req resource.DeleteRequest, res *resource.DeleteResponse) {
	var state domainModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}
	err := d.client.RemoveDomain(ctx, state.Application.ValueString(), state.Domain.ValueString())
	if api.HasCode(err, "domain_in_use") {
		res.Diagnostics.AddAttributeError(path.Root("domain"), "The domain is still in use",
			state.Domain.ValueString()+" is the address of the application, or was in the last 30 days, and tokens from there are still renewed. Move the application to another address, wait 30 days, and remove the domain then.")
		return
	}
	if err != nil {
		res.Diagnostics.AddError(failed, err.Error())
	}
}

func (*domain) ImportState(ctx context.Context, req resource.ImportStateRequest, res *resource.ImportStateResponse) {
	importInto(ctx, "domain", "APPLICATION/DOMAIN", hostName, req, res)
}

func domainState(application types.String, d api.Domain) domainModel {
	return domainModel{
		Application: application, Domain: types.StringValue(d.Domain), RecordName: types.StringValue(d.RecordName), RecordValue: types.StringValue(d.RecordValue),
		Target: types.StringValue(d.Target), State: types.StringValue(d.State),
	}
}

type canonicalDomain struct{}

func (canonicalDomain) Description(context.Context) string {
	return "must be written with small letters and without a dot at the end"
}

func (v canonicalDomain) MarkdownDescription(ctx context.Context) string { return v.Description(ctx) }

func (canonicalDomain) ValidateString(_ context.Context, req validator.StringRequest, res *validator.StringResponse) {
	given := req.ConfigValue.ValueString()
	if written := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(given), ".")); written != given {
		res.Diagnostics.AddAttributeError(req.Path, "The domain is not written the way AuthZero keeps it", "Write it as "+written+".")
	}
}
