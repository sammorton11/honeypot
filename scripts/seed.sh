#!/usr/bin/env bash
set -euo pipefail

COUNT=${1:-20}
BASE_URL=${2:-http://localhost}

ADDRESSES=(
    "185.220.101.1:12345"
    "45.33.32.156:54321"
    "198.51.100.1:22222"
    "103.21.244.0:8888"
    "91.108.4.1:33333"
    "5.9.158.75:44444"
    "194.165.16.11:55555"
    "77.247.181.165:11111"
)

NETWORKS=("tcp" "tcp4" "tcp6")

MESSAGES=(
    "SSH-2.0-OpenSSH_8.0"
    "SSH-2.0-OpenSSH_7.4"
    "SSH-2.0-libssh-0.9.3"
    "SSH-2.0-PuTTY_Release_0.76"
    "SSH-2.0-paramiko_2.11.0"
    ""
)

echo "Seeding $COUNT attempts to $BASE_URL..."

for i in $(seq 1 "$COUNT"); do
    addr=${ADDRESSES[$((RANDOM % ${#ADDRESSES[@]}))]}
    net=${NETWORKS[$((RANDOM % ${#NETWORKS[@]}))]}
    msg=${MESSAGES[$((RANDOM % ${#MESSAGES[@]}))]}

    curl -s -o /dev/null \
        -X POST "$BASE_URL/api/attempt" \
        -H "Content-Type: application/json" \
        -d "{\"address\":\"$addr\",\"network\":\"$net\",\"message\":\"$msg\"}"

    echo -n "."
done

echo ""
echo "Done — seeded $COUNT attempts"
