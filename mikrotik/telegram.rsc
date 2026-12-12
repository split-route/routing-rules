# routing-rules: IP ranges as the RouterOS address list "telegram".
# Re-running replaces the list.
/ip firewall address-list remove [find list="telegram"]
/ip firewall address-list
add list=telegram address=91.105.192.0/23
add list=telegram address=91.108.4.0/22
add list=telegram address=91.108.8.0/21
add list=telegram address=91.108.16.0/21
add list=telegram address=91.108.56.0/22
add list=telegram address=149.154.160.0/20
add list=telegram address=185.76.151.0/24
/ipv6 firewall address-list remove [find list="telegram"]
/ipv6 firewall address-list
add list=telegram address=2001:67c:4e8::/48
add list=telegram address=2001:b28:f23c::/47
add list=telegram address=2001:b28:f23f::/48
add list=telegram address=2a0a:f280::/32
