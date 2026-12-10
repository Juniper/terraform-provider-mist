package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/Juniper/terraform-provider-mist/internal/resource_org_webhook"
	"github.com/Juniper/terraform-provider-mist/internal/resource_site_webhook"
)

func legacyWebhookRules(t *testing.T) types.List {
	t.Helper()
	objType := types.ObjectType{AttrTypes: map[string]attr.Type{
		"action":   types.StringType,
		"matching": types.MapType{ElemType: types.ListType{ElemType: types.StringType}},
		"topic":    types.StringType,
	}}
	matching := types.MapValueMust(types.ListType{ElemType: types.StringType}, map[string]attr.Value{
		"type": types.ListValueMust(types.StringType, []attr.Value{types.StringValue("AP_DISCONNECTED")}),
	})
	nullMatching := types.MapNull(types.ListType{ElemType: types.StringType})
	return types.ListValueMust(objType, []attr.Value{
		types.ObjectValueMust(objType.AttrTypes, map[string]attr.Value{"action": types.StringValue("permit"), "matching": matching, "topic": types.StringValue("device-events")}),
		types.ObjectValueMust(objType.AttrTypes, map[string]attr.Value{"action": types.StringValue("block"), "matching": nullMatching, "topic": types.StringValue("alarms")}),
		types.ObjectValueMust(objType.AttrTypes, map[string]attr.Value{"action": types.StringValue("block"), "matching": nullMatching, "topic": types.StringValue("device-events")}),
	})
}

func checkUpgradedRules(t *testing.T, state tfsdk.State) {
	t.Helper()
	var rules types.Map
	if diags := state.GetAttribute(context.Background(), path.Root("rules"), &rules); diags.HasError() {
		t.Fatalf("unable to read upgraded rules: %v", diags)
	}
	deviceEvents := rules.Elements()["device-events"].(types.List).Elements()
	alarms := rules.Elements()["alarms"].(types.List).Elements()
	if len(rules.Elements()) != 2 || len(deviceEvents) != 2 || len(alarms) != 1 {
		t.Fatalf("rules must be grouped by topic, got: %v", rules)
	}
	first := deviceEvents[0].(types.Object).Attributes()["action"].(types.String).ValueString()
	second := deviceEvents[1].(types.Object).Attributes()["action"].(types.String).ValueString()
	third := alarms[0].(types.Object).Attributes()["action"].(types.String).ValueString()
	if first != "accept" || second != "drop" || third != "drop" {
		t.Errorf("permit/block must be translated to accept/drop (order kept), got %s, %s, %s", first, second, third)
	}
}

func TestOrgWebhookUpgradeStateV0(t *testing.T) {
	ctx := context.Background()
	r := &orgWebhookResource{}
	var current resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &current)
	if current.Schema.Version != 1 {
		t.Fatalf("schema version must be 1, got %d", current.Schema.Version)
	}

	upgrader := r.UpgradeState(ctx)[0]
	prior := orgWebhookModelV0{
		Id: types.StringValue("id"), Name: types.StringValue("name"), OrgId: types.StringValue("org"), Url: types.StringValue("https://example.com"),
		Headers: types.MapNull(types.StringType), Oauth2Scopes: types.ListNull(types.StringType), Topics: types.ListNull(types.StringType),
		Rules: legacyWebhookRules(t),
	}
	priorState := tfsdk.State{Schema: upgrader.PriorSchema, Raw: tftypes.NewValue(upgrader.PriorSchema.Type().TerraformType(ctx), nil)}
	if diags := priorState.Set(ctx, &prior); diags.HasError() {
		t.Fatalf("unable to set prior state: %v", diags)
	}

	resp := resource.UpgradeStateResponse{State: tfsdk.State{Schema: current.Schema, Raw: tftypes.NewValue(current.Schema.Type().TerraformType(ctx), nil)}}
	upgrader.StateUpgrader(ctx, resource.UpgradeStateRequest{State: &priorState}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("upgrade failed: %v", resp.Diagnostics)
	}
	var model resource_org_webhook.OrgWebhookModel
	if diags := resp.State.Get(ctx, &model); diags.HasError() {
		t.Fatalf("unable to read upgraded state: %v", diags)
	}
	if model.Id.ValueString() != "id" || model.Name.ValueString() != "name" || model.Url.ValueString() != "https://example.com" {
		t.Errorf("other attributes must be preserved: %v", model)
	}
	checkUpgradedRules(t, resp.State)
}

func TestSiteWebhookUpgradeStateV0(t *testing.T) {
	ctx := context.Background()
	r := &siteWebhookResource{}
	var current resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &current)
	if current.Schema.Version != 1 {
		t.Fatalf("schema version must be 1, got %d", current.Schema.Version)
	}

	upgrader := r.UpgradeState(ctx)[0]
	prior := siteWebhookModelV0{
		Id: types.StringValue("id"), Name: types.StringValue("name"), SiteId: types.StringValue("site"), Url: types.StringValue("https://example.com"),
		AssetfilterIds: types.ListNull(types.StringType), Headers: types.MapNull(types.StringType), Oauth2Scopes: types.ListNull(types.StringType), Topics: types.ListNull(types.StringType),
		Rules: legacyWebhookRules(t),
	}
	priorState := tfsdk.State{Schema: upgrader.PriorSchema, Raw: tftypes.NewValue(upgrader.PriorSchema.Type().TerraformType(ctx), nil)}
	if diags := priorState.Set(ctx, &prior); diags.HasError() {
		t.Fatalf("unable to set prior state: %v", diags)
	}

	resp := resource.UpgradeStateResponse{State: tfsdk.State{Schema: current.Schema, Raw: tftypes.NewValue(current.Schema.Type().TerraformType(ctx), nil)}}
	upgrader.StateUpgrader(ctx, resource.UpgradeStateRequest{State: &priorState}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("upgrade failed: %v", resp.Diagnostics)
	}
	var model resource_site_webhook.SiteWebhookModel
	if diags := resp.State.Get(ctx, &model); diags.HasError() {
		t.Fatalf("unable to read upgraded state: %v", diags)
	}
	if model.SiteId.ValueString() != "site" || model.Name.ValueString() != "name" {
		t.Errorf("other attributes must be preserved: %v", model)
	}
	checkUpgradedRules(t, resp.State)
}
