#!/bin/bash
# Runs on the virtax worker, next to whodunit and vx: MACHINE=mch_... bash run.sh [BUG...]. For each of the old bugs in the
# README it records the server for 24 s, sets the bug off in the middle, and asks. In 1 and 6 the value is as before by the
# end, so the question is about the moment the trouble was seen. Bug 1 kills the server only
# when two watched keys share a slot of the table, which is chance; in 1d new clients do it with other keys until the server is gone, and the question is who spoiled the
# pointer it died of.
R=/root/bugs; REDIS="src/redis-server --bind 0.0.0.0 --protected-mode no --port 6379 --save"
server() { case $1 in
  1|1d) echo "$R/redis-7.0.8/$REDIS" ;; 2) echo "$R/redis-7.0-rc2/$REDIS" ;; 4) echo "$R/redis-6.0.9/$REDIS" ;; 5) echo "$R/redis-4.0.10/$REDIS" ;;
  3) echo "$R/mosquitto-2.0.11/src/mosquitto -c $R/mosquitto.conf" ;; 6) echo "$R/mosquitto-1.5.3/src/mosquitto -c $R/mosquitto.conf" ;; esac; }
question() { case $1 in
  1) echo 'server.db[0].watched_keys->ht_used[0]' ;; 1d) echo 'de->key' ;; 2) echo 'lctx.lua->top' ;; 3) echo 'db.config->listeners[0].client_count < 0' ;;
  4) echo 'server.dirty > 1000000' ;; 5) echo 'server.maxidletime' ;;
  6) echo "sys_tree__update_clients::disconnected_count == $(grep -oP "clients/disconnected': '\K[-0-9]+" seen)" ;; esac; } # mostly -7
here=$(dirname "$0")
bugs=${*:-1 2 3 4 5 6}
for bug in $bugs; do
  vx machine exec $MACHINE -- sh -c 'pkill whodunit; pkill redis-server; pkill mosquitto; sleep .5; true'
  whodunit forget 2>/dev/null; rm -rf recording
  echo "== bug $bug: $(server $bug)"
  set -- $(server $bug); [ "${!#}" = --save ] && set -- "$@" '' # no snapshots: that would start another process
  : > said; whodunit record -machine $MACHINE -for 24s -- "$@" > said & recorder=$!
  until grep -q ^recording said || ! kill -0 $recorder; do sleep .2; done
  python3 $here/traffic.py $bug 20 | tee seen; wait $recorder; cat said
  at=; case $bug in 1|6) grep -q 'server is gone' seen || at="-at $(grep -o 'seen at [0-9:.]*' seen | cut -c9-)" ;; esac
  echo "\$ whodunit ask $at '$(question $bug)'"; whodunit ask $at "$(question $bug)" 2>&1
done
