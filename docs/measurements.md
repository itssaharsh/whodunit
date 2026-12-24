# Measurements

All of 23 and 24 December 2026. The raw output is in [results/](../results/), and every row below comes from `python3 results/tables.py`.
The scripts are `results/measure.sh`, `long/`, `bugs/` and `unseen/`. Each output begins with the build that made it:

| build, sha256 | commit | what it was measured for |
|---|---|---|
| c674c9d | 983dbb3 | the six unseen mistakes, one run each |
| 1c30c18 | db352c3 | the first three recordings of ten minutes |
| 1e4f0a7 | fb4cfc3, the code as it is now | everything else; rr's runs do not use whodunit |

Between the first two only the text of one message changed. Between the last two are three faults that these measurements
found; they are the last three in [failures.md](failures.md). How `ask` looks for a second and a line is the same in all three.

**Where.** One m8i.xlarge on AWS (4 processors, 16 GiB) with virtax 0.1.19 on one server, so everything here runs one level of
virtualization deeper than on a server of your own. The recorded machine has 2 processors, 1 GiB and Debian 13. The clients run
on the worker.

## Ten minutes at 20,000 requests a second

| run | build | requests | a second | points | the last one | the load ended | the line whodunit named | words different | answer after |
|---|---|---|---|---|---|---|---|---|---|
| 1 | 1c30c18 | 11,995,831 | 19,993 | 604 | 21:02:33.108 | 21:02:30.589 | `configSetCommand`, config.c:1059 | 0 | 128.0 s |
| 2 | 1c30c18 | 11,992,976 | 19,988 | 604 | 21:15:01.139 | 21:14:58.928 | `configSetCommand`, config.c:1059 | 0 | 125.2 s |
| 3 | 1c30c18 | 11,993,312 | 19,988 | 604 | 21:27:27.081 | 21:27:24.894 | `configSetCommand`, config.c:1059 | 0 | 123.0 s |
| 4 | 1e4f0a7 | 12,000,000 | 20,000 | 604 | 01:03:27.297 | 01:03:25.353 | `configSetCommand`, config.c:1059 | 0 | 88.0 s |
| 5 | 1e4f0a7 | 11,993,274 | 19,988 | 603 | 01:15:15.359 | 01:15:13.261 | `configSetCommand`, config.c:1059 | 0 | 162.4 s |
| 6 | 1e4f0a7 | 11,996,431 | 19,994 | 604 | 01:28:19.737 | 01:28:17.730 | `configSetCommand`, config.c:1059 | 0 | 158.6 s |

The load asks for 20,000 requests a second over 50 connections and waits for each answer. The points stopped after the load did, so the
question really is asked from the end. The answer lies in one window of half a minute with about 600,000 packets, which is replayed three
times.

rr on the same server, load and wrong setting, seed 5, without whodunit:

| requests it let through | a second | trace | the line rr named | backwards from the end | forwards from the start |
|---|---|---|---|---|---|
| 834,942 | 1,391 | 75 MB | `configSetCommand`, config.c:1059 | 1556.7 s | 129.2 s |

Under rr an answer took 35.6 ms (median) instead of 0.9 ms. Of the 1,557 seconds rr needed 642 to come to the end of its recording; then it went
backwards. Asked from the start it stops at the statement after the write, line 1061. That is quick because the wrong setting came in
minute two. Backwards one need not know when it was.

## Does a copy end as the real server did?

Redis 8.0.2, four clients at once, with connections that come and go. A window is the time between two points; it counts as the same if
every reply byte and every word of the server's writable memory are.

| 4,800 requests a second | the same | packets in the longest | keys expired |
|---|---|---|---|
| a minute, unchanged | 30 of 30 | 166,494 |  |
| the minute again, one byte of one request changed in each | 0 of 30 | 166,494 |  |
| half a minute with keys that expire | 29 of 29 | 16,954 | 4112 |
| 150 seconds, so with old points thinned out | 33 of 33 | 166,824 |  |

After 30 points only the first of them stays, so the longest windows are half a minute. For the second row one byte of one SET request was
changed in every window, and whodunit noticed it in all 30.

Higher rates, 50 connections, the first eight windows of each recording:

| requests a second, asked for | reached | the same | pause at a point, median |
|---|---|---|---|
| 10,000 | 9,885 | 8 of 8 | 62 ms |
| 20,000 | 19,790 | 8 of 8 | 67 ms |
| 30,000 | 29,677 | 8 of 8 | 70 ms |
| 50,000 | 37,223 | 8 of 8 | 75 ms |

## What it costs

|  | SET/s | GET/s | longest wait |
|---|---|---|---|
| plain | 107,933 | 116,891 | 7 ms |
| AddressSanitizer | 70,947 | 83,857 | 13 ms |
| rr 5.10.0 | 1,402 | 1,413 | 152 ms |
| whodunit, every 1h | 68,143 | 77,489 | 16 ms |
| whodunit, every 5s | 69,444 | 65,236 | 147 ms |
| whodunit, every 1s | 42,391 | 33,801 | 134 ms |
| on the worker: plain | 172,911 | 168,161 | 3 ms |
| on the worker: rr 5.10.0 | 7,082 | 7,124 | 57 ms |

"Every 1h" is the recording without any snapshot: it costs 37% of the SETs. A
snapshot every second costs much more than its waits alone. We did not look into why. The longest wait is for one request.

## The planted bug

`examples/victim.c` copies a name that is too long over the number behind it. About 1,000 requests a second for 28 seconds, set off at three
moments.

| whodunit, right line | answers after | rr, one run |
|---|---|---|
| 3 of 3 | 16.1 s, 15.9 s, 15.9 s | 25.8 s |

```
vx machine fs write $MACHINE /root/victim.c --input examples/victim.c
vx machine exec $MACHINE -- sh -c 'apt-get install -y gcc libc6-dev && gcc -g -O1 -fno-stack-protector -D_FORTIFY_SOURCE=0 -o /root/victim /root/victim.c'
./whodunit record -machine $MACHINE -for 30s -- /root/victim > said & until grep recording said; do sleep .2; done
python3 examples/victim_load.py 1 25 12; wait
./whodunit ask 'sessions[17].quota'
```

## rr and Undo

rr 5.10.0 names the same lines as whodunit: in the planted bug, in the six bugs of [history.md](history.md) and in the ten minutes above. Its
recordings are smaller, and it needs no virtual machine. It runs one thread at a time and stops at each system call, which costs a server under
load most of its speed. On the worker itself, without the second level of virtualization, it is about five times as fast as in the machine.

We have not tried Undo; what the README says of it is from its documentation.

## What the comparison leaves out

A place is left out only for a reason known before anything is compared, never because it differs. Every answer prints this list
with the number of bytes, and how many words differed there.

| left out | why |
|---|---|
| stack below the end of each thread's stack, where that is so in both machines | leftovers of calls that are over; no program may read them |
| 32 bytes per thread (rseq) | the kernel writes there which processor the thread runs on |
| the buffer of a call that had not come back at the point, if the kernel had filled it already | the data belongs after the point |
| the stacks, the file and the data of whodunit's own library | they hold the answers it writes down, not the server's memory |

Not looked at: read-only memory, processor registers, the disk, the kernel's own memory, and other processes than the
one whodunit started.
