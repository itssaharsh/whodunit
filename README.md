# whodunit

Ask a server that is running who changed a value a minute ago, and get the line of code that did it.

```
$ whodunit record -machine mch_... -- /root/victim
$ whodunit ask 'sessions[17].quota'
sessions[17].quota is 16961 (4 bytes at 0x55a8fbdf53a8) at the last point, 13:41:24.653
it became 16961 between 13:41:18.652 and 13:41:19.653 (7 forks, 2.9 s)
replay 1: rename_session at victim.c:15; 1096 packets, 19 new connections, 0 forced, replies 10401 of 10401 bytes the same, 0.2 s; 3.6 MB of memory, 0 words differ
...
sessions[17].quota was set to 16961 by rename_session at victim.c:15
...
while the server had packet 27217, sent at 13:41:19.105: "N 17 xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxAB\n" from 10.9.0.1:58806
checked: 3 of 3 replays ended as the real machine did: the same replies and the same writable memory, word for word; 6.6 s in all
```

It is built on [virtax](https://virtax.dev), which can take a point (memory and disk) of a running machine and start
more machines from it.

## How it works

1. `record` runs the server under a small agent inside a virtax machine. Every packet goes through the agent, which
   numbers it. Each second whodunit shuts the agent's gate, takes a point and opens the gate again.
2. A small library, loaded into the server with `LD_PRELOAD`, writes down each answer the server gets from outside its
   own memory: the time, which connections are ready, how many bytes a read gave, random numbers, and which thread got a
   mutex first.
3. `ask` looks up the variable in a fork of the last point, never in the live server, and bisects over the points with
   more forks to find the second in which it changed.
4. It forks the point before that second, puts a hardware watchpoint on the variable, and gives the fork the recorded
   packets and the recorded answers again, in the same order.
5. The next real point is the answer sheet. A line is named only when three replays agree, every reply byte matches the
   recording, and **the server's writable memory ends the same as in the next real point, word for word**. Otherwise the
   answer is "not proven".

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
| unchanged, a point every second | 28 of 28, then 59 of 59 (a run of 60 s) |
| keys that expire (3,899 did during the run) | 29 of 29 |
| 150 s, so three chapters (see below) | 32 of 32, two of them about a minute long with 316,184 and 299,067 packets |
| control: one byte of one request changed in each window | 2 of 59, both rightly (see below) |

In all 57 control windows that were caught, only the memory showed the change: every reply byte was the same. We traced the
two that still match: in both, the changed `SET` is followed, before the window ends, by another client's `SET` of the
same key, so nothing of the change is left and "the same" is the right answer. In none of the 57 did that happen.

**The planted bug** (`examples/victim.c`, about 1,000 requests a second): right line and right request in 3 of 3
recordings, 6.4 to 7.0 s each, with 0 words different in all 9 replays.

**What it costs**, redis-benchmark flat out with 50 connections, median of 3 runs of 200,000 requests:

| in the same kind of guest | SET/s | GET/s | longest wait |
|---|---|---|---|
| plain | 119,261 | 120,192 | 7 ms |
| whodunit, no points | 73,855 | 77,610 | 7 ms |
| whodunit, a point every 5 s (600,000 requests, so that points fall into each run) | 66,476 | 65,096 | 425 ms |
| whodunit, a point every second | 41,169 | 33,596 | 162 ms |
| measured in the morning, when plain was 106,157 and 118,694: | | | |
| AddressSanitizer build | 69,469 | 82,679 | 11 ms |
| rr 5.10.0 | 1,408 | 1,408 | 155 ms |

At 4,800 requests a second the server heard nothing for 43 to 71 ms at a point (median of each run), 240 ms at worst.

**Where the others are better.** rr runs in the same guest and names the same line for the planted bug. It took 46 s
against about 7 s, but at 1,000 requests a second it kept up without a pause (longest wait 5 ms, where each of whodunit's
points costs 40 to 100 ms), its trace was 5 MB, and it replays every instruction, where whodunit replays what the server
is told and checks how it ends. Its low top speed is partly this machine: on the box itself, one level of virtualization
less, it did about 6,000/s against 180,000/s plain. We have not tried it on bare metal. AddressSanitizer did not report
this overflow, which stays inside one struct; `-D_FORTIFY_SOURCE=3` stops the program at it.

## It must not hurt the server it watches

- **Storage.** A full virtax pool makes every disk wait, the recorded server's too. whodunit stops taking points while
  there is still room for two, says `NO MORE POINTS`, and the server runs on. We filled a pool up to that mark on
  purpose, and in a second run the worker's own disk: both times points stopped and the server kept answering, flat out,
  with no wait over 240 ms.
- **The log.** `-log` limits it (4 GB unless you say otherwise). The oldest part goes first, with its point, and `ask`
  says which time is still covered.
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
- Only Redis and the small example server have been tried. Servers that open connections themselves are not tested.
- Each capture keeps about 64 MiB of the pool until the machine is replaced, also after its point is removed (measured
  with 60 captures). A point every second would by that use up a 160 GiB pool in about 25 minutes; then points stop.
- The wait at a point grows with the pool: a median of 171 ms with about 90 of 160 GiB in use.
- After 30 chapters, about 23 minutes at a point per second, the recording starts over. No run of ours was that long.
- The variable must be 1, 2, 4 or 8 aligned bytes, and gdb must be in the machine.

## Build and run

Go, gcc and make on Linux x86-64: `make`, then `make test`. whodunit runs on a virtax worker, next to `vx`, and needs the
right to make a network device: `sudo setcap cap_net_admin+ep whodunit`.

- `whodunit prove` replays every window of a recording; with `-spoil` it changes a byte in each and has to find it.
- `-check COMMAND` adds a check of your own, such as `redis-cli debug digest`.
- `whodunit forget` removes a recording and its points.

## State

Made for the virtax hackathon, begun 23 December 2026. All code here was written during the event, most of it by an AI
coding agent. The recordings are of our own servers and our own traffic. Licence: Apache 2.0.

virtax sends its maker an hourly usage report unless a licence turns it off.
