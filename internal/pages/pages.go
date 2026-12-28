package pages

import (
	"cmp"
	"context"
	_ "embed"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	providerapi "github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"

	"authzero.dev/terraform-provider-authzero/internal/provider"
)

//go:embed index.md
var index string

var imports = map[string][]string{
	"authzero_application":                 {"TENANT/CLIENT_ID"},
	"authzero_api":                         {"TENANT/ID"},
	"authzero_organization":                {"TENANT/ID"},
	"authzero_sso_connection":              {"TENANT/ID"},
	"authzero_permission":                  {"TENANT/NAME"},
	"authzero_role":                        {"TENANT/NAME"},
	"authzero_service_access":              {"TENANT/CLIENT_ID/API"},
	"authzero_domain":                      {"TENANT/DOMAIN"},
	"authzero_security_settings":           {"TENANT"},
	"authzero_tenant_address":              {"TENANT"},
	"authzero_vault_collection":            {"TENANT/NAME"},
	"authzero_vault_secret":                {"TENANT/COLLECTION/NAME", "TENANT/COLLECTION/NAME/ORGANIZATION_ID"},
	"authzero_vault_access":                {"TENANT/COLLECTION/CLIENT_ID"},
	"authzero_relay_route":                 {"TENANT/KEY"},
	"authzero_relay_client":                {"TENANT/ROUTE/CLIENT_ID"},
	"authzero_clearance_rules":             {"TENANT/ROUTE"},
	"authzero_clearance_application_rules": {"TENANT"},
}

func Write(root string) error {
	made, err := Make(root)
	if err != nil {
		return err
	}
	for name, text := range made {
		file := filepath.Join(root, "docs", name)
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil { //nolint:gosec // public documentation
			return err
		}
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil { //nolint:gosec // public documentation
			return err
		}
	}
	return nil
}

func Make(root string) (map[string]string, error) {
	ctx := context.Background()
	p := provider.New("dev", provider.Options{})()
	var settings providerapi.SchemaResponse
	p.Schema(ctx, providerapi.SchemaRequest{}, &settings)
	example, err := os.ReadFile(filepath.Join(root, "examples", "provider.tf")) //nolint:gosec // a file of this repository
	if err != nil {
		return nil, err
	}
	b := &strings.Builder{}
	b.WriteString("## Settings\n\n")
	for _, name := range slices.Sorted(maps.Keys(settings.Schema.Attributes)) {
		a := settings.Schema.Attributes[name]
		fmt.Fprintf(b, "- `%s` (%s, optional) %s\n", name, kind(a.GetType()), a.GetMarkdownDescription())
	}
	made := map[string]string{"index.md": strings.TrimRight(strings.NewReplacer("{{example}}", string(example), "{{settings}}", b.String()).Replace(index), "\n") + "\n"}
	var errs []error
	for _, open := range p.Resources(ctx) {
		name, text, err := page(ctx, open(), root)
		errs = append(errs, err)
		made[filepath.Join("resources", name+".md")] = text
	}
	return made, errors.Join(errs...)
}

func page(ctx context.Context, r resource.Resource, root string) (string, string, error) {
	var meta resource.MetadataResponse
	r.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "authzero"}, &meta)
	var s resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &s)
	name := strings.TrimPrefix(meta.TypeName, "authzero_")
	example, err := os.ReadFile(filepath.Join(root, "examples", name+".tf")) //nolint:gosec // a file of this repository
	if err != nil {
		return name, "", err
	}
	description := s.Schema.MarkdownDescription
	first, _, _ := strings.Cut(description, ". ")
	b := &strings.Builder{}
	fmt.Fprintf(b, "---\npage_title: \"%s\"\ndescription: >-\n  %s.\n---\n\n# %s\n\n%s\n\n## Example\n\n```hcl\n%s```\n", meta.TypeName, strings.TrimSuffix(first, "."), meta.TypeName, description, example)
	write(b, 2, s.Schema.Attributes)
	if ways := imports[meta.TypeName]; len(ways) > 0 {
		b.WriteString("\n## Import\n\nSomething that exists already is never taken over silently. Import it first:\n\n```bash\n")
		for _, way := range ways {
			fmt.Fprintf(b, "terraform import %s.NAME %s\n", meta.TypeName, way)
		}
		b.WriteString("```\n")
	} else {
		b.WriteString("\n## Import\n\nNot needed. A domain that is proven already is accepted.\n")
	}
	return name, b.String(), nil
}

func write[A attribute](b *strings.Builder, level int, attributes map[string]A) {
	sections := []struct {
		title string
		fits  func(attribute) bool
	}{
		{"Required", func(a attribute) bool { return a.IsRequired() }},
		{"Optional", func(a attribute) bool { return a.IsOptional() }},
		{"Outputs", func(a attribute) bool { return !a.IsRequired() && !a.IsOptional() }},
	}
	type inner struct {
		name string
		all  map[string]schema.Attribute
	}
	var below []inner
	for _, section := range sections {
		var lines []string
		for _, name := range slices.Sorted(maps.Keys(attributes)) {
			a := attributes[name]
			if !section.fits(a) {
				continue
			}
			what := kind(a.GetType())
			if a.IsWriteOnly() {
				what += ", never stored"
			}
			lines = append(lines, fmt.Sprintf("- `%s` (%s) %s", name, what, a.GetMarkdownDescription()))
			if all := nested(a); len(all) > 0 {
				below = append(below, inner{name, all})
				lines[len(lines)-1] += " See [below](#" + name + ")."
			}
		}
		if len(lines) > 0 {
			fmt.Fprintf(b, "\n%s %s\n\n%s\n", strings.Repeat("#", level), section.title, strings.Join(lines, "\n"))
		}
	}
	for _, i := range below {
		fmt.Fprintf(b, "\n<a id=\"%s\"></a>\n\n## `%s`\n", i.name, i.name)
		write(b, 3, i.all)
	}
}

type attribute interface {
	GetType() attr.Type
	GetMarkdownDescription() string
	IsRequired() bool
	IsOptional() bool
	IsWriteOnly() bool
}

func nested(a attribute) map[string]schema.Attribute {
	switch a := a.(type) {
	case schema.SingleNestedAttribute:
		return a.Attributes
	case schema.ListNestedAttribute:
		return a.NestedObject.Attributes
	case schema.MapNestedAttribute:
		return a.NestedObject.Attributes
	}
	return nil
}

func kind(t attr.Type) string {
	switch t := t.(type) {
	case basetypes.BoolTypable:
		return "true or false"
	case basetypes.Int64Typable:
		return "number"
	case basetypes.StringTypable:
		return "text"
	case basetypes.ObjectTypable:
		return "object"
	case attr.TypeWithElementType:
		of := kind(t.ElementType())
		switch t.(type) {
		case basetypes.MapTypable:
			return "map of " + of
		case basetypes.SetTypable:
			return "set of " + of
		}
		return "list of " + of
	}
	return cmp.Or(t.String(), "value")
}
