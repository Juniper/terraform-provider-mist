---
subcategory: "Release Notes"
page_title: "v0.12.xx"
description: |-
    Release Notes for v0.12.xx
---

# Release Notes for v0.12.xx

## Release Notes for v0.12.2
**Release Date**: December 2026

### General Changes

#### Fixed

- **`mist_org_usermac` resource**: `site_ids` is now sent to Mist and read back into Terraform state. Previously, the provider ignored site assignments.

- **`mist_device_gateway` resource**: `tunnel_configs.<key>.auto_provision.latlng.lat` now sends the configured latitude to Mist for tunnel point-of-presence selection. Previously, the longitude was sent as both coordinates.

- **`mist_device_ap` and `mist_org_deviceprofile_ap` resources**: `ip_config.dns` and `ip_config.dns_suffix` are now handled correctly when Mist does not return values for them, avoiding invalid list values during state conversion.

- **Inventory lookup functions**: `search_inventory_by_claimcode`, `search_inventory_by_mac`, `search_inventory_by_serial`, `search_vc_by_member_claimcode`, and `search_vc_by_member_serial` now correctly accept the `mist_org_inventory` resource object. Previously, calls could fail with an argument value conversion error.

## Release Notes for v0.12.1
**Release Date**: December 2026

This release updates the provider to the Mist OpenAPI v2611.1.5 (`mistapi-go` SDK v0.4.113).

### General Changes

#### Attributes added

- **`mist_device_switch`, `mist_org_deviceprofile_switch`, `mist_org_networktemplate`, and `mist_site_networktemplate` resources**:
  - `port_usages.<key>.family` — Switch platform(s) the port usage is applied to (`aos`, `aoscx`, `all`, `junos`, or `junos+aoscx`)
  - `port_usages.<key>.poe_legacy_pd` — Enable the detection of legacy (pre-standard) PoE powered devices
  - `radius_config.enabled` — Whether port-access RADIUS is enabled

#### Changed

- **`mist_org_evpn_topology` and `mist_site_evpn_topology` resources**: The maximum of `evpn_options.overlay.as` and `evpn_options.underlay.as_base` was raised from `65535` to `4294967293`.

#### Fixed

- **`mist_device_switch`, `mist_org_deviceprofile_switch`, `mist_org_networktemplate`, and `mist_site_networktemplate` resources**: `port_usages.<key>.family`, `port_usages.<key>.poe_legacy_pd`, and `radius_config.enabled` were not supported by the provider, and were removed from Mist on every apply without being shown in the plan. Add them to your configuration to keep them.

- **`mist_device_switch`, `mist_org_deviceprofile_switch`, `mist_org_networktemplate`, and `mist_site_networktemplate` resources**: A routed network without a VLAN can now be configured and imported. `networks.<key>.vlan_id` now accepts an empty string (the attribute is still required), and `networks.<key>.subnet` now accepts an interface address within the prefix (e.g. `192.168.253.253/24`).

- **`mist_site_setting` and `mist_site_networktemplate` resources**: `mxtunnel.ap_subnets` can now be returned by Mist as either a list or a string. A string (e.g. the empty string set by the Mist UI when no AP subnet is configured) is treated as not set. This fixes the known issue listed in v0.12.0.

## Release Notes for v0.12.0
**Release Date**: December 2026

This release updates the provider to the Mist OpenAPI v2611.1.1 (`mistapi-go` SDK v0.4.112).

### Breaking Changes

- **`mist_org_webhook` and `mist_site_webhook` resources**: `rules` is no longer a list of objects with a `topic` attribute. It is now a map keyed by webhook topic, where each value is a list of rules. Each rule has an `action` and an optional `matching` map. The `action` values are renamed from `permit`/`block` to `accept`/`drop`. Messages that match no rule are accepted. `default_action` is deprecated in favor of `rules`. The existing Terraform state is migrated automatically (the resource schema is now version 1): legacy rules are grouped by topic and `permit`/`block` are translated to `accept`/`drop`. Update your configuration before running `terraform plan`:

  ```hcl
  # Before
  rules = [
    {
      topic  = "device-events"
      action = "permit"
      matching = {
        type = ["AP_DISCONNECTED"]
      }
    }
  ]

  # After
  rules = {
    "device-events" = [
      {
        action = "accept"
        matching = {
          type = ["AP_DISCONNECTED"]
        }
      }
    ]
  }
  ```

- **`mist_device_gateway` resource**: `idp_profiles.<key>.id` has been removed. The attribute was never populated by the provider, and the other gateway resources (`mist_org_gatewaytemplate` and `mist_org_deviceprofile_gateway`) already did not expose it. Remove it from your configuration.

### General Changes

#### Attributes added

- **`mist_device_ap` and `mist_org_deviceprofile_ap` resources**:
  - `aeroscout.locate_ble` — Whether to forward BLE advertisements to the AeroScout server for location calculation
  - `zigbee_config.type` — Zigbee integration type (`visionline` or `vostio`)
  - `zigbee_config.power_mode` and `zigbee_config.power` — Zigbee transmit power mode (`custom` or `default`) and the custom power, required if `power_mode`==`custom`
  - `zigbee_config.vostio_network_id` — If `type`==`vostio`, the `vostio.networks` entry the AP belongs to

- **`mist_device_ap` resource**:
  - `vostio.networks` — Vostio (ASSA ABLOY) ZigBee network credentials, keyed by network ID, used when `zigbee_config.type`==`vostio`. Each network has `broker_endpoint`, `client_cert`, `client_key` (sensitive), `name`, and `port`

- **`mist_device_gateway`, `mist_org_gatewaytemplate`, and `mist_site_setting` resources**:
  - `mnha_config.icl` (`back_to_back`, `encrypted`) — ICL (inter-chassis link) settings for SRX MNHA
  - `mnha_config.node_macs` — Cluster membership, positional (index 0 is `node0`, index 1 is `node1`)
  - `mnha_config.redundancy_groups` — Map of redundancy groups with the `primary_node` and the `probe_host`

- **`mist_site_networktemplate` resource**:
  - `mnha_config` — Same attributes as above (`enabled`, `icl`, `node_macs`, and `redundancy_groups`)

- **`mist_device_gateway`, `mist_org_gatewaytemplate`, and `mist_org_deviceprofile_gateway` resources**:
  - `port_config.<key>.ip_config.mnha_vip` — SRX MNHA only. Virtual IP address shared by the two nodes on the interface
  - `port_config.<key>.usage` now also accepts `ha_link` (the MNHA link port)

- **`mist_org_gatewaytemplate` resource**:
  - `enable_zone_based_policies` — SRX only. Generates the security policy from the org zone policies instead of `service_policies`
  - `snmp_config` — SNMP configuration (`client_list`, `contact`, `description`, `enabled`, `engine_id`, `engine_id_type`, `location`, `name`, `network`, `trap_groups`, `v2c_config`, `v3_config`, and `views`), using the same structure as the switch network templates

- **`mist_device_switch` resource**:
  - `aoscx_internal_vlan_range` — AOS-CX only. VLAN IDs reserved for routed-only ports and L3 LAGs, in the format `N-M`
  - `vrf_config.vrfs` — Map of per-device VRF settings, keyed by VRF name, with `loopback_ip`

- **`mist_org_networktemplate` and `mist_site_networktemplate` resources**:
  - `switch_matching.rules.<key>.aoscx_internal_vlan_range` — AOS-CX only. Same as above, set per matching rule

- **`mist_device_switch` and `mist_org_deviceprofile_switch` resources**:
  - `oob_ip_config.node1` — Out-of-band management interface of the second node (`type`, `ip`, `netmask`, `gateway`, `network`, `use_mgmt_vrf`, and `use_mgmt_vrf_for_host_out`)

- **`mist_device_switch`, `mist_org_deviceprofile_switch`, `mist_org_networktemplate`, and `mist_site_networktemplate` resources**:
  - `extra_routes.<key>.tag` — Optional route tag usable by routing policies (AOS-CX supports `1-4294967295`)
  - `routing_policies.<key>.terms.<n>.matching.tag` — List of route tags to match
  - `networks.<key>.multicast.disable_pim` — A boolean (`"true"`/`"false"`) or a variable, as a string
  - `port_usages.<key>.keep_session_for_idle_client` — Keeps the 802.1X authentication session active after the client MAC ages out of the Ethernet switching table
  - `port_usages.<key>.mcast_router_link` — Flags a port that faces an external PIM router, for bridged-overlay fabrics
  - `radius_config.no_resolve_radius_hostname` — Do not resolve the RADIUS hostname when generating the configuration
  - `switch_mgmt.enable_hw_resource_monitor` — Alarm before the switch forwarding table fills up

- **`mist_org_apitoken` resource**:
  - `oauth_enabled` — Whether the token can be used as an OAuth2 client (the token `key` is then the `client_secret`)
  - `oauth_client_id` — Read-only. OAuth2 `client_id` (`<org_id>.<token_id>`)
  - `oauth_pkce_required` — Require PKCE on the authorize request for all redirect URIs
  - `oauth_redirect_uris` — Pre-registered OAuth2 redirect URIs (absolute `https` URLs)
  - `oauth_ttl` — Access token TTL in seconds (maximum 86400)

- **`mist_org_wlan` and `mist_site_wlan` resources**:
  - `auth.disable_gtk_rekey` — Disable GTK/GMK group rekey (only honored on AP firmware < 0.15)
  - `enable_mlo` — Enable Multi-Link Operation (MLO)
  - `timezone_ie` — Include the Time Zone information element in beacons and probe responses

- **`mist_org_wxtag` and `mist_site_wxtag` resources**:
  - `gbp_tags` — List of GBP tags. `type` now also accepts `gbp_resource`

- **`mist_org_evpn_topology` and `mist_site_evpn_topology` resources**:
  - `switches.<mac>` exposes again the read-only attributes `deviceprofile_id`, `downlink_ips`, `downlinks`, `esilaglinks`, `evpn_id`, `mac`, `model`, `router_id`, `site_id`, `suggested_downlinks`, `suggested_esilaglinks`, `suggested_uplinks`, and `uplinks`, which were removed in v0.11.0. They are computed values; do not set them in the configuration

#### Changed

- **`mist_device_ap`, `mist_org_deviceprofile_ap`, and `mist_org_rftemplate` resources**: `antenna_mode` (and the radio `antenna_mode` of 2.4, 5, and 6 GHz) now accepts `1x4`.

- **`mist_org_rftemplate` resource**: The minimum of the `power_min` range was lowered to `0` for the 2.4, 5, and 6 GHz bands (it was `3` or `5`).

- **`mist_device_switch`, `mist_org_deviceprofile_switch`, `mist_org_networktemplate`, and `mist_site_networktemplate` resources**: `port_usages.<key>.reauth_interval` (and `local_port_config.<key>.reauth_interval` on `mist_device_switch`) now accepts `"0"` to disable re-authentication, in addition to values between `10` and `65535`. A numeric string is now sent to Mist as an integer.

- **`mist_org_apitoken` resource**: `oauth_ttl` no longer has a default value of `3600`. When it is not set, the attribute takes the value returned by Mist, which fixes "Provider produced inconsistent result after apply" errors.

- **`mist_org_setting` resource**: `synthetic_test.wan_speedtest.disabled` now defaults to `false`.

- **`mist_org_webhook` and `mist_site_webhook` resources**: `default_action` is deprecated (see the breaking changes above).

#### Fixed

- **`mist_site` resource**: `sitegroup_ids` can now be emptied. Removing all the sitegroups from a site previously left them unchanged in Mist and failed with "Provider produced inconsistent result after apply".

- **`mist_device_switch` resource**: `dhcpd_config` can now be set with `enabled = true` and no `config`, which is the state returned by Mist for a device with DHCP enabled and no DHCP configuration. Previously `config` was required whenever `enabled` was `true`, so a device in this state could not be imported and applied. `config` must still contain at least one entry when it is set.

- **`mist_device_ap`, `mist_org_deviceprofile_ap`, and `mist_device_switch` resources**: `ip_config.netmask6` (`other_ip_configs.<key>.netmask6` on the switch) is now validated as an IPv6 prefix length (`/0` to `/128`, with or without the leading `/`). Values like `/64` were previously rejected because they were validated as an IPv4 netmask.

- **`mist_device_switch`, `mist_org_deviceprofile_switch`, `mist_org_networktemplate`, and `mist_site_networktemplate` resources**: `switch_mgmt.radius.auth_servers.<n>.id` is now a computed value. It is assigned by Mist and previously caused "Provider produced inconsistent result after apply" errors.

- **`mist_device_switch`, `mist_org_deviceprofile_switch`, and `mist_org_networktemplate` resources**: `extra_routes6` is now converted with its own type. The previous mapping failed with "Missing ExtraRoutesValue Attribute Value" once `extra_routes.tag` was added, and on `mist_device_switch` it could panic.

- **`mist_device_switch` and `mist_org_deviceprofile_switch` resources**: `vrf_instances.<key>.vrf_extra_routes6` is now sent as `extra_routes6`. It was previously sent as `extra_routes` and overwrote `vrf_extra_routes`.

- **`mist_site_setting` resource**: The read-only `mxtunnel.created_time`, `mxtunnel.for_site`, `mxtunnel.id`, `mxtunnel.modified_time`, `mxtunnel.org_id`, and `mxtunnel.site_id` are now computed values instead of optional ones. Configurations that do not set them are not affected.

### Known Issues

- **`mist_site_setting` and `mist_site_networktemplate` resources**: For a site with a Mist Edge configured from the Mist UI, Mist can return `mxtunnel.ap_subnets` as an empty string instead of a list. The SDK then fails to read the site setting with `json: cannot unmarshal string into Go struct field tempSiteMxtunnel.ap_subnets of type []string`. This requires a fix in the Mist OpenAPI Spec and the Go SDK and is not resolved in this release.

- **`mist_org_deviceprofile_ap` resource**: `zigbee_config.vostio_network_id` can be set, but the resource does not have a `vostio` attribute to define the network. The network must be defined on the AP itself (`mist_device_ap`).
