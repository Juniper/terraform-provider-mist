package resource_org_deviceprofile_switch

import (
	"context"

	"github.com/tmunzer/mistapi-go/mistapi/models"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

func oobIpConfigsSdkToTerraform(ctx context.Context, diags *diag.Diagnostics, d *models.SwitchOobIpConfig) OobIpConfigValue {
	var gateway basetypes.StringValue
	var ip basetypes.StringValue
	var netmask basetypes.StringValue
	var network basetypes.StringValue
	var node1 = types.ObjectNull(Node1Value{}.AttributeTypes(ctx))
	var typeOob = types.StringValue("dhcp")
	var useMgmtVrf basetypes.BoolValue
	var useMgmtVrfForHostOut basetypes.BoolValue

	if d != nil && d.Gateway != nil {
		gateway = types.StringValue(*d.Gateway)
	}
	if d != nil && d.Ip != nil {
		ip = types.StringValue(*d.Ip)
	}
	if d != nil && d.Netmask != nil {
		netmask = types.StringValue(*d.Netmask)
	}
	if d != nil && d.Network != nil {
		network = types.StringValue(*d.Network)
	}
	if d != nil && d.Node1 != nil {
		node1 = oobIpConfigNode1SdkToTerraform(ctx, diags, d.Node1)
	}
	if d != nil && d.Type != nil {
		typeOob = types.StringValue(string(*d.Type))
	}
	if d != nil && d.UseMgmtVrf != nil {
		useMgmtVrf = types.BoolValue(*d.UseMgmtVrf)
	}
	if d != nil && d.UseMgmtVrfForHostOut != nil {
		useMgmtVrfForHostOut = types.BoolValue(*d.UseMgmtVrfForHostOut)
	}

	dataMapValue := map[string]attr.Value{
		"gateway":                   gateway,
		"ip":                        ip,
		"netmask":                   netmask,
		"network":                   network,
		"node1":                     node1,
		"type":                      typeOob,
		"use_mgmt_vrf":              useMgmtVrf,
		"use_mgmt_vrf_for_host_out": useMgmtVrfForHostOut,
	}
	data, e := NewOobIpConfigValue(OobIpConfigValue{}.AttributeTypes(ctx), dataMapValue)
	diags.Append(e...)

	return data
}

func oobIpConfigNode1SdkToTerraform(ctx context.Context, diags *diag.Diagnostics, d *models.SwitchOobIpConfigNode1) basetypes.ObjectValue {
	var gateway basetypes.StringValue
	var ip basetypes.StringValue
	var netmask basetypes.StringValue
	var network basetypes.StringValue
	var typeNode1 basetypes.StringValue
	var useMgmtVrf basetypes.BoolValue
	var useMgmtVrfForHostOut basetypes.BoolValue

	if d.Gateway != nil {
		gateway = types.StringValue(*d.Gateway)
	}
	if d.Ip != nil {
		ip = types.StringValue(*d.Ip)
	}
	if d.Netmask != nil {
		netmask = types.StringValue(*d.Netmask)
	}
	if d.Network != nil {
		network = types.StringValue(*d.Network)
	}
	if d.Type != nil {
		typeNode1 = types.StringValue(string(*d.Type))
	}
	if d.UseMgmtVrf != nil {
		useMgmtVrf = types.BoolValue(*d.UseMgmtVrf)
	}
	if d.UseMgmtVrfForHostOut != nil {
		useMgmtVrfForHostOut = types.BoolValue(*d.UseMgmtVrfForHostOut)
	}

	dataMapValue := map[string]attr.Value{
		"gateway":                   gateway,
		"ip":                        ip,
		"netmask":                   netmask,
		"network":                   network,
		"type":                      typeNode1,
		"use_mgmt_vrf":              useMgmtVrf,
		"use_mgmt_vrf_for_host_out": useMgmtVrfForHostOut,
	}
	data, e := NewNode1Value(Node1Value{}.AttributeTypes(ctx), dataMapValue)
	diags.Append(e...)
	o, e := data.ToObjectValue(ctx)
	diags.Append(e...)

	return o
}
