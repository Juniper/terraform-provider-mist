package provider

type OrgApitokenModel struct {
	Name              string                       `hcl:"name"`
	OauthEnabled      *bool                        `hcl:"oauth_enabled"`
	OauthPkceRequired *bool                        `hcl:"oauth_pkce_required"`
	OauthRedirectUris []string                     `hcl:"oauth_redirect_uris"`
	OauthTtl          *int64                       `hcl:"oauth_ttl"`
	OrgId             string                       `hcl:"org_id"`
	Privileges        []OrgApitokenPrivilegesValue `hcl:"privileges"`
	SrcIps            []string                     `hcl:"src_ips"`
}

type OrgApitokenPrivilegesValue struct {
	Role        string  `cty:"role" hcl:"role"`
	Scope       string  `cty:"scope" hcl:"scope"`
	SiteId      *string `cty:"site_id" hcl:"site_id"`
	SitegroupId *string `cty:"sitegroup_id" hcl:"sitegroup_id"`
	View        *string `cty:"view" hcl:"view"`
}
