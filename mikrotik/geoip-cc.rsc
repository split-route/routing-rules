# routing-rules: IP ranges as the RouterOS address list "geoip-cc".
# Re-running replaces the list.
/ip firewall address-list remove [find list="geoip-cc"]
/ip firewall address-list
/ipv6 firewall address-list remove [find list="geoip-cc"]
/ipv6 firewall address-list
add list=geoip-cc address=2001:470:18c4::/48
add list=geoip-cc address=2001:470:18fd::/48
add list=geoip-cc address=2001:470:68fd::/48
add list=geoip-cc address=2001:470:79af::/48
add list=geoip-cc address=2001:470:f97d::/48
add list=geoip-cc address=2001:470:fa0a::/48
add list=geoip-cc address=2001:470:fdfa::/48
add list=geoip-cc address=2001:4b28:a500::/40
add list=geoip-cc address=2401:b60:12f0::/44
add list=geoip-cc address=2401:af20:1b58::/48
add list=geoip-cc address=2600:70ff:b3aa::/48
add list=geoip-cc address=2602:814:fc98::/46
add list=geoip-cc address=2606:40:a2::/49
add list=geoip-cc address=2606:40:a2:8000::/51
add list=geoip-cc address=2606:40:a2:a000::/52
add list=geoip-cc address=2606:40:a2:b000::/54
add list=geoip-cc address=2606:40:c2::/48
add list=geoip-cc address=2a01:528:a500::/40
add list=geoip-cc address=2a04:1d47:a500::/40
add list=geoip-cc address=2a06:9801:34af::/48
add list=geoip-cc address=2a07:d887:2600::/40
add list=geoip-cc address=2a09:4c0:3400::/40
add list=geoip-cc address=2a09:bac4:130::/45
add list=geoip-cc address=2a09:bac4:1130::/45
add list=geoip-cc address=2a0a:6044:7727::/48
add list=geoip-cc address=2a0c:9a46:327::/48
add list=geoip-cc address=2a0d:2684:26::/48
add list=geoip-cc address=2a0e:97c0:4b27::/48
add list=geoip-cc address=2a0e:b107:2318::/45
add list=geoip-cc address=2a0f:1cc1:9850::/44
add list=geoip-cc address=2a10:24c0:9dd8::/48
add list=geoip-cc address=2a10:24c0:bc78::/48
add list=geoip-cc address=2a10:24c4:b100::/44
add list=geoip-cc address=2a10:24c4:f100::/44
add list=geoip-cc address=2a10:fa81:1826::/48
add list=geoip-cc address=2a11:a681:b000::/36
add list=geoip-cc address=2a12:f381:a500::/40
add list=geoip-cc address=2a12:f382:a500::/40
add list=geoip-cc address=2a13:a5c3:d428::/46
add list=geoip-cc address=2a13:b487:5033::/48
add list=geoip-cc address=2a14:2d45:2600::/40
add list=geoip-cc address=2a14:7580:cf26::/48
