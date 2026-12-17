additional_config_cmds = [
  "set system hostname test-switch",
  "set system domain-name test.local"
]
auto_upgrade_linecard = true
# default_port_usage = "lan"
dhcp_snooping = {
  enabled = true
  all_networks = false
  enable_arp_spoof_check = true
  enable_ip_source_guard = true
  networks = ["lan", "guest"]
}
disabled_system_defined_port_usages = ["uplink"]
dns_servers = ["8.8.8.8", "8.8.4.4", "1.1.1.1"]
dns_suffix = ["test.local", "example.com"]
extra_routes = {
  "0.0.0.0/0" = {
    via = "192.168.1.1"
    metric = 100
    preference = 1
    no_resolve = false
    discard = false
  }
  "10.0.0.0/8" = {
    via = "192.168.1.1"
    metric = 50
    preference = 2
    tag = 100
    no_resolve = true
    discard = false
    next_qualified = {
      "192.168.1.2" = {
        metric = 60
        preference = 3
      }
    }
  }
}
extra_routes6 = {
  "::/0" = {
    via = "2001:db8::1"
    metric = 100
    preference = 1
    no_resolve = false
    discard = false
  }
}
mist_nac = {
  enabled = true
  network = "lan"
}
mnha_config = {
  enabled = true
  icl = {
    back_to_back = true
    encrypted    = true
  }
  node_macs = ["aabbccddee01", "aabbccddee02"]
  redundancy_groups = {
    "1" = {
      primary_node = "node0"
      probe_host   = "192.168.1.1"
    }
    "2" = {
      primary_node = "node1"
      probe_host   = "192.168.1.2"
    }
  }
}
networks = {
  "routed" = {
    vlan_id = ""
    subnet = "10.255.30.1/29"
  }
  "lan" = {
    vlan_id = "100"
    subnet = "192.168.1.0/24"
    gateway = "192.168.1.1"
    dns_servers = ["192.168.1.1"]
    dns_suffix = ["lan.test.local"]
    disallow_mist_services = false
    isolation = false
    multicast = {
      enabled = true
      igmp_version = "3"
      disable_pim = "true"
    }
  }
  "guest" = {
    vlan_id = "200"
    subnet = "192.168.200.0/24"
    gateway = "192.168.200.1"
    dns_servers = ["8.8.8.8"]
    disallow_mist_services = true
    isolation = true
  }
}
ntp_servers = ["pool.ntp.org", "time.nist.gov"]
ospf_areas = {
  "0.0.0.0" = {
    include_loopback = true
    type = "default"
    networks = {
      "192.168.1.0/24" = {
        auth_type = "md5"
        auth_keys = {
          "1" = "ospf_key_1"
          "2" = "ospf_key_2"
        }
        bfd_minimum_interval = 100
        dead_interval = 40
        hello_interval = 10
        interface_type = "nbma"
        metric = 1
        no_readvertise_to_overlay = false
        passive = false
      }
    }
  }
}
port_mirroring = {
  "mirror1" = {
    input_networks_ingress = ["lan"]
    input_port_ids_egress = ["ge-0/0/1"]
    input_port_ids_ingress = ["ge-0/0/2"]
    output_network = "lan"
  }
}
port_usages = {
  "uplink_usage" = {
    mode = "trunk"
    port_network = "lan"
    voip_network = "voice"
    bypass_auth_when_server_down_for_voip = true
    no_local_port_config = false
    server_fail_retry_interval = 300
    stp_disable = false
    stp_edge = true
    stp_no_root_port = false
    stp_p2p = true
    stp_required = true
    speed = "auto"
    duplex = "auto"
    mac_limit = 10
    persist_mac = false
    poe_disabled = false
    poe_priority = "low"
    poe_keep_state_when_reboot = true
    poe_legacy_pd = true
    enable_qos = true
    family = "junos"
    mcast_router_link = true
    storm_control = {
      no_broadcast = false
      no_multicast = false
      no_registered_multicast = false
      no_unknown_unicast = false
      percentage = 80
    }
  }
  "dot1x_access" = {
    mode = "access"
    port_network = "lan"
    port_auth = "dot1x"
    reauth_interval = "0"
    keep_session_for_idle_client = true
  }
  "dynamic_access" = {
    mode = "dynamic"
    all_networks = false
    rules = [
      {
        description = "Dynamic access rule for uplink"
        src = "lldp_system_description"
        usage = "uplink_usage"
      }
    ]
  }
}
radius_config = {
  acct_interim_interval = 60
  acct_servers = [
    {
      host = "192.168.1.10"
      port = 1813
      secret = "radius_secret"
    }
  ]
  auth_servers = [
    {
      host = "192.168.1.10"
      port = 1812
      secret = "radius_secret"
    }
  ]
  auth_servers_retries = 3
  auth_servers_timeout = 5
  coa_enabled = true
  coa_port = 3799
  enabled = true
  network = "lan"
  no_resolve_radius_hostname = true
  source_ip = "192.168.1.100"
}
remote_syslog = {
  archive = {
    files = 10
    size = "1m"
  }
  console = {
    contents = [
      {
        facility = "any"
        severity = "info"
      }
    ]
  }
  enabled = true
  files = [
    {
      archive = {
        files = 5
        size = "1m"
      }
      contents = [
        {
          facility = "any"
          severity = "info"
        }
      ]
      file = "/var/log/messages"
      structured_data = true
    }
  ]
  network = "lan"
  send_to_all_servers = true
  servers = [
    {
      facility = "any"
      host = "192.168.1.20"
      port = 514
      protocol = "udp"
      severity = "info"
      structured_data = true
      tag = "switch"
    }
  ]
  time_format = "millisecond"
  users = [
    {
      contents = [
        {
          facility = "any"
          severity = "emergency"
        }
      ]
      user = "*"
    }
  ]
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
snmp_config = {
  client_list = [
    {
      client_list_name = "mgmt_hosts"
      clients = ["192.168.1.50/32", "192.168.1.51/32"]
    }
  ]
  community = "public"
  contact = "admin@test.local"
  description = "Test Switch"
  enabled = true
  engine_id = "test_engine"
  location = "Data Center"
  name = "test-switch"
  network = "lan"
  trap_groups = [
    {
      group_name = "mgmt_traps"
      targets = ["192.168.1.50"]
      version = "v2"
    }
  ]
  v2c_config = [
    {
      client_list_name = "mgmt_hosts"
      community_name = "public"
      view = "default"
    }
  ]
  v3_config = {
    enabled = true
    notify = [
      {
        name = "mgmt_notify"
        tag = "mgmt_tag"
        type = "trap"
      }
    ]
    notify_filter = [
      {
        contents = [
          {
            include = true
            oid = "1.3.6.1.2.1.1"
          }
        ]
        profile_name = "mgmt_filter"
      }
    ]
    target_address = [
      {
        address = "192.168.1.50"
        address_mask = "255.255.255.255"
        port = 162
        tag_list = "mgmt_tag"
        target_address_name = "mgmt_target"
        target_parameters = "mgmt_params"
      }
    ]
    target_parameters = [
      {
        message_processing_model = "v3"
        name = "mgmt_params"
        notify_filter = "mgmt_filter"
        security_level = "privacy"
        security_model = "usm"
        security_name = "mgmt_user"
      }
    ]
    vacm = {
      access = [
        {
          context_match = "exact"
          context_prefix = ""
          group_name = "mgmt_group"
          notify_view = "mgmt_view"
          read_view = "mgmt_view"
          security_level = "privacy"
          security_model = "usm"
          write_view = "mgmt_view"
        }
      ]
      security_to_group = {
        group_name = "mgmt_group"
        security_model = "usm"
        security_name = "mgmt_user"
      }
      view = [
        {
          oid = "1.3.6.1.2.1.1"
          view_name = "mgmt_view"
          view_type = "include"
        }
      ]
    }
  }
}
switch_matching = {
  enable = true
  rules = [
    {
      match_model = "EX4300"
      match_name = "switch-*"
      match_role = "access"
      name = "access_switches"
      aoscx_internal_vlan_range = "3500-3700"
      port_config = {
        "ge-0/0/0-23" = {
          usage = "lan"
          ae_lacp_force_up = true
          ae_lacp_passive  = true
        }
        "ge-0/0/24-47" = {
          usage    = "inet"
          networks = ["lan", "guest"]
        }
      }
      stp_config = {
        bridge_priority = "32768"
      }
    }
  ]
}
switch_mgmt = {
  config_revert_timer = 10
  enable_hw_resource_monitor = true
  dhcp_option_fqdn = true
  mxedge_proxy_host = "192.168.1.30"
  mxedge_proxy_port = 2222
  root_password = "admin123"
  remove_existing_configs = false
  tacacs = {
    acct_servers = [
      {
        host = "192.168.1.15"
        port = 49
        secret = "tacacs_secret"
        timeout = 10
      }
    ]
    auth_servers = [
      {
        host = "192.168.1.15"
        port = 49
        secret = "tacacs_secret"
        timeout = 10
      }
    ]
    default_role = "read"
    enabled = true
    network = "lan"
    tacplus_servers = [
      {
        host = "192.168.1.15"
        port = 49
        secret = "tacacs_secret"
        timeout = 10
      }
    ]
  }
  radius = {
    enabled = true
    network = "lan"
    use_different_radius = true
    auth_servers_retries = 3
    auth_servers_timeout = 5
    auth_servers = [
      {
        host = "192.168.1.206"
        secret = "switch-mgmt-radius-secret-1"
        port = "1812"
      },
      {
        host = "192.168.1.207"
        secret = "switch-mgmt-radius-secret-2"
      }
    ]
  }
  use_mxedge_proxy = false
}
uses_description_from_port_usage = true
vrf_config = {
  enabled = true
}
vrf_instances = {
  "mgmt_vrf" = {
    networks = ["lan"]
    multicast_config = {
      anycast_rp  = false
      rp_ip       = "192.168.1.1"
      rp_mac      = "02:00:00:00:00:03"
      peg_enabled = true
      sbd_wan_rpf = true
    }
    extra_routes = {
      "10.0.0.0/8" = {
        via = "192.168.1.1"
      }
    }
  }
  "guest_vrf" = {
    networks = ["guest"]
    extra_routes = {
      "0.0.0.0/0" = {
        via = "192.168.200.1"
      }
    }
  }
}
acl_policies = [
  {
    name = "allow_web_traffic"
    disabled = false
    src_tags = ["workstations"]
    actions = [
      {
        action = "allow"
        dst_tag = "web_servers"
      }
    ]
  },
  {
    name = "deny_guest_to_lan"
    src_tags = ["guest_devices"]
    actions = [
      {
        action = "deny"
        dst_tag = "lan_devices"
      }
    ]
  }
]
acl_tags = {
  "workstations" = {
    type = "subnet"
    subnets = ["192.168.1.0/24"]
    network = "lan"
  }
  "web_servers" = {
    type = "subnet"
    subnets = ["192.168.10.0/24"]
    specs = [
      {
        protocol = "tcp"
        port_range = "443"
      }
    ]
  }
  "guest_devices" = {
    type = "network"
    network = "guest"
  }
  "lan_devices" = {
    type = "network"
    network = "lan"
  }
  "mac_based_tag" = {
    type = "mac"
    macs = ["aa:bb:cc:dd:ee:ff", "11:22:33:44:55:66"]
    network = "lan"
  }
  "radius_based_tag" = {
    type = "radius_group"
    radius_group = "engineers"
    specs = [
      {
        protocol = "tcp"
        port_range = "22"
      }
    ]
  }
}


