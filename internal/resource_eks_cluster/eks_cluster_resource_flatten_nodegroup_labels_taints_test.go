package resource_eks_cluster

import (
	"context"
	"testing"

	"github.com/RafaySystems/terraform-provider-rafay/rafay"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestFlattenNodeGroupsMapEmptyLabelsAndTaints(t *testing.T) {
	ctx := context.TODO()
	in := &rafay.NodeGroup{Name: "ng-1"}

	cases := []struct {
		name        string
		state       NodeGroupsMapValue
		expectEmpty bool
	}{
		{
			name: "empty labels and taints in state are preserved",
			state: NodeGroupsMapValue{
				Labels:  types.MapValueMust(types.StringType, map[string]attr.Value{}),
				Taints6: types.SetValueMust(TaintsValue{}.Type(ctx), []attr.Value{}),
				state:   attr.ValueStateKnown,
			},
			expectEmpty: true,
		},
		{
			name: "null labels and taints in state stay null",
			state: NodeGroupsMapValue{
				Labels:  types.MapNull(types.StringType),
				Taints6: types.SetNull(TaintsValue{}.Type(ctx)),
				state:   attr.ValueStateKnown,
			},
		},
		{
			name:  "node group not in state stays null",
			state: NodeGroupsMapValue{},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			v := NewNodeGroupsMapValueNull()
			if diags := v.Flatten(ctx, in, tc.state); diags.HasError() {
				t.Fatalf("unexpected diags: %v", diags)
			}
			assertNullOrEmpty(t, "labels", v.Labels.IsNull(), len(v.Labels.Elements()), tc.expectEmpty)
			assertNullOrEmpty(t, "taints", v.Taints6.IsNull(), len(v.Taints6.Elements()), tc.expectEmpty)
		})
	}
}

func TestFlattenManagedNodeGroupsMapEmptyLabelsAndTaints(t *testing.T) {
	ctx := context.TODO()
	state := ManagedNodegroupsMapValue{
		Labels:  types.MapValueMust(types.StringType, map[string]attr.Value{}),
		Taints5: types.SetValueMust(Taints5Value{}.Type(ctx), []attr.Value{}),
		state:   attr.ValueStateKnown,
	}

	v := NewManagedNodegroupsMapValueNull()
	if diags := v.Flatten(ctx, &rafay.ManagedNodeGroup{Name: "mng-1"}, state); diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}
	assertNullOrEmpty(t, "labels", v.Labels.IsNull(), len(v.Labels.Elements()), true)
	assertNullOrEmpty(t, "taints", v.Taints5.IsNull(), len(v.Taints5.Elements()), true)
}

func assertNullOrEmpty(t *testing.T, field string, isNull bool, n int, expectEmpty bool) {
	t.Helper()
	if expectEmpty {
		if isNull || n != 0 {
			t.Fatalf("%s: expected empty (non-null) value, got null=%v len=%d", field, isNull, n)
		}
		return
	}
	if !isNull {
		t.Fatalf("%s: expected null, got len=%d", field, n)
	}
}
