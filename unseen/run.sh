#!/bin/bash
# Runs on the virtax worker, next to whodunit and vx: MACHINE=mch_... bash run.sh [ID...]. For each case of list.json it
# records the server for 24 s, sets the mistake off in the middle, and asks once. With "check" as the first word it runs
# the server without whodunit instead, and has gdb print the question, to see that the mistake shows and the question is one.
# CASES=../fresh takes the list and the traffic of that directory.
here=${CASES:-$(dirname "$0")}; [ "$1" = check ] && { check=yes; shift; }
of() { jq -r ".[] | select(.id == $1) | .$2" $here/list.json; }
in_() { vx machine exec $MACHINE -- "$@"; }
for id in ${*:-7 8 10 11 12 14}; do
  in_ sh -c 'pkill whodunit; pkill redis-server; pkill valkey-server; pkill mosquitto; pkill memcached; pkill beanstalkd; sleep .5; true'
  whodunit forget 2>/dev/null
  echo "== case $id: $(of $id server), seed $(of $id seed)"
  set -- $(of $id command); server=/root/unseen/$1; shift; [ "${!#}" = --save ] && set -- "$@" '' # no snapshots: that would start another process
  [ -n "$2" ] && [ "$2" = mosquitto.conf ] && set -- -c /root/unseen/mosquitto.conf
  if [ -n "$check" ]; then
    in_ sh -c 'setsid "$@" > /root/unseen/said 2>&1 < /dev/null & sleep 1' sh $server "$@"
    HOST=$(vx machine get $MACHINE --json | grep -oE '10\.64\.[0-9.]+' | head -1) python3 $here/traffic.py $id 6 > seen & sleep 8; cat seen
    in_ gdb -p "$(in_ pgrep -nx "$(basename $server)")" -batch -ex 'set debuginfod enabled off' -ex "print $(of $id question)" -ex "print &($(of $id question))" 2>&1 | grep -E '^\$|rror|No symbol|annot'
    wait; continue
  fi
  : > said; whodunit record -machine $MACHINE ${EVERY:+-every $EVERY} -for 24s -- $server "$@" > said 2>&1 & recorder=$!
  until grep -q ^recording said || ! kill -0 $recorder 2>/dev/null; do sleep .2; done
  python3 $here/traffic.py $id 20 > seen & wait $recorder; cat seen said
  echo "\$ whodunit ask '$(of $id question)'"; whodunit ask "$(of $id question)" 2>&1; wait
done
