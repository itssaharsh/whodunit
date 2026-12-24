#!/bin/bash
# Kills, cuts and spoils whodunit in every way we could think of, and shows what is left. Runs on the virtax worker, next
# to whodunit and vx: MACHINE=mch_... bash run.sh [TEST...]. The machine needs gdb, gcc and what bugs/build.sh builds. It stops
# servers in the machine, removes whodunit's copies of it, and with "gone" the machine itself. "packets" and "outside" need sudo.
cd "$(mktemp -d)" || exit; here=$OLDPWD/$(dirname "$0"); [ "${0:0:1}" = / ] && here=$(dirname "$0")
load=$here/../examples; [ -f $load/redis_load.py ] || load=$here
D=/root/bugs/redis-7.0.8/src # built by bugs/build.sh, with what gdb needs
R="$D/redis-cli -s /tmp/r.sock"; Q=server.maxmemory_samples # who set it? CONFIG SET does, some seconds into each recording
in_() { vx machine exec $MACHINE -- "$@"; }
off() { in_ sh -c 'pkill whodunit; pkill redis-server; pkill victim; pkill races; pkill memcached; sleep .3; true'; [ -d recording ] && whodunit forget; rm -rf recording; }
record() { local for=$1; shift; : > said; whodunit record -machine $MACHINE -for $for "$@" >> said 2>&1 & recorder=$!; until grep -q ^recording said || ! kill -0 $recorder 2>/dev/null; do sleep .1; done; }
say() { timeout 3 bash -c 'exec 3<>/dev/tcp/10.9.0.2/6379; printf "%s\r\n" "$0" >&3; head -1 <&3' "$1" 2>&1 | tr -d '\r'; }
redis() { local for=$1; shift; (sleep 5; say 'CONFIG SET maxmemory-samples 7') > /dev/null & record $for "$@" -- $D/redis-server --bind 0.0.0.0 --protected-mode no --save "" --appendonly no --enable-debug-command yes --unixsocket /tmp/r.sock; }
clients() { for seed in 11 12 13 14; do python3 $load/redis_load.py $seed $1 1200 > c$seed 2>&1 & done; }
alive() { [ "$(timeout 5 vx machine exec $MACHINE -- sh -c "for i in 1 2 3; do $R incr alive; sleep .1; done" 2>/dev/null | tr -d '(integer)\r ' | wc -w)" = 3 ] && echo answers || echo "DOES NOT ANSWER"; }
forks() { vx machine list --json | jq -r '.machines[]|select(.name=="whodunit-fork")|.id'; }
sweep() { for f in $(forks); do vx machine stop $f --force --wait > /dev/null 2>&1; vx machine remove $f --disks boot > /dev/null 2>&1; done; }
short() { grep -E 'was set to|not proven|^whodunit|windows the same|checked:' | cut -c1-260; }
random() { python3 -c "import random; print(round(random.uniform($1, $2), 2))"; }

recorder() { # kill -9 of "whodunit record" while it records
  for i in 1 2 3 4 5; do off; redis 60s; clients 30; sleep $(random 5 9); kill -9 $recorder; echo "$i: killed; at once the server $(alive); points and log parts: $(vx point list --json | jq '[.points[]|select(.name=="whodunit")]|length') $(ls recording/log-* | wc -l)"
    in_ $D/redis-benchmark -s /tmp/r.sock -t set -n 200000 -q | tr '\r' '\n' | tail -2 | grep SET; echo "   after that the server $(alive); from outside: $(say PING | tail -1)"; wait 2>/dev/null
    whodunit prove | short | sed 's/^/   /'; whodunit ask "$Q" 2>&1 | short | sed 's/^/   /'; done; }

agent() { # kill -9 of the agent in the machine, at any moment
  for i in 1 2 3 4 5; do off; redis 20s; clients 15; sleep $(random 5 9); in_ pkill -9 -x whodunit; echo "$i: killed; the server $(alive)"; sleep 3; echo "   3 s later the server $(alive)"; wait $recorder; echo "   record ended with $?"; sed 's/^/   /' said | sort | uniq -c | cut -c1-200; whodunit ask "$Q" 2>&1 | short | sed 's/^/   /'; wait; done; }

frozen() { # the same, in the moment in which the server's threads are frozen for a snapshot
  printf '#include <fcntl.h>\n#include <signal.h>\n#include <stdlib.h>\n#include <sys/mman.h>\nint main(int n, char **a) { volatile unsigned *s = mmap(0, 4096, PROT_READ, MAP_SHARED, open("/run/whodunit/shim", O_RDONLY), 0); while (s[1] != 4); return kill(atoi(a[1]), SIGKILL); }\n' > k.c
  vx machine fs write $MACHINE /root/k.c --input k.c; in_ gcc -O1 -o /root/k /root/k.c
  for i in 1 2 3; do off; redis 20s; clients 15; sleep $(random 5 6); timeout 9 vx machine exec $MACHINE -- sh -c '/root/k $(pgrep -nx whodunit)' && echo "$i: killed while frozen, $(grep -c 'no snapshot' said) snapshots missed before; the server $(alive)"; sleep 4; echo "   4 s later the server $(alive); the agent: $(in_ sh -c 'ps -o stat= -p $(pgrep -nx whodunit)')"; wait $recorder; tail -n +2 said | sort | uniq -c | cut -c1-120 | sed 's/^/   /'; wait; done; }

ask() { # ask killed at some moment: is a copy left, and does the next question work?
  off; redis 20s; clients 17; wait
  for how in INT TERM KILL; do for after in 0.7 2 3.5 5 6 7; do sweep; timeout -s $how $after whodunit ask "$Q" > a 2>&1; sleep 1; echo "$how after $after s: $(forks | wc -l) forks left; $(tail -1 a | cut -c1-90)"; done; done
  echo "with a fork left behind:"; whodunit ask "$Q" 2>&1 | short; whodunit forget; echo "after forget: $(forks | wc -l) forks, $(vx disk list --json | jq '[.disks[]|select(.name=="whodunit-fork")]|length') of their disks"; sweep; }

fork() { # the agent, the server or the debugger killed in the nth copy that ask makes
  victim 20s 9; echo "unharmed: $(whodunit ask 'sessions[17].quota' 2>&1 | short | tail -2 | head -1)"
  for victim in whodunit victim gdb; do for n in $(seq 1 11); do : > a; whodunit ask 'sessions[17].quota' > a 2>&1 & p=$!
    seen=; count=0; while kill -0 $p 2>/dev/null; do for f in $(forks); do case $seen in *$f*) ;; *) seen="$seen $f"; count=$((count+1)); [ $count = $n ] && { for j in 1 2 3 4 5 6; do vx machine exec $f -- pkill -9 -x "$victim" && hit=yes; sleep .1; done; } > /dev/null 2>&1; esac; done; done
    echo "$victim in fork $n: $(short < a | tail -2 | head -1)"; done; done; sweep; }

packets() { # packets between recorder and agent lost, doubled, out of order, while recording and while replaying
  shake() { for d in $(ls /sys/class/net | grep ^virtax-x); do tc qdisc show dev $d | grep -q netem || sudo tc qdisc add dev $d root netem $how limit 100000; done 2>/dev/null; }
  back() { sudo iptables -$1 INPUT -i virtax-net0 -p udp --sport 7000 -m statistic --mode random --probability 0.0${how:5:1} -j DROP; }
  for how in 'loss 1%' 'loss 5%' 'duplicate 10%' 'delay 2ms reorder 75%'; do off; redis 60s; shake; case $how in loss*) back A ;; esac; clients 26; sleep 50; failed=$(grep -l Error c1? | wc -l); wait
    echo "== $how: $(grep snapshots\; said); $failed of 4 clients had an error"
    echo "   to the machine: $(tc -s qdisc show | grep -A1 netem | grep -o 'Sent.*pkt (dropped [0-9]*')); from it: $(sudo iptables -vnxL INPUT | grep 'spt:7000' | awk '{print $1}') lost"
    (while :; do shake; sleep .05; done) & shaker=$!
    whodunit prove -windows 12 > p; grep -h 'windows the same' p; grep DIFFERENT p | head -3 | cut -c1-250; whodunit ask "$Q" 2>&1 | short
    kill $shaker; for d in $(ls /sys/class/net | grep ^virtax-x); do sudo tc qdisc del dev $d root 2>/dev/null; done; case $how in loss*) back D ;; esac; done; }

victim() { off; record $1 "${@:3}" -- /root/victim; python3 $load/victim_load.py 31 $((${1%s}-4)) $2 | grep -o '"wrong.*'; wait $recorder; cat said; }

log() { # the log full: its oldest part goes
  for when in 4 21; do victim 30s $when -log 0.005; du -sk recording; whodunit ask 'sessions[17].quota' 2>&1 | grep -E 'covered|was set|older|checked'; done; }

spoiled() { # the log changed by hand in the window in which the bug happened: a line may be named only if the copy ends as the server did
  victim 20s 9; whodunit ask 'sessions[17].quota' > a 2>&1; short < a; window=$(grep -oE 'between [0-9:.]+ and [0-9:.]+' a | cut -c9- | sed 's/ and / /'); cp -r recording clean
  for what in byte byte byte byte byte byte answer answer answer answer swap swap cut; do seed=$((seed+1)); rm -rf recording; cp -r clean recording; echo "$(python3 $here/spoil.py recording $what $seed $window)"; echo "   $(whodunit ask 'sessions[17].quota' 2>&1 | short | tail -2 | head -1)"; done; rm -rf clean; }

races() { # a program that no record of its calls can describe: threads that race without a lock
  vx machine fs write $MACHINE /root/races.c --input $here/races.c; in_ gcc -g -O1 -pthread -o /root/races /root/races.c
  for i in 1 2 3 4 5; do off; record 6s -- /root/races; wait $recorder; whodunit prove | grep 'windows the same'; whodunit ask winner 2>&1 | short; done; }

outside() { # what leaves the host while copies run, and what a copy can reach
  off; redis 20s; clients 17; wait; dev=$(ip route show default | grep -oE 'dev [^ ]+' | cut -c5-)
  sudo timeout 25 tcpdump -nqi $dev 'not port 22' > t 2>/dev/null & (whodunit prove | grep 'windows the same') & sleep 6
  for to in $(vx machine get $MACHINE --json | grep -oE '10\.64\.[0-9.]+' | head -1)/7000 1.1.1.1/443; do for try in $(seq 60); do vx machine exec $(forks | tail -1) -- timeout .3 bash -c "echo > /dev/tcp/$to" > e 2>&1; code=$?; case $code in 0|1|124) break ;; esac; done; echo "from a fork to $to: ended with $code, $(tr '\n' ' ' < e | cut -c1-150)"; done; wait
  echo "$(wc -l < t) packets left or came by $dev while the forks ran:"; awk '{print $3, $4, $5}' t | sed 's/\.[0-9]*:*\( \|$\)/\1/g' | sort | uniq -c | sort -rn | head -5; }

worker() { # virtax's worker started again while recording
  off; redis 40s; clients 35; sleep 8; sudo systemctl restart virtax-worker; echo "restarted; the server says $(say PING)"; sleep 5; echo "5 s later $(say PING)"; wait; cat said; grep -c Error c1?; whodunit prove | grep 'windows the same'; whodunit ask "$Q" 2>&1 | short; }

threads() { # servers whose threads share their work without locks: that order is not recorded
  off; record 12s -- /root/bugs/redis-6.0.9/src/redis-server --bind 0.0.0.0 --protected-mode no --save "" --appendonly no --io-threads 2 --io-threads-do-reads yes; clients 10; sleep 5; say 'CONFIG SET maxmemory-samples 7'; wait; whodunit prove | grep 'windows the same'; whodunit ask "$Q" 2>&1 | short
  off; record 24s -- /root/unseen/memcached-1.5.22/memcached -l 0.0.0.0 -p 11211 -U 0 -t 4 -u root; python3 $here/../unseen/traffic.py 12 20; wait; whodunit prove | grep 'windows the same'; whodunit ask stats.rejected_conns 2>&1 | short; }

second() { # a second recording in the machine in which the server of the first one runs on: with the agent still beside it, and without
  redis 8s; clients 6; wait; mv recording first; echo "the first recording has ended; its server $(alive)"
  record 6s -- /root/victim; wait $recorder; sed 's/^/   /' said; echo "asked for a second recording while the first agent runs: the first server $(alive)"
  in_ pkill -9 -x whodunit; sleep 3; echo "the first agent killed: the first server $(alive)"
  record 20s -- /root/victim; python3 $load/victim_load.py 31 16 9 | grep -o '"wrong.*'; wait $recorder; sed 's/^/   /' said; echo "a second recording made: the first server $(alive)"
  whodunit ask 'sessions[17].quota' 2>&1 | short; whodunit forget -dir first; }

gone() { # the recorded machine removed before anybody asks
  victim 20s 9; vx machine stop $MACHINE --force --wait > /dev/null 2>&1; vx machine remove $MACHINE --disks boot; vx machine list | grep -c $MACHINE; whodunit ask 'sessions[17].quota' 2>&1 | short; whodunit forget; }

vx machine fs write $MACHINE /root/victim.c --input $load/victim.c; in_ sh -c "$(grep -o 'gcc .* victim.c' $load/victim.c | sed 's|victim|/root/victim|g')"
for test in ${*:-recorder agent frozen ask fork packets log spoiled races threads outside worker second gone}; do echo "=== $test $(date -u +%T)"; $test; done
sweep; [ -d recording ] && whodunit forget; echo "=== end $(date -u +%T)"
