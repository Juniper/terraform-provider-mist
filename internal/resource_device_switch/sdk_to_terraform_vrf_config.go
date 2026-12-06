package resource_device_switch

import (
	"context"

	"github.com/tmunzer/mistapi-go/mistapi/models"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"

	mistutils "github.com/Juniper/terraform-provider-mist/internal/commons/utils"
)

func vrfConfigSdkToTerraform(ctx context.Context, diags *diag.Diagnostics, d *models.SwitchVrfConfig) VrfConfigValue {

	var enabled basetypes.BoolValue
	var vrfs = types.MapNull(VrfsValue{}.Type(ctx))

	if d != nil && d.Enabled != nil {
		enabled = types.BoolValue(*d.Enabled)
	}
	if d != nil && len(d.Vrfs) > 0 {
		vrfs = vrfConfigVrfsSdkToTerraform(ctx, diags, d.Vrfs)
	}

	dataMapValue := map[string]attr.Value{
		"enabled": enabled,
		"vrfs":    vrfs,
	}
	data, e := NewVrfConfigValue(VrfConfigValue{}.AttributeTypes(ctx), dataMapValue)
	diags.Append(e...)

	return data
}

func vrfConfigVrfsSdkToTerraform(ctx context.Context, diags *diag.Diagnostics, m map[string]models.SwitchVrfConfigVrf) basetypes.MapValue {
	mapItemValue := make(map[string]attr.Value)
	for k, d := range m {
		var loopbackIp basetypes.StringValue

		if d.LoopbackIp != nil {
			loopbackIp = types.StringValue(*d.LoopbackIp)
		}

		dataMapValue := map[string]attr.Value{
			"loopback_ip": loopbackIp,
		}
		data, e := NewVrfsValue(VrfsValue{}.AttributeTypes(ctx), dataMapValue)
		diags.Append(e...)

		mapItemValue[k] = data
	}

	stateResult, e := types.MapValueFrom(ctx, VrfsValue{}.Type(ctx), mapItemValue)
	diags.Append(e...)
	return stateResult
}

func vrfInstanceExtraRouteSdkToTerraform(ctx context.Context, diags *diag.Diagnostics, m map[string]models.VrfExtraRoute) basetypes.MapValue {
	mapItemValue := make(map[string]attr.Value)
	for k, d := range m {
		var via basetypes.StringValue

		if d.Via != nil {
			via = types.StringValue(*d.Via)
		}

		dataMapValue := map[string]attr.Value{
			"via": via,
		}
		data, e := NewVrfExtraRoutesValue(VrfExtraRoutesValue{}.AttributeTypes(ctx), dataMapValue)
		diags.Append(e...)

		mapItemValue[k] = data
	}

	stateResult, e := types.MapValueFrom(ctx, VrfExtraRoutesValue{}.Type(ctx), mapItemValue)
	diags.Append(e...)
	return stateResult
}

func vrfInstanceExtraRoute6SdkToTerraform(ctx context.Context, diags *diag.Diagnostics, m map[string]models.VrfExtraRoute6) basetypes.MapValue {
	mapItemValue := make(map[string]attr.Value)
	for k, d := range m {
		var via basetypes.StringValue

		if d.Via != nil {
			via = types.StringValue(*d.Via)
		}

		dataMapValue := map[string]attr.Value{
			"via": via,
		}
		data, e := NewVrfExtraRoutes6Value(VrfExtraRoutes6Value{}.AttributeTypes(ctx), dataMapValue)
		diags.Append(e...)

		mapItemValue[k] = data
	}
	stateResult, e := types.MapValueFrom(ctx, VrfExtraRoutes6Value{}.Type(ctx), mapItemValue)
	diags.Append(e...)
	return stateResult
}

func vrfInstancesSdkToTerraform(ctx context.Context, diags *diag.Diagnostics, m map[string]models.SwitchVrfInstance) basetypes.MapValue {

	dataMapValue := make(map[string]attr.Value)
	for k, d := range m {
		var evpnAutoLoopbackSubnet basetypes.StringValue
		var evpnAutoLoopbackSubnet6 basetypes.StringValue
		var extraRoutes = types.MapNull(VrfExtraRoutesValue{}.Type(ctx))
		var extraRoutes6 = types.MapNull(VrfExtraRoutes6Value{}.Type(ctx))
		var multicastConfig = types.ObjectNull(MulticastConfigValue{}.AttributeTypes(ctx))
		var networks = mistutils.ListOfStringSdkToTerraformEmpty()

		if d.EvpnAutoLoopbackSubnet != nil {
			evpnAutoLoopbackSubnet = types.StringValue(*d.EvpnAutoLoopbackSubnet)
		}
		if d.EvpnAutoLoopbackSubnet6 != nil {
			evpnAutoLoopbackSubnet6 = types.StringValue(*d.EvpnAutoLoopbackSubnet6)
		}
		if len(d.ExtraRoutes) > 0 {
			extraRoutes = vrfInstanceExtraRouteSdkToTerraform(ctx, diags, d.ExtraRoutes)
		}
		if len(d.ExtraRoutes6) > 0 {
			extraRoutes6 = vrfInstanceExtraRoute6SdkToTerraform(ctx, diags, d.ExtraRoutes6)
		}
		if d.MulticastConfig != nil {
			var anycastRp basetypes.BoolValue
			var pegEnabled basetypes.BoolValue
			var rpIp basetypes.StringValue
			var rpMac basetypes.StringValue
			var sbdSubnet basetypes.StringValue
			var sbdVlanId basetypes.Int64Value
			var sbdWanRpf basetypes.BoolValue
			if d.MulticastConfig.AnycastRp != nil {
				anycastRp = types.BoolValue(*d.MulticastConfig.AnycastRp)
			}
			if d.MulticastConfig.PegEnabled != nil {
				pegEnabled = types.BoolValue(*d.MulticastConfig.PegEnabled)
			}
			if d.MulticastConfig.RpIp != nil {
				rpIp = types.StringValue(*d.MulticastConfig.RpIp)
			}
			if d.MulticastConfig.RpMac != nil {
				rpMac = types.StringValue(*d.MulticastConfig.RpMac)
			}
			if d.MulticastConfig.SbdSubnet != nil {
				sbdSubnet = types.StringValue(*d.MulticastConfig.SbdSubnet)
			}
			if d.MulticastConfig.SbdVlanId != nil {
				sbdVlanId = types.Int64Value(int64(*d.MulticastConfig.SbdVlanId))
			}
			if d.MulticastConfig.SbdWanRpf != nil {
				sbdWanRpf = types.BoolValue(*d.MulticastConfig.SbdWanRpf)
			}
			mcv, e := NewMulticastConfigValue(MulticastConfigValue{}.AttributeTypes(ctx), map[string]attr.Value{
				"anycast_rp":  anycastRp,
				"peg_enabled": pegEnabled,
				"rp_ip":       rpIp,
				"rp_mac":      rpMac,
				"sbd_subnet":  sbdSubnet,
				"sbd_vlan_id": sbdVlanId,
				"sbd_wan_rpf": sbdWanRpf,
			})
			diags.Append(e...)
			o, e2 := mcv.ToObjectValue(ctx)
			diags.Append(e2...)
			multicastConfig = o
		}
		if d.Networks != nil {
			networks = mistutils.ListOfStringSdkToTerraform(d.Networks)
		}

		vrfMapValue := map[string]attr.Value{
			"evpn_auto_loopback_subnet":  evpnAutoLoopbackSubnet,
			"evpn_auto_loopback_subnet6": evpnAutoLoopbackSubnet6,
			"extra_routes":               extraRoutes,
			"extra_routes6":              extraRoutes6,
			"multicast_config":           multicastConfig,
			"networks":                   networks,
		}
		data, e := NewVrfInstancesValue(VrfInstancesValue{}.AttributeTypes(ctx), vrfMapValue)
		diags.Append(e...)

		dataMapValue[k] = data
	}

	stateResult, e := types.MapValueFrom(ctx, VrfInstancesValue{}.Type(ctx), dataMapValue)
	diags.Append(e...)
	return stateResult
}
