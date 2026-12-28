#!/bin/bash
# The measurements of the README and docs/measurements.md: MACHINE=mch_... bash measure.sh TEST... What it prints is kept in this
# directory as it is, and tables.py makes the tables of it. Runs on the virtax worker, next to whodunit, vx, redis-benchmark and
# load (CGO_ENABLED=0 go build ./examples/load). The machine needs gdb, gcc, rr 5.10.0 and in /root Redis 8.0.2 built twice:
# redis-8.0.2 with MALLOC=libc and asan with SANITIZER=address. rr_outside runs Redis and rr on the worker itself.
here=$(cd "$(dirname "$0")" && pwd); cd "$(mktemp -d)" || exit
in_() { vx machine exec $MACHINE -- "$@"; }
off() { in_ sh -c 'pkill whodunit; pkill -INT redis-server; sleep 1; pkill -9 rr; pkill -9 redis-server; pkill victim; sleep .3; true'; whodunit forget 2>/dev/null; }
redis="/root/redis-8.0.2/src/redis-server --bind 0.0.0.0 --protected-mode no --appendonly no --unixsocket /tmp/r.sock --save"
record() { off; : > said; whodunit record -machine $MACHINE "$@" > said 2>&1 & recorder=$!; until grep -q ^recording said || ! kill -0 $recorder 2>/dev/null; do sleep .1; done; }
clients() { for seed in 11 12 13 14; do python3 $here/../examples/redis_load.py $seed $1 1200 $2 > /dev/null 2>&1 & done; wait $recorder; cat said; pkill -f redis_load; wait; }

windows() { # each second of a minute replayed and compared; then again with one byte of one request changed in each
  record -for 60s -- $redis ''; clients 60; whodunit prove
  echo "-- one byte changed in each"; whodunit prove -spoil | tee spoil.txt; python3 -I $here/trace.py; }
expiring() { record -for 30s -- $redis ''; clients 30 ttl; whodunit prove; echo "keys that expired: $(in_ redis-cli -s /tmp/r.sock info stats | grep -oP 'expired_keys:\K\d+')"; }
coarse() { record -for 150s -every 30s -- $redis ''; clients 146; whodunit prove; } # as far apart as when old ones are thinned out
rates() { for rate in 10000 20000 30000 50000; do record -for 15s -log 12 -- $redis ''; echo "-- asked for $rate a second"; load 5 11 $rate; wait $recorder; cat said; whodunit prove -windows 8; done; }

planted() { # the planted bug of examples/victim.c, at three moments or at those that AT names
  off; vx machine fs write $MACHINE /root/victim.c --input $here/../examples/victim.c; in_ sh -c "$(grep -o 'gcc .* victim.c' $here/../examples/victim.c | sed 's|victim|/root/victim|g')"
  seed=20; for at in ${AT:-5.3 12.8 24.6}; do seed=$((seed + 1)); record -for 32s -- /root/victim; echo "-- set off after $at s"; python3 $here/../examples/victim_load.py $seed 28 $at; wait $recorder; cat said; whodunit ask 'sessions[17].quota' 2>&1; done; }
planted_rr() {
  off; in_ sh -c 'echo 1 > /proc/sys/kernel/perf_event_paranoid; rm -rf /root/traces; export _RR_TRACE_DIR=/root/traces; setsid rr record /root/victim > /root/v.log 2>&1 < /dev/null & sleep 2'
  HOST=$(vx machine get $MACHINE --json | grep -oE '10\.64\.[0-9.]+' | head -1) python3 $here/../examples/victim_load.py 22 28 12.8
  printf '%s\n' 'set confirm off' 'set pagination off' 'set debuginfod enabled off' continue 'watch -l sessions[17].quota' reverse-continue 'bt 4' | vx machine exec --input $MACHINE -- sh -c 'pkill -9 -x victim; sleep 1; du -sm /root/traces | cut -f1 | sed "s/$/ MB of trace/"; cat > /root/rr.gdb
    s=$(date +%s%N); _RR_TRACE_DIR=/root/traces timeout 300 rr replay < /root/rr.gdb > /root/rr.out 2>&1; echo "rr answered in $(( ($(date +%s%N) - s) / 1000000 )) ms"; tail -8 /root/rr.out'; }

ask_fast() { redis-benchmark -h $1 -p ${4:-6379} -t set,get -n $3 -c 50 -d 100 -r 100000 --csv 2>/dev/null | tail -n +2 | awk -F'"' -v n="$2" '{printf "%-26s %s %8.0f req/s  p50 %s p99 %s max %s ms\n", n, $2, $4, $10, $14, $16}'; }
speed() { # redis-benchmark flat out, 50 connections, three rounds
  A=$(vx machine get $MACHINE --json | grep -oE '10\.64\.[0-9.]+' | head -1)
  direct() { off; in_ sh -c "cd /root; echo 1 > /proc/sys/kernel/perf_event_paranoid; export _RR_TRACE_DIR=/root/traces; rm -rf traces; sync; setsid $1 --bind 0.0.0.0 --protected-mode no --save '' --appendonly no > /tmp/direct.log 2>&1 < /dev/null & sleep 2"; }
  under() { record -every $1 -- $redis ''; ask_fast 10.9.0.2 "whodunit, every $1" $2; pkill -TERM -x whodunit; wait $recorder; cat said; }
  for round in 1 2 3; do echo "-- round $round"
    direct ./redis-8.0.2/src/redis-server; ask_fast $A plain 200000
    direct ./asan/src/redis-server; ask_fast $A AddressSanitizer 200000
    direct 'rr record ./redis-8.0.2/src/redis-server'; ask_fast $A 'rr 5.10.0' 30000
    under 1h 200000; under 5s 1000000; under 1s 200000; done; }
rr_outside() { # rr with one level of virtualization less: on the worker itself
  vx machine fs read $MACHINE /root/redis-8.0.2/src/redis-server > redis-server; chmod +x redis-server; export _RR_TRACE_DIR=$PWD/traces; sudo sysctl -q kernel.perf_event_paranoid=-1
  for round in 1 2 3; do echo "-- round $round"
    ./redis-server --port 7379 --save '' --appendonly no > /dev/null 2>&1 & sleep 1; ask_fast 127.0.0.1 'on the worker: plain' 300000 7379; pkill -x redis-server; wait
    rr record ./redis-server --port 7379 --save '' --appendonly no > /dev/null 2>&1 & sleep 2; ask_fast 127.0.0.1 'on the worker: rr 5.10.0' 30000 7379; pkill -INT -x redis-server; sleep 2; pkill -9 -x redis-server; wait; rm -rf traces; done; }

for test in "$@"; do echo "=== $test; whodunit $(sha256sum "$(which whodunit)" | cut -c1-12); $(date -u '+%F %T') UTC"; $test; done
off; echo "=== end $(date -u +%T)"
