# routing-rules: IP ranges as the RouterOS address list "arvancloud".
# Re-running replaces the list.
/ip firewall address-list remove [find list="arvancloud"]
/ip firewall address-list
add list=arvancloud address=2.144.3.128/28
add list=arvancloud address=37.32.16.0/27
add list=arvancloud address=37.32.17.0/27
add list=arvancloud address=37.32.18.0/27
add list=arvancloud address=37.32.19.0/27
add list=arvancloud address=78.157.36.112/28
add list=arvancloud address=94.101.182.0/27
add list=arvancloud address=94.101.183.0/28
add list=arvancloud address=95.38.61.80/28
add list=arvancloud address=178.131.120.48/28
add list=arvancloud address=185.143.232.0/22
add list=arvancloud address=185.215.232.0/22
add list=arvancloud address=188.229.116.16/30
add list=arvancloud address=193.24.119.0/29
/ipv6 firewall address-list remove [find list="arvancloud"]
/ipv6 firewall address-list
