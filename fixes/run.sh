#!/bin/bash
# Runs on the virtax worker, next to whodunit and vx: MACHINE=mch_... bash run.sh [ID...]. Records each of the ten old servers as
# unseen/run.sh does, with the same traffic, and asks twice with -try: with the build that has the public fix, then with the old
# build given as if it had one. With "check" as the first word it runs the server that has the fix, without whodunit, to see that
# the mistake does not show.
top=$(cd "$(dirname "$0")/.." && pwd); [ "$1" = check ] && { check=yes; shift; }
of() { jq -r ".[] | select(.id == $1) | .$2" $here/list.json; }
in_() { vx machine exec $MACHINE -- "$@"; }
for id in ${*:-7 8 10 11 12 14 15 16 17 18}; do
  [ $id -lt 15 ] && here=$top/unseen || here=$top/fresh
  in_ sh -c 'pkill whodunit; pkill redis-server; pkill valkey-server; pkill mosquitto; pkill memcached; pkill beanstalkd; sleep .5; true'
  whodunit forget 2>/dev/null; rm -rf recording
  echo "== case $id: $(of $id server), seed $(of $id seed)"
  set -- $(of $id command); old=/root/unseen/$1; fixed=/root/unseen/${1%%/*}-fixed/${1#*/}; shift; [ "${!#}" = --save ] && set -- "$@" '' # no snapshots: that would start another process
  [ "$2" = mosquitto.conf ] && set -- -c /root/unseen/mosquitto.conf
  question=$(of $id question)
  if [ -n "$check" ]; then
    in_ sh -c 'setsid "$@" > /root/unseen/said 2>&1 < /dev/null & sleep 1' sh $fixed "$@"
    HOST=$(vx machine get $MACHINE --json | grep -oE '10\.64\.[0-9.]+' | head -1) python3 $here/traffic.py $id 6 > seen & sleep 8; cat seen
    in_ gdb -p "$(in_ pgrep -nx "$(basename $fixed)")" -batch -ex 'set debuginfod enabled off' -ex "print $question" 2>&1 | grep -E '^\$|rror|No symbol|annot'
    wait; continue
  fi
  : > said; whodunit record -machine $MACHINE -for 24s -- $old "$@" > said 2>&1 & recorder=$!
  until grep -q ^recording said || ! kill -0 $recorder 2>/dev/null; do sleep .2; done
  python3 $here/traffic.py $id 20 > seen & wait $recorder; cat seen said
  # The time in case 16 is another one in each copy, by some milliseconds, so there the question is whether it is too late: more than 7 seconds after the client began to wait for 5.
  [ $id = 16 ] && question="$question > $(($(date -d "$(grep -oP '^set off at \K\S+' seen)" +%s) + 7))000"
  rm -f with-the-fix without-it; vx machine fs read $MACHINE $fixed --output with-the-fix > /dev/null; vx machine fs read $MACHINE $old --output without-it > /dev/null
  for build in with-the-fix without-it; do echo "\$ whodunit ask -try ./$build '$question'"; whodunit ask -try ./$build "$question" 2>&1; done; wait
done
