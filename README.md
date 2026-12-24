# whodunit

**A number in your server's memory is wrong, and you do not know since when. whodunit goes back to the second in which it
went wrong and shows you the line of code that wrote it.**

It is for people who run a C or C++ server on Linux with a mistake that comes under traffic and not when they look for it.
You start the server under whodunit and let it work. When something looks wrong, you ask:

```
$ whodunit ask 'db.config->listeners[0].client_count < 0'
db.config->listeners[0].client_count is -205 (4 bytes at 0x...) at the last point, 01:32:48.330
db.config->listeners[0].client_count < 0 was true from some moment between 01:32:25.321 and 01:32:26.317 on (6 forks, 3.2 s)
...
db.config->listeners[0].client_count was set to -1 by net__socket_close at ../lib/net_mosq.c:252
    #0  net__socket_close (mosq=...) at ../lib/net_mosq.c:252
    #1  0x... in context__disconnect (context=...) at context.c:215
    ...
the newest packet the server had then: 308, sent at 01:32:26.033: the end of the connection from 10.9.0.1:42182
checked: 3 of 3 replays ended as the real machine did: the same replies and the same writable memory, word for word; 6.8 s in all
```

You asked when the number first went below zero: that was the step to -1, and by now it has come to -205. This is Mosquitto 2.0.11, a
message broker, with four clients connected. The mistake is a real one, long fixed:
[the public fix](https://github.com/eclipse-mosquitto/mosquitto/commit/79542158f4) adds one line directly below line 252.
(`...` marks where we shortened the output.)

The server runs in a small virtual machine of [virtax](https://virtax.dev). Every second whodunit takes a snapshot of that machine
while it works, and in between it writes down each network packet. When you ask, it starts copies from the snapshots, finds the
second, plays the same packets into a copy from just before it, and stops at the instruction that writes the number. It does this
three times. It names a line only if each copy ends as the real server did: the same replies and the same memory, word for
word. Otherwise the answer is "not proven".

**Does it work on mistakes it was not built on?** We [committed a list](unseen/README.md) of six old mistakes in released
servers, all with a public fix, before whodunit had run on any of them. Then each ran once:

|  | server | the mistake | the line whodunit named | the public fix changed | result | answer after |
|---|---|---|---|---|---|---|
| 7 | Redis 6.2.6 | DECRBY x -9223372036854775808 on a key that holds 100000 is answered with a number far below zero | `incrDecrCommand`, t_string.c:600 | [`decrbyCommand`](https://github.com/redis/redis/pull/9577) | writer only | 7.4 s |
| 8 | Redis 7.2.6 | after an entry was deleted from a stream, XINFO GROUPS says that 3 entries are left to read; 2 are | `streamReplyWithRange`, t_stream.c:1708 | [`streamReplyWithRange`](https://github.com/redis/redis/pull/13338) | pass | 8.4 s |
| 10 | Valkey 8.0.1 | after FUNCTION RESTORE ... REPLACE with the same library, INFO says that functions use less memory than before | none | [`functionsLibCtxClear`](https://github.com/valkey-io/valkey/pull/1255) | not named | - |
| 11 | Mosquitto 2.1.4 | a client that got 20 queued messages of QoS 0 never gets a message of QoS 1 again: its send quota is used up | none | [`db__message_dequeue_first`](https://github.com/eclipse-mosquitto/mosquitto/commit/e538da4727d1ed98bc70ad5b3758262f7f538706) | not named | - |
| 12 | memcached 1.5.22 | stats counts every connection that was accepted as rejected | `drive_machine`, memcached.c:6732 | [`drive_machine`](https://github.com/memcached/memcached/commit/d5b1c3f5f8abc2f51ed493e5a41826d510f95cbb) | pass | 8.3 s |
| 14 | beanstalkd 1.4.6 | a job that is put with 0 seconds to run should get 1 second; stats-job says 0 | `make_job_with_id`, job.c:144 | [`dispatch_cmd`](https://github.com/beanstalkd/beanstalkd/commit/69c691b550dd34559674a733e3ed250a46181d5c) | writer only | 7.5 s |

Two passes, two "writer only", two not named, none wrong. *Pass*: the function it named is one that the public fix changed.
*Writer only*: the line does write the value, but the mistake is further up, in the call chain that is printed with it. In 10 and 11
the number went up and came back to the 0 that it was at the first snapshot; whodunit looks for a change that lasted, and found none.
We had expected four passes. No case ran a second time, and the search was not changed afterwards. What whodunit said about the
reason in 10 and 11 was wrong; that message we corrected. (The fix for 11 is not in a release yet; it is
not our find. Numbers 1 to 6 are the bugs further down; 9 and 13 were taken off the list before any run.)

**Does it hold for ten minutes under load?** Redis 4.0.10 at 20,000 requests a second. After 95 seconds a client makes a wrong
setting: `CONFIG SET timeout 4294967297` is answered OK, and the timeout is 1 second. When the ten minutes are over, we ask who set it:

| | whodunit, 6 recordings | rr 5.10.0, one |
|---|---|---|
| requests Redis answered, a second | 19,988 to 20,000 | 1,391 |
| the line it named | `configSetCommand`, config.c:1059; right in 6 of 6 | the same |
| the answer came after | 88 to 162 s | 26 minutes backwards from the end, 129 s forwards from the start |
| size of the recording | 6.0 GB, and about 44 GiB of snapshots | 75 MB |

The answer takes that long because the second lies almost nine minutes back. In none of the recordings did a word of memory differ.
[rr](https://rr-project.org), the well-known recorder for one program, does well here too: the same line, a tiny recording, and just as fast
if you know that you should ask from the start. But under it this Redis answers a fourteenth of the requests. (Our worker is itself a
virtual machine, which slows rr down; [on the worker itself](docs/measurements.md#what-it-costs) rr is about five times as fast.)

There is also a result that looks better, and it says less: on six other old bugs it named the line that wrote the value in 60 of 60 runs,
and never a wrong one. That is six cases repeated ten times, and the tool was built on them. [All tries](docs/history.md)

## Run it on your own server

You need a Linux server on x86-64 with virtax on it ([one server is enough](https://docs.virtax.dev/setup/one-server)), and there
git, Go 1.26, gcc, make and jq. Your program needs debug symbols (`-g`), and it must load shared libraries. Its code stays as it is.

```
git clone https://github.com/itssaharsh/whodunit && cd whodunit && make && sudo setcap cap_net_admin+ep whodunit
export MACHINE=$(./machine.sh)                                   # a small Debian machine with gdb in it
vx machine fs write $MACHINE /root/server --mode 755 --input ./server   # yours
./whodunit record -machine $MACHINE -- /root/server --its --options     # clients on this host find it at 10.9.0.2; Ctrl-C ends it
./whodunit ask 'stats.connections'                               # any variable of it, as you would write it in gdb
```

- The question can be a variable ("who gave it the value it has?") or a condition such as `'stats.connections < 0'` ("who made
  this true?"). `-at 14:43:31` asks about a moment and not about the end.
- `./machine.sh libevent-2.1-7t64` installs Debian packages that your server needs. `CPUS=4 MEMORY=4G` make the machine larger.
- `whodunit prove` replays every window of a recording and compares it, without a question. Try it first: it says whether your
  server can be replayed at all.
- You can ask while the recording runs, but it thins out its older points, and a question can meet one that is just gone. Then ask again.
- `whodunit forget` removes a recording. The server runs on when `record` ends; stop it before you record
  again (`vx machine exec $MACHINE -- pkill server`).
- The machine is Debian 13. A server built on a newer system may ask for a newer C library than it has; then build it in the machine.
- To remove the machine: `vx machine stop $MACHINE --force --wait && vx machine remove $MACHINE --disks boot`.
- No server at hand? `examples/` has a small one with a planted bug, and [docs/measurements.md](docs/measurements.md) the commands.

**Before you use it**

- It is for a test server, or for one of several that do the same work. Clients reach the server through whodunit, and when `record`
  ends they are cut off.
- It costs speed. With a snapshot every second, Redis running flat out did 61% fewer SETs and 71% fewer GETs; with one every
  five seconds 36% and 44%. A request that meets a snapshot waits about 0.1 s, in the long recordings at worst half a second.
  [Numbers](docs/measurements.md#what-it-costs)
- A program without shared libraries, as most Go programs are, cannot be replayed, and nothing about it is proven.

## How it works

1. `record` runs the server under a small agent inside a virtax machine. The agent numbers every packet. Each second it lets
   nothing through for a moment, and virtax takes a *point*, its word for such a snapshot.
2. A small library, loaded with `LD_PRELOAD`, writes down what the server is told by these calls: the clock (`clock_gettime`,
   `gettimeofday`, `time`), what is ready (`epoll_wait`, `epoll_pwait`, `poll`), how much was read or sent (`read`, `recv`, `write`,
   `writev`, `send`, `sendmsg`), `accept`, `accept4`, `getrandom`, `getentropy`, `getrusage`, the ends of sleeps (`nanosleep`,
   `clock_nanosleep`, `usleep`), and which thread got a mutex first. **It replaces the server's condition variables with its own**,
   because it cannot see how a wait inside the C library ends.
3. `ask` looks the variable up in a *fork*, a copy of the machine from a point, never in the live server. It halves the time
   between the points with more forks until it has the step in which the value changed.
4. It forks the point before that, puts a hardware watchpoint on the variable, and gives the fork the recorded packets and
   answers again, in the same order.
5. The next real point is the answer sheet. [What the comparison leaves out](docs/measurements.md#what-the-comparison-leaves-out)
   is fixed beforehand and printed with every answer.

## What is new, and what is not

Going back in time in a debugger is old. [rr](https://rr-project.org) records a program and steps back through it, and finds the same
write as whodunit in all six bugs of the older test. [Undo](https://undo.io) sells a recorder and a debugger whose
[`last`](https://docs.undo.io/TrackingValueChanges.html) command goes to the last change of a variable. King, Dunlap and Chen
did it for whole virtual machines [in 2005](https://www.usenix.org/legacy/events/usenix05/tech/general/king/king.pdf), with checkpoints and a
reverse watchpoint. [Respec](https://www3.cs.stonybrook.edu/~dongyoon/papers/ASPLOS-10-Respec.pdf) (2010) already compared the memory
of a replay with that of the recorded run; for that it changed the Linux kernel and the C library.

What we have not seen elsewhere: whodunit does this on an ordinary fast hypervisor that cannot repeat anything exactly, with an
unchanged kernel and an unchanged C library. The snapshots that virtax takes anyway are the checkpoints and the proof.

## Limits

- **How long an answer takes depends on how far back the second is.** The newest points, at most 30, are a second apart, and an answer there
  takes about ten seconds. Older ones are half a minute apart, because a virtax machine's memory has at most 64 layers;
  there it takes one and a half to three minutes at 20,000 requests a second. After about 11 minutes at a point per second everything older becomes one step. We
  tried that with five points a second: the step was 168 seconds long, with 323,520 packets, and the right line came after 36 seconds.
- **How long it can record.** Each point keeps about 64 MiB of virtax's storage until the machine is replaced. Of a pool of 160 GiB
  virtax keeps 64 GiB in reserve; 96 GiB / 64 MiB = 1,536 points, so 25 minutes at one a second. Then points stop, and the server
  runs on. `-every 10s` makes that about four hours; we have not tried it that long. The packets are kept up to 4 GB, and then
  the oldest go; the ten minutes above needed 6 GB, so there we gave `-log 14`.
- **Not recorded:** `select`, `ppoll`, `recvfrom`, `recvmsg`, `readv`, `io_uring`, read-write locks, semaphores, spin locks, atomics, and system
  calls made without the C library. `record` says which of these calls your server can make. Where one matters, a copy ends
  differently and no line is named. An event of an edge-triggered `epoll` that comes too early in a copy is lost, with the same end.
- A thread that waits on a condition variable cannot be ended with `pthread_cancel` while whodunit records.
- A value that went away and came back to what it was at the first point is not found without `-at`.
- It names the write. If the mistake is further up, you get the call chain and have to read on.
- A variable that is written thousands of times in the second in question makes the answer slow.
- Only the first process of a server is recorded. Servers that open connections themselves are not tested.
- The variable must be 1, 2, 4 or 8 aligned bytes.
- Tried so far: Redis 4.0 to 8.0, Valkey 8.0, Mosquitto 1.5 to 2.1, memcached 1.5, beanstalkd 1.4 and the small example server.

## More

- [docs/measurements.md](docs/measurements.md): exactness, speed, the comparison with rr, and what is left out
- [docs/failures.md](docs/failures.md): what we did to break it, the faults that this found, and what whodunit does to protect the server
- [docs/history.md](docs/history.md): the six bugs it was built on, and every try
- [results/](results/): the raw output of every run that is counted; `python3 results/tables.py` makes the tables from it

`make test` runs the tests, which need no virtax.

Made for the virtax hackathon, begun 23 December 2026. All code here was written during the event, most of it by an AI
coding agent. The recordings are of our own servers and our own traffic. Licence: Apache 2.0.
