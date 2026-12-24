#!/bin/bash
# The same server, load and wrong request as run.sh, recorded with rr in the same kind of machine, without whodunit:
# MACHINE=mch_... bash rr.sh [SEED]. rr must be in the machine. The question is asked from the start on, and the debugger looks at each
# write by itself: backwards from the end it would stop at hundreds of thousands of later writes, so we did not try that.
SECS=${SECS:-600} AT=${AT:-95} RATE=${RATE:-20000}
export HOST=$(vx machine get $MACHINE --json | grep -oE '10\.64\.[0-9.]+' | head -1)
vx machine exec $MACHINE -- sh -c 'echo 1 > /proc/sys/kernel/perf_event_paranoid; pkill whodunit; pkill -9 rr; pkill redis-server; sleep .5
  rm -rf /root/traces; export _RR_TRACE_DIR=/root/traces; rr --version; df -m / | tail -1
  setsid rr record /root/bugs/redis-6.0.9/src/redis-server --bind 0.0.0.0 --protected-mode no --save "" --appendonly no > /root/rr.log 2>&1 < /dev/null & sleep 3'
echo "seed ${1:-5}, $SECS s, set off after $AT s; $(date -u +%T)"
(sleep $AT; echo "set off at $(date -u +%T.%3N)"; exec 3<>/dev/tcp/$HOST/6379; printf 'SADD colours red green blue\r\nSPOP colours 1000000000\r\n' >&3
 for i in $(seq 8); do read -r -t 5 line <&3; echo "${line%?}"; done) &
load ${1:-5} $SECS $RATE; echo "the load ended at $(date -u +%T.%3N)"; wait
vx machine exec $MACHINE -- sh -c 'pkill -9 redis-server; sleep 3; du -sm /root/traces | cut -f1 | sed "s/$/ MB of trace/"'
printf '%s\n' 'set confirm off' 'set pagination off' 'set debuginfod enabled off' 'break main' continue 'watch -l server.dirty if server.dirty > 1000000000' continue 'bt 4' |
  vx machine exec --input $MACHINE -- sh -c 'cat > /root/rr.gdb; cd /root; s=$(date +%s%N); echo "asked at $(date -u +%T)"
    _RR_TRACE_DIR=/root/traces timeout 7200 rr replay < rr.gdb > rr.out 2>&1; echo "rr ended with $? after $(( ($(date +%s%N) - s) / 1000000 )) ms"; grep -vi "warning\|dwz" rr.out | tail -25'
