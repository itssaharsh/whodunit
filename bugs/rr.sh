#!/bin/bash
# The same bugs, servers and traffic with rr: MACHINE=mch_... bash rr.sh [BUG...]. rr records the server in the same machine,
# without whodunit. Its debugger goes to the end to find the place, then runs backwards to the last write of it. Where the
# question is a condition it starts over and runs forwards to the write that makes it true: backwards took minutes there.
R=/root/bugs; REDIS="src/redis-server --bind 0.0.0.0 --protected-mode no --port 6379 --save"
server() { case $1 in
  1|1d) echo "$R/redis-7.0.8/$REDIS ''" ;; 2) echo "$R/redis-7.0-rc2/$REDIS ''" ;; 4) echo "$R/redis-6.0.9/$REDIS ''" ;; 5) echo "$R/redis-4.0.10/$REDIS ''" ;;
  3) echo "$R/mosquitto-2.0.11/src/mosquitto -c $R/mosquitto.conf" ;; 6) echo "$R/mosquitto-1.5.3/src/mosquitto -c $R/mosquitto.conf" ;; esac; }
steps() { # for the debugger, once it stands at the end; in 6 by the address, which it does not find by the name
  local watch='watch -l *$p'
  case $1 in
    1) printf '%s\n' 'set $p = &server.db[0].watched_keys->ht_used[0]' "$watch" reverse-continue ;;
    1d) printf '%s\n' 'set $p = &de->key' "$watch" reverse-continue reverse-continue ;; # the first step comes to the crash again
    2) printf '%s\n' 'set $p = &lctx.lua->top' "$watch" reverse-continue ;;
    3) printf '%s\n' 'set $p = &db.config->listeners[0].client_count' "$watch if *\$p < 0" run continue ;;
    4) printf '%s\n' 'set $p = &server.dirty' "$watch if *\$p > 1000000" run continue ;;
    5) printf '%s\n' 'set $p = &server.maxidletime' "$watch" reverse-continue ;;
    6) printf '%s\n' 'set $p = (unsigned *)((char *)&int_db - 0x258)' "$watch if *\$p == -7" run continue ;;
  esac; }
here=$(dirname "$0"); export HOST=$(vx machine get $MACHINE --json | grep -oE '10\.64\.[0-9.]+' | head -1)
for bug in ${*:-1 1d 2 3 4 5 6}; do
  echo "== bug $bug with rr"
  vx machine exec $MACHINE -- sh -c "echo 1 > /proc/sys/kernel/perf_event_paranoid; pkill whodunit; pkill -9 rr; pkill redis-server; pkill mosquitto; sleep .5; rm -rf /root/traces
    export _RR_TRACE_DIR=/root/traces; setsid rr record $(server $bug) > /root/rr.log 2>&1 < /dev/null & sleep 2.5"
  python3 $here/traffic.py $bug 20
  { printf '%s\n' 'set confirm off' 'set pagination off' 'set debuginfod enabled off' continue; steps $bug; echo 'bt 8'; } |
    vx machine exec --input $MACHINE -- sh -c 'pkill -9 redis-server; pkill -9 mosquitto; sleep 1; du -sm /root/traces | cut -f1 | sed "s/$/ MB of trace/"; cat > /root/rr.gdb; cd /root
    s=$(date +%s%N); _RR_TRACE_DIR=/root/traces timeout 300 rr replay < rr.gdb > rr.out 2>&1; echo "rr answered in $(( ($(date +%s%N)-s)/1000000 )) ms"; grep -vi "warning\|dwz" rr.out | tail -22'
done
