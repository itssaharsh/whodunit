#!/bin/bash
# Puts virtax on this boxd machine (4 vCPUs, 16 GB), as docs.virtax.dev/setup/one-server says. After ". ~/.profile", and in every
# new login, "make demo" works, as often as you like. It can be run again.
set -e -o pipefail
version=0.1.24 sum=e792cdbfb2a5cbf0a87d555f7ec4acbb6aad9674833d31645139b2cf255b6869
[[ $(uname -r) == *boxd* ]] || { echo "this is for a boxd machine: it turns off sshd, which boxd does without"; exit 1; }

# virtax-install reaches its server over SSH, also when that is the computer it runs on: with a key made here, and sshd on only until this ends
trap 'sudo systemctl stop ssh.socket ssh.service; sudo systemctl mask --quiet ssh.socket ssh.service' EXIT
sudo systemctl unmask --quiet ssh.socket ssh.service
sudo ssh-keygen -A > /dev/null
sudo systemctl start ssh.service
mkdir -p ~/.ssh && chmod 700 ~/.ssh
[ -f ~/.ssh/id_ed25519 ] || ssh-keygen -q -t ed25519 -N '' -f ~/.ssh/id_ed25519
grep -qsFf ~/.ssh/id_ed25519.pub ~/.ssh/authorized_keys || cat ~/.ssh/id_ed25519.pub >> ~/.ssh/authorized_keys
chmod 600 ~/.ssh/authorized_keys
card=$(ip -4 route show default | grep -oP 'dev \K\S+' | head -1)
address=$(ip -4 -br addr show "$card" | awk '{print $3}' | cut -d/ -f1)
ssh -o StrictHostKeyChecking=accept-new "$(id -un)@$address" true

# Docker is on every boxd machine and forwards nothing but its own: the two rules that virtax-install asks for in that case, at each start of Docker
sudo mkdir -p /etc/systemd/system/docker.service.d
for rule in '-s 10.64.0.0/10' '-d 10.64.0.0/10 -m conntrack --ctstate RELATED,ESTABLISHED'; do
  echo "ExecStartPost=/bin/sh -c 'iptables -C DOCKER-USER $rule -j ACCEPT 2> /dev/null || iptables -I DOCKER-USER $rule -j ACCEPT'"
done | sed '1i [Service]' | sudo tee /etc/systemd/system/docker.service.d/virtax.conf > /dev/null
sudo systemctl daemon-reload
sudo systemctl restart docker

# virtax builds its kernel module here; the headers of boxd's kernel are in boxd's own apt source, which is on every machine
sudo apt-get update -qq
sudo DEBIAN_FRONTEND=noninteractive apt-get install -y -qq "linux-headers-$(uname -r)" > /dev/null

mkdir -p ~/cluster && cd ~/cluster
echo "$sum  virtax-install" | sha256sum -c --status 2> /dev/null ||
  curl -fsSL -o virtax-install "https://storage.googleapis.com/virtax-releases/releases/$version/virtax-install-linux-x86_64"
echo "$sum  virtax-install" | sha256sum -c
chmod +x virtax-install
[ -f cluster.toml ] || ./virtax-install init --example single-node
sed -i "s/ubuntu@192.0.2.10/$(id -un)@$address/; s/192\.0\.2\.10/$address/; s/^outside = .*/outside = \"$card\"/; s/^version = .*/version = \"$version\"/" cluster.toml
./virtax-install up cluster.toml
curl -fsSL https://storage.googleapis.com/virtax-releases/install-vx.sh | VIRTAX_VERSION=$version sh

# The control node's own address, which stays the same in a copy of this machine; the key stays in its file. And Debian from Google's
# mirror of Docker Hub, the same image: Docker Hub counts what an address fetches without a sign-in, and this one may not be ours alone.
# shellcheck disable=SC2016
grep -qs VIRTAX_API ~/.profile || echo 'export PATH=~/.local/bin:$PATH VIRTAX_API=10.255.255.251 VIRTAX_API_KEY=$(cat ~/cluster/.virtax-state/api-key) DEBIAN=mirror.gcr.io/library/debian:13' >> ~/.profile
VIRTAX_API=10.255.255.251 VIRTAX_API_KEY=$(cat .virtax-state/api-key) ~/.local/bin/vx node list
echo 'virtax is ready. Here: ". ~/.profile", then "make demo"'
