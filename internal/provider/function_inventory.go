package provider

import (
	"context"

	"github.com/Juniper/terraform-provider-mist/internal/resource_org_inventory"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type inventoryFunctionInput struct {
	OrgID     types.String `tfsdk:"org_id"`
	Inventory types.Map    `tfsdk:"inventory"`
}

func inventoryFunctionParameter(ctx context.Context) function.ObjectParameter {
	return function.ObjectParameter{
		Name:                "inventory",
		Description:         "`mist_org_inventory` resource",
		MarkdownDescription: "`mist_org_inventory` resource",
		AttributeTypes: map[string]attr.Type{
			"org_id":    types.StringType,
			"inventory": types.MapType{ElemType: resource_org_inventory.InventoryValue{}.Type(ctx)},
		},
	}
}
