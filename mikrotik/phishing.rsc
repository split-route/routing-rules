# routing-rules: IP ranges as the RouterOS address list "phishing".
# Re-running replaces the list.
/ip firewall address-list remove [find list="phishing"]
/ip firewall address-list
add list=phishing address=34.27.98.117/32
add list=phishing address=43.134.178.58/32
add list=phishing address=43.156.0.130/32
add list=phishing address=43.159.39.69/32
add list=phishing address=49.51.43.12/32
add list=phishing address=52.20.22.249/32
add list=phishing address=54.224.107.126/32
add list=phishing address=63.250.44.196/32
add list=phishing address=87.236.176.142/32
add list=phishing address=95.93.227.58/32
add list=phishing address=106.15.183.184/32
add list=phishing address=108.163.251.91/32
add list=phishing address=114.55.101.133/32
add list=phishing address=116.202.190.126/32
add list=phishing address=130.162.240.8/32
add list=phishing address=134.122.137.206/32
add list=phishing address=144.217.58.192/32
add list=phishing address=148.135.106.233/32
add list=phishing address=153.122.138.236/32
add list=phishing address=178.162.236.222/32
add list=phishing address=192.142.45.51/32
add list=phishing address=192.169.150.169/32
add list=phishing address=195.201.45.92/32
add list=phishing address=197.248.25.27/32
add list=phishing address=198.1.195.210/32
add list=phishing address=209.141.57.175/32
add list=phishing address=210.71.197.175/32
add list=phishing address=213.60.255.191/32
add list=phishing address=217.60.237.166/32
add list=phishing address=220.178.8.154/32
/ipv6 firewall address-list remove [find list="phishing"]
/ipv6 firewall address-list
