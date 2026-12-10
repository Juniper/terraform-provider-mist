package mistvalidator

import (
	"context"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/helpers/validatordiag"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

var _ validator.String = ParseNetmask6Validator{}

type ParseNetmask6Validator struct{}

func (o ParseNetmask6Validator) Description(_ context.Context) string {
	return "Ensures that user submitted IPv6 prefix length is valid (e.g. \"/64\" or \"64\", between 0 and 128)"
}

func (o ParseNetmask6Validator) MarkdownDescription(ctx context.Context) string {
	return o.Description(ctx)
}

func (o ParseNetmask6Validator) ValidateString(_ context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}

	value := req.ConfigValue.ValueString()

	if mask, e := strconv.Atoi(strings.TrimPrefix(value, "/")); e != nil || mask < 0 || mask > 128 {
		resp.Diagnostics.Append(validatordiag.InvalidAttributeValueDiagnostic(
			req.Path,
			"value is not a valid IPv6 prefix length",
			value,
		))
	}
}

// ParseNetmask6 validates an IPv6 prefix length, in CIDR notation ("/64") or as a bare number ("64")
func ParseNetmask6() validator.String {
	return ParseNetmask6Validator{}
}
