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

func TestSiteMxtunnelApSubnetsAsArrayOfString(t *testing.T) {
	tests := map[string][]string{
		`["10.0.0.0/8","172.16.0.0/12"]`: {"10.0.0.0/8", "172.16.0.0/12"},
		`[]`:                             {},
		`""`:                             nil,
		`"10.0.0.0/8"`:                   nil,
	}
	for received, want := range tests {
		var apSubnets models.SiteMxtunnelApSubnets
		if err := json.Unmarshal([]byte(received), &apSubnets); err != nil {
			t.Fatalf("%s: %v", received, err)
		}
		got := SiteMxtunnelApSubnetsAsArrayOfString(apSubnets)
		if want == nil {
			if !got.IsNull() {
				t.Errorf("%s must be null, got %s", received, got)
			}
			continue
		}
		if got.IsNull() || len(got.Elements()) != len(want) {
			t.Fatalf("%s must be %v, got %s", received, want, got)
		}
		for i, v := range ListOfStringTerraformToSdk(got) {
			if v != want[i] {
				t.Errorf("%s: item %d must be %q, got %q", received, i, want[i], v)
			}
		}
	}

	sent, err := json.Marshal(models.SiteMxtunnelApSubnetsContainer.FromArrayOfString([]string{"10.0.0.0/8"}))
	if err != nil {
		t.Fatal(err)
	}
	if string(sent) != `["10.0.0.0/8"]` {
		t.Errorf(`ap_subnets must be sent as ["10.0.0.0/8"], got %s`, sent)
	}
}
