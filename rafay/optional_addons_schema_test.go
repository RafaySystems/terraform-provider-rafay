package rafay

import (
	"context"
	"slices"
	"testing"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

// The order of the add-ons does not matter, so the same add-ons in another
// order, whether reordered in the config or returned so by the API, plan no
// change, while adding, removing or replacing one still does.
func TestOptionalAddonsDiff(t *testing.T) {
	r := &schema.Resource{Schema: map[string]*schema.Schema{
		// as on the AKS and imported cluster resources
		"optional_addons": {Type: schema.TypeList, Optional: true, Elem: &schema.Schema{Type: schema.TypeString}, DiffSuppressFunc: suppressOptionalAddonsOrder},
		// as in spec.blueprint of the GKE and AKS v3 resources, from the shared list schema
		"spec": {Type: schema.TypeList, Optional: true, Elem: &schema.Resource{Schema: map[string]*schema.Schema{
			"blueprint": optionalAddonsBlueprintSchema(&schema.Schema{Type: schema.TypeList, Optional: true, Elem: &schema.Resource{Schema: map[string]*schema.Schema{
				"name":            {Type: schema.TypeString, Optional: true},
				"optional_addons": {Type: schema.TypeList, Optional: true, Elem: &schema.Schema{Type: schema.TypeString}},
			}}}),
		}}},
	}}
	raw := func(top, nested []interface{}) map[string]interface{} {
		return map[string]interface{}{
			"optional_addons": top,
			"spec":            []interface{}{map[string]interface{}{"blueprint": []interface{}{map[string]interface{}{"name": "bp", "optional_addons": nested}}}},
		}
	}
	// state as terraform stores it after applying [a b] at both levels
	d := schema.TestResourceDataRaw(t, r.Schema, raw([]interface{}{"a", "b"}, []interface{}{"a", "b"}))
	d.SetId("c1")
	state := d.State()

	diff := func(top, nested []interface{}) map[string]*terraform.ResourceAttrDiff {
		got, err := r.SimpleDiff(context.Background(), state, terraform.NewResourceConfigRaw(raw(top, nested)), nil)
		if err != nil {
			t.Fatal(err)
		}
		if got == nil {
			return nil
		}
		return got.Attributes
	}

	if got := diff([]interface{}{"b", "a"}, []interface{}{"b", "a"}); len(got) != 0 {
		t.Errorf("reordered add-ons planned a change: %v", got)
	}
	for name, c := range map[string][2][]interface{}{
		"top level add-on replaced": {{"a", "c"}, {"a", "b"}},
		"top level add-on removed":  {{"a"}, {"a", "b"}},
		"nested add-on replaced":    {{"a", "b"}, {"c", "a"}},
		"nested add-on added":       {{"a", "b"}, {"a", "b", "c"}},
	} {
		if got := diff(c[0], c[1]); len(got) == 0 {
			t.Errorf("%s: planned no change", name)
		}
	}
}

// Every optional_addons of every SDKv2 cluster resource and data source is a
// list, and every resource ignores its order and rejects duplicates, including
// the blueprint blocks copied from the shared schema.
func TestOptionalAddonsSchemas(t *testing.T) {
	var find func(path string, s map[string]*schema.Schema, found map[string]*schema.Schema)
	find = func(path string, s map[string]*schema.Schema, found map[string]*schema.Schema) {
		for k, v := range s {
			if k == "optional_addons" {
				found[path+k] = v
			}
			if r, ok := v.Elem.(*schema.Resource); ok {
				find(path+k+".", r.Schema, found)
			}
		}
	}
	for name, r := range map[string]*schema.Resource{
		"rafay_aks_cluster":                resourceAKSCluster(),
		"rafay_import_cluster":             resourceImportCluster(),
		"rafay_import_cluster data source": dataImportCluster(),
		"rafay_gke_cluster":                resourceGKEClusterV3(),
		"rafay_aks_cluster_v3":             resourceAKSClusterV3(),
	} {
		isResource := r.CreateContext != nil
		found := map[string]*schema.Schema{}
		find("", r.Schema, found)
		if len(found) == 0 {
			t.Errorf("%s: no optional_addons in the schema", name)
		}
		for path, v := range found {
			if v.Type != schema.TypeList {
				t.Errorf("%s: %s is %v, want a list", name, path, v.Type)
			}
			if isResource && v.DiffSuppressFunc == nil {
				t.Errorf("%s: %s does not ignore order", name, path)
			}
		}
		if isResource && r.CustomizeDiff == nil {
			t.Errorf("%s: duplicates are not rejected", name)
		}
	}
}

func TestDuplicateOptionalAddon(t *testing.T) {
	str := cty.StringVal
	block := func(addons cty.Value) cty.Value {
		return cty.ObjectVal(map[string]cty.Value{"optional_addons": addons})
	}
	nested := func(addons cty.Value) cty.Value {
		return cty.ObjectVal(map[string]cty.Value{"spec": cty.ListVal([]cty.Value{
			cty.ObjectVal(map[string]cty.Value{"blueprint": cty.ListVal([]cty.Value{block(addons)})}),
		})})
	}
	list := cty.List(cty.String)
	for name, c := range map[string]struct {
		config cty.Value
		dup    bool
	}{
		"top level duplicate":  {block(cty.ListVal([]cty.Value{str("a"), str("b"), str("a")})), true},
		"nested duplicate":     {nested(cty.ListVal([]cty.Value{str("a"), str("a")})), true},
		"unique":               {nested(cty.ListVal([]cty.Value{str("a"), str("b")})), false},
		"unset":                {block(cty.NullVal(list)), false},
		"empty":                {block(cty.ListValEmpty(cty.String)), false},
		"unknown list":         {block(cty.UnknownVal(list)), false},
		"unknown and null":     {block(cty.ListVal([]cty.Value{cty.UnknownVal(cty.String), cty.UnknownVal(cty.String), cty.NullVal(cty.String), cty.NullVal(cty.String)})), false},
		"destroy, null config": {cty.NullVal(cty.Object(map[string]cty.Type{"optional_addons": list})), false},
	} {
		if err := duplicateOptionalAddon(c.config); (err != nil) != c.dup {
			t.Errorf("%s: got %v, want an error: %v", name, err, c.dup)
		}
	}
}

// An unset or empty selection must still reach the API as [] so it clears the
// selection, never as nil.
func TestOptionalAddonNames(t *testing.T) {
	for name, v := range map[string]interface{}{
		"unset": nil,
		"empty": []interface{}{},
	} {
		if got := optionalAddonNames(v); got == nil || len(got) != 0 {
			t.Errorf("%s: got %#v, want an empty non-nil slice", name, got)
		}
	}
	if got := optionalAddonNames([]interface{}{"b", "a"}); !slices.Equal(got, []string{"b", "a"}) {
		t.Errorf("got %v, want [b a]", got)
	}
}
