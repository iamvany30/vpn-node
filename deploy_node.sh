#!/bin/bash
set -e


MASTER_URL="http://IP_ВАШЕГО_МАСТЕРА:8080"
API_KEY="SuperSecretAdminKey123"
NODE_IP=$(curl -s ifconfig.me)

echo "🛸 Установка автономного узла на сервер..."


sudo apt-get update && sudo apt-get install -y curl iptables iptables-persistent


if [ ! -f "./sing-box" ]; then
    echo "📦 Скачивание ядра Sing-Box..."
    curl -Lo sing-box.tar.gz https://github.com/SagerNet/sing-box/releases/download/v1.8.5/sing-box-1.8.5-linux-amd64.tar.gz
    tar -xzf sing-box.tar.gz --strip-components=1
    rm sing-box.tar.gz
    chmod +x sing-box
fi


iptables -t nat -A PREROUTING -p udp --dport 20000:20050 -j REDIRECT --to-ports 8444
netfilter-persistent save


sudo bash -c "cat <<EOF > /etc/systemd/system/vpn-node.service
[Unit]
Description=AimatosPanel VPN Node Agent
After=network.target

[Service]
Type=simple
WorkingDirectory=$(pwd)
ExecStart=$(pwd)/vpn-node
Restart=always
RestartSec=5
Environment=MASTER_URL=$MASTER_URL
Environment=API_KEY=$API_KEY
Environment=NODE_PORT=8085
User=root

[Install]
WantedBy=multi-user.target
EOF"

sudo systemctl daemon-reload
sudo systemctl enable vpn-node.service
sudo systemctl restart vpn-node.service

echo "🎉 Узел успешно установлен и запущен!"