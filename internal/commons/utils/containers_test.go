package mist_utils

import (
	"encoding/json"
	"testing"

	"github.com/tmunzer/mistapi-go/mistapi/models"
)

// The SDK containers only know their underlying type after being unmarshalled, so the values
// are sent through JSON as the API would do.
func TestSwitchNetworkMulticastDisablePimRoundTrip(t *testing.T) {
	tests := map[string]string{
		"true":    "true",
		"false":   "false",
		"TRUE":    `"TRUE"`,
		"True":    `"True"`,
		"1":       `"1"`,
		"t":       `"t"`,
		"{{var}}": `"{{var}}"`,
	}
	for value, wantJson := range tests {
		sent, err := json.Marshal(SwitchNetworkMulticastDisablePimFromString(value))
		if err != nil {
			t.Fatalf("%q: %v", value, err)
		}
		if string(sent) != wantJson {
			t.Errorf("%q must be sent as %s, got %s", value, wantJson, sent)
		}

		var received models.SwitchNetworkMulticastDisablePim
		if err := json.Unmarshal(sent, &received); err != nil {
			t.Fatalf("%q: %v", value, err)
		}
		if got := SwitchNetworkMulticastDisablePimAsString(received).ValueString(); got != value {
			t.Errorf("%q must be unchanged after the round trip, got %q", value, got)
		}
	}
}
