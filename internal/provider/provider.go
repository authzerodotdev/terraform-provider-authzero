package provider

import (
	"cmp"
	"context"
	"crypto/tls"
	"crypto/x509"
	"net/http"
	"os"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"authzero.dev/terraform-provider-authzero/internal/api"
)

const (
	envURL      = "AUTHZERO_URL"
	envClientID = "AUTHZERO_CLIENT_ID"
	envKey      = "AUTHZERO_PRIVATE_KEY"
)

type Options struct {
	Transport http.RoundTripper
	Getenv    func(string) string
}

type authzero struct {
	version string
	options Options
}

func New(version string, o Options) func() provider.Provider {
	if o.Getenv == nil {
		o.Getenv = os.Getenv
	}
	return func() provider.Provider { return &authzero{version, o} }
}

type settings struct {
	URL      types.String `tfsdk:"url"`
	ClientID types.String `tfsdk:"client_id"`
	KeyFile  types.String `tfsdk:"private_key_file"`
	CAFile   types.String `tfsdk:"ca_certificate_file"`
}

func (p *authzero) Metadata(_ context.Context, _ provider.MetadataRequest, res *provider.MetadataResponse) {
	res.TypeName, res.Version = "authzero", p.version
}

func (p *authzero) Schema(_ context.Context, _ provider.SchemaRequest, res *provider.SchemaResponse) {
	res.Schema = schema.Schema{
		MarkdownDescription: "Describes an application of AuthZero in files. The provider signs in as a service client of your organization, with a private key.",
		Attributes: map[string]schema.Attribute{
			"url":                 schema.StringAttribute{Optional: true, MarkdownDescription: "The address of the console. `" + envURL + "` works too. The default is `" + api.DefaultURL + "`."},
			"client_id":           schema.StringAttribute{Optional: true, MarkdownDescription: "The ID of the service client. `" + envClientID + "` works too."},
			"private_key_file":    schema.StringAttribute{Optional: true, MarkdownDescription: "The path of the private key of the service client, as PEM or as a JWK. Without it, the key itself is read from the environment variable `" + envKey + "`."},
			"ca_certificate_file": schema.StringAttribute{Optional: true, MarkdownDescription: "The path of a PEM file with your own certificate authority, for an installation that uses one."},
		},
	}
}

func (p *authzero) Configure(ctx context.Context, req provider.ConfigureRequest, res *provider.ConfigureResponse) {
	var s settings
	res.Diagnostics.Append(req.Config.Get(ctx, &s)...)
	if res.Diagnostics.HasError() {
		return
	}
	for name, v := range map[string]types.String{"url": s.URL, "client_id": s.ClientID, "private_key_file": s.KeyFile, "ca_certificate_file": s.CAFile} {
		if v.IsUnknown() {
			res.Diagnostics.AddAttributeError(path.Root(name), "This value must be known before the plan", "It depends on something that does not exist yet.")
		}
	}
	key := p.key(s, &res.Diagnostics)
	transport := p.transport(s, &res.Diagnostics)
	clientID := cmp.Or(s.ClientID.ValueString(), p.options.Getenv(envClientID))
	if clientID == "" {
		res.Diagnostics.AddAttributeError(path.Root("client_id"), "The ID of the service client is missing", "Set client_id, or the environment variable "+envClientID+".")
	}
	if res.Diagnostics.HasError() {
		return
	}
	client, err := api.New(api.Config{
		URL: cmp.Or(s.URL.ValueString(), p.options.Getenv(envURL), api.DefaultURL), ClientID: clientID, Key: key, Transport: transport,
		Now:   time.Now, //nolint:forbidigo // the clock of the provider starts here
		Sleep: sleep, UserAgent: "terraform-provider-authzero/" + p.version,
	})
	if err != nil {
		res.Diagnostics.AddError("The provider is not set up correctly", err.Error())
		return
	}
	res.ResourceData = client
}

func (p *authzero) key(s settings, diags *diag.Diagnostics) api.Key {
	raw := []byte(p.options.Getenv(envKey))
	if file := s.KeyFile.ValueString(); file != "" {
		var err error
		if raw, err = os.ReadFile(file); err != nil { //nolint:gosec // the user names the file
			diags.AddAttributeError(path.Root("private_key_file"), "The private key cannot be read", err.Error())
			return api.Key{}
		}
	}
	if len(raw) == 0 {
		diags.AddError("The private key of the service client is missing", "Set private_key_file, or put the key itself into the environment variable "+envKey+".")
		return api.Key{}
	}
	key, err := api.ParseKey(raw)
	if err != nil {
		diags.AddError("The private key of the service client cannot be used", err.Error())
	}
	return key
}

func (p *authzero) transport(s settings, diags *diag.Diagnostics) http.RoundTripper {
	if p.options.Transport != nil {
		return p.options.Transport
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	file := s.CAFile.ValueString()
	if file == "" {
		return transport
	}
	raw, err := os.ReadFile(file) //nolint:gosec // the user names the file
	if err != nil {
		diags.AddAttributeError(path.Root("ca_certificate_file"), "The certificate authority cannot be read", err.Error())
		return nil
	}
	roots, err := x509.SystemCertPool()
	if err != nil {
		roots = x509.NewCertPool()
	}
	if !roots.AppendCertsFromPEM(raw) {
		diags.AddAttributeError(path.Root("ca_certificate_file"), "The certificate authority cannot be used", "The file has no certificate in PEM.")
		return nil
	}
	transport.TLSClientConfig = &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}
	return transport
}

func sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

func (p *authzero) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		newClient, newAPI, newServiceAccess, newServiceRoles, newPermission, newRole, newTenant, newSecuritySettings, newAuditLog,
		newTenantDomain, newTenantDomainVerification, newTenantDomainPolicy, newDomainPolicy, newConsentPolicy, newPreapproval,
		newSSOConnection, newSSODomainVerification, newDomain, newDomainVerification, newApplicationAddress,
		newVaultCollection, newVaultAccess, newVaultSecret, newRelayRoute, newRelayClient, newAPIDescription, newMCPServer, newMCPTool, newClearanceRules, newClearanceClientRules,
	}
}

func (p *authzero) DataSources(context.Context) []func() datasource.DataSource { return nil }
