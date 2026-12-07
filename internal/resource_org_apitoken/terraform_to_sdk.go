package resource_org_apitoken

import (
	mistutils "github.com/Juniper/terraform-provider-mist/internal/commons/utils"
	"github.com/google/uuid"

	"github.com/tmunzer/mistapi-go/mistapi/models"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

func TerraformToSdk(plan *OrgApitokenModel) (*models.OrgApitoken, diag.Diagnostics) {
	var diags diag.Diagnostics

	data := models.OrgApitoken{}

	data.Name = plan.Name.ValueString()
	if !plan.OauthEnabled.IsNull() && !plan.OauthEnabled.IsUnknown() {
		data.OauthEnabled = plan.OauthEnabled.ValueBoolPointer()
	}
	if !plan.OauthPkceRequired.IsNull() && !plan.OauthPkceRequired.IsUnknown() {
		data.OauthPkceRequired = plan.OauthPkceRequired.ValueBoolPointer()
	}
	if !plan.OauthRedirectUris.IsNull() && !plan.OauthRedirectUris.IsUnknown() {
		// a nil slice is omitted from the payload, so an empty list must be a non-nil empty slice
		// to clear the previously registered redirect URIs
		data.OauthRedirectUris = append([]string{}, mistutils.ListOfStringTerraformToSdk(plan.OauthRedirectUris)...)
	}
	if !plan.OauthTtl.IsNull() && !plan.OauthTtl.IsUnknown() {
		data.OauthTtl = models.ToPointer(int(plan.OauthTtl.ValueInt64()))
	}
	data.Privileges = privilegesTerraformToSdk(&diags, plan.Privileges)
	data.SrcIps = mistutils.ListOfStringTerraformToSdk(plan.SrcIps)

	return &data, diags
}

func privilegesTerraformToSdk(diags *diag.Diagnostics, d basetypes.ListValue) []models.PrivilegeOrg {
	var dataList []models.PrivilegeOrg
	for _, v := range d.Elements() {
		var vInterface interface{} = v
		plan := vInterface.(PrivilegesValue)
		data := models.PrivilegeOrg{}

		data.Role = models.PrivilegeOrgRoleEnum(*plan.Role.ValueStringPointer())
		data.Scope = models.PrivilegeOrgScopeEnum(*plan.Scope.ValueStringPointer())
		if !plan.SiteId.IsNull() && !plan.SiteId.IsUnknown() {
			tmp, err := uuid.Parse(plan.SiteId.ValueString())
			if err != nil {
				diags.AddError(
					"Invalid \"site_id\" value for \"org_apitoken.privilege\" resource",
					"Could parse the UUID: "+err.Error(),
				)
			} else {
				data.SiteId = &tmp
			}
		}
		if !plan.SitegroupId.IsNull() && !plan.SitegroupId.IsUnknown() {
			tmp, err := uuid.Parse(plan.SitegroupId.ValueString())
			if err != nil {
				diags.AddError(
					"Invalid \"sitegroup_id\" value for \"org_apitoken.privilege\" resource",
					"Could parse the UUID: "+err.Error(),
				)
			} else {
				data.SitegroupId = &tmp
			}
		}

		dataList = append(dataList, data)
	}

	return dataList
}
