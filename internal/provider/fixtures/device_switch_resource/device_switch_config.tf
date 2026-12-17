
  device_id = "00000000-0000-0000-1000-5c5b35000032"
  name      = "test-switch-comprehensive"
  additional_config_cmds = ["set system host-name switch1", "set system domain-name example.com"]
  aoscx_internal_vlan_range = "3500-3700"
  extra_routes = {
    "10.50.0.0/16" = {
      via        = "10.100.0.254"
      metric     = 10
      preference = 20
      no_resolve = true
      tag        = 100
    }
  }
  oob_ip_config = {
    type                      = "static"
    ip                        = "10.255.255.10"
    netmask                   = "255.255.255.0"
    gateway                   = "10.255.255.254"
    network                   = "mgmt"
    use_mgmt_vrf              = true
    use_mgmt_vrf_for_host_out = true
    node1 = {
      type                      = "static"
      ip                        = "10.255.255.11"
      netmask                   = "255.255.255.0"
      gateway                   = "10.255.255.254"
      network                   = "mgmt"
      use_mgmt_vrf              = true
      use_mgmt_vrf_for_host_out = true
    }
  }
  radius_config = {
    auth_servers = [
      {
        host   = "192.168.1.210"
        port   = "1812"
        secret = "radius-config-secret-1"
      }
    ]
    enabled                    = true
    no_resolve_radius_hostname = true
  }
  vrf_config = {
    enabled = true
    vrfs = {
      "corp_vrf" = {
        loopback_ip = "10.100.255.1"
      }
    }
  }
  bgp_config = {
    "bgp_config_1" = {
      type                 = "internal"
      networks             = ["lan", "wan"]
      bfd_minimum_interval = 150
      local_as             = "65100"
      hold_time            = 60
      auth_key             = "bgpkey1"
      export_policy        = "export_policy_1"
      import_policy        = "import_policy_1"
      neighbors = {
        "10.1.0.1" = {
          neighbor_as   = "65100"
          hold_time     = 90
          import_policy = "import_policy_1"
          export_policy = "export_policy_1"
        }
      }
    }
    "bgp_config_2" = {
      type                 = "external"
      networks             = ["wan"]
      bfd_minimum_interval = 250
      local_as             = "65200"
      hold_time            = 150
      auth_key             = "bgpkey2"
      export_policy        = "export_policy_2"
      import_policy        = "import_policy_2"
      neighbors = {
        "192.168.100.1" = {
          neighbor_as   = "65300"
          hold_time     = 210
          import_policy = "import_policy_2"
          export_policy = "export_policy_2"
          multihop_ttl  = 10
        }
      }
    }
  }
  acl_policies = [
    {
      disabled = true
      name = "policy1"
      src_tags = ["src1", "src2"]
      actions = [
        {
          action = "allow"
          dst_tag = "dst1"
        },
        {
          action = "deny"
          dst_tag = "dst2"
        }
      ]
    },
    {
      name = "policy2"
      src_tags = ["src3"]
      actions = [
        {
          action = "allow"
          dst_tag = "dst3"
        }
      ]
    }
  ]
  acl_tags = {
    "tag1" = {
      ether_types = ["ipv4", "ipv6"]
      gbp_tag     = 1001
      macs        = ["00:11:22:33:44:55", "66:77:88:99:AA:BB"]
      network     = "net1"
      port_usage  = "access"
      radius_group = "group1"
      specs = [
        {
          port_range = "1-10"
          protocol   = "tcp"
        },
        {
          port_range = "11-20"
          protocol   = "udp"
        }
      ]
      subnets = ["192.168.1.0/24", "10.0.0.0/8"]
      type    = "mac"
    },
    "tag2" = {
      ether_types = ["ipv4"]
      gbp_tag     = 2002
      macs        = ["AA:BB:CC:DD:EE:FF"]
      network     = "net2"
      port_usage  = "trunk"
      radius_group = "group2"
      specs = [
        {
          port_range = "21-30"
          protocol   = "icmp"
        }
      ]
      subnets = ["172.16.0.0/16"]
      type    = "network"
    }
  }
  dhcp_snooping = {
    all_networks           = false
    enable_arp_spoof_check = true
    enable_ip_source_guard = true
    enabled                = true
    networks               = ["net1", "net2", "net3"]
  }
  dhcpd_config = {
    enabled = true
    config = {
      "lan" = {
        dns_servers  = ["8.8.8.8", "8.8.4.4"]
        dns_suffix   = ["example.com"]
        gateway      = "192.168.1.1"
        ip_start     = "192.168.1.100"
        ip_end       = "192.168.1.200"
        ip_start6    = "2001:db8::100"
        ip_end6      = "2001:db8::200"
        lease_time   = 86400
        type         = "local"
        type6        = "local"
        server_id_override = false
        servers      = ["192.168.1.1"]
        servers6     = ["2001:db8::1"]
        fixed_bindings = {
          "client1" = {
            ip   = "192.168.1.50"
            ip6  = "2001:db8::50"
            name = "test-client"
          }
          "client2" = {
            ip   = "192.168.1.51"
            name = "another-client"
          }
        }
        options = {
          "option1" = {
            type  = "ip"
            value = "192.168.1.1"
          }
        }
        vendor_encapsulated = {
          "vendor1" = {
            type  = "string"
            value = "test-value"
          }
        }
      }
    }
  }
  port_config = {
    "ge-0/0/0" = {
      usage              = "inet"
      description        = "Internet port"
      networks           = ["wan", "internet"]
      mtu                = 9000
      speed              = "1g"
      duplex             = "full"
      ae_lacp_force_up   = true
      ae_lacp_passive    = true
    }
    "ge-0/0/1" = {
      usage              = "inet"
      description        = "LAN port"
      networks           = ["lan"]
      poe_disabled       = true
      speed              = "10g"
    }
  }
  port_usages = {
    "access_port" = {
      all_networks     = false
      allow_dhcpd      = true
      bypass_auth_when_server_down_for_voip = true
      description      = "Access port usage"
      disabled         = false
      enable_qos       = true
      family           = "junos"
      mac_limit        = "5"
      mode             = "access"
      networks         = ["lan"]
      no_local_port_config        = false
      poe_priority                = "high"
      poe_keep_state_when_reboot  = true
      poe_legacy_pd               = true
      port_network                = "lan"
      speed                       = "auto"
      stp_disable      = false
      stp_required     = true
      server_fail_retry_interval = 300
      rules = [
        {
          description = "MAC-based access rule"
          src   = "mac"
          equals = "aa:bb:cc:dd:ee:ff"
          usage = "access"
        }
      ]
      storm_control = {
        no_broadcast          = false
        no_multicast          = false
        no_registered_multicast = false
        no_unknown_unicast    = false
        percentage            = 80
      }
    }
    "trunk_port" = {
      all_networks     = true
      allow_dhcpd      = false
      bypass_auth_when_server_down_for_voip = false
      description      = "Trunk port usage"
      disabled         = false
      enable_qos       = false
      mac_limit        = "10"
      mode             = "trunk"
      networks         = ["lan", "wan"]
      poe_priority     = "medium"
      port_network     = "lan"
      speed            = "1g"
      stp_disable      = true
      stp_required     = false
      mcast_router_link = true
      rules = [
        {
          description = "VLAN-based trunk rule"
          src   = "vlan"
          equals_any = ["100", "200"]
          usage = "trunk"
        }
      ]
    }
    "dot1x_port" = {
      mode                         = "access"
      port_network                 = "lan"
      port_auth                    = "dot1x"
      reauth_interval              = "0"
      keep_session_for_idle_client = true
    }
  }

  routing_policies = {
    test_import = {
      terms = [
        {
          matching = {
            prefix = [
              "10.1.0.0/24"
            ],
            as_path = [
              "234"
            ],
            protocol = [
              "direct"
            ],
            community = [
              "my_com"
            ],
            tag = [
              100,
              200
            ]
          },
          actions = {
            accept = true,
            community = [
              "test"
            ],
            prepend_as_path = [
              "1234"
            ],
            local_preference = "2345"
          },
          name = "test_direct"
        },
        {
          matching = {
            prefix = [
              "10.0.0.0/8"
            ],
            as_path = [
              "65000"
            ],
            protocol = [
              "bgp"
            ],
            community = [
              "test"
            ]
          },
          actions = {
            accept = true,
            community = [
              "my_community"
            ],
            prepend_as_path = [
              "432"
            ],
            local_preference = "532"
          },
          name = "test_bgp"
        },
        {
          matching = {
            prefix = [
              "10.2.0.0/24"
            ],
            as_path = [
              "45332"
            ]
          },
          actions = {
            accept = true
          },
          name = "test_none"
        },
        {
          matching = {
            prefix = [
              "10.3.0.0/24"
            ],
            as_path = [
              "2314"
            ],
            protocol = [
              "evpn"
            ]
          },
          actions = {
              accept = true
          },
          name = "test_evpn"
        },
        {
          matching = {
            prefix = [
              "10.5.0.0/25"
            ],
            protocol = [
              "ospf"
            ]
          },
          actions = {
            accept = true
          },
          name = "test_ospf"
        },
        {
          matching = {
            protocol = [
              "static"
            ]
          },
          actions = {
            accept = true
          },
          name = "test_static"
        }
      ]
    }
  }
  port_config_overwrite = {
    "ge-0/0/2" = {
      description             = "Overwrite port"
      poe_disabled            = false
      poe_keep_state_when_reboot = true
      speed                   = "1g"
    }
  }
  networks = {
    "routed" = {
      vlan_id = ""
      subnet  = "10.255.30.1/29"
    }
    "corp" = {
      vlan_id = "100"
      subnet  = "10.100.0.0/24"
      gateway = "10.100.0.1"
      multicast = {
        enabled      = true
        igmp_version = "2"
        disable_pim  = "true"
      }
    }
    "iot" = {
      vlan_id = "200"
      subnet  = "10.200.0.0/24"
    }
  }
  snmp_config = {
    enabled     = true
    location    = "server-room"
    contact     = "admin@example.com"
    v3_config = {
      notify = [
        {
          name = "notify1"
          tag  = "tag1"
          type = "trap"
        }
      ]
      notify_filter = [
        {
          profile_name = "filter1"
          categories   = ["routing", "chassis"]
        }
      ]
    }
  }
  vrf_instances = {
    "corp_vrf" = {
      networks = ["corp", "mgmt"]
      multicast_config = {
        anycast_rp = false
        rp_ip      = "10.100.0.254"
        rp_mac      = "02:00:00:00:00:04"
        peg_enabled = true
        sbd_wan_rpf = true
        sbd_subnet = "10.100.255.0/24"
        sbd_vlan_id = 4090
      }
    }
  }
  switch_mgmt = {
    enable_hw_resource_monitor = true
    radius = {
      enabled               = true
      network               = "mgmt"
      use_different_radius  = true
      auth_servers_retries  = 3
      auth_servers_timeout  = 5
      auth_servers = [
        {
          host   = "192.168.1.200"
          secret = "switch-mgmt-radius-secret-1"
          port   = "1812"
        },
        {
          host   = "192.168.1.201"
          secret = "switch-mgmt-radius-secret-2"
        }
      ]
    }
  }
  image_url = "https://example.com/switch.png"
  notes     = "Comprehensive switch config"
  model     = "QFX5100"
  serial    = "SW-1234567890"
  x         = 100.5
  y         = 200.75

