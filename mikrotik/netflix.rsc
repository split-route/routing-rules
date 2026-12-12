# routing-rules: IP ranges as the RouterOS address list "netflix".
# Re-running replaces the list.
/ip firewall address-list remove [find list="netflix"]
/ip firewall address-list
add list=netflix address=9.187.0.0/16
add list=netflix address=9.188.0.0/16
add list=netflix address=23.246.0.0/18
add list=netflix address=37.77.184.0/21
add list=netflix address=45.57.0.0/17
add list=netflix address=64.120.128.0/17
add list=netflix address=66.197.128.0/17
add list=netflix address=69.53.224.0/19
add list=netflix address=108.175.32.0/20
add list=netflix address=185.2.220.0/22
add list=netflix address=185.9.188.0/22
add list=netflix address=192.173.64.0/18
add list=netflix address=198.38.96.0/19
add list=netflix address=198.45.48.0/20
add list=netflix address=207.45.72.0/22
add list=netflix address=208.75.76.0/22
/ipv6 firewall address-list remove [find list="netflix"]
/ipv6 firewall address-list
add list=netflix address=2607:fb10::/32
add list=netflix address=2620:10c:7000::/44
add list=netflix address=2a00:86c0::/32
add list=netflix address=2a03:5640:1000::/36
add list=netflix address=2a03:5640:2000::/35
add list=netflix address=2a03:5640:4000::/34
add list=netflix address=2a03:5640:8000::/33
