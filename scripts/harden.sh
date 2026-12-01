#!/usr/bin/env bash
# Run this once on a fresh Ubuntu droplet:
#   scp scripts/harden.sh root@YOUR_SERVER_IP:~
#   ssh root@YOUR_SERVER_IP "bash harden.sh YOUR_HOME_IP"
set -euo pipefail

HOME_IP=${1:?"Usage: harden.sh YOUR_HOME_IP"}
SSH_PORT=4822

echo "==> Installing UFW..."
apt-get install -y ufw

echo "==> Configuring UFW rules..."
ufw default deny incoming
ufw default allow outgoing
ufw allow "${SSH_PORT}/tcp"   comment 'admin SSH'
ufw allow 2222/tcp             comment 'honeypot'
ufw allow from "${HOME_IP}" to any port 80 proto tcp comment 'dashboard'

echo "==> Moving SSH to port ${SSH_PORT}..."
sed -i "s/^#*Port .*/Port ${SSH_PORT}/" /etc/ssh/sshd_config

echo "==> Disabling password auth..."
sed -i 's/^#*PasswordAuthentication .*/PasswordAuthentication no/' /etc/ssh/sshd_config

echo "==> Enabling UFW..."
ufw --force enable
ufw status verbose

echo "==> Restarting SSH..."
systemctl restart sshd

echo ""
echo "Done. BEFORE closing this session, open a new terminal and verify:"
echo "  ssh -p ${SSH_PORT} root@YOUR_SERVER_IP"
echo ""
echo "Future logins: ssh -p ${SSH_PORT} root@YOUR_SERVER_IP"
