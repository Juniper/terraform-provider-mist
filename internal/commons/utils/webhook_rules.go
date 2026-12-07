package mist_utils

import (
	"context"

	"github.com/tmunzer/mistapi-go/mistapi/models"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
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

// WebhookRulesLegacyAttribute is the `rules` attribute of the webhook resources before schema
// version 1, where `rules` was a list of rules with a `topic` attribute. It is only used as
// the prior schema of the state upgraders.
func WebhookRulesLegacyAttribute() schema.Attribute {
	return schema.ListNestedAttribute{
		Optional: true,
		NestedObject: schema.NestedAttributeObject{
			Attributes: map[string]schema.Attribute{
				"action": schema.StringAttribute{Optional: true},
				"matching": schema.MapAttribute{
					Optional:    true,
					ElementType: types.ListType{ElemType: types.StringType},
				},
				"topic": schema.StringAttribute{Required: true},
			},
		},
	}
}

// legacyWebhookRuleActions translates the legacy `permit`/`block` actions
var legacyWebhookRuleActions = map[string]string{
	"permit": "accept",
	"block":  "drop",
}

// WebhookRulesLegacyToMap converts the legacy list of rules (with a `topic` attribute) into the
// map of rules by topic. Rules are grouped by topic (keeping their order) and the `permit`/`block`
// actions are translated to `accept`/`drop`.
func WebhookRulesLegacyToMap(diags *diag.Diagnostics, legacy basetypes.ListValue) basetypes.MapValue {
	if legacy.IsNull() {
		return types.MapNull(WebhookRulesType)
	}
	if legacy.IsUnknown() {
		return types.MapUnknown(WebhookRulesType)
	}

	var topicOrder []string
	byTopic := make(map[string][]attr.Value)
	for _, element := range legacy.Elements() {
		var elementInterface interface{} = element
		attrs := elementInterface.(basetypes.ObjectValue).Attributes()

		topic := ""
		if v, ok := attrs["topic"].(basetypes.StringValue); ok {
			topic = v.ValueString()
		}
		action := types.StringNull()
		if v, ok := attrs["action"].(basetypes.StringValue); ok && !v.IsNull() && !v.IsUnknown() {
			if newAction, found := legacyWebhookRuleActions[v.ValueString()]; found {
				action = types.StringValue(newAction)
			} else {
				action = v
			}
		}
		matching := types.MapNull(types.ListType{ElemType: types.StringType})
		if v, ok := attrs["matching"].(basetypes.MapValue); ok {
			matching = v
		}

		rule, e := types.ObjectValue(webhookRuleObjectType.AttrTypes, map[string]attr.Value{
			"action":   action,
			"matching": matching,
		})
		diags.Append(e...)

		if _, exists := byTopic[topic]; !exists {
			topicOrder = append(topicOrder, topic)
		}
		byTopic[topic] = append(byTopic[topic], rule)
	}

	topics := make(map[string]attr.Value)
	for _, topic := range topicOrder {
		list, e := types.ListValue(webhookRuleObjectType, byTopic[topic])
		diags.Append(e...)
		topics[topic] = list
	}
	result, e := types.MapValue(WebhookRulesType, topics)
	diags.Append(e...)
	return result
}
