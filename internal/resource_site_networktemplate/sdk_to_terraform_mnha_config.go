package resource_site_networktemplate

import (
	"context"

	"github.com/tmunzer/mistapi-go/mistapi/models"

	mistutils "github.com/Juniper/terraform-provider-mist/internal/commons/utils"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

func mnhaConfigIclSdkToTerraform(ctx context.Context, diags *diag.Diagnostics, d *models.GatewayMnhaConfigIcl) basetypes.ObjectValue {
	var backToBack basetypes.BoolValue
	var encrypted basetypes.BoolValue

	if d != nil && d.BackToBack != nil {
		backToBack = types.BoolValue(*d.BackToBack)
	}
	if d != nil && d.Encrypted != nil {
		encrypted = types.BoolValue(*d.Encrypted)
	}

	dataMapValue := map[string]attr.Value{
		"back_to_back": backToBack,
		"encrypted":    encrypted,
	}
	data, e := basetypes.NewObjectValue(IclValue{}.AttributeTypes(ctx), dataMapValue)
	diags.Append(e...)

	return data
}

func mnhaConfigRedundancyGroupsSdkToTerraform(ctx context.Context, diags *diag.Diagnostics, m map[string]models.GatewayMnhaConfigRedundancyGroup) basetypes.MapValue {
	stateValueMapValue := make(map[string]attr.Value)
	for k, d := range m {
		var primaryNode basetypes.StringValue
		var probeHost basetypes.StringValue

		if d.PrimaryNode != nil {
			primaryNode = types.StringValue(string(*d.PrimaryNode))
		}
		if d.ProbeHost != nil {
			probeHost = types.StringValue(*d.ProbeHost)
		}

		dataMapValue := map[string]attr.Value{
			"primary_node": primaryNode,
			"probe_host":   probeHost,
		}
		data, e := NewRedundancyGroupsValue(RedundancyGroupsValue{}.AttributeTypes(ctx), dataMapValue)
		diags.Append(e...)

		stateValueMapValue[k] = data
	}
	stateResultMapType := RedundancyGroupsValue{}.Type(ctx)
	stateResultMap, e := types.MapValueFrom(ctx, stateResultMapType, stateValueMapValue)
	diags.Append(e...)
	return stateResultMap
}

func mnhaConfigSdkToTerraform(ctx context.Context, diags *diag.Diagnostics, d *models.GatewayMnhaConfig) MnhaConfigValue {
	var enabled basetypes.BoolValue
	var icl = types.ObjectNull(IclValue{}.AttributeTypes(ctx))
	var nodeMacs = types.ListNull(types.StringType)
	var redundancyGroups = types.MapNull(RedundancyGroupsValue{}.Type(ctx))

	if d != nil && d.Enabled != nil {
		enabled = types.BoolValue(*d.Enabled)
	}
	if d != nil && d.Icl != nil {
		icl = mnhaConfigIclSdkToTerraform(ctx, diags, d.Icl)
	}
	if d != nil && d.NodeMacs != nil {
		nodeMacs = mistutils.ListOfStringSdkToTerraform(d.NodeMacs)
	}
	if d != nil && d.RedundancyGroups != nil {
		redundancyGroups = mnhaConfigRedundancyGroupsSdkToTerraform(ctx, diags, d.RedundancyGroups)
	}

	dataMapValue := map[string]attr.Value{
		"enabled":           enabled,
		"icl":               icl,
		"node_macs":         nodeMacs,
		"redundancy_groups": redundancyGroups,
	}
	data, e := NewMnhaConfigValue(MnhaConfigValue{}.AttributeTypes(ctx), dataMapValue)
	diags.Append(e...)

	return data
}
