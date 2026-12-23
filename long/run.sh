#!/bin/bash
# Ten minutes at 20,000 requests a second, with a wrong setting made after 95 s, and the question asked when the load is over.
# Runs on the virtax worker, next to whodunit, vx and load (CGO_ENABLED=0 go build ./examples/load), on a machine with what
# bugs/build.sh builds: MACHINE=mch_... bash run.sh [SEED]. SECS, AT, RATE and EVERY change the plan. Start with a new machine each
# time: the points of ten minutes keep about 40 GiB of the pool until the machine is gone.
SECS=${SECS:-600} AT=${AT:-95} RATE=${RATE:-20000} EVERY=${EVERY:-1s}
vx machine exec $MACHINE -- sh -c 'pkill whodunit; pkill redis-server; sleep .5; true'; whodunit forget 2>/dev/null; rm -rf recording
echo "whodunit $(sha256sum "$(which whodunit)" | cut -c1-12), seed ${1:-5}, $SECS s, set off after $AT s; $(date -u +%T)"
whodunit record -machine $MACHINE -every $EVERY -for $((SECS + 4))s -log 14 -- /root/bugs/redis-4.0.10/src/redis-server --bind 0.0.0.0 --protected-mode no --save "" --appendonly no > said 2>&1 &
until grep -q ^recording said || ! kill -0 $! 2>/dev/null; do sleep .2; done
(sleep $AT; echo "set off at $(date -u +%T.%3N): CONFIG SET timeout 4294967297, CONFIG GET timeout"; exec 3<>/dev/tcp/10.9.0.2/6379
 printf 'CONFIG SET timeout 4294967297\r\nCONFIG GET timeout\r\n' >&3; for i in 1 2 3 4 5 6; do read -r -t 2 line <&3; echo "${line%?}"; done) &
load ${1:-5} $SECS $RATE; echo "the load ended at $(date -u +%T.%3N)"; wait; cat said
echo "$(du -sm recording | cut -f1) MB of recording; $(vx cluster totals | grep Pool | sed 's/^ *//')"
echo "\$ whodunit ask server.maxidletime"; whodunit ask server.maxidletime 2>&1; date -u +%T
