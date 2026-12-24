#!/bin/sh
# Runs in the guest (Debian 13), after unseen/build.sh and fresh/build.sh: builds each of the ten old servers once more, beside the old
# one as NAME-fixed, from the same release with the program files of its public fix put in, and nothing else.
cd /root/unseen || exit
apt-get install -y -q git >git.log 2>&1
export CFLAGS="-g -O2 -fcommon -Wno-implicit-function-declaration -Wno-incompatible-pointer-types -Wno-int-conversion"
fix() { # NAME BINARY REPOSITORY COMMIT "FILES" COMMAND
  [ -d $1-fixed ] || {
    cp -a $1 $1-new && rm $1-new/$2 && curl -fsSL https://github.com/$3/commit/$4.patch >$1.patch &&
      (cd $1-new && git apply $(printf -- '--include=%s ' $5) ../$1.patch) && (cd $1-new && timeout 1800 sh -c "$6") >$1-fixed.log 2>&1
    [ -x $1-new/$2 ] && mv $1-new $1-fixed
  }
  [ -x $1-fixed/$2 ] && echo "$1-fixed: built; changed: $(diff -rq $1 $1-fixed | grep -o ' [^ ]*\.[ch] differ' | tr '\n' ';')" || echo "$1-fixed: NOT BUILT"
}
redis='make -j2 MALLOC=libc'; memcached='make -j2 memcached CFLAGS="-g -O2 -pthread -fcommon"'
V="WITH_WEBSOCKETS=no WITH_HTTP_API=no WITH_DOCS=no WITH_SQLITE=no WITH_EDITLINE=no"
fix redis-6.2.6 src/redis-server redis/redis 6f4f31f167fbaf6da1939a7764606059ca7e6de1 src/t_string.c "$redis"
fix redis-7.2.6 src/redis-server redis/redis 93fb83b4cb5090b7b48f5466924237558685b811 src/t_stream.c "$redis"
fix valkey-8.0.1 src/valkey-server valkey-io/valkey 1c18c8084451153c468e3224f31da43ff6fbd615 src/functions.c "$redis"
fix mosquitto-2.1.4 src/mosquitto eclipse-mosquitto/mosquitto e538da4727d1ed98bc70ad5b3758262f7f538706 src/database.c "make -j2 -C src $V"
fix memcached-1.5.22 memcached memcached/memcached d5b1c3f5f8abc2f51ed493e5a41826d510f95cbb memcached.c "$memcached"
fix beanstalkd-1.4.6 beanstalkd beanstalkd/beanstalkd 69c691b550dd34559674a733e3ed250a46181d5c prot.c 'make beanstalkd CFLAGS="-g -O2 -fcommon -fpermissive -include stdio.h -Dev_callback=ev_evcallback.evcb_cb_union.evcb_callback"'
fix memcached-1.4.33 memcached memcached/memcached 14595cce05304c611e160042c7c5d11f84ff150e memcached.c "$memcached"
fix redis-7.2.4 src/redis-server redis/redis 492021db95288be2095ec7f1db2ee043fac3c2d9 'src/blocked.c src/module.c src/server.c src/server.h' "$redis"
fix redis-4.0.14 src/redis-server redis/redis d6aeca862cb8a90adb0bf49ff2a002f81606d7e4 src/server.c "$redis"
fix mosquitto-2.0.16 src/mosquitto eclipse-mosquitto/mosquitto 28d96d8ebca9f6bdb7f272f1095760953e62d828 src/context.c 'make -C src -j2 mosquitto WITH_TLS=no WITH_CJSON=no'
sync
