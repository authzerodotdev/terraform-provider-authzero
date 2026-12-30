package provider

import (
	"context"
	"maps"
	"regexp"
	"slices"

	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/resourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"authzero.dev/terraform-provider-authzero/internal/api"
)

var (
	routeKey     = regexp.MustCompile(`^[a-z][a-z0-9-]{0,39}$`)
	relayMethods = []string{"GET", "HEAD", "POST", "PUT", "PATCH", "DELETE"}
	relayKinds   = append(slices.Clone(relayMethods), "WEBSOCKET")
	secretOwners = []string{"tenant", "organization", "person"}

	ruleType       = types.ObjectType{AttrTypes: map[string]attr.Type{"methods": types.SetType{ElemType: types.StringType}, "path": types.StringType}}
	permissionType = types.ObjectType{AttrTypes: map[string]attr.Type{"description": types.StringType, "rules": types.ListType{ElemType: ruleType}}}
)

type relayRoute struct{ connected }

func newRelayRoute() resource.Resource { return &relayRoute{} }

type relayRouteModel struct {
	Tenant      types.String               `tfsdk:"tenant"`
	ID          types.String               `tfsdk:"id"`
	Key         types.String               `tfsdk:"key"`
	Name        types.String               `tfsdk:"name"`
	Server      types.String               `tfsdk:"server"`
	Secret      *relaySecret               `tfsdk:"secret"`
	Service     types.String               `tfsdk:"service"`
	Recipe      types.String               `tfsdk:"recipe"`
	Permissions map[string]relayPermission `tfsdk:"permissions"`
	BaseURL     types.String               `tfsdk:"base_url"`
	Credential  types.String               `tfsdk:"credential"`
	Paused      types.Bool                 `tfsdk:"paused"`
	Data        types.String               `tfsdk:"data_protection"`
	Signed      types.Bool                 `tfsdk:"signed"`
}

type relaySecret struct {
	Collection types.String `tfsdk:"collection"`
	Name       types.String `tfsdk:"name"`
	Owner      types.String `tfsdk:"owner"`
}

type relayPermission struct {
	Description types.String `tfsdk:"description"`
	Rules       []relayRule  `tfsdk:"rules"`
}

type relayRule struct {
	Methods []string     `tfsdk:"methods"`
	Path    types.String `tfsdk:"path"`
}

func (*relayRoute) Metadata(_ context.Context, _ resource.MetadataRequest, res *resource.MetadataResponse) {
	res.TypeName = "authzero_relay_route"
}

func methodsAttribute(description string) schema.SetAttribute {
	return schema.SetAttribute{
		ElementType: types.StringType, Required: true, MarkdownDescription: description,
		Validators: []validator.Set{setvalidator.SizeAtLeast(1), setvalidator.ValueStringsAre(stringvalidator.OneOf(relayKinds...))},
	}
}

func (*relayRoute) Schema(_ context.Context, _ resource.SchemaRequest, res *resource.SchemaResponse) {
	server := fixedName("The address of the service, such as `https://api.github.com`. It may have a path, and Relay adds the path of each call to it. A change replaces the route.")
	server.Validators = []validator.String{canonicalServer{}}
	res.Schema = schema.Schema{
		MarkdownDescription: "A route of Relay. Agents call the service through it, and Relay adds the credential, so that no agent sees it. A route has exactly one of `secret`, `service` and `recipe`.",
		Attributes: map[string]schema.Attribute{
			"tenant": tenantAttribute(),
			"id":     givenOut("The same as `key`. Use it in the clients and the rules of the route, so that they are made again when the route is replaced."),
			"key":    fixedName("The name of the route in its address, such as `github`: lowercase letters, digits and hyphens. A change replaces the route."),
			"name": schema.StringAttribute{
				Optional: true, Computed: true, MarkdownDescription: "The name that people see. Without it, the name is the key.",
				Validators:    []validator.String{stringvalidator.LengthAtLeast(1), stringvalidator.RegexMatches(trimmed, "must have no spaces around it")},
				PlanModifiers: []planmodifier.String{likeTheKey{}},
			},
			"server": server,
			"secret": schema.SingleNestedAttribute{
				Optional: true, MarkdownDescription: "The secret in the Vault that Relay sends. It has to be made for Relay and for this server.",
				Attributes: map[string]schema.Attribute{
					"collection": schema.StringAttribute{Required: true, MarkdownDescription: "The name of the collection."},
					"name":       schema.StringAttribute{Required: true, MarkdownDescription: "The name of the secret."},
					"owner": schema.StringAttribute{
						Optional: true, Computed: true, Default: stringdefault.StaticString(secretOwners[0]),
						MarkdownDescription: "Whose secret it is: the one of the `tenant`, of the `organization` that the agent works for, or of the `person`. The default is `tenant`.",
						Validators:          []validator.String{stringvalidator.OneOf(secretOwners...)},
					},
				},
			},
			"service":     optionalText("The key of an outside service. Relay sends the account that the person connected."),
			"recipe":      optionalText("The ID of a published recipe. Relay sends the token that the recipe gets for each call."),
			"permissions": permissionsAttribute(),
			"data_protection": schema.StringAttribute{
				Optional: true, Computed: true,
				MarkdownDescription: "What happens to sensitive data in the requests: `off` checks nothing, `observe` records what would happen, and `enforce` masks or refuses it. What counts as sensitive is in `dlp` of `authzero_security_settings`. Without it, a new route has `off`, and Terraform leaves the setting of an existing one as it is.",
				Validators:          []validator.String{stringvalidator.OneOf("off", "observe", "enforce")},
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"base_url":   givenOut("The address that agents call instead of the server."),
			"credential": schema.StringAttribute{Computed: true, MarkdownDescription: "Whether the credential can be used now: `ready`, `missing`, `expired` or `other_server`. It is `each` when every organization or person has a secret of their own."},
			"paused":     schema.BoolAttribute{Computed: true, MarkdownDescription: "Whether the route is paused. Routes are paused in the console, and Terraform leaves that as it is."},
			"signed":     schema.BoolAttribute{Computed: true, MarkdownDescription: "Whether Relay signs each call with the signing key of the agent (Web Bot Auth). This is set in the console, and Terraform leaves it as it is."},
		},
	}
}

func permissionsAttribute() schema.MapNestedAttribute {
	return schema.MapNestedAttribute{
		Optional: true, Computed: true, Default: mapdefault.StaticValue(standardPermissions()),
		MarkdownDescription: "What a client can be allowed to do, by name. The default is `read` for `GET` and `HEAD`, and `write` for `POST`, `PUT`, `PATCH` and `DELETE`, on every path. A permission that a client has cannot go: take it away from the clients and apply first.",
		Validators:          []validator.Map{mapvalidator.SizeAtLeast(1)},
		NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
			"description": schema.StringAttribute{Required: true, MarkdownDescription: "What it allows, for the people who read it.", Validators: []validator.String{stringvalidator.RegexMatches(trimmed, "must have no spaces around it")}},
			"rules": schema.ListNestedAttribute{
				Required: true, MarkdownDescription: "The calls that it allows. One of them has to fit.",
				Validators: []validator.List{listvalidator.SizeAtLeast(1)},
				NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
					"methods": methodsAttribute("The methods, such as `GET`. `WEBSOCKET` allows a WebSocket, which `GET` does not include."),
					"path":    schema.StringAttribute{Required: true, MarkdownDescription: "The path below the server. `*` stands for one part, and `/**` at the end for everything below."},
				}},
			},
		}},
	}
}

func standardPermissions() types.Map {
	allowed := func(description string, methods ...string) attr.Value {
		rule := types.ObjectValueMust(ruleType.AttrTypes, map[string]attr.Value{"methods": setOf(methods), "path": types.StringValue("/**")})
		return types.ObjectValueMust(permissionType.AttrTypes, map[string]attr.Value{
			"description": types.StringValue(description), "rules": types.ListValueMust(ruleType, []attr.Value{rule}),
		})
	}
	return types.MapValueMust(permissionType, map[string]attr.Value{
		"read":  allowed("Read everything the service shows.", relayMethods[:2]...),
		"write": allowed("Create, change and delete.", relayMethods[2:]...),
	})
}

type likeTheKey struct{}

func (likeTheKey) Description(context.Context) string { return "Without a name, the name is the key." }

func (m likeTheKey) MarkdownDescription(ctx context.Context) string { return m.Description(ctx) }

func (likeTheKey) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, res *planmodifier.StringResponse) {
	if req.ConfigValue.IsNull() {
		res.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("key"), &res.PlanValue)...)
	}
}

func (*relayRoute) ConfigValidators(context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{resourcevalidator.ExactlyOneOf(path.MatchRoot("secret"), path.MatchRoot("service"), path.MatchRoot("recipe"))}
}

func (*relayRoute) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, res *resource.ModifyPlanResponse) {
	if ends(ctx, req, res, "key", "server") {
		var key types.String
		res.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("key"), &key)...)
		res.Diagnostics.AddWarning("A route is deleted", "Agents cannot call "+key.ValueString()+" from then on. Its clients and its Clearance rules go with it, also those that are not in the file.")
	}
}

func (m relayRouteModel) source() api.RelaySource {
	out := api.RelaySource{Service: m.Service.ValueStringPointer(), Recipe: m.Recipe.ValueStringPointer()}
	if s := m.Secret; s != nil {
		out.Secret = &api.RelaySecret{Collection: s.Collection.ValueString(), Name: s.Name.ValueString(), Owner: s.Owner.ValueString()}
	}
	return out
}

func (m relayRouteModel) permissions() []api.RelayPermission {
	out := make([]api.RelayPermission, 0, len(m.Permissions))
	for _, name := range slices.Sorted(maps.Keys(m.Permissions)) {
		p := m.Permissions[name]
		rules := make([]api.RelayRule, len(p.Rules))
		for i, r := range p.Rules {
			rules[i] = api.RelayRule{Methods: slices.Sorted(slices.Values(r.Methods)), Path: r.Path.ValueString()}
		}
		out = append(out, api.RelayPermission{Name: name, Description: p.Description.ValueString(), Rules: rules})
	}
	return out
}

func (r *relayRoute) Create(ctx context.Context, req resource.CreateRequest, res *resource.CreateResponse) {
	var plan relayRouteModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if res.Diagnostics.HasError() {
		return
	}
	made, err := r.client.CreateRoute(ctx, plan.Tenant.ValueString(), api.NewRoute{
		RelaySource: plan.source(), Key: plan.Key.ValueString(), Name: known(plan.Name, plan.Key).ValueString(), Server: plan.Server.ValueString(), Permissions: plan.permissions(), Data: plan.Data.ValueString(),
	})
	if api.HasCode(err, "route_exists") {
		res.Diagnostics.AddAttributeError(path.Root("key"), "The tenant has this route already", "To manage it here, import it with TENANT/KEY.")
		return
	}
	if err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	res.Diagnostics.Append(res.State.Set(ctx, routeState(plan.Tenant, made))...)
}

func (r *relayRoute) Read(ctx context.Context, req resource.ReadRequest, res *resource.ReadResponse) {
	var tenant, key types.String
	res.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("tenant"), &tenant)...)
	res.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("key"), &key)...)
	if res.Diagnostics.HasError() {
		return
	}
	now, found, err := r.client.Route(ctx, tenant.ValueString(), key.ValueString())
	switch {
	case err != nil:
		res.Diagnostics.AddError(failed, err.Error())
	case !found:
		res.State.RemoveResource(ctx)
	default:
		res.Diagnostics.Append(res.State.Set(ctx, routeState(tenant, now))...)
	}
}

func (r *relayRoute) Update(ctx context.Context, req resource.UpdateRequest, res *resource.UpdateResponse) {
	var plan, state relayRouteModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}
	in := api.RouteChanges{Name: changedText(state.Name, known(plan.Name, plan.Key)), Data: changedText(state.Data, known(plan.Data, state.Data))}
	if source := plan.source(); !sameJSON(source, state.source()) {
		in.RelaySource = source
	}
	if permissions := plan.permissions(); !sameJSON(permissions, state.permissions()) {
		in.Permissions = permissions
	}
	now, err := r.client.ChangeRoute(ctx, plan.Tenant.ValueString(), plan.Key.ValueString(), in)
	if err != nil {
		routeProblem(err, &res.Diagnostics)
		return
	}
	next := routeState(plan.Tenant, now)
	next.Credential, next.Paused = known(plan.Credential, next.Credential), known(plan.Paused, next.Paused)
	res.Diagnostics.Append(res.State.Set(ctx, next)...)
}

func routeProblem(err error, diags *diag.Diagnostics) {
	if api.HasCode(err, "permission_in_use") {
		diags.AddAttributeError(path.Root("permissions"), "A client still has a permission that goes", "Take it away from the clients and apply, and then from the route. "+err.Error())
		return
	}
	diags.AddError(failed, err.Error())
}

func (r *relayRoute) Delete(ctx context.Context, req resource.DeleteRequest, res *resource.DeleteResponse) {
	var state relayRouteModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteRoute(ctx, state.Tenant.ValueString(), state.Key.ValueString()); err != nil {
		res.Diagnostics.AddError(failed, err.Error())
	}
}

func (*relayRoute) ImportState(ctx context.Context, req resource.ImportStateRequest, res *resource.ImportStateResponse) {
	importInto(ctx, "key", "TENANT/KEY", routeKey, req, res)
}

func routeState(tenant types.String, r api.Route) relayRouteModel {
	out := relayRouteModel{
		Tenant: tenant, ID: types.StringValue(r.Key), Key: types.StringValue(r.Key), Name: types.StringValue(r.Name), Server: types.StringValue(r.Server),
		Service: types.StringPointerValue(r.Service), Recipe: types.StringPointerValue(r.Recipe), Permissions: map[string]relayPermission{},
		BaseURL: types.StringValue(r.BaseURL), Credential: types.StringValue(r.Credential), Paused: types.BoolValue(r.Paused), Data: types.StringValue(r.Data), Signed: types.BoolValue(r.Signed),
	}
	if s := r.Secret; s != nil {
		out.Secret = &relaySecret{Collection: types.StringValue(s.Collection), Name: types.StringValue(s.Name), Owner: types.StringValue(s.Owner)}
	}
	for _, p := range r.Permissions {
		rules := make([]relayRule, len(p.Rules))
		for i, one := range p.Rules {
			rules[i] = relayRule{Methods: one.Methods, Path: types.StringValue(one.Path)}
		}
		out.Permissions[p.Name] = relayPermission{Description: types.StringValue(p.Description), Rules: rules}
	}
	return out
}
