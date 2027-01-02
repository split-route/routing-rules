# routing-rules: IP ranges as the RouterOS address list "geoip-tf".
# Re-running replaces the list.
/ip firewall address-list remove [find list="geoip-tf"]
/ip firewall address-list
/ipv6 firewall address-list remove [find list="geoip-tf"]
/ipv6 firewall address-list
add list=geoip-tf address=2001:470:494b::/48
add list=geoip-tf address=2001:470:e0f1::/48
add list=geoip-tf address=2001:470:e966::/48
add list=geoip-tf address=2001:470:f434::/48
add list=geoip-tf address=2001:470:f52f::/48
add list=geoip-tf address=2001:470:f827::/48
add list=geoip-tf address=2001:470:fbef::/48
add list=geoip-tf address=2001:470:fe65::/48
add list=geoip-tf address=2401:b60:14d0::/44
add list=geoip-tf address=2401:af20:1bdf::/48
add list=geoip-tf address=2600:70ff:aafc::/48
add list=geoip-tf address=2602:814:ff5c::/46
add list=geoip-tf address=2a06:9801:3449::/48
add list=geoip-tf address=2a07:d887:d600::/40
add list=geoip-tf address=2a09:bac4:6b0::/45
add list=geoip-tf address=2a09:bac4:16b0::/45
add list=geoip-tf address=2a0a:6044:77d8::/48
add list=geoip-tf address=2a0a:6044:acad::/48
add list=geoip-tf address=2a0c:9a46:3d8::/48
add list=geoip-tf address=2a0e:4007:d::/48
add list=geoip-tf address=2a0e:4007:20::/48
add list=geoip-tf address=2a0e:4007:31::/48
add list=geoip-tf address=2a0f:6280:1004::/48
add list=geoip-tf address=2a10:24c0:bbd5::/48
add list=geoip-tf address=2a10:24c0:de3d::/48
add list=geoip-tf address=2a10:24c4:1500::/44
add list=geoip-tf address=2a10:24c4:5500::/44
add list=geoip-tf address=2a10:fa81:18d7::/48
add list=geoip-tf address=2a13:b487:503a::/48
add list=geoip-tf address=2a14:2d45:d600::/40
add list=geoip-tf address=2a14:7580:cfd7::/48
