package mistvalidator

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestParseNetmask6(t *testing.T) {
	tests := map[string]bool{
		"/64":  true,
		"64":   true,
		"/0":   true,
		"/128": true,
		"/129": false,
		"/-1":  false,
		"abc":  false,
		"":     false,
	}
	for value, valid := range tests {
		resp := validator.StringResponse{}
		ParseNetmask6().ValidateString(context.Background(), validator.StringRequest{ConfigValue: types.StringValue(value)}, &resp)
		if resp.Diagnostics.HasError() == valid {
			t.Errorf("value %q: valid=%v, diagnostics=%v", value, valid, resp.Diagnostics)
		}
	}
}
