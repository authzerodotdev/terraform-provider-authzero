package provider

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/go-jose/go-jose/v4"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/attr/xattr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

type keySetType struct{ basetypes.StringType }

func (keySetType) String() string { return "keySetType" }

func (t keySetType) Equal(o attr.Type) bool {
	other, ok := o.(keySetType)
	return ok && t.StringType.Equal(other.StringType)
}

func (keySetType) ValueType(context.Context) attr.Value { return keySet{} }

func (keySetType) ValueFromString(_ context.Context, v basetypes.StringValue) (basetypes.StringValuable, diag.Diagnostics) {
	return keySet{v}, nil
}

func (t keySetType) ValueFromTerraform(ctx context.Context, in tftypes.Value) (attr.Value, error) {
	v, err := t.StringType.ValueFromTerraform(ctx, in)
	if err != nil {
		return nil, err
	}
	return keySet{v.(basetypes.StringValue)}, nil
}

type keySet struct{ basetypes.StringValue }

func newKeySet(raw json.RawMessage) keySet {
	if len(raw) == 0 {
		return keySet{basetypes.NewStringNull()}
	}
	return keySet{basetypes.NewStringValue(string(raw))}
}

func (keySet) Type(context.Context) attr.Type { return keySetType{} }

func (k keySet) Equal(o attr.Value) bool {
	other, ok := o.(keySet)
	return ok && k.StringValue.Equal(other.StringValue)
}

func (k keySet) raw() json.RawMessage {
	if k.IsNull() {
		return nil
	}
	return json.RawMessage(k.ValueString())
}

func (k keySet) StringSemanticEquals(_ context.Context, o basetypes.StringValuable) (bool, diag.Diagnostics) {
	other, ok := o.(keySet)
	return ok && sameKeySet(k.ValueString(), other.ValueString()), nil
}

func (k keySet) ValidateAttribute(_ context.Context, req xattr.ValidateAttributeRequest, res *xattr.ValidateAttributeResponse) {
	if k.IsNull() || k.IsUnknown() {
		return
	}
	var set jose.JSONWebKeySet
	if json.Unmarshal([]byte(k.ValueString()), &set) != nil || len(set.Keys) == 0 {
		res.Diagnostics.AddAttributeError(req.Path, "This is not a JWK Set", `It is JSON such as {"keys": [{"kty": "EC", "crv": "P-256", "kid": "key-1", "x": "…", "y": "…"}]}.`)
		return
	}
	for _, key := range set.Keys {
		if !key.IsPublic() {
			res.Diagnostics.AddAttributeError(req.Path, "The JWK Set holds a private key", "AuthZero needs only the public key. A private key must not be in a file of Terraform or in its state.")
			return
		}
	}
}

func sameKeySet(a, b string) bool {
	left, right := canonicalKeySet(a), canonicalKeySet(b)
	return left != nil && bytes.Equal(left, right)
}

func canonicalKeySet(s string) []byte {
	var set jose.JSONWebKeySet
	if json.Unmarshal([]byte(s), &set) != nil {
		return nil
	}
	out, err := json.Marshal(set)
	if err != nil {
		return nil
	}
	return out
}

type sameKeys struct{}

func (sameKeys) Description(context.Context) string {
	return "keeps the state while the keys are the same"
}

func (m sameKeys) MarkdownDescription(ctx context.Context) string { return m.Description(ctx) }

func (sameKeys) PlanModifyString(_ context.Context, req planmodifier.StringRequest, res *planmodifier.StringResponse) {
	if req.StateValue.IsNull() || req.PlanValue.IsNull() || req.PlanValue.IsUnknown() {
		return
	}
	if sameKeySet(req.StateValue.ValueString(), req.PlanValue.ValueString()) {
		res.PlanValue = req.StateValue
	}
}
