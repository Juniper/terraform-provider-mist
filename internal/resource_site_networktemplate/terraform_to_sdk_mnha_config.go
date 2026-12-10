package resource_site_networktemplate

import (
	"context"

	"github.com/tmunzer/mistapi-go/mistapi/models"

	mistutils "github.com/Juniper/terraform-provider-mist/internal/commons/utils"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

func mnhaConfigIclTerraformToSdk(ctx context.Context, diags *diag.Diagnostics, d basetypes.ObjectValue) *models.GatewayMnhaConfigIcl {
	data := models.GatewayMnhaConfigIcl{}
	if !d.IsNull() && !d.IsUnknown() {
		plan, e := NewIclValue(d.AttributeTypes(ctx), d.Attributes())
		if e != nil {
			diags.Append(e...)
		} else {
			if plan.BackToBack.ValueBoolPointer() != nil {
				data.BackToBack = plan.BackToBack.ValueBoolPointer()
			}
			if plan.Encrypted.ValueBoolPointer() != nil {
				data.Encrypted = plan.Encrypted.ValueBoolPointer()
			}
		}
	}
	return &data
}

func mnhaConfigRedundancyGroupsTerraformToSdk(d basetypes.MapValue) map[string]models.GatewayMnhaConfigRedundancyGroup {
	dataMap := make(map[string]models.GatewayMnhaConfigRedundancyGroup)
	for k, v := range d.Elements() {
		var vInterface interface{} = v
		plan := vInterface.(RedundancyGroupsValue)

		data := models.GatewayMnhaConfigRedundancyGroup{}
		if plan.PrimaryNode.ValueStringPointer() != nil {
			data.PrimaryNode = (*models.HaClusterNodeEnum)(plan.PrimaryNode.ValueStringPointer())
		}
		if plan.ProbeHost.ValueStringPointer() != nil {
			data.ProbeHost = plan.ProbeHost.ValueStringPointer()
		}

		dataMap[k] = data
	}
	return dataMap
}

func mnhaConfigTerraformToSdk(ctx context.Context, diags *diag.Diagnostics, d MnhaConfigValue) *models.GatewayMnhaConfig {
	data := models.GatewayMnhaConfig{}
	if d.IsNull() || d.IsUnknown() {
		return &data
	}

	if d.Enabled.ValueBoolPointer() != nil {
		data.Enabled = models.ToPointer(d.Enabled.ValueBool())
	}
	if !d.Icl.IsNull() && !d.Icl.IsUnknown() {
		data.Icl = mnhaConfigIclTerraformToSdk(ctx, diags, d.Icl)
	}
	if !d.NodeMacs.IsNull() && !d.NodeMacs.IsUnknown() {
		data.NodeMacs = mistutils.ListOfStringTerraformToSdk(d.NodeMacs)
	}
	if !d.RedundancyGroups.IsNull() && !d.RedundancyGroups.IsUnknown() {
		data.RedundancyGroups = mnhaConfigRedundancyGroupsTerraformToSdk(d.RedundancyGroups)
	}

	return &data
}
