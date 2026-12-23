# whodunit

Ask a server that is running who changed a value a minute ago, and get the line of code that did it.

```
$ whodunit record -machine mch_... -- /root/victim
$ whodunit ask 'sessions[17].quota'
sessions[17].quota is 16961 (4 bytes at 0x5612e74533a8) at the last point, 10:34:54.221
it became 16961 between 10:34:35.220 and 10:34:36.219 (8 forks, 3.1 s)
...
sessions[17].quota was set to 16961 by rename_session at victim.c:15
while the server had packet 25825, sent at 10:34:35.567: "N 17 xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxAB\n" from 10.9.0.1:51946
checked: 3 of 3 replays, the same value and the same replies as the real machine; the rest of its state was not compared (-check); 8.6 s in all
```

It is built on [virtax](https://virtax.dev), which can take a point (memory and disk) of a running machine and start
more machines from it.

## How it works

1. `record` runs the server under a small agent inside a virtax machine. Every packet goes through the agent, which
   numbers it. Each second whodunit shuts the agent's gate, takes a point and opens the gate again. The packet numbers
   live in the agent's memory, so a point knows by itself which packet comes next.
2. `ask` looks up the variable in a fork of the last point, never in the live server, and bisects over the points with
   more forks to find the second in which it changed.
3. It forks the point before that second, puts a hardware watchpoint on the variable and gives the fork the recorded
   packets again. A fork's kernel picks new sequence numbers for new TCP connections, so acknowledgements, selective
   acknowledgements and echoed timestamps are rewritten, and a packet waits until the fork has said everything the real
   server had said by then.
4. The next real point is the answer sheet. A line is named only when three replays agree, their replies match the
   recording byte for byte, and the variable ends with the value it has in the next real point. Otherwise the answer is
   "not proven".

Matching replies do not prove that all of the server's state matches: see the control below. Give `-check` a command
that prints the state (for Redis, `redis-cli debug digest`) for a stronger check.

## State

Work in progress for the virtax hackathon, begun 23 December 2026. All code here was written during the event, most of
it by an AI coding agent. The recordings are of our own servers and our own traffic.

virtax sends its maker an hourly usage report unless a licence turns it off.

## Measured on 23 December

One m8i.xlarge on AWS, virtax 0.1.19, a guest with 2 processors and 1 GiB. Redis 8.0.2.

**Do replays end where the real server did?** Windows of one second between two points, compared by `DEBUG DIGEST` and
by every byte of the replies.

| traffic | windows the same |
|---|---|
| one client, 2,000 requests/s | 31 of 31 |
| four clients at once, 4,800 requests/s | 30 of 30, then 29 of 29 |
| control: one byte of one request changed in each window | 0 of 29 |

In 27 of the 29 control windows only the digest showed the change; the replies were the same.

**The planted bug** (`examples/victim.c`, about 1,000 requests/s): right line and right request in 4 of 4 recordings,
8 to 9 seconds each.

**What it costs**, redis-benchmark flat out with 50 connections, median of 3 runs:

| in the same guest | SET/s | GET/s | longest wait |
|---|---|---|---|
| plain | 106,157 | 118,694 | 5 ms |
| AddressSanitizer build | 69,469 | 82,679 | 11 ms |
| rr 5.10.0 | 1,408 | 1,408 | 155 ms |
| whodunit, no points | 80,906 | 82,988 | 5 ms |
| whodunit, a point every 5 s | 71,124 | 74,030 | 127 ms |
| whodunit, a point every second | 49,863 | 40,225 | 106 ms |

**Where the others are better.** rr runs in the same guest and names the same line for the planted bug. It took 46 s
against 8.6 s, but at 1,000 requests/s it kept up without a pause (longest wait 5 ms, where whodunit's points cost about
50 to 90 ms each), its trace was 5 MB, and it replays every instruction where whodunit replays only the network. Its low
top speed is partly this machine: on the box itself, one level of virtualization less, it did about 6,000/s against
180,000/s plain. We have not tried it on bare metal. AddressSanitizer did not report this overflow, which stays inside one
struct; `-D_FORTIFY_SOURCE=3` stops the program at it.

## Limits today

- 60 points in one recording: a virtax machine's memory has at most 64 layers and each point holds all those below it.
- A full storage pool stops the recorded server. Watch `vx cluster totals`.
- The log is not bounded: 1.9 GB for 6 million packets each way.
- Keys that expire, servers with several threads or processes, and servers that open connections themselves are not tested.
- The variable must be 1, 2, 4 or 8 aligned bytes, and gdb must be in the machine.
