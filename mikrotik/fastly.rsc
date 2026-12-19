# routing-rules: IP ranges as the RouterOS address list "fastly".
# Re-running replaces the list.
/ip firewall address-list remove [find list="fastly"]
/ip firewall address-list
add list=fastly address=23.235.32.0/20
add list=fastly address=43.249.72.0/22
add list=fastly address=90.98.0.0/17
add list=fastly address=90.98.128.0/18
add list=fastly address=103.244.50.0/24
add list=fastly address=103.245.222.0/23
add list=fastly address=103.245.224.0/24
add list=fastly address=104.156.80.0/20
add list=fastly address=140.248.64.0/18
add list=fastly address=140.248.128.0/17
add list=fastly address=146.75.0.0/17
add list=fastly address=151.101.0.0/16
add list=fastly address=157.52.64.0/18
add list=fastly address=167.82.0.0/17
add list=fastly address=167.82.128.0/20
add list=fastly address=167.82.160.0/20
add list=fastly address=167.82.224.0/20
add list=fastly address=172.111.64.0/18
add list=fastly address=185.31.16.0/22
add list=fastly address=199.27.72.0/21
add list=fastly address=199.232.0.0/16
/ipv6 firewall address-list remove [find list="fastly"]
/ipv6 firewall address-list
add list=fastly address=2a04:4e40::/32
add list=fastly address=2a04:4e42::/31
add list=fastly address=2a04:4e44::/32
