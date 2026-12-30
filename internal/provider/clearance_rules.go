package provider

import (
	"context"
	"encoding/json"
	"slices"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"authzero.dev/terraform-provider-authzero/internal/api"
)

const (
	answerRefuse = "refuse"
	answerAsk    = "ask"
	answerJudge  = "judge"
)

const askedSeconds = 600

type clearanceRules struct{ connected }

func newClearanceRules() resource.Resource { return &clearanceRules{} }

type clearanceRulesModel struct {
	Tenant types.String    `tfsdk:"tenant"`
	Route  types.String    `tfsdk:"route"`
	Task   types.String    `tfsdk:"task"`
	Rules  []clearanceRule `tfsdk:"rules"`
}

type clearanceRule struct {
	Name     types.String         `tfsdk:"name"`
	Methods  []string             `tfsdk:"methods"`
	Path     types.String         `tfsdk:"path"`
	When     []clearanceCondition `tfsdk:"when"`
	Answer   types.String         `tfsdk:"answer"`
	Mode     types.String         `tfsdk:"mode"`
	Judge    *clearanceJudge      `tfsdk:"judge"`
	Approval *clearanceApproval   `tfsdk:"approval"`
}

type clearanceCondition struct {
	Field    types.String `tfsdk:"field"`
	MoreThan types.String `tfsdk:"more_than"`
	OneOf    []string     `tfsdk:"one_of"`
}

type clearanceJudge struct {
	Show     []string     `tfsdk:"show"`
	NoAnswer types.String `tfsdk:"no_answer"`
}

type clearanceQuestion struct {
	Person         types.Bool   `tfsdk:"person"`
	OrganizationID types.String `tfsdk:"organization_id"`
	Role           types.String `tfsdk:"role"`
	Passkey        types.Bool   `tfsdk:"passkey"`
	ExpiresIn      types.Int64  `tfsdk:"expires_in"`
}

type clearanceApproval struct {
	clearanceQuestion

	Show []string `tfsdk:"show"`
}

func (*clearanceRules) Metadata(_ context.Context, _ resource.MetadataRequest, res *resource.MetadataResponse) {
	res.TypeName = "authzero_clearance_rules"
}

func someText(description string) schema.ListAttribute {
	return schema.ListAttribute{ElementType: types.StringType, Optional: true, MarkdownDescription: description, Validators: []validator.List{listvalidator.SizeAtLeast(1)}}
}

func oneOfWith(description, standard string, values ...string) schema.StringAttribute {
	return schema.StringAttribute{
		Optional: true, Computed: true, Default: stringdefault.StaticString(standard), MarkdownDescription: description,
		Validators: []validator.String{stringvalidator.OneOf(values...)},
	}
}

func questionAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"person":          flag(false, "Whether the person whom the agent works for answers. Give either `person`, or `organization_id` and `role`."),
		"organization_id": optionalText("The ID of the organization whose people answer."),
		"role":            optionalText("The role that the people who answer have in the organization."),
		"passkey":         flag(false, "Whether they have to confirm with a passkey. The default is `false`."),
		"expires_in": schema.Int64Attribute{
			Optional: true, Computed: true, Default: int64default.StaticInt64(askedSeconds),
			MarkdownDescription: "The seconds after which the question ends without an answer, from 60 to 86400. The default is 600.",
		},
	}
}

func rulesAttribute(description string, attributes map[string]schema.Attribute) schema.ListNestedAttribute {
	object := schema.NestedAttributeObject{Attributes: attributes}
	return schema.ListNestedAttribute{
		Optional: true, Computed: true, MarkdownDescription: description, NestedObject: object,
		Default:    listdefault.StaticValue(types.ListValueMust(object.Type(), []attr.Value{})),
		Validators: []validator.List{soundRules{}},
	}
}

func (*clearanceRules) Schema(_ context.Context, _ resource.SchemaRequest, res *resource.SchemaResponse) {
	approval := questionAttributes()
	approval["show"] = someText("The fields of the call that the people see, as JSON pointers such as `/amount`.")
	res.Schema = schema.Schema{
		MarkdownDescription: "What Clearance checks before a call of a route goes out. It manages all the rules of the route. " +
			"Destroying the resource leaves the rules as they are, so that nothing becomes allowed by accident: to take them away, apply `rules = []` first.",
		Attributes: map[string]schema.Attribute{
			"tenant": tenantAttribute(),
			"route":  fixedName("The route: use the `id` of `authzero_relay_route`."),
			"task":   oneOfWith("Whether an agent has to say what it works on: `none`, `any` for every task, or `server` for a task that your server started. The default is `none`.", "none", "none", "any", "server"),
			"rules": rulesAttribute("The rules, in their order. The default is no rules.", map[string]schema.Attribute{
				"name":    schema.StringAttribute{Required: true, MarkdownDescription: "The name of the rule, once in the list."},
				"methods": methodsAttribute("The methods that it is about, such as `POST`, or `WEBSOCKET` for a WebSocket."),
				"path":    schema.StringAttribute{Required: true, MarkdownDescription: "The path that it is about. `*` stands for one part, and `/**` at the end for everything below."},
				"when": schema.ListNestedAttribute{
					Optional: true, MarkdownDescription: "What the body of the call has to say. All of them have to fit. Without it, the rule is about every call.",
					Validators: []validator.List{listvalidator.SizeAtLeast(1)},
					NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
						"field":     schema.StringAttribute{Required: true, MarkdownDescription: "The field in the body, as a JSON pointer such as `/amount`."},
						"more_than": optionalText("A decimal number, as text. It fits when the field is larger."),
						"one_of":    someText("It fits when the field is one of these."),
					}},
				},
				"answer": schema.StringAttribute{
					Required: true, MarkdownDescription: "`refuse` the call, `ask` people, or let the `judge` compare it with the task.",
					Validators: []validator.String{stringvalidator.OneOf(answerRefuse, answerAsk, answerJudge)},
				},
				"mode": oneOfWith("`observe` only writes down what would happen, and `enforce` does it. The default is `observe`.", "observe", "observe", "enforce"),
				"judge": schema.SingleNestedAttribute{
					Optional: true, MarkdownDescription: "What the judge sees. Only with the answer `judge`, and needed there.",
					Attributes: map[string]schema.Attribute{
						"show":      someText("The fields of the call that the judge sees, as JSON pointers such as `/amount`."),
						"no_answer": oneOfWith("What happens when the judge is not sure or does not answer: `refuse`, or `ask` people. The default is `refuse`.", answerRefuse, answerRefuse, answerAsk),
					},
				},
				"approval": schema.SingleNestedAttribute{Optional: true, MarkdownDescription: "Who is asked, and how.", Attributes: approval},
			}),
		},
	}
}

func (*clearanceRules) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, res *resource.ModifyPlanResponse) {
	if ends(ctx, req, res, "route") {
		rulesStay(res)
	}
}

func rulesStay(res *resource.ModifyPlanResponse) {
	res.Diagnostics.AddWarning("The rules stay as they are", "Terraform only stops managing them. To take them away, apply rules = [] first.")
}

func (m clearanceRulesModel) sent() api.Clearance {
	out := api.Clearance{Task: m.Task.ValueString(), Rules: make([]api.ClearanceRule, len(m.Rules))}
	for i, r := range m.Rules {
		one := api.ClearanceRule{Name: r.Name.ValueString(), Methods: slices.Sorted(slices.Values(r.Methods)), Path: r.Path.ValueString(), Answer: r.Answer.ValueString(), Mode: r.Mode.ValueString()}
		for _, c := range r.When {
			one.When = append(one.When, api.Condition{Field: c.Field.ValueString(), MoreThan: c.MoreThan.ValueString(), OneOf: c.OneOf})
		}
		if r.Judge != nil {
			one.Judge = &api.Judge{Show: r.Judge.Show, NoAnswer: r.Judge.NoAnswer.ValueString()}
		}
		if r.Approval != nil {
			asked := r.Approval.sent()
			asked.Show = r.Approval.Show
			one.Approval = &asked
		}
		out.Rules[i] = one
	}
	return out
}

func (q clearanceQuestion) sent() api.Approval {
	return api.Approval{Person: q.Person.ValueBool(), OrganizationID: q.OrganizationID.ValueString(), Role: q.Role.ValueString(), Passkey: q.Passkey.ValueBool(), ExpiresIn: q.ExpiresIn.ValueInt64()}
}

func questionOf(a api.Approval) clearanceQuestion {
	return clearanceQuestion{
		Person: types.BoolValue(a.Person), OrganizationID: textOrNull(a.OrganizationID), Role: textOrNull(a.Role), Passkey: types.BoolValue(a.Passkey), ExpiresIn: types.Int64Value(a.ExpiresIn),
	}
}

func clearanceState(tenant, route types.String, now api.Clearance) clearanceRulesModel {
	out := clearanceRulesModel{Tenant: tenant, Route: route, Task: types.StringValue(now.Task), Rules: make([]clearanceRule, len(now.Rules))}
	for i, r := range now.Rules {
		one := clearanceRule{Name: types.StringValue(r.Name), Methods: r.Methods, Path: types.StringValue(r.Path), Answer: types.StringValue(r.Answer), Mode: types.StringValue(r.Mode)}
		for _, c := range r.When {
			one.When = append(one.When, clearanceCondition{Field: types.StringValue(c.Field), MoreThan: textOrNull(c.MoreThan), OneOf: c.OneOf})
		}
		if r.Judge != nil {
			one.Judge = &clearanceJudge{Show: r.Judge.Show, NoAnswer: types.StringValue(r.Judge.NoAnswer)}
		}
		if r.Approval != nil {
			one.Approval = &clearanceApproval{clearanceQuestion: questionOf(*r.Approval), Show: r.Approval.Show}
		}
		out.Rules[i] = one
	}
	return out
}

func sameJSON(a, b any) bool {
	left, first := json.Marshal(a)
	right, second := json.Marshal(b)
	return first == nil && second == nil && string(left) == string(right)
}

func (c *clearanceRules) Create(ctx context.Context, req resource.CreateRequest, res *resource.CreateResponse) {
	var plan clearanceRulesModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if res.Diagnostics.HasError() {
		return
	}
	in := plan.sent()
	now, found, err := c.client.Clearance(ctx, plan.Tenant.ValueString(), plan.Route.ValueString())
	if err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	if found && (len(now.Rules) > 0 || now.Task != "none") && !sameJSON(clearanceState(plan.Tenant, plan.Route, now).sent(), in) {
		res.Diagnostics.AddAttributeError(path.Root("route"), "The route has rules already", "To replace them with those of the file, import them with TENANT/ROUTE first.")
		return
	}
	if _, err := c.client.SetClearance(ctx, plan.Tenant.ValueString(), plan.Route.ValueString(), in); err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	res.Diagnostics.Append(res.State.Set(ctx, plan)...)
}

func (c *clearanceRules) Read(ctx context.Context, req resource.ReadRequest, res *resource.ReadResponse) {
	var state clearanceRulesModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}
	now, found, err := c.client.Clearance(ctx, state.Tenant.ValueString(), state.Route.ValueString())
	switch {
	case err != nil:
		res.Diagnostics.AddError(failed, err.Error())
	case !found:
		res.State.RemoveResource(ctx)
	default:
		res.Diagnostics.Append(res.State.Set(ctx, clearanceState(state.Tenant, state.Route, now))...)
	}
}

func (c *clearanceRules) Update(ctx context.Context, req resource.UpdateRequest, res *resource.UpdateResponse) {
	var plan clearanceRulesModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if res.Diagnostics.HasError() {
		return
	}
	if _, err := c.client.SetClearance(ctx, plan.Tenant.ValueString(), plan.Route.ValueString(), plan.sent()); err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	res.Diagnostics.Append(res.State.Set(ctx, plan)...)
}

func (*clearanceRules) Delete(context.Context, resource.DeleteRequest, *resource.DeleteResponse) {}

func (*clearanceRules) ImportState(ctx context.Context, req resource.ImportStateRequest, res *resource.ImportStateResponse) {
	importInto(ctx, "route", "TENANT/ROUTE", routeKey, req, res)
}

type soundRules struct{}

func (soundRules) Description(context.Context) string {
	return "every rule has a name of its own and says who answers"
}

func (v soundRules) MarkdownDescription(ctx context.Context) string { return v.Description(ctx) }

func (soundRules) ValidateList(_ context.Context, req validator.ListRequest, res *validator.ListResponse) {
	names := map[string]bool{}
	for i, one := range req.ConfigValue.Elements() {
		rule, ok := one.(types.Object)
		if !ok || rule.IsUnknown() || rule.IsNull() {
			continue
		}
		at := req.Path.AtListIndex(i)
		name, _ := rule.Attributes()["name"].(types.String)
		if folded := strings.ToLower(name.ValueString()); names[folded] {
			res.Diagnostics.AddAttributeError(at.AtName("name"), "There are two rules with the name "+name.ValueString(), "Upper and lower case make no difference.")
		} else if !name.IsUnknown() {
			names[folded] = true
		}
		for _, problem := range slices.Concat(whoAnswers(rule), contradictions(rule)) {
			res.Diagnostics.AddAttributeError(at, "The rule "+name.ValueString()+" does not fit together", problem)
		}
	}
}

func contradictions(rule types.Object) (out []string) {
	answer, routeRule := rule.Attributes()["answer"].(types.String)
	if !routeRule || answer.IsUnknown() {
		return nil
	}
	approval, judge := rule.Attributes()["approval"], rule.Attributes()["judge"].(types.Object)
	noAnswer, _ := judge.Attributes()["no_answer"].(types.String)
	switch is := answer.ValueString(); {
	case is == answerAsk && approval.IsNull():
		out = append(out, "The answer ask needs approval.")
	case is == answerRefuse && !approval.IsNull():
		out = append(out, "A rule with the answer refuse has no approval.")
	case is == answerJudge && judge.IsNull():
		out = append(out, "The answer judge needs judge.")
	case is == answerJudge && noAnswer.ValueString() == answerAsk && approval.IsNull():
		out = append(out, "With no_answer = \"ask\", the rule needs approval.")
	}
	if slices.Contains([]string{answerRefuse, answerAsk}, answer.ValueString()) && !judge.IsNull() {
		out = append(out, "Only a rule with the answer judge has judge.")
	}
	when, _ := rule.Attributes()["when"].(types.List)
	for _, one := range when.Elements() {
		condition, ok := one.(types.Object)
		if !ok || condition.IsUnknown() || condition.IsNull() {
			continue
		}
		more, some := condition.Attributes()["more_than"], condition.Attributes()["one_of"]
		if !more.IsUnknown() && !some.IsUnknown() && more.IsNull() == some.IsNull() {
			out = append(out, "Each condition has either more_than or one_of.")
		}
	}
	return out
}

func whoAnswers(rule types.Object) []string {
	approval, ok := rule.Attributes()["approval"].(types.Object)
	if !ok || approval.IsNull() || approval.IsUnknown() {
		return nil
	}
	given := approval.Attributes()
	person, _ := given["person"].(types.Bool)
	organization, role := given["organization_id"], given["role"]
	if person.IsUnknown() || organization.IsUnknown() || role.IsUnknown() {
		return nil
	}
	if organization.IsNull() != role.IsNull() || person.ValueBool() != role.IsNull() {
		return []string{"An approval has either person, or organization_id and role."}
	}
	return nil
}
