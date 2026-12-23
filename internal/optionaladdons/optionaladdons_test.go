package optionaladdons

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func list(names ...string) types.List {
	elems := make([]attr.Value, 0, len(names))
	for _, n := range names {
		elems = append(elems, types.StringValue(n))
	}
	return types.ListValueMust(types.StringType, elems)
}

func TestFromAPI(t *testing.T) {
	null := types.ListNull(types.StringType)
	for name, c := range map[string]struct {
		remote      []string
		prior, want types.List
	}{
		"same add-ons, another order": {[]string{"c", "a", "b"}, list("a", "b", "c"), list("a", "b", "c")},
		"added":                       {[]string{"b", "a"}, list("a"), list("b", "a")},
		"replaced":                    {[]string{"a", "c"}, list("a", "b"), list("a", "c")},
		"removed":                     {nil, list("a"), null},
		"none, config []":             {nil, list(), list()},
		"none, config unset":          {nil, null, null},
		"selected, config unset":      {[]string{"a"}, null, list("a")},
	} {
		if got := FromAPI(c.remote, c.prior); !got.Equal(c.want) {
			t.Errorf("%s: got %v, want %v", name, got, c.want)
		}
	}
}

func TestIgnoreOrder(t *testing.T) {
	unknown := types.ListValueMust(types.StringType, []attr.Value{types.StringValue("a"), types.StringUnknown()})
	for name, c := range map[string]struct{ state, plan, want types.List }{
		"reordered":       {list("a", "b"), list("b", "a"), list("a", "b")},
		"replaced":        {list("a", "b"), list("c", "a"), list("c", "a")},
		"removed":         {list("a", "b"), list("b"), list("b")},
		"cleared":         {list("a"), list(), list()},
		"unset":           {list("a"), types.ListNull(types.StringType), types.ListNull(types.StringType)},
		"unknown element": {list("a", "b"), unknown, unknown},
		"unknown list":    {list(), types.ListUnknown(types.StringType), types.ListUnknown(types.StringType)},
		"create":          {types.ListNull(types.StringType), list("b", "a"), list("b", "a")},
	} {
		resp := planmodifier.ListResponse{PlanValue: c.plan}
		IgnoreOrder().PlanModifyList(context.Background(), planmodifier.ListRequest{StateValue: c.state, PlanValue: c.plan}, &resp)
		if !resp.PlanValue.Equal(c.want) {
			t.Errorf("%s: got %v, want %v", name, resp.PlanValue, c.want)
		}
	}
}
