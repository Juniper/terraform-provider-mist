package provider

import (
	"context"

	mistutils "github.com/Juniper/terraform-provider-mist/internal/commons/utils"
	"github.com/Juniper/terraform-provider-mist/internal/resource_site_webhook"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithUpgradeState = &siteWebhookResource{}

// siteWebhookModelV0 is the state of the resource in schema version 0, where `rules` was a
// list of rules with a `topic` attribute.
type siteWebhookModelV0 struct {
	AssetfilterIds        types.List   `tfsdk:"assetfilter_ids"`
	DefaultAction         types.String `tfsdk:"default_action"`
	Enabled               types.Bool   `tfsdk:"enabled"`
	Headers               types.Map    `tfsdk:"headers"`
	Id                    types.String `tfsdk:"id"`
	Name                  types.String `tfsdk:"name"`
	Oauth2ClientId        types.String `tfsdk:"oauth2_client_id"`
	Oauth2ClientSecret    types.String `tfsdk:"oauth2_client_secret"`
	Oauth2GrantType       types.String `tfsdk:"oauth2_grant_type"`
	Oauth2Password        types.String `tfsdk:"oauth2_password"`
	Oauth2Scopes          types.List   `tfsdk:"oauth2_scopes"`
	Oauth2TokenUrl        types.String `tfsdk:"oauth2_token_url"`
	Oauth2Username        types.String `tfsdk:"oauth2_username"`
	OrgId                 types.String `tfsdk:"org_id"`
	Rules                 types.List   `tfsdk:"rules"`
	Secret                types.String `tfsdk:"secret"`
	SingleEventPerMessage types.Bool   `tfsdk:"single_event_per_message"`
	SiteId                types.String `tfsdk:"site_id"`
	SplunkToken           types.String `tfsdk:"splunk_token"`
	Topics                types.List   `tfsdk:"topics"`
	Type                  types.String `tfsdk:"type"`
	Url                   types.String `tfsdk:"url"`
	VerifyCert            types.Bool   `tfsdk:"verify_cert"`
}

// UpgradeState migrates the schema version 0 state, where `rules` was a list of rules, to the
// current schema, where `rules` is a map of rules by topic. The legacy `permit`/`block` actions
// are translated to `accept`/`drop`.
func (r *siteWebhookResource) UpgradeState(ctx context.Context) map[int64]resource.StateUpgrader {
	priorAttributes := make(map[string]schema.Attribute)
	for name, attribute := range resource_site_webhook.SiteWebhookResourceSchema(ctx).Attributes {
		priorAttributes[name] = attribute
	}
	priorAttributes["rules"] = mistutils.WebhookRulesLegacyAttribute()

	return map[int64]resource.StateUpgrader{
		0: {
			PriorSchema: &schema.Schema{Attributes: priorAttributes},
			StateUpgrader: func(ctx context.Context, req resource.UpgradeStateRequest, resp *resource.UpgradeStateResponse) {
				var prior siteWebhookModelV0
				resp.Diagnostics.Append(req.State.Get(ctx, &prior)...)
				if resp.Diagnostics.HasError() {
					return
				}

				upgraded := resource_site_webhook.SiteWebhookModel{
					AssetfilterIds:        prior.AssetfilterIds,
					DefaultAction:         prior.DefaultAction,
					Enabled:               prior.Enabled,
					Headers:               prior.Headers,
					Id:                    prior.Id,
					Name:                  prior.Name,
					Oauth2ClientId:        prior.Oauth2ClientId,
					Oauth2ClientSecret:    prior.Oauth2ClientSecret,
					Oauth2GrantType:       prior.Oauth2GrantType,
					Oauth2Password:        prior.Oauth2Password,
					Oauth2Scopes:          prior.Oauth2Scopes,
					Oauth2TokenUrl:        prior.Oauth2TokenUrl,
					Oauth2Username:        prior.Oauth2Username,
					OrgId:                 prior.OrgId,
					Secret:                prior.Secret,
					SingleEventPerMessage: prior.SingleEventPerMessage,
					SiteId:                prior.SiteId,
					SplunkToken:           prior.SplunkToken,
					Topics:                prior.Topics,
					Type:                  prior.Type,
					Url:                   prior.Url,
					VerifyCert:            prior.VerifyCert,
				}
				upgraded.Rules = mistutils.WebhookRulesLegacyToMap(&resp.Diagnostics, prior.Rules)

				resp.Diagnostics.Append(resp.State.Set(ctx, &upgraded)...)
			},
		},
	}
}
