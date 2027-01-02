# routing-rules: IP ranges as the RouterOS address list "ir-injected".
# Re-running replaces the list.
/ip firewall address-list remove [find list="ir-injected"]
/ip firewall address-list
add list=ir-injected address=10.10.34.0/24
/ipv6 firewall address-list remove [find list="ir-injected"]
/ipv6 firewall address-list
add list=ir-injected address=2001:4188:2:600:10:10:34:34/127
add list=ir-injected address=2001:4188:2:600:10:10:34:36/128
