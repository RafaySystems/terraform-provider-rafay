// Package optionaladdons keeps the order of a cluster's optional_addons from
// planning a change. optional_addons is a list, not a set, although the order
// of the add-ons does not matter: terraform drops the duplicates of a set
// before the provider sees the config, so a set can't reject an add-on listed
// twice.
package optionaladdons

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// sameAddons reports whether both lists are known and hold the same add-ons,
// in any order.
func sameAddons(a, b types.List) bool {
	if a.IsNull() || a.IsUnknown() || b.IsNull() || b.IsUnknown() || len(a.Elements()) != len(b.Elements()) {
		return false
	}
	count := map[attr.Value]int{}
	for _, e := range a.Elements() {
		count[e]++
	}
	for _, e := range b.Elements() {
		if e.IsUnknown() || count[e] == 0 {
			return false
		}
		count[e]--
	}
	return true
}

// FromAPI returns the add-ons the API reports as a list. It returns prior, the
// list in the state, if that has the same add-ons, so the API returning them in
// another order is no change. The API returns no add-ons for both "unset" and
// "[]", so those keep whichever of null and [] prior is.
func FromAPI(remote []string, prior types.List) types.List {
	elems := make([]attr.Value, 0, len(remote))
	for _, name := range remote {
		elems = append(elems, types.StringValue(name))
	}
	list := types.ListValueMust(types.StringType, elems)
	if sameAddons(list, prior) {
		return prior
	}
	if len(remote) == 0 {
		return types.ListNull(types.StringType)
	}
	return list
}

// IgnoreOrder returns a plan modifier that keeps the list in the state if the
// config has the same add-ons in another order.
func IgnoreOrder() planmodifier.List {
	return ignoreOrder{}
}

type ignoreOrder struct{}

func (ignoreOrder) Description(context.Context) string {
	return "The order of the add-ons does not matter."
}

func (m ignoreOrder) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (ignoreOrder) PlanModifyList(_ context.Context, req planmodifier.ListRequest, resp *planmodifier.ListResponse) {
	if sameAddons(req.StateValue, req.PlanValue) {
		resp.PlanValue = req.StateValue
	}
}
