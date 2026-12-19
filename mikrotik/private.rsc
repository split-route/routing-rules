# routing-rules: IP ranges as the RouterOS address list "private".
# Re-running replaces the list.
/ip firewall address-list remove [find list="private"]
/ip firewall address-list
add list=private address=0.0.0.0/8
add list=private address=10.0.0.0/8
add list=private address=100.64.0.0/10
add list=private address=127.0.0.0/8
add list=private address=169.254.0.0/16
add list=private address=172.16.0.0/12
add list=private address=192.0.0.0/24
add list=private address=192.0.2.0/24
add list=private address=192.88.99.0/24
add list=private address=192.168.0.0/16
add list=private address=198.18.0.0/15
add list=private address=198.51.100.0/24
add list=private address=203.0.113.0/24
add list=private address=224.0.0.0/3
/ipv6 firewall address-list remove [find list="private"]
/ipv6 firewall address-list
add list=private address=::/127
add list=private address=fc00::/7
add list=private address=fe80::/10
add list=private address=ff00::/8
