package provider

type OrgGatewaytemplateModel struct {
	AdditionalConfigCmds    []string                                          `hcl:"additional_config_cmds"`
	BgpConfig               map[string]OrgGatewaytemplateBgpConfigValue       `hcl:"bgp_config"`
	DhcpdConfig             *OrgGatewaytemplateDhcpdConfigValue               `hcl:"dhcpd_config"`
	DnsOverride             *bool                                             `hcl:"dns_override"`
	DnsServers              []string                                          `hcl:"dns_servers"`
	DnsSuffix               []string                                          `hcl:"dns_suffix"`
	EnableZoneBasedPolicies *bool                                             `hcl:"enable_zone_based_policies"`
	ExtraRoutes             map[string]OrgGatewaytemplateExtraRoutesValue     `hcl:"extra_routes"`
	ExtraRoutes6            map[string]OrgGatewaytemplateExtraRoutes6Value    `hcl:"extra_routes6"`
	GatewayMgmt             *OrgGatewaytemplateGatewayMgmtValue               `hcl:"gateway_mgmt"`
	IdpProfiles             map[string]OrgGatewaytemplateIdpProfilesValue     `hcl:"idp_profiles"`
	IpConfigs               map[string]OrgGatewaytemplateIpConfigsValue       `hcl:"ip_configs"`
	MnhaConfig              *OrgGatewaytemplateMnhaConfigValue                `hcl:"mnha_config"`
	Name                    string                                            `hcl:"name"`
	Networks                []OrgGatewaytemplateNetworksValue                 `hcl:"networks"`
	NtpOverride             *bool                                             `hcl:"ntp_override"`
	NtpServers              []string                                          `hcl:"ntp_servers"`
	OobIpConfig             *OrgGatewaytemplateOobIpConfigValue               `hcl:"oob_ip_config"`
	OrgId                   string                                            `hcl:"org_id"`
	PathPreferences         map[string]OrgGatewaytemplatePathPreferencesValue `hcl:"path_preferences"`
	PortConfig              map[string]OrgGatewaytemplatePortConfigValue      `hcl:"port_config"`
	RouterId                *string                                           `hcl:"router_id"`
	RoutingPolicies         map[string]OrgGatewaytemplateRoutingPoliciesValue `hcl:"routing_policies"`
	ServicePolicies         []OrgGatewaytemplateServicePoliciesValue          `hcl:"service_policies"`
	SnmpConfig              *OrgGatewaytemplateSnmpConfigValue                `hcl:"snmp_config"`
	SsrAdditionalConfigCmds []string                                          `hcl:"ssr_additional_config_cmds"`
	TunnelConfigs           map[string]OrgGatewaytemplateTunnelConfigsValue   `hcl:"tunnel_configs"`
	TunnelProviderOptions   *OrgGatewaytemplateTunnelProviderOptionsValue     `hcl:"tunnel_provider_options"`
	Type                    *string                                           `hcl:"type"`
	UrlFilteringDenyMsg     *string                                           `hcl:"url_filtering_deny_msg"`
	VrfConfig               *OrgGatewaytemplateVrfConfigValue                 `hcl:"vrf_config"`
	VrfInstances            map[string]OrgGatewaytemplateVrfInstancesValue    `hcl:"vrf_instances"`
}

type OrgGatewaytemplateBgpConfigValue struct {
	AuthKey                *string                                     `cty:"auth_key" hcl:"auth_key"`
	BfdMinimumInterval     *int64                                      `cty:"bfd_minimum_interval" hcl:"bfd_minimum_interval"`
	BfdMultiplier          *int64                                      `cty:"bfd_multiplier" hcl:"bfd_multiplier"`
	DisableBfd             *bool                                       `cty:"disable_bfd" hcl:"disable_bfd"`
	Export                 *string                                     `cty:"export" hcl:"export"`
	ExportPolicy           *string                                     `cty:"export_policy" hcl:"export_policy"`
	ExtendedV4Nexthop      *bool                                       `cty:"extended_v4_nexthop" hcl:"extended_v4_nexthop"`
	GracefulRestartTime    *int64                                      `cty:"graceful_restart_time" hcl:"graceful_restart_time"`
	HoldTime               *int64                                      `cty:"hold_time" hcl:"hold_time"`
	Import                 *string                                     `cty:"import" hcl:"import"`
	ImportPolicy           *string                                     `cty:"import_policy" hcl:"import_policy"`
	LocalAs                *string                                     `cty:"local_as" hcl:"local_as"`
	NeighborAs             *string                                     `cty:"neighbor_as" hcl:"neighbor_as"`
	Neighbors              map[string]OrgGatewaytemplateNeighborsValue `cty:"neighbors" hcl:"neighbors"`
	Networks               []string                                    `cty:"networks" hcl:"networks"`
	NoPrivateAs            *bool                                       `cty:"no_private_as" hcl:"no_private_as"`
	NoReadvertiseToOverlay *bool                                       `cty:"no_readvertise_to_overlay" hcl:"no_readvertise_to_overlay"`
	TunnelName             *string                                     `cty:"tunnel_name" hcl:"tunnel_name"`
	BgpConfigType          *string                                     `cty:"type" hcl:"type"`
	Via                    string                                      `cty:"via" hcl:"via"`
	VpnName                *string                                     `cty:"vpn_name" hcl:"vpn_name"`
	WanName                *string                                     `cty:"wan_name" hcl:"wan_name"`
}

type OrgGatewaytemplateNeighborsValue struct {
	Disabled     *bool   `cty:"disabled" hcl:"disabled"`
	ExportPolicy *string `cty:"export_policy" hcl:"export_policy"`
	HoldTime     *int64  `cty:"hold_time" hcl:"hold_time"`
	ImportPolicy *string `cty:"import_policy" hcl:"import_policy"`
	MultihopTtl  *int64  `cty:"multihop_ttl" hcl:"multihop_ttl"`
	NeighborAs   string  `cty:"neighbor_as" hcl:"neighbor_as"`
	TunnelVia    *string `cty:"tunnel_via" hcl:"tunnel_via"`
}

type OrgGatewaytemplateDhcpdConfigValue struct {
	Config  map[string]OrgGatewaytemplateConfigValue `cty:"config" hcl:"config"`
	Enabled *bool                                    `cty:"enabled" hcl:"enabled"`
}

type OrgGatewaytemplateConfigValue struct {
	DnsServers         []string                                             `cty:"dns_servers" hcl:"dns_servers"`
	DnsSuffix          []string                                             `cty:"dns_suffix" hcl:"dns_suffix"`
	FixedBindings      map[string]OrgGatewaytemplateFixedBindingsValue      `cty:"fixed_bindings" hcl:"fixed_bindings"`
	Gateway            *string                                              `cty:"gateway" hcl:"gateway"`
	Ip6End             *string                                              `cty:"ip6_end" hcl:"ip6_end"`
	Ip6Start           *string                                              `cty:"ip6_start" hcl:"ip6_start"`
	IpEnd4             *string                                              `cty:"ip_end" hcl:"ip_end"`
	IpStart4           *string                                              `cty:"ip_start" hcl:"ip_start"`
	LeaseTime          *int64                                               `cty:"lease_time" hcl:"lease_time"`
	Options            map[string]OrgGatewaytemplateOptionsValue            `cty:"options" hcl:"options"`
	ServerIdOverride   *bool                                                `cty:"server_id_override" hcl:"server_id_override"`
	Servers4           []string                                             `cty:"servers" hcl:"servers"`
	Serversv6          []string                                             `cty:"serversv6" hcl:"serversv6"`
	Type4              *string                                              `cty:"type" hcl:"type"`
	Type6              *string                                              `cty:"type6" hcl:"type6"`
	VendorEncapsulated map[string]OrgGatewaytemplateVendorEncapsulatedValue `cty:"vendor_encapsulated" hcl:"vendor_encapsulated"`
}

type OrgGatewaytemplateFixedBindingsValue struct {
	Ip   *string `cty:"ip" hcl:"ip"`
	Ip6  *string `cty:"ip6" hcl:"ip6"`
	Name *string `cty:"name" hcl:"name"`
}

type OrgGatewaytemplateOptionsValue struct {
	OptionsType *string `cty:"type" hcl:"type"`
	Value       *string `cty:"value" hcl:"value"`
}

type OrgGatewaytemplateVendorEncapsulatedValue struct {
	VendorEncapsulatedType *string `cty:"type" hcl:"type"`
	Value                  *string `cty:"value" hcl:"value"`
}

type OrgGatewaytemplateExtraRoutesValue struct {
	Via string `cty:"via" hcl:"via"`
}

type OrgGatewaytemplateExtraRoutes6Value struct {
	Via string `cty:"via" hcl:"via"`
}

type OrgGatewaytemplateMnhaConfigValue struct {
	Enabled          *bool                                              `cty:"enabled" hcl:"enabled"`
	Icl              *OrgGatewaytemplateIclValue                        `cty:"icl" hcl:"icl"`
	NodeMacs         []string                                           `cty:"node_macs" hcl:"node_macs"`
	RedundancyGroups map[string]OrgGatewaytemplateRedundancyGroupsValue `cty:"redundancy_groups" hcl:"redundancy_groups"`
}

type OrgGatewaytemplateIclValue struct {
	BackToBack *bool `cty:"back_to_back" hcl:"back_to_back"`
	Encrypted  *bool `cty:"encrypted" hcl:"encrypted"`
}

type OrgGatewaytemplateRedundancyGroupsValue struct {
	PrimaryNode *string `cty:"primary_node" hcl:"primary_node"`
	ProbeHost   *string `cty:"probe_host" hcl:"probe_host"`
}

type OrgGatewaytemplateGatewayMgmtValue struct {
	AdminSshkeys               []string                                    `cty:"admin_sshkeys" hcl:"admin_sshkeys"`
	AppProbing                 *OrgGatewaytemplateAppProbingValue          `cty:"app_probing" hcl:"app_probing"`
	AppUsage                   *bool                                       `cty:"app_usage" hcl:"app_usage"`
	AutoSignatureUpdate        *OrgGatewaytemplateAutoSignatureUpdateValue `cty:"auto_signature_update" hcl:"auto_signature_update"`
	ConfigRevertTimer          *int64                                      `cty:"config_revert_timer" hcl:"config_revert_timer"`
	DisableConsole             *bool                                       `cty:"disable_console" hcl:"disable_console"`
	DisableIdpPcap             *bool                                       `cty:"disable_idp_pcap" hcl:"disable_idp_pcap"`
	DisableOob                 *bool                                       `cty:"disable_oob" hcl:"disable_oob"`
	DisableUsb                 *bool                                       `cty:"disable_usb" hcl:"disable_usb"`
	FipsEnabled                *bool                                       `cty:"fips_enabled" hcl:"fips_enabled"`
	ProbeHosts                 []string                                    `cty:"probe_hosts" hcl:"probe_hosts"`
	ProbeHostsv6               []string                                    `cty:"probe_hostsv6" hcl:"probe_hostsv6"`
	ProtectRe                  *OrgGatewaytemplateProtectReValue           `cty:"protect_re" hcl:"protect_re"`
	RootPassword               *string                                     `cty:"root_password" hcl:"root_password"`
	SecurityLogSourceAddress   *string                                     `cty:"security_log_source_address" hcl:"security_log_source_address"`
	SecurityLogSourceInterface *string                                     `cty:"security_log_source_interface" hcl:"security_log_source_interface"`
}

type OrgGatewaytemplateAppProbingValue struct {
	Apps       []string                            `cty:"apps" hcl:"apps"`
	CustomApps []OrgGatewaytemplateCustomAppsValue `cty:"custom_apps" hcl:"custom_apps"`
	Enabled    *bool                               `cty:"enabled" hcl:"enabled"`
}

type OrgGatewaytemplateCustomAppsValue struct {
	Address    *string  `cty:"address" hcl:"address"`
	AppType    *string  `cty:"app_type" hcl:"app_type"`
	Hostnames  []string `cty:"hostnames" hcl:"hostnames"`
	Key        *string  `cty:"key" hcl:"key"`
	Name       *string  `cty:"name" hcl:"name"`
	Network    *string  `cty:"network" hcl:"network"`
	PacketSize *int64   `cty:"packet_size" hcl:"packet_size"`
	Protocol   *string  `cty:"protocol" hcl:"protocol"`
	Url        *string  `cty:"url" hcl:"url"`
	Vrf        *string  `cty:"vrf" hcl:"vrf"`
}

type OrgGatewaytemplateAutoSignatureUpdateValue struct {
	DayOfWeek *string `cty:"day_of_week" hcl:"day_of_week"`
	Enable    *bool   `cty:"enable" hcl:"enable"`
	TimeOfDay *string `cty:"time_of_day" hcl:"time_of_day"`
}

type OrgGatewaytemplateProtectReValue struct {
	AllowedServices []string                        `cty:"allowed_services" hcl:"allowed_services"`
	Custom          []OrgGatewaytemplateCustomValue `cty:"custom" hcl:"custom"`
	Enabled         *bool                           `cty:"enabled" hcl:"enabled"`
	HitCount        *bool                           `cty:"hit_count" hcl:"hit_count"`
	TrustedHosts    []string                        `cty:"trusted_hosts" hcl:"trusted_hosts"`
}

type OrgGatewaytemplateCustomValue struct {
	PortRange *string  `cty:"port_range" hcl:"port_range"`
	Protocol  *string  `cty:"protocol" hcl:"protocol"`
	Subnets   []string `cty:"subnets" hcl:"subnets"`
}

type OrgGatewaytemplateIdpProfilesValue struct {
	BaseProfile *string                             `cty:"base_profile" hcl:"base_profile"`
	Name        *string                             `cty:"name" hcl:"name"`
	OrgId       *string                             `cty:"org_id" hcl:"org_id"`
	Overwrites  []OrgGatewaytemplateOverwritesValue `cty:"overwrites" hcl:"overwrites"`
}

type OrgGatewaytemplateOverwritesValue struct {
	Action                      *string                                             `cty:"action" hcl:"action"`
	IpdProfileOverwriteMatching *OrgGatewaytemplateIpdProfileOverwriteMatchingValue `cty:"matching" hcl:"matching"`
	Name                        *string                                             `cty:"name" hcl:"name"`
}

type OrgGatewaytemplateIpdProfileOverwriteMatchingValue struct {
	AttackName []string `cty:"attack_name" hcl:"attack_name"`
	DstSubnet  []string `cty:"dst_subnet" hcl:"dst_subnet"`
	Severity   []string `cty:"severity" hcl:"severity"`
}

type OrgGatewaytemplateIpConfigsValue struct {
	Ip            *string  `cty:"ip" hcl:"ip"`
	Ip6           *string  `cty:"ip6" hcl:"ip6"`
	Netmask       *string  `cty:"netmask" hcl:"netmask"`
	Netmask6      *string  `cty:"netmask6" hcl:"netmask6"`
	SecondaryIps  []string `cty:"secondary_ips" hcl:"secondary_ips"`
	IpConfigsType *string  `cty:"type" hcl:"type"`
	Type6         *string  `cty:"type6" hcl:"type6"`
}

type OrgGatewaytemplateNetworksValue struct {
	DisallowMistServices *bool                                       `cty:"disallow_mist_services" hcl:"disallow_mist_services"`
	Gateway              *string                                     `cty:"gateway" hcl:"gateway"`
	Gateway6             *string                                     `cty:"gateway6" hcl:"gateway6"`
	InternalAccess       *OrgGatewaytemplateInternalAccessValue      `cty:"internal_access" hcl:"internal_access"`
	InternetAccess       *OrgGatewaytemplateInternetAccessValue      `cty:"internet_access" hcl:"internet_access"`
	Isolation            *bool                                       `cty:"isolation" hcl:"isolation"`
	Multicast            *OrgGatewaytemplateMulticastValue           `cty:"multicast" hcl:"multicast"`
	Name                 *string                                     `cty:"name" hcl:"name"`
	RoutedForNetworks    []string                                    `cty:"routed_for_networks" hcl:"routed_for_networks"`
	Subnet               string                                      `cty:"subnet" hcl:"subnet"`
	Subnet6              *string                                     `cty:"subnet6" hcl:"subnet6"`
	Tenants              map[string]OrgGatewaytemplateTenantsValue   `cty:"tenants" hcl:"tenants"`
	VlanId               *string                                     `cty:"vlan_id" hcl:"vlan_id"`
	VpnAccess            map[string]OrgGatewaytemplateVpnAccessValue `cty:"vpn_access" hcl:"vpn_access"`
	ZoneId               *string                                     `cty:"zone_id" hcl:"zone_id"`
}

type OrgGatewaytemplateInternalAccessValue struct {
	Enabled *bool `cty:"enabled" hcl:"enabled"`
}

type OrgGatewaytemplateInternetAccessValue struct {
	CreateSimpleServicePolicy    *bool                                                          `cty:"create_simple_service_policy" hcl:"create_simple_service_policy"`
	Enabled                      *bool                                                          `cty:"enabled" hcl:"enabled"`
	InternetAccessDestinationNat map[string]OrgGatewaytemplateInternetAccessDestinationNatValue `cty:"destination_nat" hcl:"destination_nat"`
	InternetAccessStaticNat      map[string]OrgGatewaytemplateInternetAccessStaticNatValue      `cty:"static_nat" hcl:"static_nat"`
	Restricted                   *bool                                                          `cty:"restricted" hcl:"restricted"`
}

type OrgGatewaytemplateInternetAccessDestinationNatValue struct {
	InternalIp *string `cty:"internal_ip" hcl:"internal_ip"`
	Name       string  `cty:"name" hcl:"name"`
	Port       *string `cty:"port" hcl:"port"`
	WanName    *string `cty:"wan_name" hcl:"wan_name"`
}

type OrgGatewaytemplateInternetAccessStaticNatValue struct {
	InternalIp string  `cty:"internal_ip" hcl:"internal_ip"`
	Name       string  `cty:"name" hcl:"name"`
	WanName    *string `cty:"wan_name" hcl:"wan_name"`
}

type OrgGatewaytemplateMulticastValue struct {
	DisableIgmp *bool                                    `cty:"disable_igmp" hcl:"disable_igmp"`
	Enabled     *bool                                    `cty:"enabled" hcl:"enabled"`
	Groups      map[string]OrgGatewaytemplateGroupsValue `cty:"groups" hcl:"groups"`
}

type OrgGatewaytemplateGroupsValue struct {
	RpIp *string `cty:"rp_ip" hcl:"rp_ip"`
}

type OrgGatewaytemplateTenantsValue struct {
	Addresses []string `cty:"addresses" hcl:"addresses"`
}

type OrgGatewaytemplateVpnAccessValue struct {
	AdvertisedSubnet          *string                                                   `cty:"advertised_subnet" hcl:"advertised_subnet"`
	AllowPing                 *bool                                                     `cty:"allow_ping" hcl:"allow_ping"`
	NatPool                   *string                                                   `cty:"nat_pool" hcl:"nat_pool"`
	NoReadvertiseToLanBgp     *bool                                                     `cty:"no_readvertise_to_lan_bgp" hcl:"no_readvertise_to_lan_bgp"`
	NoReadvertiseToLanOspf    *bool                                                     `cty:"no_readvertise_to_lan_ospf" hcl:"no_readvertise_to_lan_ospf"`
	NoReadvertiseToOverlay    *bool                                                     `cty:"no_readvertise_to_overlay" hcl:"no_readvertise_to_overlay"`
	OtherVrfs                 []string                                                  `cty:"other_vrfs" hcl:"other_vrfs"`
	Routed                    *bool                                                     `cty:"routed" hcl:"routed"`
	SourceNat                 *OrgGatewaytemplateSourceNatValue                         `cty:"source_nat" hcl:"source_nat"`
	SummarizedSubnet          *string                                                   `cty:"summarized_subnet" hcl:"summarized_subnet"`
	SummarizedSubnetToLanBgp  *string                                                   `cty:"summarized_subnet_to_lan_bgp" hcl:"summarized_subnet_to_lan_bgp"`
	SummarizedSubnetToLanOspf *string                                                   `cty:"summarized_subnet_to_lan_ospf" hcl:"summarized_subnet_to_lan_ospf"`
	VpnAccessDestinationNat   map[string]OrgGatewaytemplateVpnAccessDestinationNatValue `cty:"destination_nat" hcl:"destination_nat"`
	VpnAccessStaticNat        map[string]OrgGatewaytemplateVpnAccessStaticNatValue      `cty:"static_nat" hcl:"static_nat"`
}

type OrgGatewaytemplateSourceNatValue struct {
	ExternalIp *string `cty:"external_ip" hcl:"external_ip"`
}

type OrgGatewaytemplateVpnAccessDestinationNatValue struct {
	InternalIp *string `cty:"internal_ip" hcl:"internal_ip"`
	Name       *string `cty:"name" hcl:"name"`
	Port       *string `cty:"port" hcl:"port"`
}

type OrgGatewaytemplateVpnAccessStaticNatValue struct {
	InternalIp string `cty:"internal_ip" hcl:"internal_ip"`
	Name       string `cty:"name" hcl:"name"`
}

type OrgGatewaytemplateOobIpConfigValue struct {
	Gateway              *string                       `cty:"gateway" hcl:"gateway"`
	Ip                   *string                       `cty:"ip" hcl:"ip"`
	Netmask              *string                       `cty:"netmask" hcl:"netmask"`
	Node1                *OrgGatewaytemplateNode1Value `cty:"node1" hcl:"node1"`
	OobIpConfigType      *string                       `cty:"type" hcl:"type"`
	UseMgmtVrf           *bool                         `cty:"use_mgmt_vrf" hcl:"use_mgmt_vrf"`
	UseMgmtVrfForHostOut *bool                         `cty:"use_mgmt_vrf_for_host_out" hcl:"use_mgmt_vrf_for_host_out"`
	VlanId               *string                       `cty:"vlan_id" hcl:"vlan_id"`
}

type OrgGatewaytemplateNode1Value struct {
	Gateway              *string `cty:"gateway" hcl:"gateway"`
	Ip                   *string `cty:"ip" hcl:"ip"`
	Netmask              *string `cty:"netmask" hcl:"netmask"`
	Node1Type            *string `cty:"type" hcl:"type"`
	UseMgmtVrf           *bool   `cty:"use_mgmt_vrf" hcl:"use_mgmt_vrf"`
	UseMgmtVrfForHostOut *bool   `cty:"use_mgmt_vrf_for_host_out" hcl:"use_mgmt_vrf_for_host_out"`
	VlanId               *string `cty:"vlan_id" hcl:"vlan_id"`
}

type OrgGatewaytemplatePathPreferencesValue struct {
	Paths    []OrgGatewaytemplatePathsValue `cty:"paths" hcl:"paths"`
	Strategy *string                        `cty:"strategy" hcl:"strategy"`
}

type OrgGatewaytemplatePathsValue struct {
	Cost           *int64   `cty:"cost" hcl:"cost"`
	Disabled       *bool    `cty:"disabled" hcl:"disabled"`
	GatewayIp      *string  `cty:"gateway_ip" hcl:"gateway_ip"`
	InternetAccess *bool    `cty:"internet_access" hcl:"internet_access"`
	Name           *string  `cty:"name" hcl:"name"`
	Networks       []string `cty:"networks" hcl:"networks"`
	TargetIps      []string `cty:"target_ips" hcl:"target_ips"`
	PathsType      string   `cty:"type" hcl:"type"`
	WanName        *string  `cty:"wan_name" hcl:"wan_name"`
}

type OrgGatewaytemplatePortConfigValue struct {
	AeDisableLacp          *bool                                             `cty:"ae_disable_lacp" hcl:"ae_disable_lacp"`
	AeIdx                  *string                                           `cty:"ae_idx" hcl:"ae_idx"`
	AeLacpForceUp          *bool                                             `cty:"ae_lacp_force_up" hcl:"ae_lacp_force_up"`
	Aggregated             *bool                                             `cty:"aggregated" hcl:"aggregated"`
	Critical               *bool                                             `cty:"critical" hcl:"critical"`
	Description            *string                                           `cty:"description" hcl:"description"`
	DisableAutoneg         *bool                                             `cty:"disable_autoneg" hcl:"disable_autoneg"`
	Disabled               *bool                                             `cty:"disabled" hcl:"disabled"`
	DslType                *string                                           `cty:"dsl_type" hcl:"dsl_type"`
	DslVci                 *int64                                            `cty:"dsl_vci" hcl:"dsl_vci"`
	DslVpi                 *int64                                            `cty:"dsl_vpi" hcl:"dsl_vpi"`
	Duplex                 *string                                           `cty:"duplex" hcl:"duplex"`
	LteApn                 *string                                           `cty:"lte_apn" hcl:"lte_apn"`
	LteAuth                *string                                           `cty:"lte_auth" hcl:"lte_auth"`
	LteBackup              *bool                                             `cty:"lte_backup" hcl:"lte_backup"`
	LtePassword            *string                                           `cty:"lte_password" hcl:"lte_password"`
	LteUsername            *string                                           `cty:"lte_username" hcl:"lte_username"`
	Mtu                    *int64                                            `cty:"mtu" hcl:"mtu"`
	Name                   *string                                           `cty:"name" hcl:"name"`
	Networks               []string                                          `cty:"networks" hcl:"networks"`
	OuterVlanId            *int64                                            `cty:"outer_vlan_id" hcl:"outer_vlan_id"`
	PoeDisabled            *bool                                             `cty:"poe_disabled" hcl:"poe_disabled"`
	PoeKeepStateWhenReboot *bool                                             `cty:"poe_keep_state_when_reboot" hcl:"poe_keep_state_when_reboot"`
	PortIpConfig           *OrgGatewaytemplatePortIpConfigValue              `cty:"ip_config" hcl:"ip_config"`
	PortNetwork            *string                                           `cty:"port_network" hcl:"port_network"`
	PreserveDscp           *bool                                             `cty:"preserve_dscp" hcl:"preserve_dscp"`
	Redundant              *bool                                             `cty:"redundant" hcl:"redundant"`
	RedundantGroup         *int64                                            `cty:"redundant_group" hcl:"redundant_group"`
	RethIdx                *string                                           `cty:"reth_idx" hcl:"reth_idx"`
	RethNode               *string                                           `cty:"reth_node" hcl:"reth_node"`
	Speed                  *string                                           `cty:"speed" hcl:"speed"`
	SsrNoVirtualMac        *bool                                             `cty:"ssr_no_virtual_mac" hcl:"ssr_no_virtual_mac"`
	SvrPortRange           *string                                           `cty:"svr_port_range" hcl:"svr_port_range"`
	TrafficShaping         *OrgGatewaytemplateTrafficShapingValue            `cty:"traffic_shaping" hcl:"traffic_shaping"`
	Usage                  string                                            `cty:"usage" hcl:"usage"`
	VlanId                 *string                                           `cty:"vlan_id" hcl:"vlan_id"`
	VpnPaths               map[string]OrgGatewaytemplateVpnPathsValue        `cty:"vpn_paths" hcl:"vpn_paths"`
	WanArpPolicer          *string                                           `cty:"wan_arp_policer" hcl:"wan_arp_policer"`
	WanExtIp               *string                                           `cty:"wan_ext_ip" hcl:"wan_ext_ip"`
	WanExtIp6              *string                                           `cty:"wan_ext_ip6" hcl:"wan_ext_ip6"`
	WanExtraRoutes         map[string]OrgGatewaytemplateWanExtraRoutesValue  `cty:"wan_extra_routes" hcl:"wan_extra_routes"`
	WanExtraRoutes6        map[string]OrgGatewaytemplateWanExtraRoutes6Value `cty:"wan_extra_routes6" hcl:"wan_extra_routes6"`
	WanNetworks            []string                                          `cty:"wan_networks" hcl:"wan_networks"`
	WanProbeOverride       *OrgGatewaytemplateWanProbeOverrideValue          `cty:"wan_probe_override" hcl:"wan_probe_override"`
	WanSourceNat           *OrgGatewaytemplateWanSourceNatValue              `cty:"wan_source_nat" hcl:"wan_source_nat"`
	WanSpeedtestMode       *string                                           `cty:"wan_speedtest_mode" hcl:"wan_speedtest_mode"`
	WanType                *string                                           `cty:"wan_type" hcl:"wan_type"`
}

type OrgGatewaytemplatePortIpConfigValue struct {
	Dns              []string `cty:"dns" hcl:"dns"`
	DnsSuffix        []string `cty:"dns_suffix" hcl:"dns_suffix"`
	Gateway          *string  `cty:"gateway" hcl:"gateway"`
	Gateway6         *string  `cty:"gateway6" hcl:"gateway6"`
	Ip               *string  `cty:"ip" hcl:"ip"`
	Ip6              *string  `cty:"ip6" hcl:"ip6"`
	MnhaVip          *string  `cty:"mnha_vip" hcl:"mnha_vip"`
	Netmask          *string  `cty:"netmask" hcl:"netmask"`
	Netmask6         *string  `cty:"netmask6" hcl:"netmask6"`
	Network          *string  `cty:"network" hcl:"network"`
	PoserPassword    *string  `cty:"poser_password" hcl:"poser_password"`
	PppoeAuth        *string  `cty:"pppoe_auth" hcl:"pppoe_auth"`
	PppoeUsername    *string  `cty:"pppoe_username" hcl:"pppoe_username"`
	PortIpConfigType *string  `cty:"type" hcl:"type"`
	Type6            *string  `cty:"type6" hcl:"type6"`
}

type OrgGatewaytemplateTrafficShapingValue struct {
	ClassPercentages []int64 `cty:"class_percentages" hcl:"class_percentages"`
	Enabled          *bool   `cty:"enabled" hcl:"enabled"`
	MaxTxKbps        *int64  `cty:"max_tx_kbps" hcl:"max_tx_kbps"`
}

type OrgGatewaytemplateVpnPathsValue struct {
	BfdProfile       *string                                `cty:"bfd_profile" hcl:"bfd_profile"`
	BfdUseTunnelMode *bool                                  `cty:"bfd_use_tunnel_mode" hcl:"bfd_use_tunnel_mode"`
	Preference       *int64                                 `cty:"preference" hcl:"preference"`
	Role             *string                                `cty:"role" hcl:"role"`
	TrafficShaping   *OrgGatewaytemplateTrafficShapingValue `cty:"traffic_shaping" hcl:"traffic_shaping"`
}

type OrgGatewaytemplateWanExtraRoutesValue struct {
	Via *string `cty:"via" hcl:"via"`
}

type OrgGatewaytemplateWanExtraRoutes6Value struct {
	Via *string `cty:"via" hcl:"via"`
}

type OrgGatewaytemplateWanProbeOverrideValue struct {
	Hostnames    []string                     `cty:"hostnames" hcl:"hostnames"`
	Http         *OrgGatewaytemplateHttpValue `cty:"http" hcl:"http"`
	Ip6s         []string                     `cty:"ip6s" hcl:"ip6s"`
	Ips          []string                     `cty:"ips" hcl:"ips"`
	ProbeProfile *string                      `cty:"probe_profile" hcl:"probe_profile"`
}

type OrgGatewaytemplateHttpValue struct {
	AcceptedStatusCodes []int64  `cty:"accepted_status_codes" hcl:"accepted_status_codes"`
	Urls                []string `cty:"urls" hcl:"urls"`
}

type OrgGatewaytemplateWanSourceNatValue struct {
	Disabled *bool   `cty:"disabled" hcl:"disabled"`
	Nat6Pool *string `cty:"nat6_pool" hcl:"nat6_pool"`
	NatPool  *string `cty:"nat_pool" hcl:"nat_pool"`
}

type OrgGatewaytemplateRoutingPoliciesValue struct {
	Terms []OrgGatewaytemplateTermsValue `cty:"terms" hcl:"terms"`
}

type OrgGatewaytemplateTermsValue struct {
	Actions                   *OrgGatewaytemplateActionsValue                   `cty:"actions" hcl:"actions"`
	RoutingPolicyTermMatching *OrgGatewaytemplateRoutingPolicyTermMatchingValue `cty:"matching" hcl:"matching"`
}

type OrgGatewaytemplateActionsValue struct {
	Accept            *bool    `cty:"accept" hcl:"accept"`
	AddCommunity      []string `cty:"add_community" hcl:"add_community"`
	AddTargetVrfs     []string `cty:"add_target_vrfs" hcl:"add_target_vrfs"`
	Community         []string `cty:"community" hcl:"community"`
	ExcludeAsPath     []string `cty:"exclude_as_path" hcl:"exclude_as_path"`
	ExcludeCommunity  []string `cty:"exclude_community" hcl:"exclude_community"`
	ExportCommunities []string `cty:"export_communities" hcl:"export_communities"`
	LocalPreference   *string  `cty:"local_preference" hcl:"local_preference"`
	NextPolicy        *bool    `cty:"next_policy" hcl:"next_policy"`
	NextTerm          *bool    `cty:"next_term" hcl:"next_term"`
	PrependAsPath     []string `cty:"prepend_as_path" hcl:"prepend_as_path"`
}

type OrgGatewaytemplateRoutingPolicyTermMatchingValue struct {
	AsPath         []string                            `cty:"as_path" hcl:"as_path"`
	Community      []string                            `cty:"community" hcl:"community"`
	Network        []string                            `cty:"network" hcl:"network"`
	Prefix         []string                            `cty:"prefix" hcl:"prefix"`
	Protocol       []string                            `cty:"protocol" hcl:"protocol"`
	RouteExists    *OrgGatewaytemplateRouteExistsValue `cty:"route_exists" hcl:"route_exists"`
	VpnNeighborMac []string                            `cty:"vpn_neighbor_mac" hcl:"vpn_neighbor_mac"`
	VpnPath        []string                            `cty:"vpn_path" hcl:"vpn_path"`
	VpnPathSla     *OrgGatewaytemplateVpnPathSlaValue  `cty:"vpn_path_sla" hcl:"vpn_path_sla"`
}

type OrgGatewaytemplateRouteExistsValue struct {
	Route   *string `cty:"route" hcl:"route"`
	VrfName *string `cty:"vrf_name" hcl:"vrf_name"`
}

type OrgGatewaytemplateVpnPathSlaValue struct {
	MaxJitter  *int64 `cty:"max_jitter" hcl:"max_jitter"`
	MaxLatency *int64 `cty:"max_latency" hcl:"max_latency"`
	MaxLoss    *int64 `cty:"max_loss" hcl:"max_loss"`
}

type OrgGatewaytemplateServicePoliciesValue struct {
	Action          *string                           `cty:"action" hcl:"action"`
	Antivirus       *OrgGatewaytemplateAntivirusValue `cty:"antivirus" hcl:"antivirus"`
	Appqoe          *OrgGatewaytemplateAppqoeValue    `cty:"appqoe" hcl:"appqoe"`
	Ewf             []OrgGatewaytemplateEwfValue      `cty:"ewf" hcl:"ewf"`
	Idp             *OrgGatewaytemplateIdpValue       `cty:"idp" hcl:"idp"`
	LocalRouting    *bool                             `cty:"local_routing" hcl:"local_routing"`
	Name            *string                           `cty:"name" hcl:"name"`
	PathPreference  *string                           `cty:"path_preference" hcl:"path_preference"`
	ServicepolicyId *string                           `cty:"servicepolicy_id" hcl:"servicepolicy_id"`
	Services        []string                          `cty:"services" hcl:"services"`
	Skyatp          *OrgGatewaytemplateSkyatpValue    `cty:"skyatp" hcl:"skyatp"`
	SslProxy        *OrgGatewaytemplateSslProxyValue  `cty:"ssl_proxy" hcl:"ssl_proxy"`
	Syslog          *OrgGatewaytemplateSyslogValue    `cty:"syslog" hcl:"syslog"`
	Tenants         []string                          `cty:"tenants" hcl:"tenants"`
}

type OrgGatewaytemplateAntivirusValue struct {
	AvprofileId *string `cty:"avprofile_id" hcl:"avprofile_id"`
	Enabled     *bool   `cty:"enabled" hcl:"enabled"`
	Profile     *string `cty:"profile" hcl:"profile"`
}

type OrgGatewaytemplateAppqoeValue struct {
	Enabled *bool `cty:"enabled" hcl:"enabled"`
}

type OrgGatewaytemplateEwfValue struct {
	AlertOnly    *bool   `cty:"alert_only" hcl:"alert_only"`
	BlockMessage *string `cty:"block_message" hcl:"block_message"`
	Enabled      *bool   `cty:"enabled" hcl:"enabled"`
	Profile      *string `cty:"profile" hcl:"profile"`
}

type OrgGatewaytemplateIdpValue struct {
	AlertOnly    *bool   `cty:"alert_only" hcl:"alert_only"`
	Enabled      *bool   `cty:"enabled" hcl:"enabled"`
	IdpprofileId *string `cty:"idpprofile_id" hcl:"idpprofile_id"`
	Profile      *string `cty:"profile" hcl:"profile"`
}

type OrgGatewaytemplateSkyatpValue struct {
	DnsDgaDetection    *OrgGatewaytemplateDnsDgaDetectionValue    `cty:"dns_dga_detection" hcl:"dns_dga_detection"`
	DnsTunnelDetection *OrgGatewaytemplateDnsTunnelDetectionValue `cty:"dns_tunnel_detection" hcl:"dns_tunnel_detection"`
	HttpInspection     *OrgGatewaytemplateHttpInspectionValue     `cty:"http_inspection" hcl:"http_inspection"`
	IotDevicePolicy    *OrgGatewaytemplateIotDevicePolicyValue    `cty:"iot_device_policy" hcl:"iot_device_policy"`
}

type OrgGatewaytemplateDnsDgaDetectionValue struct {
	Enabled *bool   `cty:"enabled" hcl:"enabled"`
	Profile *string `cty:"profile" hcl:"profile"`
}

type OrgGatewaytemplateDnsTunnelDetectionValue struct {
	Enabled *bool   `cty:"enabled" hcl:"enabled"`
	Profile *string `cty:"profile" hcl:"profile"`
}

type OrgGatewaytemplateHttpInspectionValue struct {
	Enabled *bool   `cty:"enabled" hcl:"enabled"`
	Profile *string `cty:"profile" hcl:"profile"`
}

type OrgGatewaytemplateIotDevicePolicyValue struct {
	Enabled *bool `cty:"enabled" hcl:"enabled"`
}

type OrgGatewaytemplateSslProxyValue struct {
	CiphersCategory *string `cty:"ciphers_category" hcl:"ciphers_category"`
	Enabled         *bool   `cty:"enabled" hcl:"enabled"`
}

type OrgGatewaytemplateSyslogValue struct {
	Enabled     *bool    `cty:"enabled" hcl:"enabled"`
	ServerNames []string `cty:"server_names" hcl:"server_names"`
}

type OrgGatewaytemplateTunnelConfigsValue struct {
	AutoProvision  *OrgGatewaytemplateAutoProvisionValue   `cty:"auto_provision" hcl:"auto_provision"`
	IkeLifetime    *int64                                  `cty:"ike_lifetime" hcl:"ike_lifetime"`
	IkeMode        *string                                 `cty:"ike_mode" hcl:"ike_mode"`
	IkeProposals   []OrgGatewaytemplateIkeProposalsValue   `cty:"ike_proposals" hcl:"ike_proposals"`
	IpsecLifetime  *int64                                  `cty:"ipsec_lifetime" hcl:"ipsec_lifetime"`
	IpsecProposals []OrgGatewaytemplateIpsecProposalsValue `cty:"ipsec_proposals" hcl:"ipsec_proposals"`
	LocalId        *string                                 `cty:"local_id" hcl:"local_id"`
	LocalSubnets   []string                                `cty:"local_subnets" hcl:"local_subnets"`
	Mode           *string                                 `cty:"mode" hcl:"mode"`
	Networks       []string                                `cty:"networks" hcl:"networks"`
	Primary        *OrgGatewaytemplatePrimaryValue         `cty:"primary" hcl:"primary"`
	Probe          *OrgGatewaytemplateProbeValue           `cty:"probe" hcl:"probe"`
	Protocol       *string                                 `cty:"protocol" hcl:"protocol"`
	Provider       string                                  `cty:"provider" hcl:"provider"`
	Psk            *string                                 `cty:"psk" hcl:"psk"`
	RemoteSubnets  []string                                `cty:"remote_subnets" hcl:"remote_subnets"`
	Secondary      *OrgGatewaytemplateSecondaryValue       `cty:"secondary" hcl:"secondary"`
	Version        *string                                 `cty:"version" hcl:"version"`
}

type OrgGatewaytemplateAutoProvisionValue struct {
	AutoProvisionPrimary   *OrgGatewaytemplateAutoProvisionPrimaryValue   `cty:"primary" hcl:"primary"`
	AutoProvisionSecondary *OrgGatewaytemplateAutoProvisionSecondaryValue `cty:"secondary" hcl:"secondary"`
	Enabled                *bool                                          `cty:"enabled" hcl:"enabled"`
	Latlng                 *OrgGatewaytemplateLatlngValue                 `cty:"latlng" hcl:"latlng"`
	Provider               *string                                        `cty:"provider" hcl:"provider"`
	Region                 *string                                        `cty:"region" hcl:"region"`
	ServiceConnection      *string                                        `cty:"service_connection" hcl:"service_connection"`
}

type OrgGatewaytemplateAutoProvisionPrimaryValue struct {
	ProbeIps []string `cty:"probe_ips" hcl:"probe_ips"`
	WanNames []string `cty:"wan_names" hcl:"wan_names"`
}

type OrgGatewaytemplateAutoProvisionSecondaryValue struct {
	ProbeIps []string `cty:"probe_ips" hcl:"probe_ips"`
	WanNames []string `cty:"wan_names" hcl:"wan_names"`
}

type OrgGatewaytemplateLatlngValue struct {
	Lat float64 `cty:"lat" hcl:"lat"`
	Lng float64 `cty:"lng" hcl:"lng"`
}

type OrgGatewaytemplateIkeProposalsValue struct {
	AuthAlgo *string `cty:"auth_algo" hcl:"auth_algo"`
	DhGroup  *string `cty:"dh_group" hcl:"dh_group"`
	EncAlgo  *string `cty:"enc_algo" hcl:"enc_algo"`
}

type OrgGatewaytemplateIpsecProposalsValue struct {
	AuthAlgo *string `cty:"auth_algo" hcl:"auth_algo"`
	DhGroup  *string `cty:"dh_group" hcl:"dh_group"`
	EncAlgo  *string `cty:"enc_algo" hcl:"enc_algo"`
}

type OrgGatewaytemplatePrimaryValue struct {
	Hosts          []string                          `cty:"hosts" hcl:"hosts"`
	InternalIp6s   []string                          `cty:"internal_ip6s" hcl:"internal_ip6s"`
	InternalIps    []string                          `cty:"internal_ips" hcl:"internal_ips"`
	ProbeHostnames []string                          `cty:"probe_hostnames" hcl:"probe_hostnames"`
	ProbeHttp      *OrgGatewaytemplateProbeHttpValue `cty:"probe_http" hcl:"probe_http"`
	ProbeIp6s      []string                          `cty:"probe_ip6s" hcl:"probe_ip6s"`
	ProbeIps       []string                          `cty:"probe_ips" hcl:"probe_ips"`
	RemoteIds      []string                          `cty:"remote_ids" hcl:"remote_ids"`
	WanNames       []string                          `cty:"wan_names" hcl:"wan_names"`
}

type OrgGatewaytemplateProbeHttpValue struct {
	AcceptedStatusCodes []int64  `cty:"accepted_status_codes" hcl:"accepted_status_codes"`
	Urls                []string `cty:"urls" hcl:"urls"`
}

type OrgGatewaytemplateProbeValue struct {
	Interval  *int64  `cty:"interval" hcl:"interval"`
	Threshold *int64  `cty:"threshold" hcl:"threshold"`
	Timeout   *int64  `cty:"timeout" hcl:"timeout"`
	ProbeType *string `cty:"type" hcl:"type"`
}

type OrgGatewaytemplateSecondaryValue struct {
	Hosts          []string                          `cty:"hosts" hcl:"hosts"`
	InternalIp6s   []string                          `cty:"internal_ip6s" hcl:"internal_ip6s"`
	InternalIps    []string                          `cty:"internal_ips" hcl:"internal_ips"`
	ProbeHostnames []string                          `cty:"probe_hostnames" hcl:"probe_hostnames"`
	ProbeHttp      *OrgGatewaytemplateProbeHttpValue `cty:"probe_http" hcl:"probe_http"`
	ProbeIp6s      []string                          `cty:"probe_ip6s" hcl:"probe_ip6s"`
	ProbeIps       []string                          `cty:"probe_ips" hcl:"probe_ips"`
	RemoteIds      []string                          `cty:"remote_ids" hcl:"remote_ids"`
	WanNames       []string                          `cty:"wan_names" hcl:"wan_names"`
}

type OrgGatewaytemplateTunnelProviderOptionsValue struct {
	Jse     *OrgGatewaytemplateJseValue     `cty:"jse" hcl:"jse"`
	Prisma  *OrgGatewaytemplatePrismaValue  `cty:"prisma" hcl:"prisma"`
	Zscaler *OrgGatewaytemplateZscalerValue `cty:"zscaler" hcl:"zscaler"`
}

type OrgGatewaytemplateJseValue struct {
	NumUsers *int64  `cty:"num_users" hcl:"num_users"`
	OrgName  *string `cty:"org_name" hcl:"org_name"`
}

type OrgGatewaytemplatePrismaValue struct {
	ServiceAccountName *string `cty:"service_account_name" hcl:"service_account_name"`
}

type OrgGatewaytemplateZscalerValue struct {
	AupBlockInternetUntilAccepted       *bool                                 `cty:"aup_block_internet_until_accepted" hcl:"aup_block_internet_until_accepted"`
	AupEnabled                          *bool                                 `cty:"aup_enabled" hcl:"aup_enabled"`
	AupForceSslInspection               *bool                                 `cty:"aup_force_ssl_inspection" hcl:"aup_force_ssl_inspection"`
	AupTimeoutInDays                    *int64                                `cty:"aup_timeout_in_days" hcl:"aup_timeout_in_days"`
	AuthRequired                        *bool                                 `cty:"auth_required" hcl:"auth_required"`
	CautionEnabled                      *bool                                 `cty:"caution_enabled" hcl:"caution_enabled"`
	DnBandwidth                         *float64                              `cty:"dn_bandwidth" hcl:"dn_bandwidth"`
	IdleTimeInMinutes                   *int64                                `cty:"idle_time_in_minutes" hcl:"idle_time_in_minutes"`
	OfwEnabled                          *bool                                 `cty:"ofw_enabled" hcl:"ofw_enabled"`
	SubLocations                        []OrgGatewaytemplateSubLocationsValue `cty:"sub_locations" hcl:"sub_locations"`
	SurrogateIp                         *bool                                 `cty:"surrogate_ip" hcl:"surrogate_ip"`
	SurrogateIpEnforcedForKnownBrowsers *bool                                 `cty:"surrogate_ip_enforced_for_known_browsers" hcl:"surrogate_ip_enforced_for_known_browsers"`
	SurrogateRefreshTimeInMinutes       *int64                                `cty:"surrogate_refresh_time_in_minutes" hcl:"surrogate_refresh_time_in_minutes"`
	UpBandwidth                         *float64                              `cty:"up_bandwidth" hcl:"up_bandwidth"`
	XffForwardEnabled                   *bool                                 `cty:"xff_forward_enabled" hcl:"xff_forward_enabled"`
}

type OrgGatewaytemplateSubLocationsValue struct {
	AupBlockInternetUntilAccepted       *bool    `cty:"aup_block_internet_until_accepted" hcl:"aup_block_internet_until_accepted"`
	AupEnabled                          *bool    `cty:"aup_enabled" hcl:"aup_enabled"`
	AupForceSslInspection               *bool    `cty:"aup_force_ssl_inspection" hcl:"aup_force_ssl_inspection"`
	AupTimeoutInDays                    *int64   `cty:"aup_timeout_in_days" hcl:"aup_timeout_in_days"`
	AuthRequired                        *bool    `cty:"auth_required" hcl:"auth_required"`
	CautionEnabled                      *bool    `cty:"caution_enabled" hcl:"caution_enabled"`
	DnBandwidth                         *float64 `cty:"dn_bandwidth" hcl:"dn_bandwidth"`
	IdleTimeInMinutes                   *int64   `cty:"idle_time_in_minutes" hcl:"idle_time_in_minutes"`
	Name                                *string  `cty:"name" hcl:"name"`
	OfwEnabled                          *bool    `cty:"ofw_enabled" hcl:"ofw_enabled"`
	SurrogateIp                         *bool    `cty:"surrogate_ip" hcl:"surrogate_ip"`
	SurrogateIpEnforcedForKnownBrowsers *bool    `cty:"surrogate_ip_enforced_for_known_browsers" hcl:"surrogate_ip_enforced_for_known_browsers"`
	SurrogateRefreshTimeInMinutes       *int64   `cty:"surrogate_refresh_time_in_minutes" hcl:"surrogate_refresh_time_in_minutes"`
	UpBandwidth                         *float64 `cty:"up_bandwidth" hcl:"up_bandwidth"`
}

type OrgGatewaytemplateVrfConfigValue struct {
	Enabled *bool `cty:"enabled" hcl:"enabled"`
}

type OrgGatewaytemplateVrfInstancesValue struct {
	Networks []string `cty:"networks" hcl:"networks"`
}

type OrgGatewaytemplateSnmpConfigValue struct {
	ClientList   []OrgGatewaytemplateClientListValue `cty:"client_list" hcl:"client_list"`
	Contact      *string                             `cty:"contact" hcl:"contact"`
	Description  *string                             `cty:"description" hcl:"description"`
	Enabled      *bool                               `cty:"enabled" hcl:"enabled"`
	EngineId     *string                             `cty:"engine_id" hcl:"engine_id"`
	EngineIdType *string                             `cty:"engine_id_type" hcl:"engine_id_type"`
	Location     *string                             `cty:"location" hcl:"location"`
	Name         *string                             `cty:"name" hcl:"name"`
	Network      *string                             `cty:"network" hcl:"network"`
	TrapGroups   []OrgGatewaytemplateTrapGroupsValue `cty:"trap_groups" hcl:"trap_groups"`
	V2cConfig    []OrgGatewaytemplateV2cConfigValue  `cty:"v2c_config" hcl:"v2c_config"`
	V3Config     *OrgGatewaytemplateV3ConfigValue    `cty:"v3_config" hcl:"v3_config"`
	Views        []OrgGatewaytemplateViewsValue      `cty:"views" hcl:"views"`
}

type OrgGatewaytemplateClientListValue struct {
	ClientListName *string  `cty:"client_list_name" hcl:"client_list_name"`
	Clients        []string `cty:"clients" hcl:"clients"`
}

type OrgGatewaytemplateTrapGroupsValue struct {
	Categories []string `cty:"categories" hcl:"categories"`
	GroupName  *string  `cty:"group_name" hcl:"group_name"`
	Targets    []string `cty:"targets" hcl:"targets"`
	Version    *string  `cty:"version" hcl:"version"`
}

type OrgGatewaytemplateV2cConfigValue struct {
	Authorization  *string `cty:"authorization" hcl:"authorization"`
	ClientListName *string `cty:"client_list_name" hcl:"client_list_name"`
	CommunityName  *string `cty:"community_name" hcl:"community_name"`
	View           *string `cty:"view" hcl:"view"`
}

type OrgGatewaytemplateV3ConfigValue struct {
	Notify           []OrgGatewaytemplateNotifyValue           `cty:"notify" hcl:"notify"`
	NotifyFilter     []OrgGatewaytemplateNotifyFilterValue     `cty:"notify_filter" hcl:"notify_filter"`
	TargetAddress    []OrgGatewaytemplateTargetAddressValue    `cty:"target_address" hcl:"target_address"`
	TargetParameters []OrgGatewaytemplateTargetParametersValue `cty:"target_parameters" hcl:"target_parameters"`
	Usm              []OrgGatewaytemplateUsmValue              `cty:"usm" hcl:"usm"`
	Vacm             *OrgGatewaytemplateVacmValue              `cty:"vacm" hcl:"vacm"`
}

type OrgGatewaytemplateNotifyValue struct {
	Name       *string `cty:"name" hcl:"name"`
	Tag        *string `cty:"tag" hcl:"tag"`
	NotifyType *string `cty:"type" hcl:"type"`
}

type OrgGatewaytemplateNotifyFilterValue struct {
	Categories     []string                                `cty:"categories" hcl:"categories"`
	ProfileName    *string                                 `cty:"profile_name" hcl:"profile_name"`
	Snmpv3Contents []OrgGatewaytemplateSnmpv3ContentsValue `cty:"contents" hcl:"contents"`
}

type OrgGatewaytemplateSnmpv3ContentsValue struct {
	Include *bool   `cty:"include" hcl:"include"`
	Oid     *string `cty:"oid" hcl:"oid"`
}

type OrgGatewaytemplateTargetAddressValue struct {
	Address           *string `cty:"address" hcl:"address"`
	AddressMask       *string `cty:"address_mask" hcl:"address_mask"`
	Port              *string `cty:"port" hcl:"port"`
	TagList           *string `cty:"tag_list" hcl:"tag_list"`
	TargetAddressName *string `cty:"target_address_name" hcl:"target_address_name"`
	TargetParameters  *string `cty:"target_parameters" hcl:"target_parameters"`
}

type OrgGatewaytemplateTargetParametersValue struct {
	MessageProcessingModel *string `cty:"message_processing_model" hcl:"message_processing_model"`
	Name                   *string `cty:"name" hcl:"name"`
	NotifyFilter           *string `cty:"notify_filter" hcl:"notify_filter"`
	SecurityLevel          *string `cty:"security_level" hcl:"security_level"`
	SecurityModel          *string `cty:"security_model" hcl:"security_model"`
	SecurityName           *string `cty:"security_name" hcl:"security_name"`
}

type OrgGatewaytemplateUsmValue struct {
	EngineType     *string                              `cty:"engine_type" hcl:"engine_type"`
	RemoteEngineId *string                              `cty:"remote_engine_id" hcl:"remote_engine_id"`
	Snmpv3Users    []OrgGatewaytemplateSnmpv3UsersValue `cty:"users" hcl:"users"`
}

type OrgGatewaytemplateSnmpv3UsersValue struct {
	AuthenticationPassword *string `cty:"authentication_password" hcl:"authentication_password"`
	AuthenticationType     *string `cty:"authentication_type" hcl:"authentication_type"`
	EncryptionPassword     *string `cty:"encryption_password" hcl:"encryption_password"`
	EncryptionType         *string `cty:"encryption_type" hcl:"encryption_type"`
	Name                   *string `cty:"name" hcl:"name"`
}

type OrgGatewaytemplateVacmValue struct {
	Access          []OrgGatewaytemplateAccessValue         `cty:"access" hcl:"access"`
	SecurityToGroup *OrgGatewaytemplateSecurityToGroupValue `cty:"security_to_group" hcl:"security_to_group"`
}

type OrgGatewaytemplateAccessValue struct {
	GroupName  *string                             `cty:"group_name" hcl:"group_name"`
	PrefixList []OrgGatewaytemplatePrefixListValue `cty:"prefix_list" hcl:"prefix_list"`
}

type OrgGatewaytemplatePrefixListValue struct {
	ContextPrefix  *string `cty:"context_prefix" hcl:"context_prefix"`
	NotifyView     *string `cty:"notify_view" hcl:"notify_view"`
	ReadView       *string `cty:"read_view" hcl:"read_view"`
	SecurityLevel  *string `cty:"security_level" hcl:"security_level"`
	SecurityModel  *string `cty:"security_model" hcl:"security_model"`
	PrefixListType *string `cty:"type" hcl:"type"`
	WriteView      *string `cty:"write_view" hcl:"write_view"`
}

type OrgGatewaytemplateSecurityToGroupValue struct {
	SecurityModel     *string                                    `cty:"security_model" hcl:"security_model"`
	Snmpv3VacmContent []OrgGatewaytemplateSnmpv3VacmContentValue `cty:"content" hcl:"content"`
}

type OrgGatewaytemplateSnmpv3VacmContentValue struct {
	Group        *string `cty:"group" hcl:"group"`
	SecurityName *string `cty:"security_name" hcl:"security_name"`
}

type OrgGatewaytemplateViewsValue struct {
	Include  *bool   `cty:"include" hcl:"include"`
	Oid      *string `cty:"oid" hcl:"oid"`
	ViewName *string `cty:"view_name" hcl:"view_name"`
}
