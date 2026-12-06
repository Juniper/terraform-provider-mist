
  name = "comprehensive_ap_profile_3"
  aeroscout {
    enabled = true
    host = "aeroscout.example.com"
    locate_ble = true
    locate_connected = true
    port = 1144
  }
  airista {
    enabled = true
    host = "airista.example.com"
    port = 8080
  }
  ble_config {
    beacon_enabled = true
    beacon_rate = 5
    beacon_rate_mode = "custom"
    beam_disabled = [1, 3, 5]
    custom_ble_packet_enabled = true
    custom_ble_packet_frame = "0201061aff4c000215"
    custom_ble_packet_freq_msec = 1000
    ibeacon_enabled = true
    ibeacon_adv_power = -4
    ibeacon_freq_msec = 1000
    ibeacon_major = 123
    ibeacon_minor = 456
    ibeacon_uuid = "550e8400-e29b-41d4-a716-446655440000"
    power = 5
    power_mode = "custom"
  }
  disable_eth1 = false
  disable_eth2 = false
  disable_eth3 = false
  disable_module = false
  esl_config {
    enabled = true
    type = "imagotag"
    host = "esl.example.com"
    port = 443
    channel = 5
    verify_cert = true
    vlan_id = 1
  }
  ip_config {
    type = "static"
    ip = "192.168.1.10"
    netmask = "255.255.255.0"
    gateway = "192.168.1.1"
    type6 = "static"
    ip6 = "2001:db8::10"
    netmask6 = "/64"
    gateway6 = "2001:db8::1"
    dns = ["8.8.8.8", "8.8.4.4"]
    dns_suffix = ["example.com", "local"]
    mtu = 1500
    vlan_id = 100
  }
  lacp_config {
    enabled = true
  }
  led {
    enabled = true
    brightness = 200
  }
  mesh {
    enabled       = true
    role          = "base"
    group         = 1
    bands         = ["24", "5"]
    use_wpa3_on_5 = true
  }
  ntp_servers = ["pool.ntp.org", "time.google.com"]
  poe_passthrough = true
  port_config = {
    "eth0" = {
      disabled = false
      forwarding = "all"
      enable_mac_auth = true
      mac_auth_preferred = false
      mac_auth_protocol = "eap-md5"
      port_vlan_id = 100
      vlan_ids = "10,20,30"
      mx_tunnel_id = "550e8400-e29b-41d4-a716-446655440001"
      wxtunnel_id = "550e8400-e29b-41d4-a716-446655440002"
      dynamic_vlan = {
        enabled = true
        default_vlan_id = 1
        type = "standard"
        vlans = {
          "staff" = "10"
          "guest" = "20"
        }
      }
      mist_nac = {
        enabled = true
        acct_interim_interval = 3600
        auth_servers_retries = 3
        auth_servers_timeout = 30
        coa_enabled = true
        network = "corp"
        fast_dot1x_timers = false
        source_ip = "192.168.1.10"
      }
      radius_config = {
        acct_interim_interval = 3600
        auth_servers_retries = 3
        auth_servers_timeout = 30
        coa_enabled = true
        network = "corp"
        source_ip = "192.168.1.10"
        auth_servers = [
          {
            host = "radius1.example.com"
            port = "1812"
            secret = "radius_secret"
          }
        ]
        acct_servers = [
          {
            host = "radius1.example.com"
            port = "1813"
            secret = "radius_secret"
          }
        ]
      }
      radsec = {
        enabled = true
        coa_enabled = true
        idle_timeout = "60"
        server_name = "radsec.example.com"
        use_mxedge = false
        use_site_mxedge = false
        mxcluster_ids = ["550e8400-e29b-41d4-a716-446655440003", "550e8400-e29b-41d4-a716-446655440004"]
        proxy_hosts = ["proxy1.example.com", "proxy2.example.com"]
        servers = [
          {
            host = "radsec1.example.com"
            port = 2083
          }
        ]
      }
    }
  }
  uplink_port_config = {
    dot1x = true
    keep_wlans_up_if_down = false
  }
  usb_config = {
    cacert = "-----BEGIN CERTIFICATE-----\nMIIDXTCCAkWgAwIBAgIJAKL0UG+mRKSzMA0GCSqGSIb3DQEBCwUAMEUxCzAJBgNV\n-----END CERTIFICATE-----"
    channel = 1
    enabled = true
    host = "usb.example.com"
    port = 443
    type = "imagotag"
    verify_cert = true
  }
  radio_config = {
    allow_rrm_disable = true
    ant_gain_24 = 0
    ant_gain_5 = 2
    ant_gain_6 = 3
    antenna_select = "external"
    rrm_managed = true
    antenna_mode = "default"
    band_24_usage = "auto"
    full_automatic_rrm = false
    indoor_use = true
    scanning_enabled = true
    band_24 = {
      power             = 10
      channel           = 6
      channels          = [1, 6, 11]
      bandwidth         = 20
      allow_rrm_disable = false
      disabled          = false
      ant_gain          = 0
      antenna_mode      = "default"
      power_max         = 16
      power_min         = 10
      preamble          = "auto"
    }
    band_5 = {
      power                = 15
      channel              = 36
      channels             = [36, 40, 44, 48]
      bandwidth            = 80
      allow_rrm_disable    = false
      disabled             = false
      ant_gain             = 2
      antenna_mode         = "default"
      antenna_beam_pattern = "medium"
      power_max            = 16
      power_min            = 12
      preamble             = "auto"
    }
    band_6 = {
      power                = 18
      channel              = 37
      channels             = [37, 41, 45, 49]
      bandwidth            = 160
      allow_rrm_disable    = false
      disabled             = false
      ant_gain             = 3
      antenna_mode         = "default"
      antenna_beam_pattern = "medium"
      power_max            = 17
      power_min            = 10
      preamble             = "auto"
      standard_power       = true
    }
  }
  zigbee_config = {
    enabled         = true
    allow_join      = "always"
    channel         = 15
    extended_pan_id = "0xabcdef1234567890"
    pan_id          = "0x1234"
    power_mode      = "custom"
    power           = 10
    type            = "vostio"
    vostio_network_id = "1001"
  }
  mqtt_config = {
    enabled       = true
    broker_host   = "mqtt.example.com"
    broker_port   = 1883
    broker_proto  = "tcp"
    default_topic = "mist/ble/unmatched"
    username      = "ap_publisher"
    format        = "json"
  }
  uwb_config = {
    enabled = true
    host    = "uwb.example.com"
    port    = 3000
    slot    = 1
    type    = "zigpos"
  }
