#!/bin/bash
# Ten minutes at 20,000 requests a second, with one wrong request after 95 s, and the question asked when the load is over.
# The mistake is number 4 of docs/history.md: SPOP with a count of a thousand million takes three words out of a set, and Redis 6.0.9
# counts a thousand million changes since the last save. 85 lines in 19 files of its source write that number (server.dirty), and the
# load makes them write it about 18,000 times a second, which comes to 11 million in ten minutes.
# Runs on the virtax worker, next to whodunit, vx and load (CGO_ENABLED=0 go build ./examples/load), on a machine with what
# bugs/build.sh builds: MACHINE=mch_... bash run.sh [SEED]. SECS, AT, RATE and EVERY change the plan. Start with a new machine each
# time: the snapshots of ten minutes keep about 44 GiB of the pool until the machine is gone. TRY=FILE also tries a build that has the fix;
# OLD=FILE asks an older whodunit the same about the same recording, after the new one.
SECS=${SECS:-600} AT=${AT:-95} RATE=${RATE:-20000} EVERY=${EVERY:-1s}
vx machine exec $MACHINE -- sh -c 'pkill whodunit; pkill redis-server; sleep .5; true'; whodunit forget 2>/dev/null
echo "whodunit $(sha256sum "$(which whodunit)" | cut -c1-12), seed ${1:-5}, $SECS s, set off after $AT s; $(date -u +%T)"
cached() { fincore -nbo res,size recording/log-* | awk '{r += $1; s += $2} END {printf "%.1f of the %.1f GB of the log are in the memory of this machine\n", r / 1e9, s / 1e9}'; }
used() { vx cluster pool --json | jq '.volumes[0].used / 1073741824 * 10 | round / 10'; }; before=$(used)
whodunit record -machine $MACHINE -every $EVERY -for $((SECS + 4))s -log 14 -- /root/bugs/redis-6.0.9/src/redis-server --bind 0.0.0.0 --protected-mode no --save "" --appendonly no > said 2>&1 &
until grep -q ^recording said || ! kill -0 $! 2>/dev/null; do sleep .2; done
(sleep $AT; exec 3<>/dev/tcp/10.9.0.2/6379; say() { printf "$1\r\n" >&3; for i in $(seq $2); do read -r -t 2 line <&3; echo "$1: ${line%?}"; done; }
 say 'SADD colours red green blue' 1; echo "set off at $(date -u +%T.%3N) from port $(ss -Htnp state established dst 10.9.0.2:6379 | grep "pid=$BASHPID," | grep -oE '10.9.0.1:[0-9]+')"; say 'SPOP colours 1000000000' 7) &
load ${1:-5} $SECS $RATE; echo "the load ended at $(date -u +%T.%3N)"; wait; cat said
echo "$(du -sm recording | cut -f1) MB of recording; virtax's pool: $before GiB used before, $(used) GiB now"
cached; echo "\$ whodunit ask -without ${TRY:+-try $TRY }'server.dirty > 1000000000'"; whodunit ask -without ${TRY:+-try "$TRY"} 'server.dirty > 1000000000' 2>&1; date -u +%T
[ -z "$OLD" ] || { cached; echo "== asked again, of whodunit $(sha256sum "$OLD" | cut -c1-12)"; "$OLD" ask -without 'server.dirty > 1000000000' 2>&1; cached; date -u +%T; }
