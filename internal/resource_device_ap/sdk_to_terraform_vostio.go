package resource_device_ap

import (
	"context"

	"github.com/tmunzer/mistapi-go/mistapi/models"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

// vostioPreviousClientKeys returns the `client_key` of each network of the previous plan or state.
// `client_key` is write-only: it is never returned by Mist, so the configured value has to be preserved.
func vostioPreviousClientKeys(previous VostioValue) map[string]basetypes.StringValue {
	clientKeys := make(map[string]basetypes.StringValue)
	if previous.IsNull() || previous.IsUnknown() || previous.Networks.IsNull() || previous.Networks.IsUnknown() {
		return clientKeys
	}
	for k, v := range previous.Networks.Elements() {
		var vInterface interface{} = v
		if network, ok := vInterface.(NetworksValue); ok && !network.ClientKey.IsNull() && !network.ClientKey.IsUnknown() {
			clientKeys[k] = network.ClientKey
		}
	}
	return clientKeys
}

func vostioNetworksSdkToTerraform(ctx context.Context, diags *diag.Diagnostics, m map[string]models.ApVostioNetwork, previousClientKeys map[string]basetypes.StringValue) basetypes.MapValue {
	stateValueMap := make(map[string]attr.Value)
	for k, d := range m {
		var brokerEndpoint basetypes.StringValue
		var clientCert basetypes.StringValue
		var clientKey basetypes.StringValue
		var name basetypes.StringValue
		var port basetypes.Int64Value

		if d.BrokerEndpoint != nil {
			brokerEndpoint = types.StringValue(*d.BrokerEndpoint)
		}
		if d.ClientCert != nil {
			clientCert = types.StringValue(*d.ClientCert)
		}
		if d.ClientKey != nil {
			clientKey = types.StringValue(*d.ClientKey)
		} else if previousClientKey, ok := previousClientKeys[k]; ok {
			clientKey = previousClientKey
		}
		if d.Name != nil {
			name = types.StringValue(*d.Name)
		}
		if d.Port != nil {
			port = types.Int64Value(int64(*d.Port))
		}

		dataMapValue := map[string]attr.Value{
			"broker_endpoint": brokerEndpoint,
			"client_cert":     clientCert,
			"client_key":      clientKey,
			"name":            name,
			"port":            port,
		}
		data, e := NewNetworksValue(NetworksValue{}.AttributeTypes(ctx), dataMapValue)
		diags.Append(e...)

		stateValueMap[k] = data
	}
	stateResult, e := types.MapValueFrom(ctx, NetworksValue{}.Type(ctx), stateValueMap)
	diags.Append(e...)
	return stateResult
}

func vostioSdkToTerraform(ctx context.Context, diags *diag.Diagnostics, d *models.ApVostio, previous VostioValue) VostioValue {
	var networks = types.MapNull(NetworksValue{}.Type(ctx))

	if d.Networks != nil {
		networks = vostioNetworksSdkToTerraform(ctx, diags, d.Networks, vostioPreviousClientKeys(previous))
	}

	dataMapValue := map[string]attr.Value{
		"networks": networks,
	}
	data, e := NewVostioValue(VostioValue{}.AttributeTypes(ctx), dataMapValue)
	diags.Append(e...)

	return data
}
