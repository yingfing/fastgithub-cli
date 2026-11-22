#!/bin/bash
# 透明模式 iptables 规则（需要 root；不透明使用则只需浏览器设代理 127.0.0.1:8118）
# 用法: ./iptables.sh start|stop
PORT_HTTPS=8443
PORT_HTTP=8280

case "$1" in
start)
    iptables -t nat -A PREROUTING -p tcp -d 20.205.243.166 --dport 443 -j REDIRECT --to-port $PORT_HTTPS 2>/dev/null || true
    # 按 github 网段重定向（优选 IP 是动态的，按已知 GitHub 网段）
    for net in 20.205.243.0/24 140.82.112.0/20 185.199.108.0/22 192.30.252.0/22 20.27.177.0/24 20.200.245.0/24 4.208.26.0/24 4.160.170.0/23 20.26.156.0/24; do
        iptables -t nat -A PREROUTING -p tcp -s 0.0.0.0/0 -d $net --dport 443 -j REDIRECT --to-port $PORT_HTTPS
        iptables -t nat -A PREROUTING -p tcp -s 0.0.0.0/0 -d $net --dport 80 -j REDIRECT --to-port $PORT_HTTP
    done
    echo "iptables 透明重定向已启用"
    ;;
stop)
    iptables -t nat -D PREROUTING -p tcp --dport 443 -j REDIRECT --to-port $PORT_HTTPS 2>/dev/null || true
    while iptables -t nat -D PREROUTING -p tcp --dport 443 -j REDIRECT --to-port $PORT_HTTPS 2>/dev/null; do :; done
    while iptables -t nat -D PREROUTING -p tcp --dport 80 -j REDIRECT --to-port $PORT_HTTP 2>/dev/null; do :; done
    echo "iptables 规则已清除"
    ;;
esac
