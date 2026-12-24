# whodunit

**A number in your server's memory is wrong, and you do not know since when. whodunit goes back to the second in which it
went wrong and shows you the line of code that wrote it, and the request that line was working on.**

It is for people who run a C or C++ server on Linux with a mistake that comes under traffic and not when they look for it.
You start the server under whodunit and let it work. When something looks wrong, you ask:

```
$ whodunit ask 'db.config->listeners[0].client_count < 0'
db.config->listeners[0].client_count is -205 (4 bytes at 0x...) at the last snapshot, 09:25:16.185
db.config->listeners[0].client_count < 0 was true from some moment between 09:24:53.172 and 09:24:54.169 on (6 copies, 3.4 s)
...
db.config->listeners[0].client_count was set to -1 by net__socket_close at ../lib/net_mosq.c:252
    #0  net__socket_close (mosq=...) at ../lib/net_mosq.c:252
    #1  0x... in context__disconnect (context=...) at context.c:215
    ...
that thread was working on: "\xe0\x00" from 10.9.0.1:58842, sent at 09:24:53.806
checked: 3 of 3 replays ended as the real machine did: the same replies and the same writable memory, word for word; 7.1 s in all
```

Three times it played that second again in a copy of the server, and each copy ended with the same memory as the real one, word for
word. Without that it says "not proven" and names no line. This is Mosquitto 2.0.11, a message broker; four clients are connected and
it counts -205. A real mistake, long fixed, and one of those we built whodunit on:
[the public fix](https://github.com/eclipse-mosquitto/mosquitto/commit/79542158f4) adds one line directly below line 252.
(`...` marks where we shortened the output.)

The server runs in a small virtual machine of [virtax](https://virtax.dev). Every second whodunit has virtax take a snapshot of it
while it works, and in between it writes down each network packet. When you ask, it starts copies from the snapshots, finds the
second, plays the same packets into a copy from just before it, and stops at the instruction that writes the number. The next real
snapshot shows whether that copy did what the real server did.

## Ten minutes under load

Redis 6.0.9 answers 20,000 requests a second from 50 connections. After 95 seconds one more client sends `SPOP colours 1000000000`: take a thousand million
words out of a set that has three. Redis takes three, and counts a thousand million changes to its data
([a real mistake](https://github.com/redis/redis/pull/8140), long fixed). When the ten minutes are over, we ask who did that to `server.dirty`. The source
is no help: 85 lines in 19 files write this number, and here they do it about 18,000 times a second.

| | whodunit, 5 recordings | rr 5.10.0, one |
|---|---|---|
| requests Redis answered, a second | 19,989 to 20,000 | 1,407 |
| the line it named | `spopWithCountCommand`, t_set.c:432; right in 5 of 5 | the same write; rr stops at the statement after it, t_set.c:437 |
| the request it named | `SPOP colours 1000000000` from that client; right in 5 of 5 | not asked |
| the answer came after | 365 to 382 s | 252 s, asked from the start on |
| size of the recording | 5.7 GB, and 44 GiB of snapshots | 78 MB |

In none of the recordings did a word of memory differ. One more copy got the same packets without that client's, and there the
number did not jump: at the end of that half minute it was 2.1 million. Five recordings on the code before its last changes gave
the same line and request, 5 of 5. An answer takes that long because the debugger looks at each write of the number, about
540,000 of them in half a minute, three times over. [rr](https://rr-project.org), the well-known recorder for one program, finds
the same line with a tiny recording, but Redis answers 1,407 requests a second under it here. Our test machine is a virtual
machine inside a virtual machine, which slows rr down: [one level up, on the host itself](docs/measurements.md#what-it-costs), a
benchmark reached 7,133 under rr.

## Mistakes it was not built on

We [committed a list](unseen/README.md) of six old mistakes in released servers, all with a public fix, before whodunit had run
on any of them. Then each ran once:

| server | the mistake | the line whodunit named | the public fix changed | result | answer after |
|---|---|---|---|---|---|
| Redis 6.2.6 | DECRBY x -9223372036854775808 on a key that holds 100000 is answered with a number far below zero | `incrDecrCommand`, t_string.c:600 | [`decrbyCommand`](https://github.com/redis/redis/pull/9577) | writer only | 7.4 s |
| Redis 7.2.6 | after an entry was deleted from a stream, XINFO GROUPS says that 3 entries are left to read; 2 are | `streamReplyWithRange`, t_stream.c:1708 | [`streamReplyWithRange`](https://github.com/redis/redis/pull/13338) | pass | 8.4 s |
| Valkey 8.0.1 | after FUNCTION RESTORE ... REPLACE with the same library, INFO says that functions use less memory than before | none | [`functionsLibCtxClear`](https://github.com/valkey-io/valkey/pull/1255) | not named | - |
| Mosquitto 2.1.4 | a client that got 20 queued messages of QoS 0 never gets a message of QoS 1 again: its send quota is used up | none | [`db__message_dequeue_first`](https://github.com/eclipse-mosquitto/mosquitto/commit/e538da4727d1ed98bc70ad5b3758262f7f538706) | not named | - |
| memcached 1.5.22 | stats counts every connection that was accepted as rejected | `drive_machine`, memcached.c:6732 | [`drive_machine`](https://github.com/memcached/memcached/commit/d5b1c3f5f8abc2f51ed493e5a41826d510f95cbb) | pass | 8.3 s |
| beanstalkd 1.4.6 | a job that is put with 0 seconds to run should get 1 second; stats-job says 0 | `make_job_with_id`, job.c:144 | [`dispatch_cmd`](https://github.com/beanstalkd/beanstalkd/commit/69c691b550dd34559674a733e3ed250a46181d5c) | writer only | 7.5 s |

Two passes, two "writer only", two not named, none wrong. *Pass*: the function it named is one that the public fix changed.
*Writer only*: the line does write the value, but the mistake is further up, in the call chain that is printed with it. In the
two not named, the number had gone away and come back within a second. whodunit looks for that now, and names both; that is [a
later run](docs/measurements.md#the-mistakes-it-was-not-built-on-again), so the table above stays the result. (The fix for
Mosquitto 2.1.4 is not in a release yet; it is not our find.)

After that change we committed [a fresh list of four](fresh/README.md), again before any run: one "writer only", three not
named, none wrong. The storage of our machine had run full, so in three of the four the snapshots stopped before the mistake.
With room, a second run gave three passes, one "writer only", none wrong.

## Try it

You need a Linux server on x86-64 with virtax on it ([one server is enough](https://docs.virtax.dev/setup/one-server)), and there
git, Go 1.26, gcc, make, jq and python3.

```
git clone https://github.com/itssaharsh/whodunit && cd whodunit && make demo
```

This makes a machine, records a small server with a planted bug for half a minute, asks, and removes the machine again. It takes about
a minute, and longer the first time. With your own server:

```
sudo setcap cap_net_admin+ep whodunit
export MACHINE=$(./machine.sh)                                   # a small Debian 13 machine with gdb in it
vx machine fs write $MACHINE /root/server --mode 755 --input ./server   # yours, built with -g
./whodunit record -machine $MACHINE -- /root/server --its --options     # clients on this host find it at 10.9.0.2; Ctrl-C ends it
./whodunit prove                                                 # can this server be replayed at all?
./whodunit ask 'stats.connections < 0'                           # any variable of it, as you would write it in gdb
```

- Without a condition the question is "who gave it the value it has?". `-at 14:43:31` asks about a moment and not about the end.
- `./machine.sh libevent-2.1-7t64` installs Debian packages that your server needs. `CPUS=4 MEMORY=4G` make the machine larger.
- `whodunit forget` removes a recording. The server runs on when `record` ends; stop it before you record again
  (`vx machine exec $MACHINE -- pkill server`).
- To remove the machine: `vx machine stop $MACHINE --force --wait && vx machine remove $MACHINE --disks boot`.

## Before you use it

- It is for a test server, or for one of several that do the same work. Clients reach the server through whodunit, and when `record`
  ends they are cut off.
- It costs speed. With a snapshot every second, Redis running flat out did 61% fewer SETs and 71% fewer GETs; with one every
  five seconds 38% and 45%. A request that meets a snapshot waits about 0.1 s, in the long recordings at worst 0.6 s.
  [Numbers](docs/measurements.md#what-it-costs)
- **An answer** about the last half minute takes about ten seconds. Older snapshots are half a minute apart, and there it takes minutes
  under load.
- **It names the write.** If the mistake is further up, you get the call chain and have to read on. It names the request only if the thread
  that wrote had read it itself; for a timer, or when one thread reads and another works, it says that it cannot tell. `ask -without` runs one
  more copy without that client's packets and prints the number it ends with.
- **It cannot replay every server.** Your program must load shared libraries, as most Go programs do not. Threads that share memory without locks,
  and calls that it does not record, make a copy end differently: then no line is named. Redis with `--io-threads` is such a case, and
  memcached with four threads under full load.
- Tried so far: Redis 4.0 to 8.0, Valkey 8.0, Mosquitto 1.5 to 2.1, memcached 1.4 and 1.5, beanstalkd 1.4 and the small example server.
  [All limits](docs/limits.md)

## What is new, and what is not

Going back in time in a debugger is old. [rr](https://rr-project.org) records a program and steps back through it, and found the same
write as whodunit wherever we tried both. [Undo](https://undo.io) sells a recorder and a debugger whose
[`last`](https://docs.undo.io/TrackingValueChanges.html) command goes to the last change of a variable. For whole virtual machines King, Dunlap and Chen
did it [in 2005](https://www.usenix.org/legacy/events/usenix05/tech/general/king/king.pdf), and [Rewind VM](https://github.com/fzakaria/rewindvm) does it
this year: one processor and a guest kernel of its own make each of its runs repeatable.
[Respec](https://www3.cs.stonybrook.edu/~dongyoon/papers/ASPLOS-10-Respec.pdf) (2010) already compared the memory of a replay with that of the
recorded run.

What we have not seen elsewhere: whodunit does not make the machine repeatable. The server runs at speed on two processors of an ordinary
hypervisor, which can promise nothing about a replay. A real snapshot, taken during the run, is the answer sheet that proves the replay or
throws it away.

## More

- [docs/measurements.md](docs/measurements.md): exactness, speed, the comparison with rr, and what is left out
- [docs/limits.md](docs/limits.md): what it does not record, and how long it can record
- [docs/how.md](docs/how.md): how it works, step by step
- [docs/failures.md](docs/failures.md): what we did to break it, the faults that this found, and what whodunit does to protect the server
- [docs/history.md](docs/history.md): the six bugs it was built on, and every try
- [results/](results/): the raw output of every run that is counted; `python3 results/tables.py` makes the tables from it

`make test` runs the tests, which need no virtax.

Made for the virtax hackathon, begun 23 December 2026. All code here was written during the event, most of it by an AI
coding agent. The recordings are of our own servers and our own traffic. Licence: Apache 2.0.
