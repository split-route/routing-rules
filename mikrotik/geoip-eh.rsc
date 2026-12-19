# routing-rules: IP ranges as the RouterOS address list "geoip-eh".
# Re-running replaces the list.
/ip firewall address-list remove [find list="geoip-eh"]
/ip firewall address-list
/ipv6 firewall address-list remove [find list="geoip-eh"]
/ipv6 firewall address-list
add list=geoip-eh address=2401:b60:1fd0::/44
add list=geoip-eh address=2401:af20:1b6c::/48
add list=geoip-eh address=2a04:1d41:bd00::/40
add list=geoip-eh address=2a04:1d42:bd00::/40
add list=geoip-eh address=2a04:1d43:bd00::/40
add list=geoip-eh address=2a04:1d44:bd00::/40
add list=geoip-eh address=2a04:1d45:bd00::/40
add list=geoip-eh address=2a04:1d46:bd00::/40
add list=geoip-eh address=2a04:1d47:bd00::/40
add list=geoip-eh address=2a05:dfc1:8c0c::/48
add list=geoip-eh address=2a0a:6040:f6c::/48
add list=geoip-eh address=2a0a:6044:7742::/48
add list=geoip-eh address=2a0c:9a46:342::/48
add list=geoip-eh address=2a0d:2684:41::/48
add list=geoip-eh address=2a0e:b107:23e8::/45
add list=geoip-eh address=2a0f:1cc1:d170::/44
add list=geoip-eh address=2a0f:1cc5:1f6c::/48
add list=geoip-eh address=2a10:24c0:8858::/47
add list=geoip-eh address=2a10:24c0:885a::/48
add list=geoip-eh address=2a10:24c0:a920::/47
add list=geoip-eh address=2a10:24c0:a922::/48
add list=geoip-eh address=2a10:24c4:2ac0::/43
add list=geoip-eh address=2a10:24c4:2ae0::/44
add list=geoip-eh address=2a10:24c4:6ac0::/43
add list=geoip-eh address=2a10:24c4:6ae0::/44
add list=geoip-eh address=2a12:f381:bd00::/40
add list=geoip-eh address=2a12:f382:bd00::/40
