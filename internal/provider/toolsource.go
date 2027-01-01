package provider

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/attr/xattr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

type toolSourceType struct{ basetypes.StringType }

func (toolSourceType) String() string { return "toolSourceType" }

func (t toolSourceType) Equal(o attr.Type) bool {
	other, ok := o.(toolSourceType)
	return ok && t.StringType.Equal(other.StringType)
}

func (toolSourceType) ValueType(context.Context) attr.Value { return toolSource{} }

func (toolSourceType) ValueFromString(_ context.Context, v basetypes.StringValue) (basetypes.StringValuable, diag.Diagnostics) {
	return toolSource{v}, nil
}

func (t toolSourceType) ValueFromTerraform(ctx context.Context, in tftypes.Value) (attr.Value, error) {
	v, err := t.StringType.ValueFromTerraform(ctx, in)
	if err != nil {
		return nil, err
	}
	return toolSource{v.(basetypes.StringValue)}, nil
}

type toolSource struct{ basetypes.StringValue }

func newToolSource(raw json.RawMessage) toolSource {
	return toolSource{basetypes.NewStringValue(string(raw))}
}

func (toolSource) Type(context.Context) attr.Type { return toolSourceType{} }

func (s toolSource) Equal(o attr.Value) bool {
	other, ok := o.(toolSource)
	return ok && s.StringValue.Equal(other.StringValue)
}

func (s toolSource) StringSemanticEquals(_ context.Context, o basetypes.StringValuable) (bool, diag.Diagnostics) {
	other, ok := o.(toolSource)
	return ok && sameDocument(s.ValueString(), other.ValueString()), nil
}

func (s toolSource) name() string {
	var named struct {
		Name string `json:"name"`
	}
	if s.IsNull() || s.IsUnknown() || json.Unmarshal([]byte(s.ValueString()), &named) != nil {
		return ""
	}
	return named.Name
}

func (s toolSource) ValidateAttribute(_ context.Context, req xattr.ValidateAttributeRequest, res *xattr.ValidateAttributeResponse) {
	if !s.IsNull() && !s.IsUnknown() && s.name() == "" {
		res.Diagnostics.AddAttributeError(req.Path, "This is not a tool", "It is a JSON object with a name, in the language authzero.tool/v1.")
	}
}

func sameDocument(a, b string) bool {
	left, right := canonicalDocument(a), canonicalDocument(b)
	return left != nil && bytes.Equal(left, right)
}

func canonicalDocument(s string) []byte {
	d := json.NewDecoder(bytes.NewReader([]byte(s)))
	d.UseNumber()
	var v any
	if d.Decode(&v) != nil {
		return nil
	}
	out, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	return out
}

type sameTool struct{}

func (sameTool) Description(context.Context) string {
	return "keeps the state while the tool is the same"
}

func (m sameTool) MarkdownDescription(ctx context.Context) string { return m.Description(ctx) }

func (sameTool) PlanModifyString(_ context.Context, req planmodifier.StringRequest, res *planmodifier.StringResponse) {
	if req.StateValue.IsNull() || req.PlanValue.IsNull() || req.PlanValue.IsUnknown() {
		return
	}
	if sameDocument(req.StateValue.ValueString(), req.PlanValue.ValueString()) {
		res.PlanValue = req.StateValue
	}
}
