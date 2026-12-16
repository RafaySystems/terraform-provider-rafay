package mksstringplanmodifier

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// UseStateOrNullForUnknown returns a plan modifier that, when the planned value
// is unknown, copies the prior state value even if it is null. If state is also
// unknown (e.g. create), it sets a known null. Create and Update save the plan
// as state, so a computed_optional string omitted from HCL must never stay
// unknown; the next refresh fills it from the hub.
func UseStateOrNullForUnknown() planmodifier.String {
	return useStateOrNullForUnknown{}
}

type useStateOrNullForUnknown struct{}

func (m useStateOrNullForUnknown) Description(_ context.Context) string {
	return "If config omits this value, keep prior state (including null); never leave unknown."
}

func (m useStateOrNullForUnknown) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m useStateOrNullForUnknown) PlanModifyString(_ context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if !req.PlanValue.IsUnknown() {
		return
	}
	if !req.StateValue.IsUnknown() {
		resp.PlanValue = req.StateValue
		return
	}
	resp.PlanValue = types.StringNull()
}
