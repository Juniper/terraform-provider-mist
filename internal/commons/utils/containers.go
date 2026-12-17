package mist_utils

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/tmunzer/mistapi-go/mistapi/models"
)

// StringOrNumberContainer is an interface for SDK types that can hold either a string or number value
type StringOrNumberContainer interface {
	AsString() (*string, bool)
	AsNumber() (*int, bool)
}

// ContainerAsString converts any SDK container type that implements StringOrNumberContainer to a Terraform StringValue
func ContainerAsString[T StringOrNumberContainer](container T) basetypes.StringValue {
	if v, ok := container.AsString(); ok && v != nil {
		return types.StringValue(*v)
	} else if v, ok := container.AsNumber(); ok && v != nil {
		return types.StringValue(fmt.Sprintf("%d", *v))
	}

	return types.StringNull()
}

// Legacy function wrappers for backward compatibility
func WlanVlanAsString(vlanId models.WlanVlanIdWithVariable) basetypes.StringValue {
	return ContainerAsString(&vlanId)
}

func VlanAsString(vlanId models.VlanIdWithVariable) basetypes.StringValue {
	return ContainerAsString(&vlanId)
}

func GatewayVlanAsString(vlanId models.GatewayPortVlanIdWithVariable) basetypes.StringValue {
	return ContainerAsString(&vlanId)
}

func WlanDynamicVlanAsString(vlanId models.WlanDynamicVlanDefaultVlanId) basetypes.StringValue {
	return ContainerAsString(&vlanId)
}

func WlanDynamicVlanDefaultVlanIdDeprecatedAsString(vlanId models.WlanDynamicVlanDefaultVlanIdDeprecated) basetypes.StringValue {
	return ContainerAsString(&vlanId)
}

func PskVlanAsString(vlanId models.PskVlanId) basetypes.StringValue {
	return ContainerAsString(&vlanId)
}

func SwitchPortUsageReauthIntervalAsString(vlanId models.SwitchPortUsageReauthInterval) basetypes.StringValue {
	return ContainerAsString(&vlanId)
}

// SwitchPortUsageReauthIntervalFromString sends an integer when the string is a canonical integer,
// and the raw string otherwise (e.g. a variable like "{{var}}").
func SwitchPortUsageReauthIntervalFromString(s string) models.SwitchPortUsageReauthInterval {
	// only canonical integers are sent as numbers (not "007", "+5" or " 5"), so the value
	// returned by Mist is identical to the configured one
	if i, err := strconv.Atoi(s); err == nil && strconv.Itoa(i) == s {
		return models.SwitchPortUsageReauthIntervalContainer.FromNumber(i)
	}
	return models.SwitchPortUsageReauthIntervalContainer.FromString(s)
}

// SwitchNetworkMulticastDisablePimAsString converts the bool-or-string SDK value to a Terraform StringValue.
func SwitchNetworkMulticastDisablePimAsString(v models.SwitchNetworkMulticastDisablePim) basetypes.StringValue {
	if b, ok := v.AsBoolean(); ok && b != nil {
		return types.StringValue(strconv.FormatBool(*b))
	}
	if s, ok := v.AsString(); ok && s != nil {
		return types.StringValue(*s)
	}
	return types.StringNull()
}

// SwitchNetworkMulticastDisablePimFromString sends a boolean only when the string is exactly
// "true"/"false" (the values returned by SwitchNetworkMulticastDisablePimAsString), and the raw
// string otherwise (e.g. a variable like "{{var}}", or other spellings such as "TRUE" or "1").
// Other spellings must stay strings, as they would be returned as "true"/"false" by Mist and
// would not match the configured value.
func SwitchNetworkMulticastDisablePimFromString(s string) models.SwitchNetworkMulticastDisablePim {
	switch s {
	case "true":
		return models.SwitchNetworkMulticastDisablePimContainer.FromBoolean(true)
	case "false":
		return models.SwitchNetworkMulticastDisablePimContainer.FromBoolean(false)
	default:
		return models.SwitchNetworkMulticastDisablePimContainer.FromString(s)
	}
}

// SwitchPortUsageServerFailRetryIntervalAsInt64 converts the int-or-string SDK value to a Terraform Int64Value.
// Non-numeric strings are returned as null.
func SwitchPortUsageServerFailRetryIntervalAsInt64(interval models.SwitchPortUsageServerFailRetryInterval) basetypes.Int64Value {
	if v, ok := interval.AsNumber(); ok && v != nil {
		return types.Int64Value(int64(*v))
	}
	if v, ok := interval.AsString(); ok && v != nil {
		if i, err := strconv.ParseInt(strings.TrimSpace(*v), 10, 64); err == nil {
			return types.Int64Value(i)
		}
	}
	return types.Int64Null()
}

func DscpAsString(vlanId models.Dscp) basetypes.StringValue {
	return ContainerAsString(&vlanId)
}

func WlanBonjourAdditionalVlanIdsAsArrayOfString(diags *diag.Diagnostics, vlanIds models.AdditionalVlanIds) basetypes.ListValue {
	var items []attr.Value
	if stringIds, stringOk := vlanIds.AsString(); stringOk && stringIds != nil {
		for _, id := range strings.Split(*stringIds, ",") {
			if id != "" {
				items = append(items, types.StringValue(id))
			}
		}
	}
	if len(items) > 0 {
		list, e := types.ListValue(basetypes.StringType{}, items)
		diags.Append(e...)
		return list
	} else {
		return types.ListNull(types.StringType)
	}
}

func WlanBonjourAdditionalVlanIds2AsArrayOfString(diags *diag.Diagnostics, vlanIds models.AdditionalVlanIds2) basetypes.ListValue {
	var items []attr.Value
	if stringIds, stringOk := vlanIds.AsString(); stringOk && stringIds != nil {
		for _, id := range strings.Split(*stringIds, ",") {
			if id != "" {
				items = append(items, types.StringValue(id))
			}
		}
	}
	if len(items) > 0 {
		list, e := types.ListValue(basetypes.StringType{}, items)
		diags.Append(e...)
		return list
	} else {
		return types.ListNull(types.StringType)
	}
}

func WlanVlanIdsAsArrayOfString(diags *diag.Diagnostics, vlanIds *models.WlanVlanIds) basetypes.ListValue {
	var items []attr.Value
	if stringIds, stringOk := vlanIds.AsString(); stringOk {
		for _, id := range strings.Split(*stringIds, ",") {
			if id != "" {
				items = append(items, types.StringValue(id))
			}
		}
	} else if arrayIds, arrayOk := vlanIds.AsArrayOfVlanIdWithVariable4(); arrayOk {
		for _, id := range *arrayIds {
			items = append(items, VlanAsString(id))
		}
	}
	list, e := types.ListValue(basetypes.StringType{}, items)
	diags.Append(e...)
	return list
}

// SiteMxtunnelApSubnetsAsArrayOfString converts the array-or-string SDK value to a Terraform ListValue.
// Strings (e.g. the "" returned when no AP subnet is configured) are returned as null, as Mist only
// applies `ap_subnets` when it is a list.
func SiteMxtunnelApSubnetsAsArrayOfString(apSubnets models.SiteMxtunnelApSubnets) basetypes.ListValue {
	if v, ok := apSubnets.AsArrayOfString(); ok && v != nil {
		return ListOfStringSdkToTerraform(*v)
	}
	return types.ListNull(types.StringType)
}

func BgpAsAsString(bgpAs *models.BgpAs) basetypes.StringValue {
	return ContainerAsString(bgpAs)
}

func BgpLocalAsAsString(bgpAs *models.BgpLocalAs) basetypes.StringValue {
	return ContainerAsString(bgpAs)
}

func RadiusCoaPortAsString(bgpAs *models.RadiusCoaPort) basetypes.StringValue {
	return ContainerAsString(bgpAs)
}

func RadiusAcctPortAsString(bgpAs *models.RadiusAcctPort) basetypes.StringValue {
	return ContainerAsString(bgpAs)
}

func RadiusAuthPortAsString(bgpAs *models.RadiusAuthPort) basetypes.StringValue {
	return ContainerAsString(bgpAs)
}

func SyslogFilesAsString(bgpAs *models.RemoteSyslogArchiveFiles) basetypes.StringValue {
	return ContainerAsString(bgpAs)
}

func SyslogPortAsString(bgpAs *models.RemoteSyslogServerPort) basetypes.StringValue {
	return ContainerAsString(bgpAs)
}

func SwitchPortUsageMacLimitAsString(bgpAs *models.SwitchPortUsageMacLimit) basetypes.StringValue {
	return ContainerAsString(bgpAs)
}

func SwitchPortOverwriteUsageMacLimitAsString(bgpAs *models.SwitchPortUsageMacLimitOverwrite) basetypes.StringValue {
	return ContainerAsString(bgpAs)
}

func SwitchPortUsageMtuAsString(bgpAs *models.SwitchPortUsageMtu) basetypes.StringValue {
	return ContainerAsString(bgpAs)
}

func SwitchMgmtMxedgeProxyPortsAsString(bgpAs *models.SwitchMgmtMxedgeProxyPort) basetypes.StringValue {
	return ContainerAsString(bgpAs)
}

func GatewayPortConfigRethIdxAsString(bgpAs *models.GatewayPortConfigRethIdx) basetypes.StringValue {
	return ContainerAsString(bgpAs)
}

func RadsecIdleTimeoutAsString(bgpAs *models.RadsecIdleTimeout) basetypes.StringValue {
	return ContainerAsString(bgpAs)
}

func SponsorLinkValidityDurationAsString(bgpAs *models.SponsorLinkValidityDuration) basetypes.StringValue {
	return ContainerAsString(bgpAs)
}

func GbpTagAsString(gbpTag models.NacTagGbpTag) basetypes.StringValue {
	return ContainerAsString(&gbpTag)
}

func WlanLimitAsString(bgpAs *models.WlanLimit) basetypes.StringValue {
	return ContainerAsString(bgpAs)
}

func ServiceDscpAsString(container *models.ServiceDscp) basetypes.StringValue {
	return ContainerAsString(container)
}

func ServiceMaxJitterAsString(container *models.ServiceMaxJitter) basetypes.StringValue {
	return ContainerAsString(container)
}

func ServiceMaxLatencyAsString(container *models.ServiceMaxLatency) basetypes.StringValue {
	return ContainerAsString(container)
}

func ServiceMaxLossAsString(container *models.ServiceMaxLoss) basetypes.StringValue {
	return ContainerAsString(container)
}

func NextHopViaAsString(via *models.NextHopVia) basetypes.StringValue {
	if via == nil {
		return types.StringNull()
	}
	if str, ok := via.AsString(); ok && str != nil {
		return types.StringValue(*str)
	} else if arr, ok := via.AsArrayOfString(); ok && arr != nil && len(*arr) > 0 {
		// If it's an array, join all elements with commas
		return types.StringValue(strings.Join(*arr, ","))
	}
	return types.StringNull()
}
