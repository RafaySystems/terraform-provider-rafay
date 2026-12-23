package rafay

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// optional_addons is a list, not a set, although the order of the add-ons does
// not matter: terraform drops the duplicates of a set before the provider sees
// the config, so a set can't reject an add-on listed twice. Its order is
// ignored by suppressOptionalAddonsOrder instead.

// optionalAddonNames returns the add-on names of an optional_addons list, never
// nil, so an unset or empty selection still goes to the API as [].
func optionalAddonNames(v interface{}) []string {
	names, _ := v.([]interface{})
	return toArrayString(names)
}

// suppressOptionalAddonsOrder is the DiffSuppressFunc of optional_addons: the
// same add-ons in another order, in the config or from the API, are no change.
func suppressOptionalAddonsOrder(k, _, newValue string, d *schema.ResourceData) bool {
	// a list that is not known yet reads as empty, but is not "no add-ons"
	if strings.HasSuffix(k, ".#") && newValue == "" {
		return false
	}
	o, n := d.GetChange(k[:strings.LastIndex(k, ".")])
	oldNames, newNames := optionalAddonNames(o), optionalAddonNames(n)
	slices.Sort(oldNames)
	slices.Sort(newNames)
	return slices.Equal(oldNames, newNames)
}

// optionalAddonsCustomizeDiff rejects an add-on listed twice, as the API does.
func optionalAddonsCustomizeDiff(_ context.Context, d *schema.ResourceDiff, _ interface{}) error {
	return duplicateOptionalAddon(d.GetRawConfig())
}

// duplicateOptionalAddon returns an error if any optional_addons in the config,
// at any level, lists an add-on more than once.
func duplicateOptionalAddon(config cty.Value) error {
	return cty.Walk(config, func(p cty.Path, v cty.Value) (bool, error) {
		if len(p) == 0 || p[len(p)-1] != (cty.GetAttrStep{Name: "optional_addons"}) {
			return true, nil
		}
		if v.IsNull() || !v.IsKnown() {
			return false, nil
		}
		seen := map[string]bool{}
		for _, e := range v.AsValueSlice() {
			if e.IsNull() || !e.IsKnown() {
				continue
			}
			name := e.AsString()
			if seen[name] {
				return false, fmt.Errorf("optional_addons: duplicate add-on %q", name)
			}
			seen[name] = true
		}
		return false, nil
	})
}

// optionalAddonsBlueprintSchema returns a copy of a blueprint block whose
// optional_addons ignores order. It is a copy because the block comes from the
// generated resource.ClusterSchema, which every resource shares.
func optionalAddonsBlueprintSchema(blueprint *schema.Schema) *schema.Schema {
	elem, ok := blueprint.Elem.(*schema.Resource)
	if !ok || elem.Schema["optional_addons"] == nil {
		return blueprint
	}
	fields := make(map[string]*schema.Schema, len(elem.Schema))
	for k, v := range elem.Schema {
		fields[k] = v
	}
	optionalAddons := *elem.Schema["optional_addons"]
	optionalAddons.DiffSuppressFunc = suppressOptionalAddonsOrder
	fields["optional_addons"] = &optionalAddons

	out := *blueprint
	out.Elem = &schema.Resource{Schema: fields}
	return &out
}
