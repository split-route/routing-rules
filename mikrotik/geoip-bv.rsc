# routing-rules: IP ranges as the RouterOS address list "geoip-bv".
# Re-running replaces the list.
/ip firewall address-list remove [find list="geoip-bv"]
/ip firewall address-list
add list=geoip-bv address=209.18.126.0/24
/ipv6 firewall address-list remove [find list="geoip-bv"]
/ipv6 firewall address-list
add list=geoip-bv address=2401:af20:1b55::/48
add list=geoip-bv address=2602:814:fc84::/46
add list=geoip-bv address=2a04:1d44:a000::/40
add list=geoip-bv address=2a04:1d45:a000::/40
add list=geoip-bv address=2a09:4c0:3000::/40
add list=geoip-bv address=2a09:bac4:108::/45
add list=geoip-bv address=2a09:bac4:1108::/45
add list=geoip-bv address=2a0a:6044:7722::/48
add list=geoip-bv address=2a0c:9a46:322::/48
add list=geoip-bv address=2a0d:2684:21::/48
add list=geoip-bv address=2a0e:97c0:4b22::/48
add list=geoip-bv address=2a0e:b107:1af0::/44
add list=geoip-bv address=2a0e:b107:22f0::/45
add list=geoip-bv address=2a0f:1cc1:fd30::/44
add list=geoip-bv address=2a12:f381:a000::/40
add list=geoip-bv address=2a12:f382:a000::/40
add list=geoip-bv address=2a13:c8c4:fdfd::/48
add list=geoip-bv address=2a14:7580:cf21::/48
