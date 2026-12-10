package resource_org_deviceprofile_switch

import (
	"context"

	"github.com/tmunzer/mistapi-go/mistapi/models"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"

	mistutils "github.com/Juniper/terraform-provider-mist/internal/commons/utils"
)

func switchMgmtProtectCustomReSdkToTerraform(ctx context.Context, diags *diag.Diagnostics, l []models.ProtectReCustom) basetypes.ListValue {
	var dataList []CustomValue

	for _, d := range l {

		var portRange basetypes.StringValue
		var protocol basetypes.StringValue
		var subnets = mistutils.ListOfStringSdkToTerraformEmpty()

		if d.PortRange != nil {
			portRange = types.StringValue(*d.PortRange)
		}
		if d.Protocol != nil {
			protocol = types.StringValue(string(*d.Protocol))
		}
		if d.Subnets != nil {
			subnets = mistutils.ListOfStringSdkToTerraform(d.Subnets)
		}

		dataMapValue := map[string]attr.Value{
			"port_range": portRange,
			"protocol":   protocol,
			"subnets":    subnets,
		}
		data, e := NewCustomValue(CustomValue{}.AttributeTypes(ctx), dataMapValue)
		diags.Append(e...)

		dataList = append(dataList, data)
	}
	datalistType := CustomValue{}.Type(ctx)
	r, e := types.ListValueFrom(ctx, datalistType, dataList)
	diags.Append(e...)

	return r
}

func switchMgmtProtectReSdkToTerraform(ctx context.Context, diags *diag.Diagnostics, d *models.ProtectRe) basetypes.ObjectValue {

	var allowedServices = basetypes.NewListValueMust(basetypes.StringType{}, []attr.Value{})
	var custom = basetypes.NewListValueMust(CustomValue{}.Type(ctx), []attr.Value{})
	var enabled basetypes.BoolValue
	var hitCount basetypes.BoolValue
	var trustedHosts = basetypes.NewListValueMust(basetypes.StringType{}, []attr.Value{})

	if d.AllowedServices != nil {
		var items []attr.Value
		var itemsType attr.Type = basetypes.StringType{}
		for _, item := range d.AllowedServices {
			items = append(items, types.StringValue(string(item)))
		}
		list, _ := types.ListValue(itemsType, items)
		allowedServices = list
	}
	if d.Custom != nil {
		custom = switchMgmtProtectCustomReSdkToTerraform(ctx, diags, d.Custom)
	}
	if d.Enabled != nil {
		enabled = types.BoolValue(*d.Enabled)
	}
	if d.HitCount != nil {
		hitCount = types.BoolValue(*d.HitCount)
	}
	if d.TrustedHosts != nil {
		trustedHosts = mistutils.ListOfStringSdkToTerraform(d.TrustedHosts)
	}

	dataMapValue := map[string]attr.Value{
		"allowed_services": allowedServices,
		"custom":           custom,
		"enabled":          enabled,
		"hit_count":        hitCount,
		"trusted_hosts":    trustedHosts,
	}
	data, e := NewProtectReValue(ProtectReValue{}.AttributeTypes(ctx), dataMapValue)
	diags.Append(e...)

	o, e := data.ToObjectValue(ctx)
	diags.Append(e...)
	return o
}

func switchMgmtTacacsAcctSdkToTerraform(ctx context.Context, diags *diag.Diagnostics, l []models.TacacsAcctServer) basetypes.ListValue {

	var acctValueList []attr.Value
	for _, d := range l {
		var host basetypes.StringValue
		var port basetypes.StringValue
		var secret basetypes.StringValue
		var timeout basetypes.Int64Value

		if d.Host != nil {
			host = types.StringValue(*d.Host)
		}
		if d.Port != nil {
			port = types.StringValue(*d.Port)
		}
		if d.Secret != nil {
			secret = types.StringValue(*d.Secret)
		}
		if d.Timeout != nil {
			timeout = types.Int64Value(int64(*d.Timeout))
		}

		dataMapValue := map[string]attr.Value{
			"host":    host,
			"port":    port,
			"secret":  secret,
			"timeout": timeout,
		}
		data, e := NewTacacctServersValue(TacacctServersValue{}.AttributeTypes(ctx), dataMapValue)
		diags.Append(e...)

		acctValueList = append(acctValueList, data)
	}

	acctStateListType := TacacctServersValue{}.Type(ctx)
	acctStateList, e := types.ListValueFrom(ctx, acctStateListType, acctValueList)
	diags.Append(e...)

	return acctStateList
}

func switchMgmtTacacsAuthSdkToTerraform(ctx context.Context, diags *diag.Diagnostics, l []models.TacacsAuthServer) basetypes.ListValue {

	var acctValueList []attr.Value
	for _, d := range l {

		var host basetypes.StringValue
		var port basetypes.StringValue
		var secret basetypes.StringValue
		var timeout basetypes.Int64Value

		if d.Host != nil {
			host = types.StringValue(*d.Host)
		}
		if d.Port != nil {
			port = types.StringValue(*d.Port)
		}
		if d.Secret != nil {
			secret = types.StringValue(*d.Secret)
		}
		if d.Timeout != nil {
			timeout = types.Int64Value(int64(*d.Timeout))
		}

		dataMapValue := map[string]attr.Value{
			"host":    host,
			"port":    port,
			"secret":  secret,
			"timeout": timeout,
		}
		data, e := NewTacplusServersValue(TacplusServersValue{}.AttributeTypes(ctx), dataMapValue)
		diags.Append(e...)

		acctValueList = append(acctValueList, data)
	}

	acctStateListType := TacplusServersValue{}.Type(ctx)
	acctStateList, e := types.ListValueFrom(ctx, acctStateListType, acctValueList)
	diags.Append(e...)

	return acctStateList
}

func switchMgmtTacacsSdkToTerraform(ctx context.Context, diags *diag.Diagnostics, d *models.Tacacs) basetypes.ObjectValue {

	var defaultRole basetypes.StringValue
	var enabled basetypes.BoolValue
	var network basetypes.StringValue
	var acctServers = types.ListNull(TacacctServersValue{}.Type(ctx))
	var tacplusServers = types.ListNull(TacplusServersValue{}.Type(ctx))

	if d != nil {
		if d.DefaultRole != nil {
			defaultRole = types.StringValue(string(*d.DefaultRole))
		}
		if d.Enabled != nil {
			enabled = types.BoolValue(*d.Enabled)
		}
		if d.Network != nil {
			network = types.StringValue(*d.Network)
		}
		acctServers = switchMgmtTacacsAcctSdkToTerraform(ctx, diags, d.AcctServers)
		tacplusServers = switchMgmtTacacsAuthSdkToTerraform(ctx, diags, d.TacplusServers)

	}

	dataMapValue := map[string]attr.Value{
		"default_role":    defaultRole,
		"enabled":         enabled,
		"network":         network,
		"acct_servers":    acctServers,
		"tacplus_servers": tacplusServers,
	}
	data, e := NewTacacsValue(TacacsValue{}.AttributeTypes(ctx), dataMapValue)
	diags.Append(e...)

	o, e := data.ToObjectValue(ctx)
	diags.Append(e...)
	return o
}

func switchMgmtRadiusAuthServersSdkToTerraform(ctx context.Context, diags *diag.Diagnostics, l []models.SwitchMgmtRadiusAuthServer) basetypes.ListValue {

	var authValueList []attr.Value
	for _, d := range l {
		var id basetypes.StringValue
		var port basetypes.StringValue

		host := types.StringValue(d.Host)
		secret := types.StringValue(d.Secret)
		if d.Id != nil {
			id = types.StringValue(d.Id.String())
		}
		if d.Port != nil {
			port = mistutils.RadiusAuthPortAsString(d.Port)
		}

		dataMapValue := map[string]attr.Value{
			"host":   host,
			"id":     id,
			"port":   port,
			"secret": secret,
		}
		data, e := NewRadiusAuthServersValue(RadiusAuthServersValue{}.AttributeTypes(ctx), dataMapValue)
		diags.Append(e...)

		authValueList = append(authValueList, data)
	}

	authStateListType := RadiusAuthServersValue{}.Type(ctx)
	authStateList, e := types.ListValueFrom(ctx, authStateListType, authValueList)
	diags.Append(e...)

	return authStateList
}

func switchMgmtRadiusSdkToTerraform(ctx context.Context, diags *diag.Diagnostics, d *models.SwitchRadius) basetypes.ObjectValue {

	var authServers = types.ListNull(RadiusAuthServersValue{}.Type(ctx))
	var authServersRetries basetypes.Int64Value
	var authServersTimeout basetypes.Int64Value
	var enabled basetypes.BoolValue
	var network basetypes.StringValue
	var useDifferentRadius basetypes.BoolValue

	if d != nil {
		if d.AuthServers != nil {
			authServers = switchMgmtRadiusAuthServersSdkToTerraform(ctx, diags, d.AuthServers)
		}
		if d.AuthServersRetries != nil {
			authServersRetries = types.Int64Value(int64(*d.AuthServersRetries))
		}
		if d.AuthServersTimeout != nil {
			authServersTimeout = types.Int64Value(int64(*d.AuthServersTimeout))
		}
		if d.Enabled != nil {
			enabled = types.BoolValue(*d.Enabled)
		}
		if d.Network != nil {
			network = types.StringValue(*d.Network)
		}
		if d.UseDifferentRadius != nil {
			useDifferentRadius = types.BoolValue(*d.UseDifferentRadius)
		}
	}

	dataMapValue := map[string]attr.Value{
		"auth_servers":         authServers,
		"auth_servers_retries": authServersRetries,
		"auth_servers_timeout": authServersTimeout,
		"enabled":              enabled,
		"network":              network,
		"use_different_radius": useDifferentRadius,
	}
	data, e := NewRadiusValue(RadiusValue{}.AttributeTypes(ctx), dataMapValue)
	diags.Append(e...)

	o, e := data.ToObjectValue(ctx)
	diags.Append(e...)
	return o
}

func switchLocalAccountUserSdkToTerraform(ctx context.Context, diags *diag.Diagnostics, m map[string]models.ConfigSwitchLocalAccountsUser) basetypes.MapValue {
	dataMapValue := make(map[string]attr.Value)
	for k, d := range m {
		var password basetypes.StringValue
		var role basetypes.StringValue

		if d.Password != nil {
			password = types.StringValue(*d.Password)
		}
		if d.Role != nil {
			role = types.StringValue(string(*d.Role))
		}

		itemMapAttrType := LocalAccountsValue{}.AttributeTypes(ctx)
		itemMapValue := map[string]attr.Value{
			"password": password,
			"role":     role,
		}
		data, e := NewLocalAccountsValue(itemMapAttrType, itemMapValue)
		diags.Append(e...)

		dataMapValue[k] = data
	}
	stateType := LocalAccountsValue{}.Type(ctx)
	stateResult, e := types.MapValueFrom(ctx, stateType, dataMapValue)
	diags.Append(e...)
	return stateResult
}

func switchMgmtSdkToTerraform(ctx context.Context, diags *diag.Diagnostics, d *models.SwitchMgmt) SwitchMgmtValue {

	var apAffinityThreshold basetypes.Int64Value
	var cliBanner basetypes.StringValue
	var cliIdleTimeout basetypes.Int64Value
	var configRevertTimer basetypes.Int64Value
	var dhcpOptionFqdn basetypes.BoolValue
	var disableOobDownAlarm basetypes.BoolValue
	var enableHwResourceMonitor basetypes.BoolValue
	var fipsEnabled basetypes.BoolValue
	var localAccounts = types.MapNull(LocalAccountsValue{}.Type(ctx))
	var mxedgeProxyHost basetypes.StringValue
	var mxedgeProxyPort basetypes.StringValue
	var protectRe = types.ObjectNull(ProtectReValue{}.AttributeTypes(ctx))
	var radius = types.ObjectNull(RadiusValue{}.AttributeTypes(ctx))
	var removeExistingConfigs basetypes.BoolValue
	var rootPassword basetypes.StringValue
	var tacacs = types.ObjectNull(TacacsValue{}.AttributeTypes(ctx))
	var useMxedgeProxy basetypes.BoolValue

	if d != nil {
		if d.ApAffinityThreshold != nil {
			apAffinityThreshold = types.Int64Value(int64(*d.ApAffinityThreshold))
		}
		if d.CliBanner != nil {
			cliBanner = types.StringValue(*d.CliBanner)
		}
		if d.ConfigRevertTimer != nil {
			configRevertTimer = types.Int64Value(int64(*d.ConfigRevertTimer))
		}
		if d.CliIdleTimeout != nil {
			cliIdleTimeout = types.Int64Value(int64(*d.CliIdleTimeout))
		}
		if d.DhcpOptionFqdn != nil {
			dhcpOptionFqdn = types.BoolValue(*d.DhcpOptionFqdn)
		}
		if d.DisableOobDownAlarm != nil {
			disableOobDownAlarm = types.BoolValue(*d.DisableOobDownAlarm)
		}
		if d.EnableHwResourceMonitor != nil {
			enableHwResourceMonitor = types.BoolValue(*d.EnableHwResourceMonitor)
		}
		if d.FipsEnabled != nil {
			fipsEnabled = types.BoolValue(*d.FipsEnabled)
		}
		if d.LocalAccounts != nil {
			localAccounts = switchLocalAccountUserSdkToTerraform(ctx, diags, d.LocalAccounts)
		}
		if d.MxedgeProxyHost != nil {
			mxedgeProxyHost = types.StringValue(*d.MxedgeProxyHost)
		}
		if d.MxedgeProxyPort != nil {
			mxedgeProxyPort = mistutils.SwitchMgmtMxedgeProxyPortsAsString(d.MxedgeProxyPort)
		}
		if d.ProtectRe != nil {
			protectRe = switchMgmtProtectReSdkToTerraform(ctx, diags, d.ProtectRe)
		}
		if d.Radius != nil {
			radius = switchMgmtRadiusSdkToTerraform(ctx, diags, d.Radius)
		}
		if d.RemoveExistingConfigs != nil {
			removeExistingConfigs = types.BoolValue(*d.RemoveExistingConfigs)
		}
		if d.RootPassword != nil {
			rootPassword = types.StringValue(*d.RootPassword)
		}
		if d.Tacacs != nil {
			tacacs = switchMgmtTacacsSdkToTerraform(ctx, diags, d.Tacacs)
		}
		if d.UseMxedgeProxy != nil {
			useMxedgeProxy = types.BoolValue(*d.UseMxedgeProxy)
		}
	}

	dataMapValue := map[string]attr.Value{
		"ap_affinity_threshold":      apAffinityThreshold,
		"cli_banner":                 cliBanner,
		"cli_idle_timeout":           cliIdleTimeout,
		"config_revert_timer":        configRevertTimer,
		"dhcp_option_fqdn":           dhcpOptionFqdn,
		"disable_oob_down_alarm":     disableOobDownAlarm,
		"enable_hw_resource_monitor": enableHwResourceMonitor,
		"fips_enabled":               fipsEnabled,
		"local_accounts":             localAccounts,
		"mxedge_proxy_host":          mxedgeProxyHost,
		"mxedge_proxy_port":          mxedgeProxyPort,
		"protect_re":                 protectRe,
		"radius":                     radius,
		"remove_existing_configs":    removeExistingConfigs,
		"root_password":              rootPassword,
		"tacacs":                     tacacs,
		"use_mxedge_proxy":           useMxedgeProxy,
	}
	data, e := NewSwitchMgmtValue(SwitchMgmtValue{}.AttributeTypes(ctx), dataMapValue)
	diags.Append(e...)

	return data
}
