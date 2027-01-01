package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"authzero.dev/terraform-provider-authzero/internal/api"
)

type proof struct {
	owner       string
	found       bool
	verified    bool
	recordName  string
	recordValue string
}

type subject struct{ application, owner, domain string }

type verification struct {
	connected
	name   string
	owner  string
	schema schema.Schema
	look   func(ctx context.Context, c *api.Caller, s subject) (proof, error)
	verify func(ctx context.Context, c *api.Caller, s subject) error
}

func newDomainVerification() resource.Resource {
	return &verification{
		name: "authzero_domain_verification",
		schema: schema.Schema{
			MarkdownDescription: "The proof that a domain of the application is yours. AuthZero looks for the TXT record once in each `apply`, and never waits for it. Removing this resource changes nothing in AuthZero.",
			Attributes: map[string]schema.Attribute{
				"application": applicationAttribute(),
				"domain":      fixedDomain("The domain, best as a reference to `authzero_domain`. Let this resource depend on the TXT record."),
			},
		},
		look: func(ctx context.Context, c *api.Caller, s subject) (proof, error) {
			d, found, err := c.Domain(ctx, s.application, s.domain)
			return proof{"The application " + s.application, found, d.State == api.DomainVerified, d.RecordName, d.RecordValue}, err
		},
		verify: func(ctx context.Context, c *api.Caller, s subject) error {
			return c.VerifyDomain(ctx, s.application, s.domain)
		},
	}
}

func newSSODomainVerification() resource.Resource {
	return &verification{
		name:  "authzero_sso_domain_verification",
		owner: "connection_id",
		schema: schema.Schema{
			MarkdownDescription: "The proof that an email domain belongs to the company of a single sign-on connection. AuthZero looks for the TXT record once in each `apply`, and never waits for it. Removing this resource changes nothing in AuthZero. A development application does not need it.",
			Attributes: map[string]schema.Attribute{
				"application":   applicationAttribute(),
				"connection_id": fixedName("The ID of the connection, best as a reference to `authzero_sso_connection`."),
				"domain":        fixedDomain("One of the domains of the connection. Let this resource depend on its TXT record."),
			},
		},
		look: func(ctx context.Context, c *api.Caller, s subject) (proof, error) {
			one, _, err := c.Connection(ctx, s.application, s.owner)
			d, found := one.Domain(s.domain)
			return proof{"The connection " + s.owner, found, d.State == api.DomainVerified, d.RecordName, d.RecordValue}, err
		},
		verify: func(ctx context.Context, c *api.Caller, s subject) error {
			return c.VerifyConnectionDomain(ctx, s.application, s.owner, s.domain)
		},
	}
}

func newTenantDomainVerification() resource.Resource {
	return &verification{
		name:  "authzero_tenant_domain_verification",
		owner: "tenant_id",
		schema: schema.Schema{
			MarkdownDescription: "The proof that an email domain belongs to a tenant. AuthZero looks for the TXT record once in each `apply`, and never waits for it. Removing this resource changes nothing in AuthZero. A development application does not need it.",
			Attributes: map[string]schema.Attribute{
				"application": applicationAttribute(),
				"tenant_id":   fixedName("The ID of the tenant, best as a reference to `authzero_tenant`."),
				"domain":      fixedDomain("The domain, best as a reference to `authzero_tenant_domain`. Let this resource depend on the TXT record."),
			},
		},
		look: func(ctx context.Context, c *api.Caller, s subject) (proof, error) {
			d, found, err := c.TenantDomain(ctx, s.application, s.owner, s.domain)
			return proof{"The tenant " + s.owner, found, d.State == api.DomainVerified, d.RecordName, d.RecordValue}, err
		},
		verify: func(ctx context.Context, c *api.Caller, s subject) error {
			return c.VerifyTenantDomain(ctx, s.application, s.owner, s.domain)
		},
	}
}

func (v *verification) Metadata(_ context.Context, _ resource.MetadataRequest, res *resource.MetadataResponse) {
	res.TypeName = v.name
}

func (v *verification) Schema(_ context.Context, _ resource.SchemaRequest, res *resource.SchemaResponse) {
	res.Schema = v.schema
}

func (v *verification) subject(ctx context.Context, get func(ctx context.Context, at path.Path, target any) diag.Diagnostics, diags *diag.Diagnostics) subject {
	var application, owner, domain types.String
	diags.Append(get(ctx, path.Root("application"), &application)...)
	diags.Append(get(ctx, path.Root("domain"), &domain)...)
	if v.owner != "" {
		diags.Append(get(ctx, path.Root(v.owner), &owner)...)
	}
	return subject{application.ValueString(), owner.ValueString(), domain.ValueString()}
}

func (v *verification) Create(ctx context.Context, req resource.CreateRequest, res *resource.CreateResponse) {
	s := v.subject(ctx, req.Plan.GetAttribute, &res.Diagnostics)
	if res.Diagnostics.HasError() {
		return
	}
	now, err := v.look(ctx, v.client, s)
	if err == nil && !now.found {
		res.Diagnostics.AddAttributeError(path.Root("domain"), "There is no such domain", fmt.Sprintf("%s does not have the domain %s.", now.owner, s.domain))
		return
	}
	if err == nil && !now.verified {
		err = v.verify(ctx, v.client, s)
	}
	if api.HasCode(err, "domain_not_verified") {
		res.Diagnostics.AddAttributeError(path.Root("domain"), "The TXT record is not there yet",
			fmt.Sprintf("Create the TXT record %s with the value %s, and apply again. A new record can take a while to appear.", now.recordName, now.recordValue))
		return
	}
	if err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	res.State.Raw = req.Plan.Raw
}

func (v *verification) Read(ctx context.Context, req resource.ReadRequest, res *resource.ReadResponse) {
	s := v.subject(ctx, req.State.GetAttribute, &res.Diagnostics)
	if res.Diagnostics.HasError() {
		return
	}
	now, err := v.look(ctx, v.client, s)
	switch {
	case err != nil:
		res.Diagnostics.AddError(failed, err.Error())
	case !now.found || !now.verified:
		res.State.RemoveResource(ctx)
	}
}

func (*verification) Update(context.Context, resource.UpdateRequest, *resource.UpdateResponse) {}

func (*verification) Delete(context.Context, resource.DeleteRequest, *resource.DeleteResponse) {}
