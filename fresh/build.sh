#!/bin/sh
# Runs in the guest (Debian 13), after unseen/build.sh, whose packages it needs: builds the four servers of fresh/README.md from their
# public sources, unchanged, into /root/unseen beside the others.
cd /root/unseen || exit
export CFLAGS="-g -O2 -fcommon -Wno-implicit-function-declaration -Wno-incompatible-pointer-types -Wno-int-conversion"
get() { [ -d $1 ] || curl -fsSL https://github.com/$2/archive/refs/tags/$3.tar.gz | tar xz; }
try() { [ -x $1/$2 ] || (cd $1 && timeout 1800 sh -c "$3") >$1.log 2>&1; [ -x $1/$2 ] && echo "$1: built" || echo "$1: NOT BUILT, see $1.log"; }
get memcached-1.4.33 memcached/memcached 1.4.33; try memcached-1.4.33 memcached './autogen.sh && ./configure && make -j2 memcached CFLAGS="-g -O2 -pthread -fcommon"'
get redis-7.2.4 redis/redis 7.2.4; try redis-7.2.4 src/redis-server 'make -j2 MALLOC=libc'
get redis-4.0.14 redis/redis 4.0.14; try redis-4.0.14 src/redis-server 'make -j2 MALLOC=libc'
get mosquitto-2.0.16 eclipse-mosquitto/mosquitto v2.0.16; try mosquitto-2.0.16 src/mosquitto 'make -C src -j2 mosquitto WITH_TLS=no WITH_CJSON=no'
sync
