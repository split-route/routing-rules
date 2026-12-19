# routing-rules: IP ranges as the RouterOS address list "derak".
# Re-running replaces the list.
/ip firewall address-list remove [find list="derak"]
/ip firewall address-list
add list=derak address=5.145.115.0/24
add list=derak address=5.145.118.0/23
add list=derak address=45.63.43.128/28
add list=derak address=45.77.87.48/28
add list=derak address=89.222.113.80/28
add list=derak address=116.202.90.176/28
add list=derak address=159.69.229.224/28
add list=derak address=165.232.92.112/28
add list=derak address=178.62.222.208/28
add list=derak address=185.24.252.192/27
add list=derak address=185.24.254.64/27
add list=derak address=185.24.255.192/27
add list=derak address=185.24.255.224/28
add list=derak address=192.168.204.48/28
add list=derak address=207.148.25.64/28
/ipv6 firewall address-list remove [find list="derak"]
/ipv6 firewall address-list
add list=derak address=2a01:4f8:c0:2da6::/64
add list=derak address=2a04:2f00:1:185f::/64
add list=derak address=2a04:2f00:2:185f::/64
add list=derak address=2a04:2f00:3:185f::/64
add list=derak address=2a04:2f00:ff01::/64
add list=derak address=2a04:2f00:ff02::/64
add list=derak address=2a04:2f00:ff03::/64
add list=derak address=2a04:2f00:ff06::/64
add list=derak address=2a04:2f00:ff08::/64
add list=derak address=2a04:2f00:ff09::/64
