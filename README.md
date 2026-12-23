# whodunit

**A number in your server's memory is wrong, and you do not know since when. whodunit goes back to the second in which it
went wrong and shows you the line of code that wrote it.**

It is for people who run a C or C++ server on Linux with a bug that comes under real traffic and not when they look for it.
You start the server under whodunit and let it work. When something looks wrong, you ask:

```
$ whodunit ask 'db.config->listeners[0].client_count < 0'
db.config->listeners[0].client_count is -205 (4 bytes at 0x55ea22a4c8d4) at the last point, 18:10:36.583
... was true from some moment between 18:10:13.572 and 18:10:14.566 on (6 forks, 2.8 s)

db.config->listeners[0].client_count was set to -1 by net__socket_close at ../lib/net_mosq.c:252
    #0  net__socket_close (mosq=mosq@entry=0x55ea22a57080) at ../lib/net_mosq.c:252
    #1  0x000055e9f41720e3 in context__disconnect (context=context@entry=0x55ea22a57080) at context.c:215
    #2  0x000055e9f417a02f in do_disconnect (context=context@entry=0x55ea22a57080, reason=reason@entry=0) at loop.c:372
    ...
the newest packet the server had then: 308, sent at 18:10:14.292: the end of the connection from 10.9.0.1:47378
checked: 3 of 3 replays ended as the real machine did: the same replies and the same writable memory, word for word; 6.1 s in all
```

This is Mosquitto 2.0.11, a message broker. Four clients were connected, and it believed that there were minus 205. You get the
line, how the program came to it, and the newest packet it had been given by then. The bug is a real one, long fixed:
[the public fix](https://github.com/eclipse-mosquitto/mosquitto/commit/79542158f4) adds one line directly below line 252.
(`...` marks where we shortened the output.)

Between your question and the answer this happens:

1. While the server worked, it ran in a small virtual machine. Every second whodunit saved a snapshot of that whole machine,
   memory included, and in between it wrote down each network packet.
2. Now it starts copies of the machine from a few of these snapshots, looks at the number in each, and so finds the second in
   which it went wrong. The running server is not touched.
3. It starts one more copy from just before that second, sends it the same packets again, and stops it at the instruction
   that writes the number.
4. It does this three times and checks each copy against the real server: the same replies, and at the end the same memory,
   word for word. If a copy differs, the answer is "not proven" and no line is named.

**How often does it work?** We took six old bugs in released versions of Redis and Mosquitto and ran each of them ten times on
the final code. Every run counts.

| of 60 runs | |
|---|---|
| named the line that wrote the wrong value | **60** |
| - and it is in the function that the public fix changed | 40, all runs of four of the six bugs |
| - and the mistake is further up in the call chain, which is printed | 20, all runs of the other two bugs |
| named no line | 0 |
| named a wrong line | **0** |

An answer took 5.1 to 9.7 seconds. Ten rounds before the last fix gave 59 of 60: once the broker said -8, and our script asked
who had made it -7. The table per bug, and the earlier tries that failed, are [below](#six-old-bugs-in-released-servers).

The virtual machines are those of [virtax](https://virtax.dev), which takes a snapshot of a running machine in about a tenth
of a second and starts a copy from it in a fraction of a second. virtax calls a snapshot a *point* and a copy a *fork*, and so
does the rest of this page.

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

## What is new

Going back in time in a debugger is not new. [rr](https://rr-project.org) records a program and steps back through it, and
King, Dunlap and Chen did it for whole virtual machines
[in 2005](https://www.usenix.org/legacy/events/usenix05/tech/general/king/king.pdf). There the machine repeats itself exactly,
instruction by instruction, and that costs speed. This is new, as far as we know:

- It runs on an ordinary, fast hypervisor that cannot repeat anything exactly. A copy gets the packets and the outside answers
  that the server got, and does its own work again. Then it is **checked against what really happened**,
  because the next point is there. A replay can go wrong, and whodunit notices.
- It starts from the nearest point, so the time to an answer depends on the second in question and not on how long the
  recording is.
- The question comes afterwards. While the server runs nobody has to know what to look for.

## Six old bugs in released servers

We wrote the list down before we ran any of them: the bug, the version, the public fix, the function that counts as the
right answer, and the question. **Pass** means that the function in whodunit's answer is one the public fix changed.
**Writer only** means that whodunit named the place where the value was written, but the fix is somewhere else. That is not
a pass. All six servers are built from the release sources with `-g -O2` (Redis with the C library's allocator, not its
own; Mosquitto without TLS). Other clients read and write all the time, and the bug is set off once, or in 3 all the time.

| | the bug | whodunit's answer | the public fix changed | ten runs | seconds, median | rr, one run |
|---|---|---|---|---|---|---|
| 1 | Redis 7.0.8: `FLUSHALL` frees entries of the table of watched keys while it walks through it | `dictGenericDelete at dict.c:428`; the fixed function is the fourth line of the call chain, `multi.c:443` | `touchAllWatchedKeysInDb` ([11854](https://github.com/redis/redis/pull/11854)) | writer only 10 | 5.6 s | 24.7 s |
| 2 | Redis 7.0-rc2: a refused script leaves two values on Lua's stack each time | `lua_getfield at lapi.c:552`; the fixed function is the next line, `eval.c:482` | `evalGenericCommand` ([10519](https://github.com/redis/redis/pull/10519)) | writer only 10 | 8.3 s | 24.9 s |
| 3 | Mosquitto 2.0.11: each client that leaves is counted off twice | `net__socket_close at net_mosq.c:252` | `net__socket_close` ([79542158](https://github.com/eclipse-mosquitto/mosquitto/commit/79542158f4)) | pass 10 | 6.8 s | 6.3 s |
| 4 | Redis 6.0.9: `SPOP key 1000000` on a set of three counts as a million changes | `spopWithCountCommand at t_set.c:432` | `spopWithCountCommand` ([8140](https://github.com/redis/redis/pull/8140)) | pass 10 | 9.0 s | 19.8 s |
| 5 | Redis 4.0.10: `CONFIG SET timeout 4294967297` is answered OK, and the timeout is 1 second | `configSetCommand at config.c:1059` | `configSetCommand` ([5020](https://github.com/redis/redis/pull/5020)) | pass 10 | 8.1 s | 26.5 s |
| 6 | Mosquitto 1.5.3: publishes that -7 clients are disconnected | `sys_tree__update_clients at sys_tree.c:84` | `sys_tree__update_clients` ([9f7577aa](https://github.com/eclipse-mosquitto/mosquitto/commit/9f7577aab6)) | pass 10 | 7.3 s | 10.2 s |

In 1 and 2 the mistake is not where the value is written, and whodunit cannot know that. What it gives there is the call chain.

**Ten rounds**, all six bugs in each, one round after the other, with a new machine before every second round. What counts as
what was written down before the first. In all 60 runs the three replays agreed, with 0 words different. We had done the ten
rounds once before, and then the long recording below showed that a fix of that day refused very long windows. So we mended that
and did all ten again. In the first ten, one run named no line: Mosquitto published -8 and not -7, and the fixed question `== -7`
found nothing to explain. `bugs/run.sh` now asks about the number that was published.

**It took several tries to get there, and these are all of them.** The tool was never changed for one bug; each gap was closed for
any server, and the measurements were made again afterwards.

| try | 1 | 2 | 3 | 4 | 5 | 6 |
|---|---|---|---|---|---|---|
| first, plain questions | not named | writer only | pass | not proven | pass | not named |
| second, conditions in 3, 4 and 6 | not named | not proven | not proven | pass | pass | not named |
| third, `-at` in 1 and 6 | writer only | writer only | pass | pass | pass | not named, then pass |
| fourth, on a new machine | writer only | writer only | pass | pass | pass | pass |
| fifth, this README's steps from an empty clone | writer only | writer only | not named | pass | pass | pass |
| sixth, the same again | writer only | writer only | not named | pass | pass | pass |
| seventh, on a new machine | writer only | writer only | pass | pass | pass | pass |
| eighth to tenth, one after the other | writer only | writer only | pass | pass | pass | pass |
| ten rounds, before the last fix | writer only 10 | writer only 10 | pass 10 | pass 10 | pass 10 | pass 9, not named 1 |
| **ten rounds, the final code** | writer only 10 | writer only 10 | pass 10 | pass 10 | pass 10 | pass 10 |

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
| keys that expire (3,903 did during the run) | 29 of 29 |
| 150 s, so three chapters (see below) | 32 of 32, two of them about a minute long with 312,679 and 299,188 packets |
| control: one byte of one request changed in each window | 0 of 58, as it should be |

In 56 of the 58 control windows only the memory showed the change: every reply byte was the same. (The 59th window had no
request to change.) In an earlier run 1 of 58 ended the same, and rightly so: the changed `SET` was followed, before the window
ended, by another `SET` of the same key. The first two rows, the control and the speeds are from the build just before the last
fix, which only lets a replay wait longer for a very long window to load.

**The planted bug** (`examples/victim.c`, about 1,000 requests a second): right line and right request in 3 of 3
recordings, 7.1 to 7.6 s each, with 0 words different in all 9 replays.

**What it costs**, redis-benchmark flat out with 50 connections, median of 3 runs of 200,000 requests:

| in the same kind of guest | SET/s | GET/s | longest wait |
|---|---|---|---|
| plain | 108,401 | 122,549 | 5 ms |
| whodunit, no points | 71,994 | 77,459 | 15 ms |
| whodunit, a point every 5 s (runs of 1,000,000 requests, so that points fall into each) | 66,858 | 65,062 | 484 ms |
| whodunit, a point every second | 39,093 | 30,553 | 139 ms |
| measured in the morning, when plain was 106,157 and 118,694: | | | |
| AddressSanitizer build | 69,469 | 82,679 | 11 ms |
| rr 5.10.0 | 1,408 | 1,408 | 155 ms |

At 4,800 requests a second the server heard nothing for 65 to 75 ms at a point (median of each run), 257 ms at worst.

**Where the others are better.** rr runs in the same guest and names the same line for all six old bugs and the planted one.
On those recordings of about 24 s it needed 6 to 27 s, whodunit 5 to 10; for the planted bug, 40 s long, 46 s against about
8. Where our question is a condition, rr was quick only when told to run forwards to it (6 s in bug 3; backwards it took
282 s). At 500 to 1,000 requests a second rr keeps up without a pause (longest wait 5 ms, where each of whodunit's points
costs 40 to 100 ms), its traces were 5 to 13 MB, and it replays every instruction, where whodunit replays what the server
is told and checks how it ends. Its low top speed is partly this machine: on the box itself, one level of virtualization
less, it did about 6,000/s against 180,000/s plain. We have not tried it on bare metal. AddressSanitizer did not report
the planted overflow, which stays inside one struct; `-D_FORTIFY_SOURCE=3` stops the program at it.

## It must not hurt the server it watches

- **The way to the server leads through `record`.** While it records, clients reach the server through whodunit. When `record`
  ends or is killed, the server runs on in its machine, but clients outside cannot reach it any more. So it is for a test
  server, or for one of several servers that do the same work.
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
  in under a second. The past then becomes one long window per chapter; one of 300,000 packets takes 40 to 50 s to
  replay.

## We tried to break it

`failures/run.sh` does all of this. We wrote down what should happen before we ran it. It found five faults, now fixed, with
tests. None of them had led to a wrong line. The fix for lost packets had a fault of its own: it refused windows of a whole
chapter. The long recording above found that, and it is fixed too. Each row is from the code after its fix.

| what we did | what happened |
|---|---|
| killed `whodunit record` in the middle, 5 times | the server ran on (clients outside were cut off, see above); the recording up to then could be asked, right line 5 of 5. **Fault:** `forget` did not know the point that was just being taken, and left it; it finds it now |
| killed the agent beside the server, 5 times at any moment and 3 times while the server stood still for a point | the server answers. **Fault:** in the 3 it stood still for ever; now it runs on by itself |
| stopped `ask` at 18 moments | after Ctrl-C or `kill` no copy is left running (**fault:** one was). After `kill -9` one can be left, and `whodunit forget` removes it |
| killed the agent, the server or the debugger inside a copy, 33 times | 18 times it did not matter and the right line came; 15 times there was an error or "not proven". Never a wrong line |
| between recorder and agent, lost 1% or 5% of the packets, doubled 10%, or held a quarter back for 2 ms so that they came out of order, while recording and while asking | 48 of 48 windows the same, right line 4 of 4. **Two faults:** a replay waited for ever when its last packet was lost, and an answer that came twice gave the next point a wrong place, so that nothing could be proven |
| let the log run full | the oldest part goes. Asked about a bug in the part that is gone, it says so and names nothing; about a later one, right line |
| changed the recording by hand: one byte of a request, one byte of what the kernel had answered, two packets swapped, one taken out, 13 times | 10 times "not proven" or "the log has only 1098 of the 1099 packets". 3 times the change left no trace in memory or replies at the next point, and the line was right |
| recorded a program whose two threads race without a lock, 5 times | 10 of 21 windows the same; no line was named in any of the five |
| started virtax's worker again while recording | the server kept answering, one point was thrown away, 38 of 38 windows the same, right line |
| removed the recorded machine, then asked | right line, 3 of 3 |
| looked at what leaves the host while copies run | nothing of theirs; a copy reaches neither the internet nor the recorded machine. In that time only the host's own packets (time, ARP, its package server) passed its network card |

## Limits

- The library must load: a static program, which most Go programs are, does not load it, and nothing about it can be proven.
- The order in which threads touch atomics, read-write locks and spin locks is not recorded, and two threads that start at
  the same moment can trade places. Such a server can end differently; the answer is then "not proven".
- A server that uses fault signals for its own work, as a Java machine does, would be taken for one that dies.
- A variable that is written many thousands of times in the second in question makes the answer slow, because the copy stops at
  each write: `server.dirty` of a busy Redis took 21 s, and about 65 s while the test filled the database.
- It names the write. When the mistake is elsewhere, as in bugs 1 and 2, you get the call chain and have to read on.
- Only the first process of a server is recorded. One that goes into the background, or that has worker processes, is not tested.
- A server that ends by itself, or by `SIGKILL`, leaves no last point; one that dies of a fault or `abort` does.
- Only Redis (4.0 to 8.0), Mosquitto (1.5.3 and 2.0.11) and the small example server have been tried. Servers that open connections themselves are not tested.
- Each capture keeps about 64 MiB of the pool until the machine is replaced, also after its point is removed (measured
  with 60 captures). A point every second would by that use up a 160 GiB pool in about 25 minutes; then points stop.
- virtax wants 20 GiB free on the worker's own disk, and whodunit 4 more, or there are no points.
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
