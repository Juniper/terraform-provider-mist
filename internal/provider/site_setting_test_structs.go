package provider

type SiteSettingModel struct {
	AllowMist                    *bool                                      `hcl:"allow_mist"`
	Analytic                     *SiteSettingAnalyticValue                  `hcl:"analytic"`
	ApSyntheticTest              *SiteSettingApSyntheticTestValue           `hcl:"ap_synthetic_test"`
	ApUpdownThreshold            *int64                                     `hcl:"ap_updown_threshold"`
	AutoUpgrade                  *SiteSettingAutoUpgradeValue               `hcl:"auto_upgrade"`
	AutoUpgradeEsl               *SiteSettingAutoUpgradeEslValue            `hcl:"auto_upgrade_esl"`
	BgpNeighborUpdownThreshold   *int64                                     `hcl:"bgp_neighbor_updown_threshold"`
	BleConfig                    *SiteSettingBleConfigValue                 `hcl:"ble_config"`
	ConfigAutoRevert             *bool                                      `hcl:"config_auto_revert"`
	ConfigPushPolicy             *SiteSettingConfigPushPolicyValue          `hcl:"config_push_policy"`
	CriticalUrlMonitoring        *SiteSettingCriticalUrlMonitoringValue     `hcl:"critical_url_monitoring"`
	DeviceUpdownThreshold        *int64                                     `hcl:"device_updown_threshold"`
	EnableUnii4                  *bool                                      `hcl:"enable_unii_4"`
	Engagement                   *SiteSettingEngagementValue                `hcl:"engagement"`
	GatewayMgmt                  *SiteSettingGatewayMgmtValue               `hcl:"gateway_mgmt"`
	GatewayTunnelUpdownThreshold *int64                                     `hcl:"gateway_tunnel_updown_threshold"`
	GatewayUpdownThreshold       *int64                                     `hcl:"gateway_updown_threshold"`
	Iotproxy                     *SiteSettingIotproxyValue                  `hcl:"iotproxy"`
	JuniperSrx                   *SiteSettingJuniperSrxValue                `hcl:"juniper_srx"`
	Led                          *SiteSettingLedValue                       `hcl:"led"`
	Marvis                       *SiteSettingMarvisValue                    `hcl:"marvis"`
	MnhaConfig                   *SiteSettingMnhaConfigValue                `hcl:"mnha_config"`
	MxedgeMgmt                   *SiteSettingMxedgeMgmtValue                `hcl:"mxedge_mgmt"`
	Mxtunnel                     *SiteSettingMxtunnelValue                  `hcl:"mxtunnel"`
	Occupancy                    *SiteSettingOccupancyValue                 `hcl:"occupancy"`
	PersistConfigOnDevice        *bool                                      `hcl:"persist_config_on_device"`
	Proxy                        *SiteSettingProxyValue                     `hcl:"proxy"`
	RemoveExistingConfigs        *bool                                      `hcl:"remove_existing_configs"`
	ReportGatt                   *bool                                      `hcl:"report_gatt"`
	Rogue                        *SiteSettingRogueValue                     `hcl:"rogue"`
	Rtsa                         *SiteSettingRtsaValue                      `hcl:"rtsa"`
	SimpleAlert                  *SiteSettingSimpleAlertValue               `hcl:"simple_alert"`
	SiteId                       string                                     `hcl:"site_id"`
	Skyatp                       *SiteSettingSkyatpValue                    `hcl:"skyatp"`
	SleThresholds                *SiteSettingSleThresholdsValue             `hcl:"sle_thresholds"`
	SrxApp                       *SiteSettingSrxAppValue                    `hcl:"srx_app"`
	SshKeys                      []string                                   `hcl:"ssh_keys"`
	Ssr                          *SiteSettingSsrValue                       `hcl:"ssr"`
	SwitchUpdownThreshold        *int64                                     `hcl:"switch_updown_threshold"`
	SyntheticTest                *SiteSettingSyntheticTestValue             `hcl:"synthetic_test"`
	TrackAnonymousDevices        *bool                                      `hcl:"track_anonymous_devices"`
	TuntermMonitoring            []SiteSettingTuntermMonitoringValue        `hcl:"tunterm_monitoring"`
	TuntermMonitoringDisabled    *bool                                      `hcl:"tunterm_monitoring_disabled"`
	TuntermMulticastConfig       SiteSettingTuntermMulticastConfigValue     `hcl:"tunterm_multicast_config"`
	UplinkPortConfig             *SiteSettingUplinkPortConfigValue          `hcl:"uplink_port_config"`
	UwbConfig                    *SiteSettingUwbConfigValue                 `hcl:"uwb_config"`
	Vars                         map[string]string                          `hcl:"vars"`
	VarsAnnotations              map[string]SiteSettingVarsAnnotationsValue `hcl:"vars_annotations"`
	Vna                          *SiteSettingVnaValue                       `hcl:"vna"`
	VpnPathUpdownThreshold       *int64                                     `hcl:"vpn_path_updown_threshold"`
	VpnPeerUpdownThreshold       *int64                                     `hcl:"vpn_peer_updown_threshold"`
	VsInstance                   map[string]SiteSettingVsInstanceValue      `hcl:"vs_instance"`
	WanVna                       *SiteSettingWanVnaValue                    `hcl:"wan_vna"`
	Wids                         *SiteSettingWidsValue                      `hcl:"wids"`
	Wifi                         *SiteSettingWifiValue                      `hcl:"wifi"`
	WiredVna                     *SiteSettingWiredVnaValue                  `hcl:"wired_vna"`
	ZoneOccupancyAlert           *SiteSettingZoneOccupancyAlertValue        `hcl:"zone_occupancy_alert"`
}

type SiteSettingAnalyticValue struct {
	Enabled *bool `cty:"enabled" hcl:"enabled"`
}

type SiteSettingApSyntheticTestValue struct {
	AdditionalVlanIds []string `cty:"additional_vlan_ids" hcl:"additional_vlan_ids"`
}

type SiteSettingAutoUpgradeValue struct {
	CustomVersions map[string]string `cty:"custom_versions" hcl:"custom_versions"`
	DayOfWeek      *string           `cty:"day_of_week" hcl:"day_of_week"`
	Enabled        *bool             `cty:"enabled" hcl:"enabled"`
	TimeOfDay      *string           `cty:"time_of_day" hcl:"time_of_day"`
	Version        *string           `cty:"version" hcl:"version"`
}

type SiteSettingAutoUpgradeEslValue struct {
	AllowDowngrade *bool             `cty:"allow_downgrade" hcl:"allow_downgrade"`
	CustomVersions map[string]string `cty:"custom_versions" hcl:"custom_versions"`
	DayOfWeek      *string           `cty:"day_of_week" hcl:"day_of_week"`
	Enabled        *bool             `cty:"enabled" hcl:"enabled"`
	TimeOfDay      *string           `cty:"time_of_day" hcl:"time_of_day"`
	Version        *string           `cty:"version" hcl:"version"`
}

type SiteSettingBleConfigValue struct {
	BeaconEnabled           *bool   `cty:"beacon_enabled" hcl:"beacon_enabled"`
	BeaconRate              *int64  `cty:"beacon_rate" hcl:"beacon_rate"`
	BeaconRateMode          *string `cty:"beacon_rate_mode" hcl:"beacon_rate_mode"`
	BeamDisabled            []int64 `cty:"beam_disabled" hcl:"beam_disabled"`
	CustomBlePacketEnabled  *bool   `cty:"custom_ble_packet_enabled" hcl:"custom_ble_packet_enabled"`
	CustomBlePacketFrame    *string `cty:"custom_ble_packet_frame" hcl:"custom_ble_packet_frame"`
	CustomBlePacketFreqMsec *int64  `cty:"custom_ble_packet_freq_msec" hcl:"custom_ble_packet_freq_msec"`
	EddystoneUidAdvPower    *int64  `cty:"eddystone_uid_adv_power" hcl:"eddystone_uid_adv_power"`
	EddystoneUidBeams       *string `cty:"eddystone_uid_beams" hcl:"eddystone_uid_beams"`
	EddystoneUidEnabled     *bool   `cty:"eddystone_uid_enabled" hcl:"eddystone_uid_enabled"`
	EddystoneUidFreqMsec    *int64  `cty:"eddystone_uid_freq_msec" hcl:"eddystone_uid_freq_msec"`
	EddystoneUidInstance    *string `cty:"eddystone_uid_instance" hcl:"eddystone_uid_instance"`
	EddystoneUidNamespace   *string `cty:"eddystone_uid_namespace" hcl:"eddystone_uid_namespace"`
	EddystoneUrlAdvPower    *int64  `cty:"eddystone_url_adv_power" hcl:"eddystone_url_adv_power"`
	EddystoneUrlBeams       *string `cty:"eddystone_url_beams" hcl:"eddystone_url_beams"`
	EddystoneUrlEnabled     *bool   `cty:"eddystone_url_enabled" hcl:"eddystone_url_enabled"`
	EddystoneUrlFreqMsec    *int64  `cty:"eddystone_url_freq_msec" hcl:"eddystone_url_freq_msec"`
	EddystoneUrlUrl         *string `cty:"eddystone_url_url" hcl:"eddystone_url_url"`
	IbeaconAdvPower         *int64  `cty:"ibeacon_adv_power" hcl:"ibeacon_adv_power"`
	IbeaconBeams            *string `cty:"ibeacon_beams" hcl:"ibeacon_beams"`
	IbeaconEnabled          *bool   `cty:"ibeacon_enabled" hcl:"ibeacon_enabled"`
	IbeaconFreqMsec         *int64  `cty:"ibeacon_freq_msec" hcl:"ibeacon_freq_msec"`
	IbeaconMajor            *int64  `cty:"ibeacon_major" hcl:"ibeacon_major"`
	IbeaconMinor            *int64  `cty:"ibeacon_minor" hcl:"ibeacon_minor"`
	IbeaconUuid             *string `cty:"ibeacon_uuid" hcl:"ibeacon_uuid"`
	Power                   *int64  `cty:"power" hcl:"power"`
	PowerMode               *string `cty:"power_mode" hcl:"power_mode"`
}

type SiteSettingConfigPushPolicyValue struct {
	NoPush     *bool                       `cty:"no_push" hcl:"no_push"`
	PushWindow *SiteSettingPushWindowValue `cty:"push_window" hcl:"push_window"`
}

type SiteSettingPushWindowValue struct {
	Enabled *bool                  `cty:"enabled" hcl:"enabled"`
	Hours   *SiteSettingHoursValue `cty:"hours" hcl:"hours"`
}

type SiteSettingHoursValue struct {
	Fri *string `cty:"fri" hcl:"fri"`
	Mon *string `cty:"mon" hcl:"mon"`
	Sat *string `cty:"sat" hcl:"sat"`
	Sun *string `cty:"sun" hcl:"sun"`
	Thu *string `cty:"thu" hcl:"thu"`
	Tue *string `cty:"tue" hcl:"tue"`
	Wed *string `cty:"wed" hcl:"wed"`
}

type SiteSettingCriticalUrlMonitoringValue struct {
	Enabled  *bool                      `cty:"enabled" hcl:"enabled"`
	Monitors []SiteSettingMonitorsValue `cty:"monitors" hcl:"monitors"`
}

type SiteSettingMonitorsValue struct {
	Url    *string `cty:"url" hcl:"url"`
	VlanId *string `cty:"vlan_id" hcl:"vlan_id"`
}

type SiteSettingEngagementValue struct {
	DwellTagNames *SiteSettingDwellTagNamesValue `cty:"dwell_tag_names" hcl:"dwell_tag_names"`
	DwellTags     *SiteSettingDwellTagsValue     `cty:"dwell_tags" hcl:"dwell_tags"`
	Hours         *SiteSettingHoursValue         `cty:"hours" hcl:"hours"`
	MaxDwell      *int64                         `cty:"max_dwell" hcl:"max_dwell"`
	MinDwell      *int64                         `cty:"min_dwell" hcl:"min_dwell"`
}

type SiteSettingDwellTagNamesValue struct {
	Bounce    *string `cty:"bounce" hcl:"bounce"`
	Engaged   *string `cty:"engaged" hcl:"engaged"`
	Passerby  *string `cty:"passerby" hcl:"passerby"`
	Stationed *string `cty:"stationed" hcl:"stationed"`
}

type SiteSettingDwellTagsValue struct {
	Bounce    *string `cty:"bounce" hcl:"bounce"`
	Engaged   *string `cty:"engaged" hcl:"engaged"`
	Passerby  *string `cty:"passerby" hcl:"passerby"`
	Stationed *string `cty:"stationed" hcl:"stationed"`
}

type SiteSettingGatewayMgmtValue struct {
	AdminSshkeys               []string                             `cty:"admin_sshkeys" hcl:"admin_sshkeys"`
	AppProbing                 *SiteSettingAppProbingValue          `cty:"app_probing" hcl:"app_probing"`
	AppUsage                   *bool                                `cty:"app_usage" hcl:"app_usage"`
	AutoSignatureUpdate        *SiteSettingAutoSignatureUpdateValue `cty:"auto_signature_update" hcl:"auto_signature_update"`
	ConfigRevertTimer          *int64                               `cty:"config_revert_timer" hcl:"config_revert_timer"`
	DisableConsole             *bool                                `cty:"disable_console" hcl:"disable_console"`
	DisableIdpPcap             *bool                                `cty:"disable_idp_pcap" hcl:"disable_idp_pcap"`
	DisableOob                 *bool                                `cty:"disable_oob" hcl:"disable_oob"`
	DisableUsb                 *bool                                `cty:"disable_usb" hcl:"disable_usb"`
	FipsEnabled                *bool                                `cty:"fips_enabled" hcl:"fips_enabled"`
	ProbeHosts                 []string                             `cty:"probe_hosts" hcl:"probe_hosts"`
	ProbeHostsv6               []string                             `cty:"probe_hostsv6" hcl:"probe_hostsv6"`
	ProtectRe                  *SiteSettingProtectReValue           `cty:"protect_re" hcl:"protect_re"`
	RootPassword               *string                              `cty:"root_password" hcl:"root_password"`
	SecurityLogSourceAddress   *string                              `cty:"security_log_source_address" hcl:"security_log_source_address"`
	SecurityLogSourceInterface *string                              `cty:"security_log_source_interface" hcl:"security_log_source_interface"`
}

type SiteSettingAppProbingValue struct {
	Apps       []string                     `cty:"apps" hcl:"apps"`
	CustomApps []SiteSettingCustomAppsValue `cty:"custom_apps" hcl:"custom_apps"`
	Enabled    *bool                        `cty:"enabled" hcl:"enabled"`
}

type SiteSettingCustomAppsValue struct {
	AppType    *string  `cty:"app_type" hcl:"app_type"`
	Hostnames  []string `cty:"hostnames" hcl:"hostnames"`
	Name       string   `cty:"name" hcl:"name"`
	Network    *string  `cty:"network" hcl:"network"`
	PacketSize *int64   `cty:"packet_size" hcl:"packet_size"`
	Protocol   string   `cty:"protocol" hcl:"protocol"`
	Vrf        *string  `cty:"vrf" hcl:"vrf"`
}

type SiteSettingAutoSignatureUpdateValue struct {
	DayOfWeek *string `cty:"day_of_week" hcl:"day_of_week"`
	Enable    *bool   `cty:"enable" hcl:"enable"`
	TimeOfDay *string `cty:"time_of_day" hcl:"time_of_day"`
}

type SiteSettingProtectReValue struct {
	AllowedServices []string                 `cty:"allowed_services" hcl:"allowed_services"`
	Custom          []SiteSettingCustomValue `cty:"custom" hcl:"custom"`
	Enabled         *bool                    `cty:"enabled" hcl:"enabled"`
	HitCount        *bool                    `cty:"hit_count" hcl:"hit_count"`
	TrustedHosts    []string                 `cty:"trusted_hosts" hcl:"trusted_hosts"`
}

type SiteSettingCustomValue struct {
	PortRange *string  `cty:"port_range" hcl:"port_range"`
	Protocol  *string  `cty:"protocol" hcl:"protocol"`
	Subnets   []string `cty:"subnets" hcl:"subnets"`
}

type SiteSettingIotproxyValue struct {
	Enabled    *bool                       `cty:"enabled" hcl:"enabled"`
	Visionline *SiteSettingVisionlineValue `cty:"visionline" hcl:"visionline"`
}

type SiteSettingVisionlineValue struct {
	AccessId *string  `cty:"access_id" hcl:"access_id"`
	Cacerts  []string `cty:"cacerts" hcl:"cacerts"`
	Enabled  *bool    `cty:"enabled" hcl:"enabled"`
	Host     *string  `cty:"host" hcl:"host"`
	Password *string  `cty:"password" hcl:"password"`
	Port     *int64   `cty:"port" hcl:"port"`
	Username *string  `cty:"username" hcl:"username"`
}

type SiteSettingJuniperSrxValue struct {
	Gateways              []SiteSettingGatewaysValue      `cty:"gateways" hcl:"gateways"`
	MistNacUserRoleSource *string                         `cty:"mist_nac_user_role_source" hcl:"mist_nac_user_role_source"`
	SendMistNacUserInfo   *bool                           `cty:"send_mist_nac_user_info" hcl:"send_mist_nac_user_info"`
	SrxAutoUpgrade        *SiteSettingSrxAutoUpgradeValue `cty:"auto_upgrade" hcl:"auto_upgrade"`
}

type SiteSettingGatewaysValue struct {
	ApiKey      *string `cty:"api_key" hcl:"api_key"`
	ApiPassword *string `cty:"api_password" hcl:"api_password"`
	ApiUrl      *string `cty:"api_url" hcl:"api_url"`
}

type SiteSettingSrxAutoUpgradeValue struct {
	CustomVersions map[string]string `cty:"custom_versions" hcl:"custom_versions"`
	Enabled        *bool             `cty:"enabled" hcl:"enabled"`
	Snapshot       *bool             `cty:"snapshot" hcl:"snapshot"`
	Version        *string           `cty:"version" hcl:"version"`
}

type SiteSettingLedValue struct {
	Brightness *int64 `cty:"brightness" hcl:"brightness"`
	Enabled    *bool  `cty:"enabled" hcl:"enabled"`
}

type SiteSettingMarvisValue struct {
	AutoOperations *SiteSettingAutoOperationsValue `cty:"auto_operations" hcl:"auto_operations"`
}

type SiteSettingAutoOperationsValue struct {
	ApInsufficientCapacity                 *bool `cty:"ap_insufficient_capacity" hcl:"ap_insufficient_capacity"`
	ApLoop                                 *bool `cty:"ap_loop" hcl:"ap_loop"`
	ApNonCompliant                         *bool `cty:"ap_non_compliant" hcl:"ap_non_compliant"`
	BouncePortForAbnormalPoeClient         *bool `cty:"bounce_port_for_abnormal_poe_client" hcl:"bounce_port_for_abnormal_poe_client"`
	DisablePortWhenDdosProtocolViolation   *bool `cty:"disable_port_when_ddos_protocol_violation" hcl:"disable_port_when_ddos_protocol_violation"`
	DisablePortWhenRogueDhcpServerDetected *bool `cty:"disable_port_when_rogue_dhcp_server_detected" hcl:"disable_port_when_rogue_dhcp_server_detected"`
	GatewayNonCompliant                    *bool `cty:"gateway_non_compliant" hcl:"gateway_non_compliant"`
	SwitchMisconfiguredPort                *bool `cty:"switch_misconfigured_port" hcl:"switch_misconfigured_port"`
	SwitchPortStuck                        *bool `cty:"switch_port_stuck" hcl:"switch_port_stuck"`
}

type SiteSettingMnhaConfigValue struct {
	Enabled          *bool                                       `cty:"enabled" hcl:"enabled"`
	Icl              *SiteSettingIclValue                        `cty:"icl" hcl:"icl"`
	NodeMacs         []string                                    `cty:"node_macs" hcl:"node_macs"`
	RedundancyGroups map[string]SiteSettingRedundancyGroupsValue `cty:"redundancy_groups" hcl:"redundancy_groups"`
}

type SiteSettingIclValue struct {
	BackToBack *bool `cty:"back_to_back" hcl:"back_to_back"`
	Encrypted  *bool `cty:"encrypted" hcl:"encrypted"`
}

type SiteSettingRedundancyGroupsValue struct {
	PrimaryNode *string `cty:"primary_node" hcl:"primary_node"`
	ProbeHost   *string `cty:"probe_host" hcl:"probe_host"`
}

type SiteSettingMxedgeMgmtValue struct {
	ConfigAutoRevert *bool   `cty:"config_auto_revert" hcl:"config_auto_revert"`
	FipsEnabled      *bool   `cty:"fips_enabled" hcl:"fips_enabled"`
	MistPassword     *string `cty:"mist_password" hcl:"mist_password"`
	OobIpType        *string `cty:"oob_ip_type" hcl:"oob_ip_type"`
	OobIpType6       *string `cty:"oob_ip_type6" hcl:"oob_ip_type6"`
	RootPassword     *string `cty:"root_password" hcl:"root_password"`
}

type SiteSettingMxtunnelValue struct {
	AdditionalMxtunnels map[string]SiteSettingAdditionalMxtunnelsValue `cty:"additional_mxtunnels" hcl:"additional_mxtunnels"`
	ApSubnets           []string                                       `cty:"ap_subnets" hcl:"ap_subnets"`
	AutoPreemption      *SiteSettingAutoPreemptionValue                `cty:"auto_preemption" hcl:"auto_preemption"`
	Clusters            []SiteSettingClustersValue                     `cty:"clusters" hcl:"clusters"`
	CreatedTime         *float64                                       `cty:"created_time" hcl:"created_time"`
	Enabled             *bool                                          `cty:"enabled" hcl:"enabled"`
	ForSite             *bool                                          `cty:"for_site" hcl:"for_site"`
	HelloInterval       *int64                                         `cty:"hello_interval" hcl:"hello_interval"`
	HelloRetries        *int64                                         `cty:"hello_retries" hcl:"hello_retries"`
	Hosts               []string                                       `cty:"hosts" hcl:"hosts"`
	Id                  *string                                        `cty:"id" hcl:"id"`
	ModifiedTime        *float64                                       `cty:"modified_time" hcl:"modified_time"`
	Mtu                 *int64                                         `cty:"mtu" hcl:"mtu"`
	OrgId               *string                                        `cty:"org_id" hcl:"org_id"`
	Protocol            *string                                        `cty:"protocol" hcl:"protocol"`
	Radsec              *SiteSettingRadsecValue                        `cty:"radsec" hcl:"radsec"`
	SiteId              *string                                        `cty:"site_id" hcl:"site_id"`
	VlanIds             []int64                                        `cty:"vlan_ids" hcl:"vlan_ids"`
}

type SiteSettingAdditionalMxtunnelsValue struct {
	HelloInterval   *int64                            `cty:"hello_interval" hcl:"hello_interval"`
	HelloRetries    *int64                            `cty:"hello_retries" hcl:"hello_retries"`
	Protocol        *string                           `cty:"protocol" hcl:"protocol"`
	TuntermClusters []SiteSettingTuntermClustersValue `cty:"tunterm_clusters" hcl:"tunterm_clusters"`
	VlanIds         []int64                           `cty:"vlan_ids" hcl:"vlan_ids"`
}

type SiteSettingTuntermClustersValue struct {
	Name         *string  `cty:"name" hcl:"name"`
	TuntermHosts []string `cty:"tunterm_hosts" hcl:"tunterm_hosts"`
}

type SiteSettingAutoPreemptionValue struct {
	DayOfWeek *string `cty:"day_of_week" hcl:"day_of_week"`
	Enabled   *bool   `cty:"enabled" hcl:"enabled"`
	TimeOfDay *string `cty:"time_of_day" hcl:"time_of_day"`
}

type SiteSettingClustersValue struct {
	Name         *string  `cty:"name" hcl:"name"`
	TuntermHosts []string `cty:"tunterm_hosts" hcl:"tunterm_hosts"`
}

type SiteSettingRadsecValue struct {
	AcctServers []SiteSettingAcctServersValue `cty:"acct_servers" hcl:"acct_servers"`
	AuthServers []SiteSettingAuthServersValue `cty:"auth_servers" hcl:"auth_servers"`
	Enabled     *bool                         `cty:"enabled" hcl:"enabled"`
	UseMxedge   *bool                         `cty:"use_mxedge" hcl:"use_mxedge"`
}

type SiteSettingAcctServersValue struct {
	Host           string  `cty:"host" hcl:"host"`
	KeywrapEnabled *bool   `cty:"keywrap_enabled" hcl:"keywrap_enabled"`
	KeywrapFormat  *string `cty:"keywrap_format" hcl:"keywrap_format"`
	KeywrapKek     *string `cty:"keywrap_kek" hcl:"keywrap_kek"`
	KeywrapMack    *string `cty:"keywrap_mack" hcl:"keywrap_mack"`
	Port           *string `cty:"port" hcl:"port"`
	Secret         string  `cty:"secret" hcl:"secret"`
}

type SiteSettingAuthServersValue struct {
	Host                        string  `cty:"host" hcl:"host"`
	KeywrapEnabled              *bool   `cty:"keywrap_enabled" hcl:"keywrap_enabled"`
	KeywrapFormat               *string `cty:"keywrap_format" hcl:"keywrap_format"`
	KeywrapKek                  *string `cty:"keywrap_kek" hcl:"keywrap_kek"`
	KeywrapMack                 *string `cty:"keywrap_mack" hcl:"keywrap_mack"`
	Port                        *string `cty:"port" hcl:"port"`
	RequireMessageAuthenticator *bool   `cty:"require_message_authenticator" hcl:"require_message_authenticator"`
	Secret                      string  `cty:"secret" hcl:"secret"`
}

type SiteSettingOccupancyValue struct {
	AssetsEnabled             *bool  `cty:"assets_enabled" hcl:"assets_enabled"`
	ClientsEnabled            *bool  `cty:"clients_enabled" hcl:"clients_enabled"`
	MinDuration               *int64 `cty:"min_duration" hcl:"min_duration"`
	SdkclientsEnabled         *bool  `cty:"sdkclients_enabled" hcl:"sdkclients_enabled"`
	UnconnectedClientsEnabled *bool  `cty:"unconnected_clients_enabled" hcl:"unconnected_clients_enabled"`
}

type SiteSettingProxyValue struct {
	Disabled *bool   `cty:"disabled" hcl:"disabled"`
	Url      *string `cty:"url" hcl:"url"`
}

type SiteSettingRogueValue struct {
	AllowedVlanIds    []int64  `cty:"allowed_vlan_ids" hcl:"allowed_vlan_ids"`
	Enabled           *bool    `cty:"enabled" hcl:"enabled"`
	HoneypotEnabled   *bool    `cty:"honeypot_enabled" hcl:"honeypot_enabled"`
	MinDuration       *int64   `cty:"min_duration" hcl:"min_duration"`
	MinRogueDuration  *int64   `cty:"min_rogue_duration" hcl:"min_rogue_duration"`
	MinRogueRssi      *int64   `cty:"min_rogue_rssi" hcl:"min_rogue_rssi"`
	MinRssi           *int64   `cty:"min_rssi" hcl:"min_rssi"`
	WhitelistedBssids []string `cty:"whitelisted_bssids" hcl:"whitelisted_bssids"`
	WhitelistedSsids  []string `cty:"whitelisted_ssids" hcl:"whitelisted_ssids"`
}

type SiteSettingRtsaValue struct {
	AppWaking             *bool `cty:"app_waking" hcl:"app_waking"`
	DisableDeadReckoning  *bool `cty:"disable_dead_reckoning" hcl:"disable_dead_reckoning"`
	DisablePressureSensor *bool `cty:"disable_pressure_sensor" hcl:"disable_pressure_sensor"`
	Enabled               *bool `cty:"enabled" hcl:"enabled"`
	TrackAsset            *bool `cty:"track_asset" hcl:"track_asset"`
}

type SiteSettingSimpleAlertValue struct {
	ArpFailure  *SiteSettingArpFailureValue  `cty:"arp_failure" hcl:"arp_failure"`
	DhcpFailure *SiteSettingDhcpFailureValue `cty:"dhcp_failure" hcl:"dhcp_failure"`
	DnsFailure  *SiteSettingDnsFailureValue  `cty:"dns_failure" hcl:"dns_failure"`
}

type SiteSettingArpFailureValue struct {
	ClientCount   *int64 `cty:"client_count" hcl:"client_count"`
	Duration      *int64 `cty:"duration" hcl:"duration"`
	IncidentCount *int64 `cty:"incident_count" hcl:"incident_count"`
}

type SiteSettingDhcpFailureValue struct {
	ClientCount   *int64 `cty:"client_count" hcl:"client_count"`
	Duration      *int64 `cty:"duration" hcl:"duration"`
	IncidentCount *int64 `cty:"incident_count" hcl:"incident_count"`
}

type SiteSettingDnsFailureValue struct {
	ClientCount   *int64 `cty:"client_count" hcl:"client_count"`
	Duration      *int64 `cty:"duration" hcl:"duration"`
	IncidentCount *int64 `cty:"incident_count" hcl:"incident_count"`
}

type SiteSettingSkyatpValue struct {
	Enabled          *bool `cty:"enabled" hcl:"enabled"`
	SendIpMacMapping *bool `cty:"send_ip_mac_mapping" hcl:"send_ip_mac_mapping"`
}

type SiteSettingSleThresholdsValue struct {
	Capacity      *int64 `cty:"capacity" hcl:"capacity"`
	Coverage      *int64 `cty:"coverage" hcl:"coverage"`
	Throughput    *int64 `cty:"throughput" hcl:"throughput"`
	Timetoconnect *int64 `cty:"timetoconnect" hcl:"timetoconnect"`
}

type SiteSettingSrxAppValue struct {
	Enabled *bool `cty:"enabled" hcl:"enabled"`
}

type SiteSettingSsrValue struct {
	ConductorHosts []string                        `cty:"conductor_hosts" hcl:"conductor_hosts"`
	ConductorToken *string                         `cty:"conductor_token" hcl:"conductor_token"`
	DisableStats   *bool                           `cty:"disable_stats" hcl:"disable_stats"`
	Proxy          *SiteSettingProxyValue          `cty:"proxy" hcl:"proxy"`
	SsrAutoUpgrade *SiteSettingSsrAutoUpgradeValue `cty:"auto_upgrade" hcl:"auto_upgrade"`
}

type SiteSettingSsrAutoUpgradeValue struct {
	Channel        *string           `cty:"channel" hcl:"channel"`
	CustomVersions map[string]string `cty:"custom_versions" hcl:"custom_versions"`
	Enabled        *bool             `cty:"enabled" hcl:"enabled"`
	Version        *string           `cty:"version" hcl:"version"`
}

type SiteSettingSyntheticTestValue struct {
	Aggressiveness *string                                 `cty:"aggressiveness" hcl:"aggressiveness"`
	CustomProbes   map[string]SiteSettingCustomProbesValue `cty:"custom_probes" hcl:"custom_probes"`
	Disabled       *bool                                   `cty:"disabled" hcl:"disabled"`
	LanNetworks    []SiteSettingLanNetworksValue           `cty:"lan_networks" hcl:"lan_networks"`
	Vlans          []SiteSettingVlansValue                 `cty:"vlans" hcl:"vlans"`
	WanSpeedtest   *SiteSettingWanSpeedtestValue           `cty:"wan_speedtest" hcl:"wan_speedtest"`
}

type SiteSettingCustomProbesValue struct {
	Aggressiveness   *string `cty:"aggressiveness" hcl:"aggressiveness"`
	Target           *string `cty:"target" hcl:"target"`
	Threshold        *int64  `cty:"threshold" hcl:"threshold"`
	CustomProbesType *string `cty:"type" hcl:"type"`
}

type SiteSettingLanNetworksValue struct {
	Networks []string `cty:"networks" hcl:"networks"`
	Probes   []string `cty:"probes" hcl:"probes"`
}

type SiteSettingVlansValue struct {
	CustomTestUrls []string `cty:"custom_test_urls" hcl:"custom_test_urls"`
	Disabled       *bool    `cty:"disabled" hcl:"disabled"`
	Probes         []string `cty:"probes" hcl:"probes"`
	VlanIds        []string `cty:"vlan_ids" hcl:"vlan_ids"`
}

type SiteSettingWanSpeedtestValue struct {
	Disabled  *bool   `cty:"disabled" hcl:"disabled"`
	TimeOfDay *string `cty:"time_of_day" hcl:"time_of_day"`
}

type SiteSettingTuntermMonitoringValue struct {
	Host      *string `cty:"host" hcl:"host"`
	Port      *int64  `cty:"port" hcl:"port"`
	Protocol  *string `cty:"protocol" hcl:"protocol"`
	SrcVlanId *int64  `cty:"src_vlan_id" hcl:"src_vlan_id"`
	Timeout   *int64  `cty:"timeout" hcl:"timeout"`
}

type SiteSettingTuntermMulticastConfigValue struct {
	Mdns         *SiteSettingMdnsValue `cty:"mdns" hcl:"mdns"`
	MulticastAll *bool                 `cty:"multicast_all" hcl:"multicast_all"`
	Ssdp         SiteSettingSsdpValue  `cty:"ssdp" hcl:"ssdp"`
}

type SiteSettingMdnsValue struct {
	Enabled *bool   `cty:"enabled" hcl:"enabled"`
	VlanIds []int64 `cty:"vlan_ids" hcl:"vlan_ids"`
}

type SiteSettingSsdpValue struct {
	Enabled *bool   `cty:"enabled" hcl:"enabled"`
	VlanIds []int64 `cty:"vlan_ids" hcl:"vlan_ids"`
}

type SiteSettingUplinkPortConfigValue struct {
	Dot1x             *bool `cty:"dot1x" hcl:"dot1x"`
	KeepWlansUpIfDown *bool `cty:"keep_wlans_up_if_down" hcl:"keep_wlans_up_if_down"`
}

type SiteSettingUwbConfigValue struct {
	Enabled       *bool   `cty:"enabled" hcl:"enabled"`
	Host          *string `cty:"host" hcl:"host"`
	Port          *int64  `cty:"port" hcl:"port"`
	Slot          *int64  `cty:"slot" hcl:"slot"`
	UwbConfigType *string `cty:"type" hcl:"type"`
}

type SiteSettingVarsAnnotationsValue struct {
	Note                *string `cty:"note" hcl:"note"`
	VarsAnnotationsType *string `cty:"type" hcl:"type"`
}

type SiteSettingVnaValue struct {
	Enabled *bool `cty:"enabled" hcl:"enabled"`
}

type SiteSettingVsInstanceValue struct {
	Networks []string `cty:"networks" hcl:"networks"`
}

type SiteSettingWanVnaValue struct {
	Enabled *bool `cty:"enabled" hcl:"enabled"`
}

type SiteSettingWidsValue struct {
	RepeatedAuthFailures *SiteSettingRepeatedAuthFailuresValue `cty:"repeated_auth_failures" hcl:"repeated_auth_failures"`
}

type SiteSettingRepeatedAuthFailuresValue struct {
	Duration  *int64 `cty:"duration" hcl:"duration"`
	Threshold *int64 `cty:"threshold" hcl:"threshold"`
}

type SiteSettingWifiValue struct {
	CiscoEnabled                      *bool   `cty:"cisco_enabled" hcl:"cisco_enabled"`
	Disable11k                        *bool   `cty:"disable_11k" hcl:"disable_11k"`
	DisableRadiosWhenPowerConstrained *bool   `cty:"disable_radios_when_power_constrained" hcl:"disable_radios_when_power_constrained"`
	EnableArpSpoofCheck               *bool   `cty:"enable_arp_spoof_check" hcl:"enable_arp_spoof_check"`
	EnableSharedRadioScanning         *bool   `cty:"enable_shared_radio_scanning" hcl:"enable_shared_radio_scanning"`
	Enabled                           *bool   `cty:"enabled" hcl:"enabled"`
	LocateConnected                   *bool   `cty:"locate_connected" hcl:"locate_connected"`
	LocateUnconnected                 *bool   `cty:"locate_unconnected" hcl:"locate_unconnected"`
	MeshAllowDfs                      *bool   `cty:"mesh_allow_dfs" hcl:"mesh_allow_dfs"`
	MeshEnableCrm                     *bool   `cty:"mesh_enable_crm" hcl:"mesh_enable_crm"`
	MeshEnabled                       *bool   `cty:"mesh_enabled" hcl:"mesh_enabled"`
	MeshPsk                           *string `cty:"mesh_psk" hcl:"mesh_psk"`
	MeshSsid                          *string `cty:"mesh_ssid" hcl:"mesh_ssid"`
	ProxyArp                          *string `cty:"proxy_arp" hcl:"proxy_arp"`
}

type SiteSettingWiredVnaValue struct {
	Enabled *bool `cty:"enabled" hcl:"enabled"`
}

type SiteSettingZoneOccupancyAlertValue struct {
	EmailNotifiers []string `cty:"email_notifiers" hcl:"email_notifiers"`
	Enabled        *bool    `cty:"enabled" hcl:"enabled"`
	Threshold      *int64   `cty:"threshold" hcl:"threshold"`
}
