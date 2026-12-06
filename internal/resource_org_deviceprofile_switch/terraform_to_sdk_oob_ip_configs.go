package resource_org_deviceprofile_switch

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/tmunzer/mistapi-go/mistapi/models"
)

func oobIpConfigTerraformToSdk(ctx context.Context, d OobIpConfigValue) *models.SwitchOobIpConfig {

	data := models.SwitchOobIpConfig{}

	if d.Gateway.ValueStringPointer() != nil {
		data.Gateway = d.Gateway.ValueStringPointer()
	}
	if d.Ip.ValueStringPointer() != nil {
		data.Ip = d.Ip.ValueStringPointer()
	}
	if d.Netmask.ValueStringPointer() != nil {
		data.Netmask = d.Netmask.ValueStringPointer()
	}
	if d.Network.ValueStringPointer() != nil {
		data.Network = d.Network.ValueStringPointer()
	}
	if !d.Node1.IsNull() && !d.Node1.IsUnknown() {
		data.Node1 = oobIpConfigNode1TerraformToSdk(ctx, d.Node1)
	}
	if d.OobIpConfigType.ValueStringPointer() != nil {
		data.Type = (*models.IpTypeEnum)(d.OobIpConfigType.ValueStringPointer())
	}
	if d.UseMgmtVrf.ValueBoolPointer() != nil {
		data.UseMgmtVrf = d.UseMgmtVrf.ValueBoolPointer()
	}
	if d.UseMgmtVrfForHostOut.ValueBoolPointer() != nil {
		data.UseMgmtVrfForHostOut = d.UseMgmtVrfForHostOut.ValueBoolPointer()
	}

	return &data
}

func oobIpConfigNode1TerraformToSdk(ctx context.Context, d basetypes.ObjectValue) *models.SwitchOobIpConfigNode1 {
	plan := NewNode1ValueMust(d.AttributeTypes(ctx), d.Attributes())
	data := models.SwitchOobIpConfigNode1{}

	if plan.Gateway.ValueStringPointer() != nil {
		data.Gateway = plan.Gateway.ValueStringPointer()
	}
	if plan.Ip.ValueStringPointer() != nil {
		data.Ip = plan.Ip.ValueStringPointer()
	}
	if plan.Netmask.ValueStringPointer() != nil {
		data.Netmask = plan.Netmask.ValueStringPointer()
	}
	if plan.Network.ValueStringPointer() != nil {
		data.Network = plan.Network.ValueStringPointer()
	}
	if plan.Node1Type.ValueStringPointer() != nil {
		data.Type = (*models.IpTypeEnum)(plan.Node1Type.ValueStringPointer())
	}
	if plan.UseMgmtVrf.ValueBoolPointer() != nil {
		data.UseMgmtVrf = plan.UseMgmtVrf.ValueBoolPointer()
	}
	if plan.UseMgmtVrfForHostOut.ValueBoolPointer() != nil {
		data.UseMgmtVrfForHostOut = plan.UseMgmtVrfForHostOut.ValueBoolPointer()
	}

	return &data
}
