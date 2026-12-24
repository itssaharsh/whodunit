#!/bin/bash
# make demo: records the small server with the planted bug for half a minute, asks who wrote the wrong number and whether a fix helps,
# asks again after one byte of the recording was changed, and removes what it made. Needs virtax with vx, jq and python3. Takes about two
# minutes, and longer the first time, when virtax gets Debian.
set -e -o pipefail
here=$(cd "$(dirname "$0")" && pwd); PATH=$here/..:$PATH
getcap "$here/../whodunit" | grep -q cap_net_admin || sudo setcap cap_net_admin+ep "$here/../whodunit"
cd "$(mktemp -d)"
echo "making a machine; its messages are in $PWD/machine.log"
machine=$(machine.sh gcc libc6-dev 2> machine.log) || { tail machine.log; exit 1; }
network=$(vx machine get $machine --json | grep -om1 'net_[a-z0-9]*')
trap 'set +e; whodunit forget; vx machine stop $machine --force --wait > /dev/null; vx machine remove $machine --disks boot; vx network remove $network' EXIT
sed 's/strcpy(sessions\[id\].name, name)/snprintf(sessions[id].name, sizeof sessions[id].name, "%s", name)/' "$here/victim.c" > victim-fixed.c
for name in "$here/victim" victim-fixed; do
  vx machine fs write $machine "/root/$(basename $name).c" --input "$name.c"
  vx machine exec $machine -- gcc -g -O1 -fno-stack-protector -D_FORTIFY_SOURCE=0 -o "/root/$(basename $name)" "/root/$(basename $name).c"
done
vx machine fs read $machine /root/victim-fixed --output victim-fixed
whodunit record -machine $machine -for 30s -- /root/victim > said 2>&1 &
until grep -q ^recording said; do kill -0 $! 2> /dev/null || { cat said; exit 1; }; sleep .2; done
echo "eight clients for 26 seconds; every session has a quota of 100, and one request will spoil that of session 17"
python3 "$here/victim_load.py" 7 26 9
wait $!; cat said
echo "victim-fixed is the same server with one line changed: it copies no more of a name than there is room for"
echo "$ whodunit ask -without -try ./victim-fixed 'sessions[17].quota'"
whodunit ask -without -try ./victim-fixed 'sessions[17].quota'

echo; echo "now we change one byte of the recording: the last letter of the name that was too long, which the server wrote into the quota"
python3 "$here/../failures/spoil.py" recording byte 0 00:00:00.000 23:59:59.999 xAB
echo "$ whodunit ask 'sessions[17].quota'"
whodunit ask 'sessions[17].quota' > changed 2>&1 || true; cat changed
grep -q 'not proven' changed && echo "the replay does not end as the real server did, so whodunit names no line"
