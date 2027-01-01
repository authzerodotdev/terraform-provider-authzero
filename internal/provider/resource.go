package provider

import (
	"context"
	"regexp"
	"slices"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"authzero.dev/terraform-provider-authzero/internal/api"
)

const failed = "AuthZero refused this"

var (
	applicationName   = regexp.MustCompile(`^[a-z][a-z0-9-]{1,61}[a-z0-9]$`)
	trimmed           = regexp.MustCompile(`(?s)^\S(.*\S)?$`)
	signingAlgorithms = []string{"ES256", "RS256"}
)

type connected struct{ client *api.Caller }

func (c *connected) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if client, ok := req.ProviderData.(*api.Caller); ok {
		c.client = client
	}
}

func applicationAttribute() schema.StringAttribute {
	return schema.StringAttribute{
		Required: true, MarkdownDescription: "The name of the application, the first part of its built-in address.",
		Validators:    []validator.String{stringvalidator.RegexMatches(applicationName, "must be the name of an application")},
		PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
	}
}

func fixedName(description string) schema.StringAttribute {
	return schema.StringAttribute{
		Required: true, MarkdownDescription: description,
		PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
	}
}

func optionalText(description string) schema.StringAttribute {
	return schema.StringAttribute{
		Optional: true, MarkdownDescription: description,
		Validators: []validator.String{stringvalidator.LengthAtLeast(1)},
	}
}

func ends(ctx context.Context, req resource.ModifyPlanRequest, res *resource.ModifyPlanResponse, fixed ...string) bool {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return !req.State.Raw.IsNull()
	}
	for _, name := range append(fixed, "application") {
		var before, after types.String
		res.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root(name), &before)...)
		res.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root(name), &after)...)
		if !after.Equal(before) {
			return true
		}
	}
	return false
}

func nothingNew(req resource.ModifyPlanRequest, res *resource.ModifyPlanResponse, given ...string) {
	var before, after map[string]tftypes.Value
	if req.State.Raw.IsNull() || res.Plan.Raw.IsNull() || req.State.Raw.As(&before) != nil || res.Plan.Raw.As(&after) != nil {
		return
	}
	for name, v := range after {
		if !slices.Contains(given, name) && !v.Equal(before[name]) {
			return
		}
	}
	res.Plan.Raw = req.State.Raw
}

func givenOut(description string) schema.StringAttribute {
	return schema.StringAttribute{
		Computed: true, MarkdownDescription: description,
		PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
	}
}

func algorithmAttribute(what string) schema.StringAttribute {
	return schema.StringAttribute{
		Optional: true, Computed: true, Default: stringdefault.StaticString(signingAlgorithms[0]),
		MarkdownDescription: "How AuthZero signs " + what + ": `ES256` or `RS256`. Choose `RS256` for a reader that cannot verify `ES256`. The default is `ES256`.",
		Validators:          []validator.String{stringvalidator.OneOf(signingAlgorithms...)},
	}
}

func listAttribute(description string, standard ...string) schema.SetAttribute {
	return schema.SetAttribute{
		ElementType: types.StringType, Optional: true, Computed: true,
		Default: setdefault.StaticValue(setOf(standard)), MarkdownDescription: description,
	}
}

func wordsAttribute(description string) schema.MapAttribute {
	return schema.MapAttribute{
		ElementType: types.StringType, Optional: true, Computed: true,
		Default: mapdefault.StaticValue(wordsFrom(nil)), MarkdownDescription: description,
	}
}

func wordsFrom(words map[string]string) types.Map {
	elements := make(map[string]attr.Value, len(words))
	for name, text := range words {
		elements[name] = types.StringValue(text)
	}
	return types.MapValueMust(types.StringType, elements)
}

func wordsOf(ctx context.Context, words types.Map, diags *diag.Diagnostics) map[string]string {
	out := map[string]string{}
	diags.Append(words.ElementsAs(ctx, &out, false)...)
	return out
}

func changedWords(ctx context.Context, before, after types.Map, diags *diag.Diagnostics) *map[string]string {
	if after.Equal(before) {
		return nil
	}
	words := wordsOf(ctx, after, diags)
	return &words
}

func changedNumber(before, after types.Int64) *int64 {
	if after.Equal(before) {
		return nil
	}
	return after.ValueInt64Pointer()
}

func setOf(values []string) types.Set {
	elements := make([]attr.Value, len(values))
	for i, v := range values {
		elements[i] = types.StringValue(v)
	}
	return types.SetValueMust(types.StringType, elements)
}

func listOf(ctx context.Context, set types.Set, diags *diag.Diagnostics) []string {
	out := []string{}
	diags.Append(set.ElementsAs(ctx, &out, false)...)
	slices.Sort(out)
	return out
}

func changedList(ctx context.Context, before, after types.Set, diags *diag.Diagnostics) *[]string {
	if after.Equal(before) {
		return nil
	}
	list := listOf(ctx, after, diags)
	return &list
}

func changedText(before, after types.String) *string {
	if after.Equal(before) {
		return nil
	}
	return after.ValueStringPointer()
}

func changedOrCleared(before, after types.String) *string {
	if after.Equal(before) {
		return nil
	}
	text := after.ValueString()
	return &text
}

func changedFlag(before, after types.Bool) *bool {
	if after.Equal(before) {
		return nil
	}
	return after.ValueBoolPointer()
}

func textOrNull(s string) types.String {
	if s == "" {
		return types.StringNull()
	}
	return types.StringValue(s)
}

func importInto(ctx context.Context, attribute, form string, valid *regexp.Regexp, req resource.ImportStateRequest, res *resource.ImportStateResponse) {
	application, id, ok := strings.Cut(req.ID, "/")
	if !ok || !applicationName.MatchString(application) || !valid.MatchString(id) || strings.Trim(id, ".") == "" {
		res.Diagnostics.AddError("The import needs "+form, "Got "+req.ID+".")
		return
	}
	res.Diagnostics.Append(res.State.SetAttribute(ctx, path.Root("application"), application)...)
	res.Diagnostics.Append(res.State.SetAttribute(ctx, path.Root(attribute), id)...)
}

type part struct {
	attribute string
	valid     *regexp.Regexp
}

func importPair(ctx context.Context, outer, inner part, form string, req resource.ImportStateRequest, res *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "/")
	if len(parts) != 3 || !outer.valid.MatchString(parts[1]) {
		res.Diagnostics.AddError("The import needs "+form, "Got "+req.ID+".")
		return
	}
	importInto(ctx, inner.attribute, form, inner.valid, resource.ImportStateRequest{ID: parts[0] + "/" + parts[2]}, res)
	res.Diagnostics.Append(res.State.SetAttribute(ctx, path.Root(outer.attribute), parts[1])...)
}
