# Measurements

All of 23 and 24 December 2026. The raw output is in [results/](../results/), and every row below comes from `python3 results/tables.py`.
The scripts are `results/measure.sh`, `long/`, `bugs/` and `unseen/`. Each output begins with the build that made it:

| build, sha256 | commit | what it was measured for |
|---|---|---|
| c674c9d | 983dbb3 | the six unseen mistakes, the first run |
| 1c30c18 | db352c3 | the six older recordings of ten minutes, 1 to 3 |
| 1e4f0a7 | fb4cfc3 | the six older recordings of ten minutes, 4 to 6 |
| 0e5f52d | 0a04e53 | the six unseen mistakes, the second run; recordings of ten minutes 1 to 5 |
| 5898ebc | c98cd43 | the four fresh mistakes, both runs |
| ae76895 | f79a79a | everything else; rr's runs do not use whodunit |

In between are the faults that measuring found ([failures.md](failures.md)), and new parts: ask names the request, looks for a value that went away
and came back, notices when two threads write at the same moment, and can leave a client out.

**Where.** One m8i.xlarge on AWS (4 processors, 16 GiB) with virtax 0.1.19 on one server, so everything here runs one level of
virtualization deeper than on a server of your own. The recorded machine has 2 processors, 1 GiB and Debian 13. The clients run
on the host.

## Ten minutes at 20,000 requests a second

| run | build | requests | a second | snapshots | the last one | the load ended | the line whodunit named | the request it named | the number without that client | words different | answer after |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | 0e5f52d | 11,998,667 | 19,997 | 604 | 05:01:55.409 | 05:01:53.301 | `spopWithCountCommand`, t_set.c:432 | `SPOP colours 1000000000`, right | - | 0 | 343.9 s |
| 2 | 0e5f52d | 12,000,000 | 20,000 | 604 | 05:18:00.098 | 05:17:58.126 | `spopWithCountCommand`, t_set.c:432 | `SPOP colours 1000000000`, right | - | 0 | 347.2 s |
| 3 | 0e5f52d | 12,000,000 | 20,000 | 604 | 05:34:08.229 | 05:34:06.449 | `spopWithCountCommand`, t_set.c:432 | `SPOP colours 1000000000`, right | - | 0 | 348.6 s |
| 4 | 0e5f52d | 12,000,000 | 20,000 | 604 | 05:50:18.841 | 05:50:16.892 | `spopWithCountCommand`, t_set.c:432 | `SPOP colours 1000000000`, right | - | 0 | 355.4 s |
| 5 | 0e5f52d | 11,994,288 | 19,990 | 603 | 06:06:35.176 | 06:06:32.760 | `spopWithCountCommand`, t_set.c:432 | `SPOP colours 1000000000`, right | - | 0 | 356.9 s |
| 6 | ae76895 | 12,000,000 | 20,000 | 604 | 07:49:21.531 | 07:49:19.615 | `spopWithCountCommand`, t_set.c:432 | `SPOP colours 1000000000`, right | 2,139,056 | 0 | 365.1 s |
| 7 | ae76895 | 11,993,953 | 19,989 | 604 | 08:06:20.936 | 08:06:18.787 | `spopWithCountCommand`, t_set.c:432 | `SPOP colours 1000000000`, right | 2,142,912 | 0 | 373.8 s |
| 8 | ae76895 | 11,999,136 | 19,998 | 604 | 08:23:26.183 | 08:23:24.175 | `spopWithCountCommand`, t_set.c:432 | `SPOP colours 1000000000`, right | 2,140,163 | 0 | 379.3 s |
| 9 | ae76895 | 11,995,154 | 19,991 | 604 | 08:40:37.611 | 08:40:35.442 | `spopWithCountCommand`, t_set.c:432 | `SPOP colours 1000000000`, right | 2,145,440 | 0 | 381.6 s |
| 10 | ae76895 | 11,995,834 | 19,993 | 604 | 08:57:50.453 | 08:57:48.325 | `spopWithCountCommand`, t_set.c:432 | `SPOP colours 1000000000`, right | 2,139,144 | 0 | 381.9 s |

The question is `server.dirty > 1000000000`, fixed [before the first of these runs](https://github.com/itssaharsh/whodunit/commit/92faff6). The number grows
by about 18,000 a second under this load, and is written in 85 lines in 19 files
(`grep -E "server\.dirty *(\+\+|--|\+=|-=|=[^=])"`). The load asks for 20,000 requests a second over 50 connections and waits for each answer. The snapshots stopped
after the load did, so the question really is asked from the end. The answer lies in one window of half a minute with about 600,000 packets, which
is replayed three times. The number without that client is that of one more copy, at the end of the same window; the time for it is not in the last column.
virtax's pool held 44 GiB more after a recording than before it.

rr on the same server, load and request, without whodunit. The debugger is asked from the start on, because backwards from the end it would first stop at
hundreds of thousands of later writes; we did not try that:

| requests it let through | a second | trace | the line rr named | answer after, asked from the start |
|---|---|---|---|---|
| 844,211 | 1,407 | 78 MB | `spopWithCountCommand`, t_set.c:437 | 252.2 s |

**Six older recordings** (`results/long/whodunit-1.txt` to `-6.txt`, builds 1c30c18 and 1e4f0a7) had an easier question: who set Redis 4.0.10's
`server.maxidletime`, which only one line writes while the server runs. The line is right in all six, after 88 to 162 seconds. **The request that they
name is wrong in all six:** it is the newest packet that the server had been given, and not the CONFIG SET. The outputs stay as they are. There rr
let 1,391 requests a second through, and named the same line after 1,557 seconds backwards from the end or 129 forwards from the start.

## The mistakes it was not built on, again

[unseen/](../unseen/README.md) and [fresh/](../fresh/README.md) say what the lists are and what the words mean. The first run of each counts. The second run of
the six came after whodunit had learned to name requests, the third after two more changes that the second had shown to be needed.

| server | first run, the one that counts | second run | third run, on the final code | the request it named |
|---|---|---|---|---|
| Redis 6.2.6 | writer only, 7.4 s | writer only, 9.0 s | writer only, 7.9 s | `DECRBY x -9223372036854775808` |
| Redis 7.2.6 | pass, 8.4 s | pass, 8.6 s | pass, 8.9 s | `XREADGROUP GROUP g c COUNT 1 STREAMS s >` |
| Valkey 8.0.1 | not named | not named | pass, 34.2 s | `FUNCTION RESTORE \xf5@P#!lua name=lib1\n...` |
| Mosquitto 2.1.4 | not named | not named | pass, 31.9 s | `\x10\r\x00\x04MQTT\x04\x00\x00<\x00\x01c` |
| memcached 1.5.22 | pass, 8.3 s | not named | pass, 8.6 s | a new connection |
| beanstalkd 1.4.6 | writer only, 7.5 s | writer only, 7.8 s | writer only, 8.2 s | `put 0 0 0 1 a` |

| server | the mistake | the public fix changed | first run, the one that counts | second run | the line it named then | the request it named then |
|---|---|---|---|---|---|---|
| memcached 1.4.33 | cache_memlimit 5000 is answered OK, and the limit is 904 MB | [`process_memlimit_command`](https://github.com/memcached/memcached/commit/14595cce05304c611e160042c7c5d11f84ff150e) | writer only | writer only, 8.0 s | `do_slabs_adjust_mem_limit`, slabs.c:605 | `cache_memlimit 5000` |
| Redis 7.2.4 | a client that waits at most 5 seconds for news waits 8, because a message that is not for it starts its time anew | [`blockForKeys`](https://github.com/redis/redis/pull/13004) | not named (a write before the mistake) | pass, 8.8 s | `blockForKeys`, blocked.c:373 | `XADD s * f v` |
| Redis 4.0.14 | after one EXEC with two commands in it, INFO says that EXEC was called three times | [`call`](https://github.com/redis/redis/commit/d6aeca862cb8a90adb0bf49ff2a002f81606d7e4) | not named | pass, 7.5 s | `call`, server.c:2263 | `EXEC` |
| Mosquitto 2.0.16 | the broker tells a client that it may have 20 unfinished messages, and keeps a limit of 1 | [`context__init`](https://github.com/eclipse-mosquitto/mosquitto/commit/28d96d8ebca9f6bdb7f272f1095760953e62d828) | not named | pass, 7.4 s | `context__init`, context.c:86 | a new connection |

The first run of these four met a full storage pool: about thirty trial recordings in the same machine had left too little room, so the snapshots
stopped before the mistake (16, 17) or never began (18). whodunit said so each time. The second run is the same program on a machine with room.

## Does a copy end as the real server did?

Redis 8.0.2, four clients at once, with connections that come and go. A window is the time between two snapshots; it counts as the same if
every reply byte and every word of the server's writable memory are.

| 4,800 requests a second | the same | packets in the longest | keys expired |
|---|---|---|---|
| a minute, unchanged | 30 of 30 | 166,370 |  |
| the minute again, one byte of one request changed in each | 0 of 30 | 166,370 |  |
| half a minute with keys that expire | 29 of 29 | 17,110 | 4103 |
| 150 seconds, so with old snapshots thinned out | 33 of 33 | 166,218 |  |

After 30 snapshots only the first of them stays, so the longest windows are half a minute. For the second row one byte of one SET request was
changed in every window, and whodunit noticed it in all 30.

Higher rates, 50 connections, the first eight windows of each recording:

| requests a second, asked for | reached | the same | pause at a snapshot, median |
|---|---|---|---|
| 10,000 | 9,888 | 8 of 8 | 63 ms |
| 20,000 | 19,789 | 8 of 8 | 70 ms |
| 30,000 | 29,462 | 8 of 8 | 73 ms |
| 50,000 | 38,127 | 8 of 8 | 74 ms |

## What it costs

|  | SET/s | GET/s | longest wait |
|---|---|---|---|
| plain | 109,230 | 117,925 | 4 ms |
| AddressSanitizer | 70,771 | 86,543 | 9 ms |
| rr 5.10.0 | 1,408 | 1,419 | 153 ms |
| whodunit, every 1h | 71,531 | 77,220 | 20 ms |
| whodunit, every 5s | 68,018 | 64,458 | 156 ms |
| whodunit, every 1s | 42,096 | 34,014 | 147 ms |
| on the host itself: plain | 175,644 | 173,110 | 1 ms |
| on the host itself: rr 5.10.0 | 7,133 | 7,189 | 57 ms |

"Every 1h" is the recording without any snapshot: it costs 35% of the SETs. A
snapshot every second costs much more than its waits alone. We did not look into why. The longest wait is for one request.

## The planted bug

`examples/victim.c` copies a name that is too long over the number behind it. About 1,000 requests a second for 28 seconds, set off at three
moments.

| whodunit, right line | answers after | rr, one run |
|---|---|---|
| 3 of 3 | 16.5 s, 16.5 s, 16.5 s | 25.6 s |

`make demo` does this once and removes everything again.

## rr and Undo

rr 5.10.0 names the same lines as whodunit: in the planted bug, in the six bugs of [history.md](history.md) and in the ten minutes above. Its
recordings are smaller, and it needs no virtual machine. It runs one thread at a time and stops at each system call, which costs a server under
load most of its speed. On the host itself, without the second level of virtualization, it is about five times as fast as in the machine (the last two rows of the table above).

We have not tried Undo; what the README says of it is from its documentation.

## What the comparison leaves out

A place is left out only for a reason known before anything is compared, never because it differs. Every answer prints this list
with the number of bytes, and how many words differed there.

| left out | why |
|---|---|
| stack below the end of each thread's stack, where that is so in both machines | leftovers of calls that are over; no program may read them |
| 32 bytes per thread (rseq) | the kernel writes there which processor the thread runs on |
| the buffer of a call that had not come back at the snapshot, if the kernel had filled it already | the data belongs after the snapshot |
| the stacks, the file and the data of whodunit's own library | they hold the answers it writes down, not the server's memory |

Not looked at: read-only memory, processor registers, the disk, the kernel's own memory, and other processes than the
one whodunit started.
