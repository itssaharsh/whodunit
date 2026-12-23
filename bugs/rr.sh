#!/bin/bash
# The same bugs, servers and traffic with rr: MACHINE=mch_... bash rr.sh [BUG...]. rr records the server in the same machine,
# without whodunit; then its debugger goes to the end, watches the same place and runs backwards to the write asked for.
R=/root/bugs; REDIS="src/redis-server --bind 0.0.0.0 --protected-mode no --port 6379 --save"
server() { case $1 in
  1|1d) echo "$R/redis-7.0.8/$REDIS ''" ;; 2) echo "$R/redis-7.0-rc2/$REDIS ''" ;; 4) echo "$R/redis-6.0.9/$REDIS ''" ;; 5) echo "$R/redis-4.0.10/$REDIS ''" ;;
  3) echo "$R/mosquitto-2.0.11/src/mosquitto -c $R/mosquitto.conf" ;; 6) echo "$R/mosquitto-1.5.3/src/mosquitto -c $R/mosquitto.conf" ;; esac; }
place() { case $1 in # what to watch, and what must have been so before the write (6: by its address, which the debugger does not find by the name)
  1) echo 'set $p = &server.db[0].watched_keys->ht_used[0]|1' ;; 1d) echo 'set $p = &de->key|1' ;; 2) echo 'set $p = &lctx.lua->top|1' ;;
  3) echo 'set $p = &db.config->listeners[0].client_count|*$p >= 0' ;; 4) echo 'set $p = &server.dirty|*$p <= 1000000' ;; 5) echo 'set $p = &server.maxidletime|1' ;;
  6) echo 'set $p = (unsigned *)((char *)&int_db - 0x258)|*$p != -7' ;; esac; }
here=$(dirname "$0"); export HOST=$(vx machine get $MACHINE --json | grep -oE '10\.64\.[0-9.]+' | head -1)
for bug in ${*:-1 1d 2 3 4 5 6}; do
  echo "== bug $bug with rr"
  vx machine exec $MACHINE -- sh -c "echo 1 > /proc/sys/kernel/perf_event_paranoid; pkill whodunit; pkill redis-server; pkill mosquitto; sleep .5; rm -rf /root/traces
    export _RR_TRACE_DIR=/root/traces; setsid rr record $(server $bug) > /root/rr.log 2>&1 < /dev/null & sleep 2.5"
  python3 $here/traffic.py $bug 20
  IFS='|' read -r p before <<< "$(place $bug)"
  printf '%s\n' 'set confirm off' 'set pagination off' 'set debuginfod enabled off' continue "$p" "watch -l *\$p if $before" reverse-continue 'bt 8' |
    vx machine exec --input $MACHINE -- sh -c 'pkill -9 redis-server; pkill -9 mosquitto; sleep 1; du -sm /root/traces | cut -f1 | sed "s/$/ MB of trace/"; cat > /root/rr.gdb; cd /root
    s=$(date +%s%N); _RR_TRACE_DIR=/root/traces timeout 300 rr replay < rr.gdb > rr.out 2>&1; echo "rr answered in $(( ($(date +%s%N)-s)/1000000 )) ms"; grep -vi "warning\|dwz" rr.out | tail -22'
done
