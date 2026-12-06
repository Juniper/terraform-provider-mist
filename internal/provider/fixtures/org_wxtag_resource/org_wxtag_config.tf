name      = "Comprehensive_WxTag_Test"
type      = "match"
match     = "client_mac"
op        = "in"
values    = ["aa:bb:cc:dd:ee:ff", "11:22:33:44:55:66", "77:88:99:aa:bb:cc"]
mac       = "5c5b35000000"
vlan_id   = "30"
specs = [
  {
    protocol   = "tcp"
    port_range = "80-443"
    subnets    = ["10.0.1.0/24", "10.0.2.0/24"]
  },
  {
    protocol   = "udp"
    port_range = "53"
    subnets    = ["192.168.1.0/24"]
  }
]

␞
name = "wxtag_gbp_resource"
type = "gbp_resource"
gbp_tags = [100, 200, 65535]
specs = [
  {
    protocol   = "tcp"
    port_range = "443"
    subnets    = ["10.10.0.0/16"]
  }
]
