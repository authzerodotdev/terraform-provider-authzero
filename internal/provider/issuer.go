package provider

import (
	"context"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const wellKnown = "/.well-known/openid-configuration"

type issuerType struct{ basetypes.StringType }

func (issuerType) String() string { return "issuerType" }

func (t issuerType) Equal(o attr.Type) bool {
	other, ok := o.(issuerType)
	return ok && t.StringType.Equal(other.StringType)
}

func (issuerType) ValueType(context.Context) attr.Value { return issuer{} }

func (issuerType) ValueFromString(_ context.Context, v basetypes.StringValue) (basetypes.StringValuable, diag.Diagnostics) {
	return issuer{v}, nil
}

func (t issuerType) ValueFromTerraform(ctx context.Context, in tftypes.Value) (attr.Value, error) {
	v, err := t.StringType.ValueFromTerraform(ctx, in)
	if err != nil {
		return nil, err
	}
	return issuer{v.(basetypes.StringValue)}, nil
}

type issuer struct{ basetypes.StringValue }

func (issuer) Type(context.Context) attr.Type { return issuerType{} }

func (i issuer) Equal(o attr.Value) bool {
	other, ok := o.(issuer)
	return ok && i.StringValue.Equal(other.StringValue)
}

func (i issuer) StringSemanticEquals(_ context.Context, o basetypes.StringValuable) (bool, diag.Diagnostics) {
	other, ok := o.(issuer)
	return ok && i.same(other), nil
}

func (i issuer) same(other issuer) bool {
	plain := func(v issuer) string {
		return strings.TrimSuffix(strings.TrimSuffix(v.ValueString(), wellKnown), "/")
	}
	return !i.IsNull() && !other.IsNull() && !i.IsUnknown() && !other.IsUnknown() && plain(i) == plain(other)
}
