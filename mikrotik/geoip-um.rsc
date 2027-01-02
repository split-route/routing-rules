# routing-rules: IP ranges as the RouterOS address list "geoip-um".
# Re-running replaces the list.
/ip firewall address-list remove [find list="geoip-um"]
/ip firewall address-list
add list=geoip-um address=179.64.24.0/23
/ipv6 firewall address-list remove [find list="geoip-um"]
/ipv6 firewall address-list
add list=geoip-um address=2001:470:180a::/48
add list=geoip-um address=2001:470:283f::/48
add list=geoip-um address=2001:470:4a09::/48
add list=geoip-um address=2001:470:5892::/48
add list=geoip-um address=2001:470:6e0e::/48
add list=geoip-um address=2001:470:7180::/48
add list=geoip-um address=2001:470:84d3::/48
add list=geoip-um address=2001:470:c251::/48
add list=geoip-um address=2001:470:dc34::/48
add list=geoip-um address=2001:470:ec8f::/48
add list=geoip-um address=2001:470:f33e::/48
add list=geoip-um address=2001:470:f45c::/48
add list=geoip-um address=2001:470:f848::/48
add list=geoip-um address=2001:470:f91f::/48
add list=geoip-um address=2001:470:f930::/48
add list=geoip-um address=2001:470:fe7e::/48
add list=geoip-um address=2401:b60:1f40::/44
add list=geoip-um address=2401:af20:1bea::/48
add list=geoip-um address=2600:70ff:a40e::/48
add list=geoip-um address=2600:70ff:f062::/48
add list=geoip-um address=2602:814:ff9c::/46
add list=geoip-um address=2605:59c0:6300::/40
add list=geoip-um address=2606:40:22c2::/48
add list=geoip-um address=2a06:9801:34df::/48
add list=geoip-um address=2a07:d887:e600::/40
add list=geoip-um address=2a09:bac4:730::/45
add list=geoip-um address=2a09:bac4:1730::/45
add list=geoip-um address=2a0a:6044:77e8::/48
add list=geoip-um address=2a0c:9a46:3e8::/48
add list=geoip-um address=2a0d:2587:7fed::/48
add list=geoip-um address=2a0f:5707:ffa5::/48
add list=geoip-um address=2a10:fa81:18e7::/48
add list=geoip-um address=2a14:2d45:e600::/40
add list=geoip-um address=2a14:7580:cfe7::/48
