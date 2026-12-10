package resource_device_ap

import (
	"github.com/tmunzer/mistapi-go/mistapi/models"

	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

func vostioNetworksTerraformToSdk(d basetypes.MapValue) map[string]models.ApVostioNetwork {
	data := make(map[string]models.ApVostioNetwork)
	for key, value := range d.Elements() {
		var valueInterface interface{} = value
		plan := valueInterface.(NetworksValue)

		network := models.ApVostioNetwork{}
		if plan.BrokerEndpoint.ValueStringPointer() != nil {
			network.BrokerEndpoint = plan.BrokerEndpoint.ValueStringPointer()
		}
		if plan.ClientCert.ValueStringPointer() != nil {
			network.ClientCert = plan.ClientCert.ValueStringPointer()
		}
		if plan.ClientKey.ValueStringPointer() != nil {
			network.ClientKey = plan.ClientKey.ValueStringPointer()
		}
		if plan.Name.ValueStringPointer() != nil {
			network.Name = plan.Name.ValueStringPointer()
		}
		if plan.Port.ValueInt64Pointer() != nil {
			network.Port = models.ToPointer(int(plan.Port.ValueInt64()))
		}
		data[key] = network
	}
	return data
}

func vostioTerraformToSdk(d VostioValue) *models.ApVostio {
	data := models.ApVostio{}

	if !d.Networks.IsNull() && !d.Networks.IsUnknown() {
		data.Networks = vostioNetworksTerraformToSdk(d.Networks)
	}

	return &data
}
