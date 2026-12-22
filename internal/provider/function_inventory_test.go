package provider

import (
	"testing"

	"github.com/Juniper/terraform-provider-mist/internal/resource_org_inventory"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

func TestInventoryFunctionsDecodeArgument(t *testing.T) {
	ctx := t.Context()
	const (
		deviceID  = "00000000-0000-0000-1000-001122334455"
		chassisID = "00000000-0000-0000-1000-001122334466"
		siteID    = "00000000-0000-0000-0000-000000000001"
		orgID     = "00000000-0000-0000-0000-000000000002"
	)
	deviceType := resource_org_inventory.InventoryValue{}.Type(ctx)
	deviceAttrs := resource_org_inventory.InventoryValue{}.AttributeTypes(ctx)
	device := resource_org_inventory.NewInventoryValueMust(deviceAttrs, map[string]attr.Value{
		"claim_code":             types.StringValue("TEST1234ABC5678"),
		"deviceprofile_id":       types.StringNull(),
		"hostname":               types.StringNull(),
		"id":                     types.StringValue(deviceID),
		"mac":                    types.StringValue("001122334455"),
		"model":                  types.StringNull(),
		"org_id":                 types.StringValue(orgID),
		"serial":                 types.StringValue("TEST-SERIAL"),
		"site_id":                types.StringValue(siteID),
		"type":                   types.StringValue("switch"),
		"unclaim_when_destroyed": types.BoolValue(false),
		"vc_mac":                 types.StringValue("001122334466"),
	})
	devices := types.MapValueMust(deviceType, map[string]attr.Value{"001122334455": device})

	for _, tc := range []struct {
		name string
		fn   function.Function
		key  string
		id   string
	}{
		{"claim_code", NewSearchInventoryByClaimcodeFunction(), "test1234abc5678", deviceID},
		{"mac", NewSearchInventoryByMacFunction(), "001122334455", deviceID},
		{"serial", NewSearchInventoryBySerialFunction(), "test-serial", deviceID},
		{"vc_claim_code", NewSearchVcByMemberClaimcodeFunction(), "test1234abc5678", chassisID},
		{"vc_serial", NewSearchVcByMemberSerialFunction(), "test-serial", chassisID},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var definition function.DefinitionResponse
			tc.fn.Definition(ctx, function.DefinitionRequest{}, &definition)
			parameter := definition.Definition.Parameters[0].(function.ObjectParameter)
			input := types.ObjectValueMust(parameter.AttributeTypes, map[string]attr.Value{
				"org_id":    types.StringValue(orgID),
				"inventory": devices,
			})
			req := function.RunRequest{
				Arguments: function.NewArgumentsData([]attr.Value{input, types.StringValue(tc.key)}),
			}
			resp := function.RunResponse{Result: function.NewResultData(types.ObjectUnknown(deviceAttrs))}
			tc.fn.Run(ctx, req, &resp)
			if resp.Error != nil {
				t.Fatal(resp.Error)
			}
			result, ok := resp.Result.Value().(basetypes.ObjectValuable)
			if !ok {
				t.Fatalf("expected a device object, got %T", resp.Result.Value())
			}
			obj, diags := result.ToObjectValue(ctx)
			if diags.HasError() {
				t.Fatal(diags)
			}
			attrs := obj.Attributes()
			if !types.StringValue(tc.id).Equal(attrs["id"]) || !types.StringValue(siteID).Equal(attrs["site_id"]) {
				t.Fatalf("got id %v and site_id %v, want %q and %q", attrs["id"], attrs["site_id"], tc.id, siteID)
			}
		})
	}
}
