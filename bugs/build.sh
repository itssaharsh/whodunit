#!/bin/sh
# Runs in the guest (Debian 13): builds the six old servers of bugs/README.md from their releases, unchanged, into /root/bugs.
set -e
mkdir -p /root/bugs && cd /root/bugs
apt-get install -y -q uuid-dev >/dev/null 2>&1
export CFLAGS="-g -O2 -fcommon -Wno-implicit-function-declaration -Wno-incompatible-pointer-types -Wno-int-conversion"
for v in 7.0.8 7.0-rc2 6.0.9 4.0.10; do
  [ -x redis-$v/src/redis-server ] && continue
  curl -fsSL https://github.com/redis/redis/archive/refs/tags/$v.tar.gz | tar xz
  make -C redis-$v -j2 MALLOC=libc >redis-$v.log 2>&1
done
for v in 2.0.11 1.5.3; do
  [ -x mosquitto-$v/src/mosquitto ] && continue
  curl -fsSL https://github.com/eclipse-mosquitto/mosquitto/archive/refs/tags/v$v.tar.gz | tar xz
  make -C mosquitto-$v/src -j2 mosquitto WITH_TLS=no WITH_CJSON=no >mosquitto-$v.log 2>&1
done
printf 'user root\nsys_interval 1\nlistener 1883 0.0.0.0\nallow_anonymous true\npersistence false\n' >mosquitto.conf
sync
