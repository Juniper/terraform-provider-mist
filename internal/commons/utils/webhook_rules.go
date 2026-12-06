package mist_utils

import (
	"context"

	"github.com/tmunzer/mistapi-go/mistapi/models"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

var webhookRuleMatchingType = types.MapType{ElemType: types.ListType{ElemType: types.StringType}}

var webhookRuleObjectType = types.ObjectType{
	AttrTypes: map[string]attr.Type{
		"action":   types.StringType,
		"matching": webhookRuleMatchingType,
	},
}

// WebhookRulesType is the element type of the webhook `rules` attribute: map<topic, list<rule>>
var WebhookRulesType = types.ListType{ElemType: webhookRuleObjectType}

func WebhookRulesSdkToTerraform(ctx context.Context, diags *diag.Diagnostics, data map[string][]models.WebhookRule) basetypes.MapValue {
	topics := make(map[string]attr.Value)
	for topic, rules := range data {
		var ruleValues []attr.Value
		for _, r := range rules {
			var matching = types.MapNull(types.ListType{ElemType: types.StringType})
			if r.Matching != nil {
				m := make(map[string]attr.Value)
				for k, v := range r.Matching {
					m[k] = ListOfStringSdkToTerraform(v)
				}
				mv, e := types.MapValue(types.ListType{ElemType: types.StringType}, m)
				diags.Append(e...)
				matching = mv
			}
			rv, e := types.ObjectValue(webhookRuleObjectType.AttrTypes, map[string]attr.Value{
				"action":   types.StringValue(string(r.Action)),
				"matching": matching,
			})
			diags.Append(e...)
			ruleValues = append(ruleValues, rv)
		}
		lv, e := types.ListValue(webhookRuleObjectType, ruleValues)
		diags.Append(e...)
		topics[topic] = lv
	}
	result, e := types.MapValue(WebhookRulesType, topics)
	diags.Append(e...)
	return result
}

func WebhookRulesTerraformToSdk(data basetypes.MapValue) map[string][]models.WebhookRule {
	result := make(map[string][]models.WebhookRule)
	for topic, topicValue := range data.Elements() {
		var listInterface interface{} = topicValue
		var rules []models.WebhookRule
		for _, ruleValue := range listInterface.(basetypes.ListValue).Elements() {
			var objInterface interface{} = ruleValue
			attrs := objInterface.(basetypes.ObjectValue).Attributes()

			r := models.WebhookRule{}
			if action, ok := attrs["action"].(basetypes.StringValue); ok {
				r.Action = models.WebhookRuleActionEnum(action.ValueString())
			}
			if matching, ok := attrs["matching"].(basetypes.MapValue); ok && !matching.IsNull() && !matching.IsUnknown() {
				m := make(map[string][]string)
				for k, v := range matching.Elements() {
					var vInterface interface{} = v
					m[k] = ListOfStringTerraformToSdk(vInterface.(basetypes.ListValue))
				}
				r.Matching = m
			}
			rules = append(rules, r)
		}
		result[topic] = rules
	}
	return result
}
