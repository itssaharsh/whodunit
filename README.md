# whodunit

**A number in your server's memory is wrong, and you do not know since when. whodunit goes back to the second in which it
went wrong and shows you the line of code that wrote it, and the request that line was working on.**

You start a C or C++ server under whodunit, on Linux, and let it work. When something looks wrong, you ask.
[Watch it: 2 minutes 16](https://youtu.be/Cqrkp6yRE8Q), or
[see it run on virtax, on one of GitHub's free runners](https://github.com/itssaharsh/whodunit/actions/runs/51680526251): it names the line and the request, shows that a one-line fix helps,
and after one byte of the recording was changed it says `not proven` ([all of its output](results/public-run.txt)). That is a small run; the numbers here come from our own server.

## Ten minutes under load

Redis 6.0.9 answers 20,000 requests a second from 50 connections. After 95 seconds one more client sends `SPOP colours 1000000000`: take a
thousand million words out of a set that has three. Redis takes three, and counts a thousand million changes to its data. The source is no
help: 85 lines in 19 files write that number, and here they do it about 18,000 times a second. When the ten minutes are over, we ask:

```
$ whodunit ask -without 'server.dirty > 1000000000'
server.dirty is 1010735115 (8 bytes at 0x...) at the last snapshot, 00:27:03.098
server.dirty > 1000000000 was true from some moment between 00:18:32.778 and 00:19:02.800 (11 copies, 8.6 s)
a copy that stopped 29 times in between ended as the real machine did ...
server.dirty > 1000000000 was true from some moment between 00:18:37.394 and 00:18:38.396
...
server.dirty was set to 1001692085 by spopWithCountCommand at t_set.c:432
    #0  spopWithCountCommand (c=...) at t_set.c:432
    #1  0x... in call (c=...) at server.c:3354
    ...
that thread was working on: "SPOP colours 1000000000\r\n" from 10.9.0.1:41586, sent at 00:18:37.554
checked: 3 of 3 replays ended as that copy stood there: the same replies and the same writable memory, word for word; 59.2 s in all
...
one more copy got the same packets without the 7 of 10.9.0.1:41586 and ran by itself: at its end server.dirty is 1709909
so without that client it is not so
```

The line, the command, the client. (`...` marks where we shortened the output.) We recorded these ten minutes five times:

| five recordings of ten minutes, the current version | |
|---|---|
| the right line, `spopWithCountCommand`, t_set.c:432 | **5 of 5** |
| the right request of the right client | **5 of 5** |
| words of memory in which a copy differed from the real server | **0** |
| `server.dirty` in a copy without that client | 1,702,619 to 1,711,984, and not above 1,000,000,000 |
| requests Redis answered while it was recorded | 19,988 to 19,995 a second |
| the answer came after | 58 to 62 s |

The last copy is the counter-check: it got the same packets without that client's, and there the number does not jump. This is
[a real mistake](https://github.com/redis/redis/pull/8140), long fixed, and one of the six that we built whodunit on.

## How it does that

The server runs in a small virtual machine of [virtax](https://virtax.dev). Every second whodunit has virtax take a snapshot of it
while it works, and in between it writes down each network packet. When you ask, it starts copies from the snapshots and finds the two between which the
number went wrong. They are a second apart; those of long ago are thinned out to one for every half minute, and there one copy first plays that half minute and
finds the second in it. Then whodunit plays the packets of that second into a copy again, and stops at the instruction that writes the number.

The real snapshots are the answer sheet: a copy must arrive at the next one with the same replies and the same writable memory as the real
server, word for word. And the second that counts is played three times, each time with the same end. Only then does whodunit name a
line; otherwise it says "not proven". We tested that check with Redis 8.0.2 at 4,800 requests a second: 91 of 91 stretches between two
snapshots ended the same, up to 166,573 packets long, and when we changed one byte of one request in each of 30, it noticed all 30. [Step by step](docs/how.md)

## Ten old mistakes in released servers

A Redis client that should wait 5 seconds waits 8. memcached counts each connection that it accepted as rejected. Ten such mistakes, all
public and all with a public fix, each recorded for 24 seconds and asked about once, all with the current version:

| servers | mistakes | named the line that wrote the wrong value | the public fix changed that very function |
|---|---|---|---|
| Redis 4.0.14, 6.2.6, 7.2.4, 7.2.6 | 4 | 4 | 3 |
| Mosquitto 2.0.16, 2.1.4 | 2 | 2 | 2 |
| memcached 1.4.33, 1.5.22 | 2 | 2 | 1 |
| Valkey 8.0.1 | 1 | 1 | 1 |
| beanstalkd 1.4.6 | 1 | 1 | 0 |
| **together** | **10** | **10** | **7** |

In the other three the function that the fix changed is in the call chain, which whodunit prints with the line. An answer came after 8 to 30
seconds. whodunit has learned from some of these since it first met them; every run, the first tries too, is in
[docs/measurements.md](docs/measurements.md#ten-old-mistakes-in-released-servers).

## Does the fix help?

With the line and the request in hand you write a fix. `-try` gives your build the very packets that spoiled the number. Here it is Redis 6.0.9 with
[the public fix](https://github.com/redis/redis/pull/8140) put in, after one of the ten-minute recordings above:

```
$ whodunit ask -without -try ./redis-fixed 'server.dirty > 1000000000'
...
for each of 3 runs two more copies start the server anew at 22:56:23.403 and get all 1919328 packets up to 22:57:59.463, at the pace of then
run 1: with the old build it is 1001702474
run 1: with ./redis-fixed it is 1702982
...
so with ./redis-fixed it is not so
```

The old build, started in the same way, is the control: if it does not go wrong again in each of three runs, whodunit says that nothing can be said. We asked this
about the ten mistakes above, with their public fixes and with the old build given as if it were one. The list and the rule were [committed before the first run](fixes/README.md):

| ten recordings in each run, two questions about each | right | wrong | cannot tell |
|---|---|---|---|
| the build with the public fix, first run, each build started once | 9 | 0 | 1 |
| the build with the public fix, second run, each build started three times | 10 | 0 | 0 |
| the build with the public fix, third run, the current version | 8 | 0 | 2 |
| the old build given as a fix, first run, each build started once | 10 | 0 | 0 |
| the old build given as a fix, second run, each build started three times | 9 | 0 | 1 |
| the old build given as a fix, third run, the current version | 8 | 0 | 2 |

## Speed

| | SETs a second | GETs a second |
|---|---|---|
| whodunit, a snapshot every second | 42,517 | 33,356 |
| whodunit, a snapshot every five seconds | 69,677 | 66,979 |
| rr 5.10.0 | 1,411 | 1,414 |
| rr 5.10.0 on the host itself | 7,133 | 7,189 |
| nothing recording | 102,459 | 111,545 |

That is Redis with `redis-benchmark` flat out over 50 connections, median of three runs. [rr](https://rr-project.org) is the well-known recorder for
one program. On the same machine Redis does 30 times as many SETs and 24 times as many GETs under whodunit, and virtax takes a snapshot of it each second. That
machine is a virtual machine inside a virtual machine, which slows rr down, so its number on the host itself stands beside it. In
the ten minutes above rr let 1,407 requests a second through, and whodunit the full 20,000.
[All numbers](docs/measurements.md#what-it-costs)

## Try it

You need a Linux server on x86-64 with virtax on it ([one server is enough](https://docs.virtax.dev/setup/one-server)), and there
git, Go 1.26, gcc, make, jq and python3.

```
git clone https://github.com/itssaharsh/whodunit && cd whodunit && make demo
```

This makes a machine, records a small server with a planted bug for half a minute, asks, tries a build in which one line is fixed, asks again after
one byte of the recording was changed, and removes the machine again. It takes about three minutes, and longer the first time. Without a server: fork this repository, enable its
workflows under Actions, choose "demo on virtax" and press "Run workflow". That puts virtax on GitHub's runner and does the same, in about five minutes.

On a [boxd](https://boxd.sh) machine of your own, with 4 vCPUs and 16 GB, it takes a little over four minutes from nothing to the answer (press Enter when it asks to connect):

```
boxd machine new whodunit-$USER --vcpu 4 --isolated
git clone https://github.com/itssaharsh/whodunit && cd whodunit && ./boxd.sh && . ~/.profile
make demo
```

With your own server:

```
sudo setcap cap_net_admin+ep whodunit
export MACHINE=$(./machine.sh)                                   # a small Debian 13 machine with gdb in it
vx machine fs write $MACHINE /root/server --mode 755 --input ./server   # yours, built with -g
./whodunit record -machine $MACHINE -- /root/server --its --options     # clients on this host find it at 10.9.0.2; Ctrl-C ends it
./whodunit prove                                                 # does this server replay exactly?
./whodunit ask 'stats.connections < 0'                           # any variable of it, as you would write it in gdb
```

- Without a condition the question is "who gave it the value it has?". `-at 14:43:31` asks about a moment and not about the end.
- `-without` runs one more copy without the client that did it. `-try ./server-fixed` gives your fixed build, also built with `-g`, the same packets.
- `./machine.sh libevent-2.1-7t64` installs Debian packages that your server needs. `CPUS=4 MEMORY=4G` make the machine larger.
- `whodunit forget` removes a recording. The server runs on when `record` ends; stop it before you record again
  (`vx machine exec $MACHINE -- pkill server`).
- To remove the machine and its network: `NET=$(vx machine get $MACHINE --json | grep -om1 'net_[a-z0-9]*')`, then
  `vx machine stop $MACHINE --force --wait && vx machine remove $MACHINE --disks boot && vx network remove $NET`. The network
  `whodunit-past`, where the copies live, stays for the next question; `vx network list` has its id.

## What it needs

- A test server, or one of several that do the same work: clients reach it through whodunit, and when `record` ends they are cut off.
- Debug symbols (`-g`), and a program that loads shared libraries.
- It was run on Redis 4.0 to 8.0, Valkey 8.0, Mosquitto 1.5 to 2.1, memcached 1.4 and 1.5, beanstalkd 1.4 and the small example server.
  `whodunit prove` shows whether yours replays exactly. [What is recorded and supported, and for how long](docs/limits.md)

## What is new

Going back in time in a debugger is not: [rr](https://rr-project.org) does it for one program and found the same write as whodunit wherever we tried
both, and [Undo](https://undo.io) sells a recorder and a debugger whose [`last`](https://docs.undo.io/TrackingValueChanges.html) command goes to
the last change of a variable. For whole virtual machines King, Dunlap and Chen did it
[in 2005](https://www.usenix.org/legacy/events/usenix05/tech/general/king/king.pdf), and [Rewind VM](https://github.com/fzakaria/rewindvm) does it this year, with
one processor and a guest kernel of its own that make each run repeatable. [Respec](https://www3.cs.stonybrook.edu/~dongyoon/papers/ASPLOS-10-Respec.pdf)
(2010) already compared the memory of a replay with that of the recorded run. Nor is it new to give recorded input to a changed program:
[Dora](https://www.cs.columbia.edu/~nieh/pubs/asplos2013_dora.pdf) replayed recordings of Apache and MySQL with patched versions in 2013, and
[TCPCopy](https://github.com/session-replay-tools/tcpcopy) and [GoReplay](https://github.com/probelabs/goreplay) send the traffic of one server to another version of it. `-try` asks both builds
for the variable inside.

What we have not seen elsewhere: whodunit does not need a machine that is repeatable. The server runs at speed on two processors of an ordinary
hypervisor, which can promise nothing about a replay. A real snapshot, taken during the run, proves the replay or throws it away.

## More

- [docs/measurements.md](docs/measurements.md): every run, the comparison with rr, and what exactly is compared
- [docs/how.md](docs/how.md): how it works, step by step
- [docs/limits.md](docs/limits.md): what is recorded and supported, and how long it can record
- [docs/failures.md](docs/failures.md): what we did to break it, and how the server is protected
- [results/](results/): the raw output of every run that is counted; `python3 results/tables.py` makes the tables of docs/ from it

`make test` runs the tests, which need no virtax.

Made for the virtax hackathon, begun 23 December 2026. All code here was written during the event, most of it by an AI
coding agent. The recordings are of our own servers and our own traffic. Licence: Apache 2.0.
