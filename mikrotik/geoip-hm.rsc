# routing-rules: IP ranges as the RouterOS address list "geoip-hm".
# Re-running replaces the list.
/ip firewall address-list remove [find list="geoip-hm"]
/ip firewall address-list
add list=geoip-hm address=179.64.26.0/23
/ipv6 firewall address-list remove [find list="geoip-hm"]
/ipv6 firewall address-list
add list=geoip-hm address=2401:af20:1b83::/48
add list=geoip-hm address=2605:59c0:6500::/40
add list=geoip-hm address=2a04:1d42:d500::/40
add list=geoip-hm address=2a04:1d46:d500::/40
add list=geoip-hm address=2a09:4c0:6a01::/48
add list=geoip-hm address=2a09:4c0:6a02::/47
add list=geoip-hm address=2a09:4c0:6a04::/46
add list=geoip-hm address=2a09:4c0:6a08::/47
add list=geoip-hm address=2a09:4c0:6a0b::/48
add list=geoip-hm address=2a09:4c0:6a0c::/46
add list=geoip-hm address=2a09:4c0:6a10::/44
add list=geoip-hm address=2a09:4c0:6a20::/43
add list=geoip-hm address=2a09:4c0:6a40::/42
add list=geoip-hm address=2a09:4c0:6a80::/42
add list=geoip-hm address=2a09:4c0:6ac0::/43
add list=geoip-hm address=2a09:4c0:6af0::/44
add list=geoip-hm address=2a0a:6044:7760::/48
add list=geoip-hm address=2a0b:4e07:5323::/48
add list=geoip-hm address=2a0c:9a46:360::/48
add list=geoip-hm address=2a0d:2684:60::/48
add list=geoip-hm address=2a0e:97c0:4b61::/48
add list=geoip-hm address=2a0f:1cc1:fd90::/44
add list=geoip-hm address=2a12:f381:d500::/40
add list=geoip-hm address=2a12:f382:d500::/40
add list=geoip-hm address=2a14:67c3:790::/44
