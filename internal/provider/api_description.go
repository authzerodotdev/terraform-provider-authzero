package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/resourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"authzero.dev/terraform-provider-authzero/internal/api"
)

const (
	maxDocument    = 2 << 20
	maxDescriptors = 2796204
	maxOperations  = 256 << 10
)

type apiDescription struct{ connected }

func newAPIDescription() resource.Resource { return &apiDescription{} }

type apiDescriptionModel struct {
	Application types.String  `tfsdk:"application"`
	Route       types.String  `tfsdk:"route"`
	Document    types.String  `tfsdk:"document"`
	Descriptors types.String  `tfsdk:"descriptors"`
	GraphQL     *graphQLModel `tfsdk:"graphql"`
	Title       types.String  `tfsdk:"title"`
	Version     types.String  `tfsdk:"version"`
	CreatedAt   types.String  `tfsdk:"created_at"`
}

type graphQLModel struct {
	Schema     types.String      `tfsdk:"schema"`
	Operations types.String      `tfsdk:"operations"`
	Scalars    map[string]string `tfsdk:"scalars"`
}

func (*apiDescription) Metadata(_ context.Context, _ resource.MetadataRequest, res *resource.MetadataResponse) {
	res.TypeName = "authzero_api_description"
}

func (*apiDescription) Schema(_ context.Context, _ resource.SchemaRequest, res *resource.SchemaResponse) {
	res.Schema = schema.Schema{
		MarkdownDescription: "What the API behind a route of Relay can do: exactly one of `document`, `descriptors` and `graphql`, as the route `speaks`. The tools of MCP servers are checked against it. AuthZero does not give it back: when somebody replaced it in the console, or after an import, the next plan sends the one from your files again.",
		Attributes: map[string]schema.Attribute{
			"application": applicationAttribute(),
			"route":       fixedName("The route: use the `id` of `authzero_relay_route`. A change takes the description away from the old route."),
			"document": schema.StringAttribute{
				Optional: true, MarkdownDescription: "For a route that speaks `http`: OpenAPI 3 as JSON or YAML, at most 2 MB, such as `file(\"orders.yaml\")`. Its servers must include the server of the route.",
				Validators: []validator.String{stringvalidator.LengthBetween(1, maxDocument)},
			},
			"descriptors": schema.StringAttribute{
				Optional: true, MarkdownDescription: "For a route that speaks `grpc`: a `FileDescriptorSet` in Base64, at most 2 MB, such as `filebase64(\"orders.binpb\")`. `buf build -o orders.binpb` writes it, and `protoc --include_imports --descriptor_set_out` too.",
				Validators: []validator.String{stringvalidator.LengthBetween(1, maxDescriptors)},
			},
			"graphql": schema.SingleNestedAttribute{
				Optional: true, MarkdownDescription: "For a route that speaks `graphql`. Agents fill in the variables of these operations and never send a query of their own.",
				Attributes: map[string]schema.Attribute{
					"schema":     schema.StringAttribute{Required: true, MarkdownDescription: "The schema language, or the answer to the introspection query as JSON.", Validators: []validator.String{stringvalidator.LengthBetween(1, maxDocument)}},
					"operations": schema.StringAttribute{Required: true, MarkdownDescription: "Queries and mutations with a name, 1 to 100, and their fragments.", Validators: []validator.String{stringvalidator.LengthBetween(1, maxOperations)}},
					"scalars": schema.MapAttribute{
						ElementType: types.StringType, Optional: true, MarkdownDescription: "How the scalars of the schema are written in JSON: `string`, `integer`, `number` or `boolean`, such as `{ DateTime = \"string\" }`. A scalar that is not here has no type.",
						Validators: []validator.Map{mapvalidator.SizeBetween(1, 100), mapvalidator.ValueStringsAre(stringvalidator.OneOf("string", "integer", "number", "boolean"))},
					},
				},
			},
			"title":      schema.StringAttribute{Computed: true, MarkdownDescription: "The title in the description."},
			"version":    schema.StringAttribute{Computed: true, MarkdownDescription: "The version in the description."},
			"created_at": schema.StringAttribute{Computed: true, MarkdownDescription: "When AuthZero got the description."},
		},
	}
}

func (*apiDescription) ConfigValidators(context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{resourcevalidator.ExactlyOneOf(path.MatchRoot("document"), path.MatchRoot("descriptors"), path.MatchRoot("graphql"))}
}

func (m apiDescriptionModel) says() (in api.NewAPIDescription, at path.Path) {
	switch {
	case m.GraphQL != nil:
		return api.NewAPIDescription{GraphQL: &api.GraphQLDescription{Schema: m.GraphQL.Schema.ValueString(), Operations: m.GraphQL.Operations.ValueString(), Scalars: m.GraphQL.Scalars}}, path.Root("graphql")
	case !m.Descriptors.IsNull():
		return api.NewAPIDescription{Descriptors: m.Descriptors.ValueStringPointer()}, path.Root("descriptors")
	}
	return api.NewAPIDescription{Document: m.Document.ValueStringPointer()}, path.Root("document")
}

func (d *apiDescription) Create(ctx context.Context, req resource.CreateRequest, res *resource.CreateResponse) {
	var plan apiDescriptionModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if res.Diagnostics.HasError() {
		return
	}
	_, exists, err := d.client.APIDescription(ctx, plan.Application.ValueString(), plan.Route.ValueString())
	if err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	if exists {
		res.Diagnostics.AddAttributeError(path.Root("route"), "The route has a description already", "To manage it here, import it with APPLICATION/ROUTE.")
		return
	}
	if d.send(ctx, &plan, &res.Diagnostics); res.Diagnostics.HasError() {
		return
	}
	res.Diagnostics.Append(res.State.Set(ctx, plan)...)
}

func (d *apiDescription) send(ctx context.Context, plan *apiDescriptionModel, diags *diag.Diagnostics) {
	in, at := plan.says()
	now, err := d.client.DescribeAPI(ctx, plan.Application.ValueString(), plan.Route.ValueString(), in)
	if err != nil {
		diags.AddAttributeError(at, failed, err.Error())
		return
	}
	for _, one := range now.Unfit {
		diags.AddWarning("A tool no longer fits the API", "The tool "+one.Tool+" of the MCP server "+one.Server+" goes on as it is, until it gets a new version. "+api.Joined(one.Problems))
	}
	plan.see(now)
}

func (m *apiDescriptionModel) see(now api.APIDescription) {
	m.Title, m.Version, m.CreatedAt = types.StringValue(now.Title), types.StringValue(now.Version), types.StringValue(now.CreatedAt)
}

func (d *apiDescription) Read(ctx context.Context, req resource.ReadRequest, res *resource.ReadResponse) {
	var state apiDescriptionModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}
	now, found, err := d.client.APIDescription(ctx, state.Application.ValueString(), state.Route.ValueString())
	switch {
	case err != nil:
		res.Diagnostics.AddError(failed, err.Error())
	case !found:
		res.State.RemoveResource(ctx)
	default:
		if state.CreatedAt.ValueString() != now.CreatedAt {
			state.Document, state.Descriptors, state.GraphQL = types.StringNull(), types.StringNull(), nil
		}
		state.see(now)
		res.Diagnostics.Append(res.State.Set(ctx, state)...)
	}
}

func (d *apiDescription) Update(ctx context.Context, req resource.UpdateRequest, res *resource.UpdateResponse) {
	var plan apiDescriptionModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if res.Diagnostics.HasError() {
		return
	}
	if d.send(ctx, &plan, &res.Diagnostics); res.Diagnostics.HasError() {
		return
	}
	res.Diagnostics.Append(res.State.Set(ctx, plan)...)
}

func (d *apiDescription) Delete(ctx context.Context, req resource.DeleteRequest, res *resource.DeleteResponse) {
	var state apiDescriptionModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}
	if err := d.client.ForgetAPI(ctx, state.Application.ValueString(), state.Route.ValueString()); err != nil {
		res.Diagnostics.AddError(failed, err.Error())
	}
}

func (*apiDescription) ImportState(ctx context.Context, req resource.ImportStateRequest, res *resource.ImportStateResponse) {
	importInto(ctx, "route", "APPLICATION/ROUTE", routeKey, req, res)
}
