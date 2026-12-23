# whodunit

Ask a server that is running who changed a value a minute ago, and get the line of code that did it.

```
$ whodunit record -machine mch_... -- /root/bugs/mosquitto-2.0.11/src/mosquitto -c /root/bugs/mosquitto.conf
$ whodunit ask 'db.config->listeners[0].client_count < 0'
db.config->listeners[0].client_count is -205 (4 bytes at 0x5602762578d4) at the last point, 15:55:11.121
db.config->listeners[0].client_count < 0 was true from some moment between 15:54:48.106 and 15:54:49.105 on (6 forks, 3.3 s)
replay 1: net__socket_close at ../lib/net_mosq.c:252; 396 packets, 11 new connections, 0 forced, replies 44 of 44 bytes the same, 0.1 s; 0.1 MB of memory, 0 words differ
...
db.config->listeners[0].client_count was set to -1 by net__socket_close at ../lib/net_mosq.c:252
    #0  net__socket_close (mosq=mosq@entry=0x560276262080) at ../lib/net_mosq.c:252
    #1  0x000056024ba610e3 in context__disconnect (context=context@entry=0x560276262080) at context.c:215
...
checked: 3 of 3 replays ended as the real machine did: the same replies and the same writable memory, word for word; 7.1 s in all
```

This is a real bug in a released server. Mosquitto 2.0.11 counts off each client that leaves twice, so with 4 clients
connected it believes it has minus 205. whodunit names line 252 of `net_mosq.c`.
[The public fix](https://github.com/eclipse-mosquitto/mosquitto/commit/79542158f4) adds one line, directly below it.

It is built on [virtax](https://virtax.dev), which can take a point (memory and disk) of a running machine and start
more machines from it.

## How it works

1. `record` runs the server under a small agent inside a virtax machine. Every packet goes through the agent, which
   numbers it. Each second whodunit shuts the agent's gate, takes a point and opens the gate again.
2. A small library, loaded into the server with `LD_PRELOAD`, writes down each answer the server gets from outside its
   own memory: the time, which connections are ready, how many bytes a read gave, random numbers, and which thread got a
   mutex first.
3. `ask` looks up the variable in a fork of the last point, never in the live server, and bisects over the points with
   more forks to find the second in which it changed. The question can be a variable ("who gave it the value it has?") or
   a condition such as `server.dirty > 1000000` ("who made this true?"), and `-at 14:43:31` asks about a moment.
4. It forks the point before that second, puts a hardware watchpoint on the variable, and gives the fork the recorded
   packets and the recorded answers again, in the same order.
5. The next real point is the answer sheet. A line is named only when three replays agree, every reply byte matches the
   recording, and **the server's writable memory ends the same as in the next real point, word for word**. Otherwise the
   answer is "not proven".

**A server that dies.** The library holds the failing thread where it failed until whodunit has taken a last point; then
the signal goes on to the server's own handler. `ask` says in which function it died, and a name in the question means
what it means there: `whodunit ask 'de->key'` tells who spoiled the pointer that crashed it.

## Six old bugs in released servers

We wrote the list down before we ran any of them: the bug, the version, the public fix, the function that counts as the
right answer, and the question. **Pass** means that the function in whodunit's answer is one the public fix changed.
**Writer only** means that whodunit named the place where the value was written, but the fix is somewhere else. That is not
a pass. All six servers are built from the release sources with `-g -O2` (Redis with the C library's allocator, not its
own; Mosquitto without TLS). Other clients read and write all the time, and the bug is set off once, or in 3 all the time.

| | the bug | whodunit's answer | the public fix changed | result | whodunit | rr |
|---|---|---|---|---|---|---|
| 1 | Redis 7.0.8: `FLUSHALL` frees entries of the table of watched keys while it walks through it | `dictGenericDelete at dict.c:428`; the fixed function is the fourth line of the call chain, `multi.c:443` | `touchAllWatchedKeysInDb` ([11854](https://github.com/redis/redis/pull/11854)) | writer only | 5.9 s | 24.7 s |
| 2 | Redis 7.0-rc2: a refused script leaves two values on Lua's stack each time | `lua_getfield at lapi.c:552`; the fixed function is the next line, `eval.c:482` | `evalGenericCommand` ([10519](https://github.com/redis/redis/pull/10519)) | writer only | 8.9 s | 24.9 s |
| 3 | Mosquitto 2.0.11: each client that leaves is counted off twice | `net__socket_close at net_mosq.c:252` | `net__socket_close` ([79542158](https://github.com/eclipse-mosquitto/mosquitto/commit/79542158f4)) | **pass** | 7.1 s | 6.3 s |
| 4 | Redis 6.0.9: `SPOP key 1000000` on a set of three counts as a million changes | `spopWithCountCommand at t_set.c:432` | `spopWithCountCommand` ([8140](https://github.com/redis/redis/pull/8140)) | **pass** | 9.3 s | 19.8 s |
| 5 | Redis 4.0.10: `CONFIG SET timeout 4294967297` is answered OK, and the timeout is 1 second | `configSetCommand at config.c:1059` | `configSetCommand` ([5020](https://github.com/redis/redis/pull/5020)) | **pass** | 8.5 s | 26.5 s |
| 6 | Mosquitto 1.5.3: publishes that -7 clients are disconnected | `sys_tree__update_clients at sys_tree.c:84` | `sys_tree__update_clients` ([9f7577aa](https://github.com/eclipse-mosquitto/mosquitto/commit/9f7577aab6)) | **pass** | 8.0 s | 10.2 s |

So four passes and two writers. In 1 and 2 the bug is not at the write, and whodunit cannot know that; what it gives there
is the call chain. All answers are 3 of 3 replays with 0 words different.

**It took several tries, and these are all of them.** The tool was never changed for one bug; each gap was closed for any
server, and the measurements below were made again afterwards.

| try | 1 | 2 | 3 | 4 | 5 | 6 |
|---|---|---|---|---|---|---|
| first, plain questions | not named | writer only | pass | not proven | pass | not named |
| second, conditions in 3, 4 and 6 | not named | not proven | not proven | pass | pass | not named |
| third, `-at` in 1 and 6 | writer only | writer only | pass | pass | pass | not named, then pass |
| fourth, on a new machine | writer only | writer only | pass | pass | pass | pass |
| fifth, this README's steps from an empty clone | writer only | writer only | not named | pass | pass | pass |
| sixth, the same again | writer only | writer only | not named | pass | pass | pass |
| last, the final code on a new machine | writer only | writer only | pass | pass | pass | pass |

Why they failed: the server crashed and left no point after the bug (1, first); a fork had another host name, which Redis
reads (4); a thread was held one call away from where a fork stops (2); replays had to agree on something that need not be
the same (3); gdb does not know names in a function that the compiler put into another (6, first); the value was right
again by the end (1 and 6, second); we asked for less than zero of a number without a sign (6, third); and the recording
began too late, so the count was below zero at its first point (3, fifth and sixth: first because virtax copies all the
memory in use for a machine's first point, then because the first kept point came a second after the start). In the first
try our own traffic script also failed to set off bug 4.

**When bug 1 kills the server.** It does so only when both watched keys share a slot of the table. This question was not on
the list; we added it when whodunit had learned to keep a dying server's last moment. Seven attempts of ours to make it
crash failed before one did; the first of them showed that a server started through `env` did not start, which it does now.

```
$ whodunit ask 'de->key'
the server died of SIGSEGV in touchAllWatchedKeysInDb at multi.c:415
...
de->key was set to 94285034578159 by zfree at zmalloc.c:315
    #0  0x00007fce8df82f49 in free () from target:/lib/x86_64-linux-gnu/libc.so.6
    #1  0x000055c528bc7aff in zfree (ptr=<optimized out>) at zmalloc.c:315
...
    #5  0x000055c528c1866c in unwatchAllKeys (c=0x55c52dae8530) at multi.c:330
    #6  0x000055c528c18d70 in touchAllWatchedKeysInDb (emptied=0x55c52da5a6f0, replaced_with=replaced_with@entry=0x0) at multi.c:443
...
```

It died in the function that the fix changed, of a pointer that the same function had freed. It took 8.1 s (rr: 7.6 s).

`bugs/` has the scripts: `build.sh` builds the servers in the machine, `run.sh` records and asks, `rr.sh` does the
same with rr.

## What the comparison leaves out

The rule: a place is left out only for a reason known before anything is compared, never because it differs. Every run
prints this list with the number of bytes, and how many words differed there.

| left out | why |
|---|---|
| stack below the end of each thread's stack, where that is so in both machines | leftovers of calls that are over; no program may read them |
| 32 bytes per thread (rseq) | the kernel writes there which processor the thread runs on |
| the buffer of a call that had not come back at the point, if the kernel had filled it already | the data belongs after the point |
| the stacks, the file and the data of whodunit's own library | they hold the answers it writes down, not the server's memory |

Not looked at: read-only memory, processor registers, the disk, the kernel's own memory, and other processes than the
one whodunit started.

## Measured on 23 December

One m8i.xlarge on AWS, virtax 0.1.19, a guest with 2 processors and 1 GiB. Redis 8.0.2, four clients at once, 4,800
requests a second together, with connections that come and go. A window is the time between two points.

| | windows whose memory and replies end the same |
|---|---|
| unchanged, a point every second for 60 s | 59 of 59 |
| keys that expire (3,918 did during the run) | 28 of 28 |
| 150 s, so three chapters (see below) | 32 of 32, two of them about a minute long with 315,221 and 300,489 packets |
| control: one byte of one request changed in each window | 1 of 58, rightly (see below) |

In 54 of the 57 control windows that were caught, only the memory showed the change: every reply byte was the same. In the
other 3 one byte of a reply differed. We traced the one that still matches: the changed `SET` is followed, before the window ends, by another `SET` of the same key, so the
changed value is gone and "the same" is the right answer. That was also so in one of the 57 that were caught. (The 59th
window had no request to change.) The rows for expiring keys and chapters, and the speeds below, are from just before the
last change, which only moved the first point to the start.

**The planted bug** (`examples/victim.c`, about 1,000 requests a second): right line and right request in 3 of 3
recordings, 7.6 to 8.1 s each, with 0 words different in all 9 replays.

**What it costs**, redis-benchmark flat out with 50 connections, median of 3 runs of 200,000 requests:

| in the same kind of guest | SET/s | GET/s | longest wait |
|---|---|---|---|
| plain | 130,804 | 143,575 | 7 ms |
| whodunit, no points | 75,672 | 77,670 | 7 ms |
| whodunit, a point every 5 s (runs of 1,000,000 requests, so that points fall into each) | 66,747 | 65,219 | 680 ms |
| whodunit, a point every second | 40,177 | 31,949 | 127 ms |
| measured in the morning, when plain was 106,157 and 118,694: | | | |
| AddressSanitizer build | 69,469 | 82,679 | 11 ms |
| rr 5.10.0 | 1,408 | 1,408 | 155 ms |

At 4,800 requests a second the server heard nothing for 69 to 100 ms at a point (median of each run), 309 ms at worst.

**Where the others are better.** rr runs in the same guest and names the same line for all six old bugs and the planted one.
On those recordings of about 24 s it needed 6 to 27 s, whodunit 6 to 9; for the planted bug, 40 s long, 46 s against about
8. Where our question is a condition, rr was quick only when told to run forwards to it (6 s in bug 3; backwards it took
282 s). At 500 to 1,000 requests a second rr keeps up without a pause (longest wait 5 ms, where each of whodunit's points
costs 40 to 100 ms), its traces were 5 to 13 MB, and it replays every instruction, where whodunit replays what the server
is told and checks how it ends. Its low top speed is partly this machine: on the box itself, one level of virtualization
less, it did about 6,000/s against 180,000/s plain. We have not tried it on bare metal. AddressSanitizer did not report
the planted overflow, which stays inside one struct; `-D_FORTIFY_SOURCE=3` stops the program at it.

## It must not hurt the server it watches

- **Storage.** A full virtax pool makes every disk wait, the recorded server's too. whodunit stops taking points while
  there is still room for two, says `NO MORE POINTS`, and the server runs on. We filled a pool up to that mark on
  purpose, and in a second run the worker's own disk: both times points stopped and the server kept answering, flat out,
  with no wait over 240 ms (measured before the last changes, which are not in that part).
- **The log.** `-log` limits it (4 GB unless you say otherwise). The oldest part goes first, with its point, and `ask`
  says which time is still covered.
- **The first point** copies all the memory in use, which can take seconds. It is taken, and thrown away, before `record`
  says that the server is there; the later ones copy only what has changed. The first kept one is taken then too, so
  nothing that a client does is older than the recording.
- **A server that dies** waits for its last point, at most 3 seconds, before its own handler gets the signal.
- **Late points.** If virtax takes a point later than half a second after the gate was shut, the gate opens anyway and the
  point is thrown away.
- **Long recordings.** A virtax machine's memory has at most 64 layers, and each point holds all those below it. After 60
  points whodunit closes a chapter: it keeps the chapter's first point and drops the rest, and virtax merges their layers
  in under a second. The past then becomes one long window per chapter; one of 300,000 packets takes about 35 to 45 s to
  replay.

## Limits

- The library must load: a static program, which most Go programs are, does not load it, and nothing about it can be proven.
- The order in which threads touch atomics, read-write locks and spin locks is not recorded, and two threads that start at
  the same moment can trade places. Such a server can end differently; the answer is then "not proven".
- A server that uses fault signals for its own work, as a Java machine does, would be taken for one that dies.
- It names the write. When the mistake is elsewhere, as in bugs 1 and 2, you get the call chain and have to read on.
- A server that ends by itself, or by `SIGKILL`, leaves no last point; one that dies of a fault or `abort` does.
- Only Redis (4.0 to 8.0), Mosquitto (1.5.3 and 2.0.11) and the small example server have been tried. Servers that open connections themselves are not tested.
- Each capture keeps about 64 MiB of the pool until the machine is replaced, also after its point is removed (measured
  with 60 captures). A point every second would by that use up a 160 GiB pool in about 25 minutes; then points stop.
- The wait at a point grows with the pool: a median of 171 ms with about 90 of 160 GiB in use.
- After 30 chapters, about 23 minutes at a point per second, the recording starts over. No run of ours was that long.
- The variable must be 1, 2, 4 or 8 aligned bytes, and gdb must be in the machine.

## Build and run

It needs Linux on x86-64, Go, gcc and make, and runs on a virtax worker, next to `vx`. `make test` runs the tests, which need
no virtax.

```
make && sudo setcap cap_net_admin+ep whodunit && export PATH=$PWD:$PATH

# a machine with gdb in it
NET=$(vx network create --name lab --json | jq -r .id)
DISK=$(vx disk from-image docker.io/library/debian:13 --name debian --json | jq -r .id); vx disk wait $DISK
export MACHINE=$(vx machine create $DISK --name base --cpus 2 --memory 1G --net eth0=$NET --wait --json -- sleep infinity | jq -r .id)
vx machine exec $MACHINE -- sh -c 'apt-get update && apt-get install -y gdb gcc make curl'

# the planted bug
vx machine fs write $MACHINE /root/victim.c --input examples/victim.c
vx machine exec $MACHINE -- gcc -g -O1 -fno-stack-protector -D_FORTIFY_SOURCE=0 -o /root/victim /root/victim.c
whodunit record -machine $MACHINE -for 30s -- /root/victim > said &
until grep recording said || ! kill -0 $!; do sleep .2; done    # the first point can take some seconds
python3 examples/victim_load.py 1 25 12; wait
whodunit ask 'sessions[17].quota'

# the old bugs; rr.sh also needs rr in the machine
vx machine fs write $MACHINE /root/build.sh --input bugs/build.sh
vx machine exec $MACHINE -- sh /root/build.sh
bash bugs/run.sh
```

- `whodunit prove` replays every window of a recording; with `-spoil` it changes a byte in each and has to find it.
- `-check COMMAND` adds a check of your own, such as `redis-cli debug digest`.
- `whodunit forget` removes a recording and its points.
- When `record` ends, the server runs on. Stop it before you record again:
  `vx machine exec $MACHINE -- sh -c 'pkill whodunit; pkill victim'`.

## State

Made for the virtax hackathon, begun 23 December 2026. All code here was written during the event, most of it by an AI
coding agent. The recordings are of our own servers and our own traffic. Licence: Apache 2.0.

virtax sends its maker an hourly usage report unless a licence turns it off.
