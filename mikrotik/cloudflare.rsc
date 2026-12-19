# routing-rules: IP ranges as the RouterOS address list "cloudflare".
# Re-running replaces the list.
/ip firewall address-list remove [find list="cloudflare"]
/ip firewall address-list
add list=cloudflare address=103.21.244.0/22
add list=cloudflare address=103.22.200.0/22
add list=cloudflare address=103.31.4.0/22
add list=cloudflare address=104.16.0.0/13
add list=cloudflare address=104.24.0.0/14
add list=cloudflare address=108.162.192.0/18
add list=cloudflare address=131.0.72.0/22
add list=cloudflare address=141.101.64.0/18
add list=cloudflare address=162.158.0.0/15
add list=cloudflare address=172.64.0.0/13
add list=cloudflare address=173.245.48.0/20
add list=cloudflare address=188.114.96.0/20
add list=cloudflare address=190.93.240.0/20
add list=cloudflare address=197.234.240.0/22
add list=cloudflare address=198.41.128.0/17
/ipv6 firewall address-list remove [find list="cloudflare"]
/ipv6 firewall address-list
add list=cloudflare address=2400:cb00::/32
add list=cloudflare address=2405:8100::/32
add list=cloudflare address=2405:b500::/32
add list=cloudflare address=2606:4700::/32
add list=cloudflare address=2803:f800::/32
add list=cloudflare address=2a06:98c0::/29
add list=cloudflare address=2c0f:f248::/32
