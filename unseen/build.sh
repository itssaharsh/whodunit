#!/bin/sh
# Runs in the guest (Debian 13): builds the six servers of unseen/README.md from their public sources, unchanged, into
# /root/unseen. Each has half an hour; one that does not build is written down as not run. (memcached's own
# flags make each warning of today's compiler an error, so it gets the flags on make's command line.)
mkdir -p /root/unseen && cd /root/unseen || exit
apt-get install -y -q autoconf automake libtool pkg-config libevent-dev libssl-dev libcjson-dev >apt.log 2>&1
export CFLAGS="-g -O2 -fcommon"
get() { [ -d $1 ] || curl -fsSL https://github.com/$2/archive/refs/tags/$3.tar.gz | tar xz; }
try() { # NAME BINARY COMMAND
  began=$(date +%s); [ -x $1/$2 ] || (cd $1 && timeout 1800 sh -c "$3") >$1.log 2>&1
  [ -x $1/$2 ] && echo "$1: built in $(($(date +%s) - began)) s" || echo "$1: NOT BUILT, see $1.log"
}
get redis-6.2.6 redis/redis 6.2.6; try redis-6.2.6 src/redis-server 'make -j2 MALLOC=libc'
get redis-7.2.6 redis/redis 7.2.6; try redis-7.2.6 src/redis-server 'make -j2 MALLOC=libc'
get valkey-8.0.1 valkey-io/valkey 8.0.1; try valkey-8.0.1 src/valkey-server 'make -j2 MALLOC=libc'
V="WITH_WEBSOCKETS=no WITH_HTTP_API=no WITH_DOCS=no WITH_SQLITE=no WITH_EDITLINE=no"
get mosquitto-2.1.4 eclipse-mosquitto/mosquitto v2.1.4; try mosquitto-2.1.4 src/mosquitto "make -C libcommon $V && make -j2 -C src $V"
get memcached-1.5.22 memcached/memcached 1.5.22; try memcached-1.5.22 memcached './autogen.sh && ./configure && make -j2 memcached CFLAGS="-g -O2 -pthread -fcommon"'
get beanstalkd-1.4.6 beanstalkd/beanstalkd v1.4.6
try beanstalkd-1.4.6 beanstalkd './autogen.sh && ./configure && make beanstalkd CFLAGS="-g -O2 -fcommon -fpermissive -include stdio.h -Dev_callback=ev_evcallback.evcb_cb_union.evcb_callback"'
printf 'listener 1883 0.0.0.0\nallow_anonymous true\nqueue_qos0_messages true\npersistence false\nuser root\n' >mosquitto.conf
sync
