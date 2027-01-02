#!/usr/bin/env bash
# Prepares a new Ubuntu or Debian server for MyX. Run it as root, from a PC:
#
#   ssh ubuntu@SERVER "sudo bash -s" <setup.sh
#
# Running it again is safe: it keeps what is there. DEPLOY_KEY is the public
# half of the key GitHub deploys with.
set -euo pipefail

repo=${REPO:-https://github.com/MyXtreme/MyX.git}
branch=${BRANCH:-main}
here=/opt/myx/deploy/production
export DEBIAN_FRONTEND=noninteractive

# Docker's own packages: the distribution's are older and come without Compose.
# shellcheck source=/dev/null
. /etc/os-release
apt-get update -q
apt-get install -qy ca-certificates curl git unattended-upgrades
install -d -m 755 /etc/apt/keyrings
curl -fsSL "https://download.docker.com/linux/$ID/gpg" -o /etc/apt/keyrings/docker.asc
echo "deb [signed-by=/etc/apt/keyrings/docker.asc] https://download.docker.com/linux/$ID $VERSION_CODENAME stable" \
  >/etc/apt/sources.list.d/docker.list
apt-get update -q
apt-get install -qy docker-ce docker-ce-cli containerd.io docker-compose-plugin
systemctl enable --quiet --now docker

# Security updates install themselves. Some need a restart, after the backup.
cat >/etc/apt/apt.conf.d/52-myx <<'CONF'
APT::Periodic::Update-Package-Lists "1";
APT::Periodic::Unattended-Upgrade "1";
Unattended-Upgrade::Automatic-Reboot "true";
Unattended-Upgrade::Automatic-Reboot-Time "04:00";
CONF

# Everything runs as this user. It can use Docker, which is as good as root.
id deploy >/dev/null 2>&1 || useradd --create-home --shell /bin/bash --groups docker deploy
if [[ ! -d /opt/myx ]]; then
  install -d -o deploy -g deploy /opt/myx
  runuser -u deploy -- git clone --quiet --branch "$branch" "$repo" /opt/myx
fi

if [[ ! -e $here/.env ]]; then
  install -o deploy -g deploy -m 600 $here/.env.example $here/.env
  sed -i "s/^POSTGRES_PASSWORD=$/&$(openssl rand -hex 24)/; s/^ORIGIN_SECRET=$/&$(openssl rand -hex 32)/" $here/.env
fi

# With this key GitHub can run deploy.sh and nothing else.
if [[ -n ${DEPLOY_KEY:-} ]]; then
  install -d -o deploy -g deploy -m 700 /home/deploy/.ssh
  echo "restrict,command=\"$here/deploy.sh\" $DEPLOY_KEY" >/home/deploy/.ssh/authorized_keys
  chown deploy:deploy /home/deploy/.ssh/authorized_keys
  chmod 600 /home/deploy/.ssh/authorized_keys
fi

systemctl link --quiet $here/myx-backup.service
systemctl enable --quiet --now $here/myx-backup.timer

echo "ready. Next: fill in $here/.env, then run $here/deploy.sh <commit> as the user deploy"
