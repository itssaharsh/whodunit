# Measurements

All of 23 to 25 December 2026. The raw output is in [results/](../results/), and every row below comes from `python3 results/tables.py`.
The scripts are `results/measure.sh`, `long/`, `bugs/` and `unseen/`. Each output begins with the build that made it:

| build, sha256 | commit | what it was measured for |
|---|---|---|
| c674c9d | 983dbb3 | the six unseen mistakes, the first run |
| 1c30c18 | db352c3 | the six older recordings of ten minutes, 1 to 3 |
| 1e4f0a7 | fb4cfc3 | the six older recordings of ten minutes, 4 to 6 |
| 0e5f52d | 0a04e53 | the six unseen mistakes, the second run; recordings of ten minutes 1 to 5 |
| 5898ebc | c98cd43 | the four fresh mistakes, both runs |
| ae76895 | f79a79a | recordings of ten minutes 6 to 10, the six unseen mistakes for the third time, the six bugs, windows at higher rates, planted bug, failures, full storage; rr's runs do not use whodunit |
| 47c109a | 07abb88 | recordings of ten minutes 11 to 15, the ten old mistakes, one more planted bug, `make demo`, two recordings in one machine, windows, speed |
| 438e5bf | 2ab729b | the ten public fixes, the first run |
| 573b8b4 | 38d0532 | recordings of ten minutes 16 to 20, the ten old mistakes, the ten public fixes again, `make demo` |
| c911ee2 | 25bc80f, the current version | recordings of ten minutes 21 to 25, the ten old mistakes twice, the ten public fixes for the third time, windows, `make demo`; and small checks: [asking while the recording runs](../results/long/while-recording.txt), the time to read the log, twelve more of mistake 12 |

In between came fixes and new parts: ask names the request, looks for a value that went away and came back, notices when two threads write at the
same moment, and can leave a client out. The last one, `ask -without`, is all that the program of f79a79a has more than that of c98cd43. 07abb88
has the fixes of a code review: ask finds the newest change and not some earlier one, reads C++ names, and refuses a `float`. 38d0532 has `ask -try`, which
touches neither the recording nor the comparison, so windows and speed were not measured again. 25bc80f [answers faster](#faster-answers-about-a-moment-long-ago) about a moment
long ago; that changed the replay and not the recording, so windows were measured again and speed was not. Outputs of earlier
builds that led to a fix are in `results/failures/`, with the build in their names.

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
| 11 | 47c109a | 12,000,000 | 20,000 | 604 | 14:39:09.266 | 14:39:07.446 | `spopWithCountCommand`, t_set.c:432 | `SPOP colours 1000000000`, right | 2,141,118 | 0 | 335.1 s |
| 12 | 47c109a | 12,000,000 | 20,000 | 604 | 14:55:32.731 | 14:55:30.828 | `spopWithCountCommand`, t_set.c:432 | `SPOP colours 1000000000`, right | 2,142,265 | 0 | 342.1 s |
| 13 | 47c109a | 12,000,000 | 20,000 | 604 | 15:12:04.543 | 15:12:02.631 | `spopWithCountCommand`, t_set.c:432 | `SPOP colours 1000000000`, right | 2,142,928 | 0 | 343.6 s |
| 14 | 47c109a | 11,998,636 | 19,997 | 604 | 15:28:37.665 | 15:28:35.611 | `spopWithCountCommand`, t_set.c:432 | `SPOP colours 1000000000`, right | 2,144,677 | 0 | 354.6 s |
| 15 | 47c109a | 12,000,000 | 20,000 | 604 | 15:45:22.191 | 15:45:20.283 | `spopWithCountCommand`, t_set.c:432 | `SPOP colours 1000000000`, right | 2,143,506 | 0 | 357.4 s |
| 16 | 573b8b4 | 11,998,400 | 19,997 | 604 | 20:02:28.802 | 20:02:27.210 | `spopWithCountCommand`, t_set.c:432 | `SPOP colours 1000000000`, right | 2,137,323 | 0 | 362.3 s |
| 17 | 573b8b4 | 12,000,000 | 20,000 | 604 | 20:32:42.420 | 20:32:40.511 | `spopWithCountCommand`, t_set.c:432 | `SPOP colours 1000000000`, right | 2,144,732 | 0 | 380.9 s |
| 18 | 573b8b4 | 11,993,899 | 19,989 | 604 | 20:49:52.985 | 20:49:50.583 | `spopWithCountCommand`, t_set.c:432 | `SPOP colours 1000000000`, right | 2,143,142 | 0 | 375.0 s |
| 19 | 573b8b4 | 11,993,115 | 19,988 | 603 | 21:06:57.753 | 21:06:55.522 | `spopWithCountCommand`, t_set.c:432 | `SPOP colours 1000000000`, right | 2,139,932 | 0 | 379.1 s |
| 20 | 573b8b4 | 12,000,000 | 20,000 | 604 | 21:24:07.984 | 21:24:06.765 | `spopWithCountCommand`, t_set.c:432 | `SPOP colours 1000000000`, right | 2,142,509 | 0 | 379.4 s |
| 21 | c911ee2 | 11,997,292 | 19,995 | 604 | 23:06:24.855 | 23:06:25.318 | `spopWithCountCommand`, t_set.c:432 | `SPOP colours 1000000000`, right | 1,702,619 | 0 | 57.9 s |
| 22 | c911ee2 | 11,993,830 | 19,989 | 604 | 23:33:59.862 | 23:34:00.648 | `spopWithCountCommand`, t_set.c:432 | `SPOP colours 1000000000`, right | 1,708,363 | 0 | 61.9 s |
| 23 | c911ee2 | 11,993,406 | 19,989 | 603 | 23:51:36.826 | 23:51:37.456 | `spopWithCountCommand`, t_set.c:432 | `SPOP colours 1000000000`, right | 1,710,419 | 0 | 62.3 s |
| 24 | c911ee2 | 11,992,889 | 19,988 | 604 | 00:09:20.811 | 00:09:21.630 | `spopWithCountCommand`, t_set.c:432 | `SPOP colours 1000000000`, right | 1,711,984 | 0 | 59.9 s |
| 25 | c911ee2 | 11,993,691 | 19,989 | 604 | 00:27:03.098 | 00:27:03.708 | `spopWithCountCommand`, t_set.c:432 | `SPOP colours 1000000000`, right | 1,709,909 | 0 | 59.2 s |

The mistake is number 4 of [the six it was built on](#the-six-bugs-it-was-built-on). The question is `server.dirty > 1000000000`, fixed [before the first of these runs](https://github.com/itssaharsh/whodunit/commit/92faff6). The number grows
by about 18,000 a second under this load, and is written in 85 lines in 19 files
(`grep -E "server\.dirty *(\+\+|--|\+=|-=|=[^=])"`). The load asks for 20,000 requests a second over 50 connections and waits for each answer. The snapshots stopped
after the load did, so the question really is asked from the end. The answer lies in one window of half a minute with about 600,000 packets, which
was replayed three times up to run 20; [since then](#faster-answers-about-a-moment-long-ago) one second of it is. The number without that client is that of one more copy, at the end of the same window; the time for it is not in the last column.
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

## Faster answers about a moment long ago

whodunit thins out old snapshots to one for every half minute, so a question about a moment long ago means half a minute of traffic. Up to
build 573b8b4 that half minute was replayed three times with the variable watched, which takes five to six minutes at 20,000 requests a second.
Now it is replayed once, without watching, in a copy that stops wherever a snapshot was. There virtax takes a snapshot of the copy before and
after the change, the copy goes on to the end and must be what the real machine was, and only that second is replayed three times with the variable watched.

**The aim and the rule, written before the first counted run.** The aim: after ten minutes at 20,000 requests a second the answer comes within two
minutes, with the same line and the same request as before.

- Five new recordings of ten minutes, 21 to 25, with the load, the mistake and the question of the runs before. Each is asked by the new program first
  and then by build 573b8b4, so both times are of the same recording. A run is right if it names `spopWithCountCommand`, t_set.c:432, and the SPOP of the client that sent it,
  and if no word of memory and no byte of the replies differs in any copy that is compared. The time is the one that whodunit prints.
- The ten old mistakes twice, one run each: with a snapshot every second as before, and with one every 200 ms, so that the snapshots around the mistake are gone when the question comes.
  The lines must be the ten lines of before. In 10 and 11 the wrong value was there before, went away and came back in a moment, so there we expect that whodunit says so and replays the whole step.
- The ten public fixes, the windows between two snapshots, `make demo` and the public run once more, because the replay was changed.
- Every run is in `results/` and below, whatever it shows. If the program has to be changed after a counted run, that run stays here and all of them are done again.

**What came out**, 24 December, 22:39 UTC and later, build c911ee2, which is commit 25bc80f. The program was not changed after the first of these runs. The five recordings, asked by both programs:

| run | packets in the half minute | in the second that is replayed three times | both name the same line and request | words different, new program | words different, build 573b8b4 | answer after, new program | answer after, build 573b8b4 |
|---|---|---|---|---|---|---|---|
| 21 | 604,320 | 20,107 | yes | 0 | 0 | 57.9 s | 342.5 s |
| 22 | 604,127 | 20,162 | yes | 0 | 0 | 61.9 s | 349.0 s |
| 23 | 605,223 | 20,097 | yes | 0 | 0 | 62.3 s | 356.8 s |
| 24 | 607,516 | 20,132 | yes | 0 | 0 | 59.9 s | 356.9 s |
| 25 | 603,290 | 20,162 | yes | 0 | 0 | 59.2 s | 359.1 s |

Five of five are right with both programs. The answer now comes after 58 to 62 seconds; the program before took 342 to 359 for the same recordings.

The ten old mistakes with a snapshot every 200 ms (`results/unseen/often.txt` and `results/fresh/often.txt`):

| server | the line whodunit named | the request it named | the same line as above | what was replayed three times, in packets | answer after |
|---|---|---|---|---|---|
| Redis 6.2.6 | `incrDecrCommand`, t_string.c:600 | `DECRBY x -9223372036854775808` | yes | one step of 111 in 3,187 | 15.1 s |
| Redis 7.2.6 | `streamReplyWithRange`, t_stream.c:1708 | `XREADGROUP GROUP g c COUNT 1 STREAMS s >` | yes | one step of 115 in 3,244 | 17.2 s |
| Valkey 8.0.1 | `functionsLibCtxClear`, functions.c:174 | `FUNCTION RESTORE \xf5@P#!lua name=lib1\n...` | yes | the whole step: the value came back in it | 24.1 s |
| Mosquitto 2.1.4 | `db__message_dequeue_first`, database.c:411 | `\x10\r\x00\x04MQTT\x04\x00\x00<\x00\x01c` | yes | the whole step: the value came back in it | 16.4 s |
| memcached 1.5.22 | `drive_machine`, memcached.c:6732 | a new connection | yes | one step of 102 in 3,443 | 19.4 s |
| beanstalkd 1.4.6 | `make_job_with_id`, job.c:144 | `put 0 0 0 1 a` | yes | one step of 258 in 10,857 | 17.3 s |
| memcached 1.4.33 | `do_slabs_adjust_mem_limit`, slabs.c:605 | `cache_memlimit 5000` | yes | one step of 106 in 3,171 | 15.4 s |
| Redis 7.2.4 | `blockForKeys`, blocked.c:373 | `XADD s * f v` | yes | one step of 102 in 3,231 | 12.6 s |
| Redis 4.0.14 | `call`, server.c:2263 | `EXEC` | yes | one step of 109 in 3,241 | 18.6 s |
| Mosquitto 2.0.16 | `context__init`, context.c:86 | a new connection | yes | one step of 54 in 1,786 | 17.8 s |

The other runs are in their own places below: [the ten with a snapshot every second](#ten-old-mistakes-in-released-servers), [the ten fixes](#does-the-fix-help), [the windows](#does-a-copy-end-as-the-real-server-did)
and [`make demo`](#the-planted-bug).

**Why runs 16 to 20 took longer than 11 to 15.** In all twenty a watched replay of the half minute took 98 to 103 seconds. What differs is the rest, 39 to 82 seconds: the program read
the whole log twice, 6 GB, and that depends on how much of the log the computer still has in its memory.
With a log of 1.0 GB that step took it 8.0 seconds when the log had to come from the disk, and 0.3 when it was in memory.
Now `ask` reads only the beginning of each part of the log for it: 0.25 and 0.02 seconds ([output](../results/long/reading.txt)).

## On virtax 0.1.24

virtax 0.1.24 is of 27 December. Up to 0.1.19 a machine with more than 64 layers of memory could not go on, and each snapshot is one, so whodunit thinned out all snapshots
but the newest 30. Since 0.1.20 virtax merges these layers under a machine's own snapshots. So whodunit now keeps every snapshot, a second apart, and thins out the oldest only
when virtax's storage runs short.

**The rule, written before the first counted run.** The program is the one of the commit that brings this text (95f23c6), on the same AWS machine as before.

- Five recordings of ten minutes, from 26 on, with the load, the mistake and the question of the runs before. A run is right if it names `spopWithCountCommand`, t_set.c:432, and the SPOP of
  the client that sent it, and if no word of memory and no byte of the replies differs in any copy that is compared. The time is the one that whodunit prints.
- The ten old mistakes and the ten public fixes once more, one run each, by the rules of [unseen/](../unseen/README.md) and [fixes/](../fixes/README.md); the lines must be the ten lines of before.
- The windows between two snapshots, also with snapshots half a minute apart, and `make demo`.
- Every run is in `results/` and below, whatever it shows. If the program has to be changed after a counted run, that run stays here and all of them are done again.

**What run 26 showed, and what was changed after it.** The line and the request were right and no word of memory differed, but Redis answered fewer than 20,000 requests a second, and the
answer took 110.2 seconds. A new snapshot kept the server waiting the longer the more snapshots there were: 69 ms with 10 of them, 94 with 70, about 200 with
270; and a copy took longer to start. On a [boxd](https://boxd.sh) machine with 8 processors it did not: 41 ms with 604. So now the oldest snapshots are also thinned out when the
last ten kept the server waiting for more than 80 ms (median). With that program, by the same rule and again committed before the first run:

- Five recordings on the AWS machine, 27 to 31, and everything else in the list above.
- Three on the boxd machine, 32 to 34, with virtax's storage large enough for every snapshot (200 GiB). It is asked for 20,000 requests a second too; how many it reaches is in the table.

**After run 27: it was the upgrade.** We had brought this machine from 0.1.19 to 0.1.24 at 09:01 UTC and began run 26 at 09:02 and run 27 at 09:55. virtax ends such an upgrade
[an hour after the last node has the new release](https://docs.virtax.dev/setup/upgrades), by raising its rules. Since then the same program on the same machine waits 41 ms at a snapshot, with 134 of them.
So 26 and 27 are of a machine whose upgrade was not finished. They stay in the table. The program stays as it is, and there is one more recording, 35, so that five are of a finished upgrade: 28 to 31 and 35.
The rest of the list, the ten old mistakes, the ten fixes, the windows and `make demo`, runs on the boxd machine, at the same time, so that it all ends sooner.

## Ten old mistakes in released servers

**The current version**, one run each: the six of [unseen/](../unseen/README.md) (`results/unseen/sixth.txt`) and the four of
[fresh/](../fresh/README.md) (`results/fresh/fifth.txt`). All are public mistakes with a public fix.

| server | the mistake | the line whodunit named | the public fix changed | the same function | answer after |
|---|---|---|---|---|---|
| Redis 6.2.6 | DECRBY x -9223372036854775808 on a key that holds 100000 is answered with a number far below zero | `incrDecrCommand`, t_string.c:600 | [`decrbyCommand`](https://github.com/redis/redis/pull/9577) | no, in the call chain | 8.3 s |
| Redis 7.2.6 | after an entry was deleted from a stream, XINFO GROUPS says that 3 entries are left to read; 2 are | `streamReplyWithRange`, t_stream.c:1708 | [`streamReplyWithRange`](https://github.com/redis/redis/pull/13338) | yes | 9.4 s |
| Valkey 8.0.1 | after FUNCTION RESTORE ... REPLACE with the same library, INFO says that functions use less memory than before | `functionsLibCtxClear`, functions.c:174 | [`functionsLibCtxClear`](https://github.com/valkey-io/valkey/pull/1255) | yes | 29.6 s |
| Mosquitto 2.1.4 | a client that got 20 queued messages of QoS 0 never gets a message of QoS 1 again: its send quota is used up | `db__message_dequeue_first`, database.c:411 | [`db__message_dequeue_first`](https://github.com/eclipse-mosquitto/mosquitto/commit/e538da4727d1ed98bc70ad5b3758262f7f538706) | yes | 27.2 s |
| memcached 1.5.22 | stats counts every connection that was accepted as rejected | `drive_machine`, memcached.c:6732 | [`drive_machine`](https://github.com/memcached/memcached/commit/d5b1c3f5f8abc2f51ed493e5a41826d510f95cbb) | yes | 9.2 s |
| beanstalkd 1.4.6 | a job that is put with 0 seconds to run should get 1 second; stats-job says 0 | `make_job_with_id`, job.c:144 | [`dispatch_cmd`](https://github.com/beanstalkd/beanstalkd/commit/69c691b550dd34559674a733e3ed250a46181d5c) | no, in the call chain | 8.3 s |
| memcached 1.4.33 | cache_memlimit 5000 is answered OK, and the limit is 904 MB | `do_slabs_adjust_mem_limit`, slabs.c:605 | [`process_memlimit_command`](https://github.com/memcached/memcached/commit/14595cce05304c611e160042c7c5d11f84ff150e) | no, in the call chain | 8.4 s |
| Redis 7.2.4 | a client that waits at most 5 seconds for news waits 8, because a message that is not for it starts its time anew | `blockForKeys`, blocked.c:373 | [`blockForKeys`](https://github.com/redis/redis/pull/13004) | yes | 9.6 s |
| Redis 4.0.14 | after one EXEC with two commands in it, INFO says that EXEC was called three times | `call`, server.c:2263 | [`call`](https://github.com/redis/redis/commit/d6aeca862cb8a90adb0bf49ff2a002f81606d7e4) | yes | 8.5 s |
| Mosquitto 2.0.16 | the broker tells a client that it may have 20 unfinished messages, and keeps a limit of 1 | `context__init`, context.c:86 | [`context__init`](https://github.com/eclipse-mosquitto/mosquitto/commit/28d96d8ebca9f6bdb7f272f1095760953e62d828) | yes | 8.1 s |

It named the line that wrote the wrong value in 10 of 10. In 7 of 10 that line is in a function that the public fix changed; in the others the fix is further up, in the
call chain that is printed with the line.

### Every run of these ten, first tries too

The two READMEs say how the lists were made and what the words mean. Each list was committed before whodunit had run on any of it, and by its rule the first
run is the test on mistakes that whodunit did not know. The first run of the six, 23 December:

| server | the mistake | the line whodunit named | the public fix changed | result | answer after |
|---|---|---|---|---|---|
| Redis 6.2.6 | DECRBY x -9223372036854775808 on a key that holds 100000 is answered with a number far below zero | `incrDecrCommand`, t_string.c:600 | [`decrbyCommand`](https://github.com/redis/redis/pull/9577) | writer only | 7.4 s |
| Redis 7.2.6 | after an entry was deleted from a stream, XINFO GROUPS says that 3 entries are left to read; 2 are | `streamReplyWithRange`, t_stream.c:1708 | [`streamReplyWithRange`](https://github.com/redis/redis/pull/13338) | pass | 8.4 s |
| Valkey 8.0.1 | after FUNCTION RESTORE ... REPLACE with the same library, INFO says that functions use less memory than before | none | [`functionsLibCtxClear`](https://github.com/valkey-io/valkey/pull/1255) | not named | - |
| Mosquitto 2.1.4 | a client that got 20 queued messages of QoS 0 never gets a message of QoS 1 again: its send quota is used up | none | [`db__message_dequeue_first`](https://github.com/eclipse-mosquitto/mosquitto/commit/e538da4727d1ed98bc70ad5b3758262f7f538706) | not named | - |
| memcached 1.5.22 | stats counts every connection that was accepted as rejected | `drive_machine`, memcached.c:6732 | [`drive_machine`](https://github.com/memcached/memcached/commit/d5b1c3f5f8abc2f51ed493e5a41826d510f95cbb) | pass | 8.3 s |
| beanstalkd 1.4.6 | a job that is put with 0 seconds to run should get 1 second; stats-job says 0 | `make_job_with_id`, job.c:144 | [`dispatch_cmd`](https://github.com/beanstalkd/beanstalkd/commit/69c691b550dd34559674a733e3ed250a46181d5c) | writer only | 7.5 s |

In the two not named the value had gone away and come back within a second; whodunit then learned to look for that. The second run came after it had also learned to
name requests, the third after two more changes that the second had shown to be needed:

| server | first run, the one that counts | second run | third run | the request it named |
|---|---|---|---|---|
| Redis 6.2.6 | writer only, 7.4 s | writer only, 9.0 s | writer only, 7.9 s | `DECRBY x -9223372036854775808` |
| Redis 7.2.6 | pass, 8.4 s | pass, 8.6 s | pass, 8.9 s | `XREADGROUP GROUP g c COUNT 1 STREAMS s >` |
| Valkey 8.0.1 | not named | not named | pass, 34.2 s | `FUNCTION RESTORE \xf5@P#!lua name=lib1\n...` |
| Mosquitto 2.1.4 | not named | not named | pass, 31.9 s | `\x10\r\x00\x04MQTT\x04\x00\x00<\x00\x01c` |
| memcached 1.5.22 | pass, 8.3 s | not named | pass, 8.6 s | a new connection |
| beanstalkd 1.4.6 | writer only, 7.5 s | writer only, 7.8 s | writer only, 8.2 s | `put 0 0 0 1 a` |

The four, listed after those changes:

| server | the mistake | the public fix changed | first run, the one that counts | second run | the line it named then | the request it named then |
|---|---|---|---|---|---|---|
| memcached 1.4.33 | cache_memlimit 5000 is answered OK, and the limit is 904 MB | [`process_memlimit_command`](https://github.com/memcached/memcached/commit/14595cce05304c611e160042c7c5d11f84ff150e) | writer only | writer only, 8.0 s | `do_slabs_adjust_mem_limit`, slabs.c:605 | `cache_memlimit 5000` |
| Redis 7.2.4 | a client that waits at most 5 seconds for news waits 8, because a message that is not for it starts its time anew | [`blockForKeys`](https://github.com/redis/redis/pull/13004) | not named (a write before the mistake) | pass, 8.8 s | `blockForKeys`, blocked.c:373 | `XADD s * f v` |
| Redis 4.0.14 | after one EXEC with two commands in it, INFO says that EXEC was called three times | [`call`](https://github.com/redis/redis/commit/d6aeca862cb8a90adb0bf49ff2a002f81606d7e4) | not named | pass, 7.5 s | `call`, server.c:2263 | `EXEC` |
| Mosquitto 2.0.16 | the broker tells a client that it may have 20 unfinished messages, and keeps a limit of 1 | [`context__init`](https://github.com/eclipse-mosquitto/mosquitto/commit/28d96d8ebca9f6bdb7f272f1095760953e62d828) | not named | pass, 7.4 s | `context__init`, context.c:86 | a new connection |

In the first run of these four the storage pool of our machine was full of about thirty trial recordings, so the snapshots
stopped before the mistake (16, 17) or never began (18); whodunit said so each time. The second run is the same program on a machine with room.

## Does the fix help?

`ask -try` and the ten mistakes above. [fixes/](../fixes/README.md) has the list, the rule, and how each build was made; list and rule were committed before the first run. There are
two questions about each recording: with the release that has the public fix, where "it is not so" is right, and with the old release given as if it had one, where "it is the
same" is right. **The first run**, 24 December, build 438e5bf, which started each build once (`results/fixes/run.txt`):

|  | server and fix | the old build's number | with the public fix | answer | the old build's number, asked again | the old build, given as a fix | answer |
|---|---|---|---|---|---|---|---|
| 7 | [Redis 6.2.6](https://github.com/redis/redis/pull/9577) | -9223372036854675808 | 100000 | right | -9223372036854675808 | -9223372036854675808 | right |
| 8 | [Redis 7.2.6](https://github.com/redis/redis/pull/13338) | 2 | -1 | right | 2 | 2 | right |
| 10 | [Valkey 8.0.1](https://github.com/valkey-io/valkey/pull/1255) | 0 | 240 | right | 0 | 0 | right |
| 11 | [Mosquitto 2.1.4](https://github.com/eclipse-mosquitto/mosquitto/commit/e538da4727d1ed98bc70ad5b3758262f7f538706) | 0 | 19 | right | 0 | 0 | right |
| 12 | [memcached 1.5.22](https://github.com/memcached/memcached/commit/d5b1c3f5f8abc2f51ed493e5a41826d510f95cbb) | 15 | 0 | right | 15 | 15 | right |
| 14 | [beanstalkd 1.4.6](https://github.com/beanstalkd/beanstalkd/commit/69c691b550dd34559674a733e3ed250a46181d5c) | 60000000 | - | cannot tell | 1 | 1 | right |
| 15 | [memcached 1.4.33](https://github.com/memcached/memcached/commit/14595cce05304c611e160042c7c5d11f84ff150e) | 947912704 | 5242880000 | right | 947912704 | 947912704 | right |
| 16 | [Redis 7.2.4](https://github.com/redis/redis/pull/13004) | 1798138635378 | 1798138632378 | right | 1798138635377 | 1798138635377 | right |
| 17 | [Redis 4.0.14](https://github.com/redis/redis/commit/d6aeca862cb8a90adb0bf49ff2a002f81606d7e4) | 3 | 1 | right | 3 | 3 | right |
| 18 | [Mosquitto 2.0.16](https://github.com/eclipse-mosquitto/mosquitto/commit/28d96d8ebca9f6bdb7f272f1095760953e62d828) | 1 | 20 | right | 1 | 1 | right |

With the fix: right: 9, wrong: 0, cannot tell: 1; with no fix: right: 10, wrong: 0, cannot tell: 0. In 14 the old build did not go wrong again in its copy, so whodunit said nothing about the fix: two clients can be served in another order than
in the real server. Since then each build is started three times, and all runs must agree. In the second run that happened once more in 14, with the other question.

The second run, build 573b8b4 (`results/fixes/second.txt`):

|  | server and fix | the old build's number | with the public fix | answer | the old build's number, asked again | the old build, given as a fix | answer |
|---|---|---|---|---|---|---|---|
| 7 | [Redis 6.2.6](https://github.com/redis/redis/pull/9577) | -9223372036854675808 | 100000 | right | -9223372036854675808 | -9223372036854675808 | right |
| 8 | [Redis 7.2.6](https://github.com/redis/redis/pull/13338) | 2 | -1 | right | 2 | 2 | right |
| 10 | [Valkey 8.0.1](https://github.com/valkey-io/valkey/pull/1255) | 0 | 240 | right | 0 | 0 | right |
| 11 | [Mosquitto 2.1.4](https://github.com/eclipse-mosquitto/mosquitto/commit/e538da4727d1ed98bc70ad5b3758262f7f538706) | 0 | 19 | right | 0 | 0 | right |
| 12 | [memcached 1.5.22](https://github.com/memcached/memcached/commit/d5b1c3f5f8abc2f51ed493e5a41826d510f95cbb) | 15 | 0 | right | 15 | 15 | right |
| 14 | [beanstalkd 1.4.6](https://github.com/beanstalkd/beanstalkd/commit/69c691b550dd34559674a733e3ed250a46181d5c) | 1 | 1000000000 | right | 60000000 | - | cannot tell |
| 15 | [memcached 1.4.33](https://github.com/memcached/memcached/commit/14595cce05304c611e160042c7c5d11f84ff150e) | 947912704 | 5242880000 | right | 947912704 | 947912704 | right |
| 16 | [Redis 7.2.4](https://github.com/redis/redis/pull/13004) | 1798140682356; 1798140682357 | 1798140679356; 1798140679357 | right | 1798140682356; 1798140682357 | 1798140682356; 1798140682357 | right |
| 17 | [Redis 4.0.14](https://github.com/redis/redis/commit/d6aeca862cb8a90adb0bf49ff2a002f81606d7e4) | 3 | 1 | right | 3 | 3 | right |
| 18 | [Mosquitto 2.0.16](https://github.com/eclipse-mosquitto/mosquitto/commit/28d96d8ebca9f6bdb7f272f1095760953e62d828) | 1 | 20 | right | 1 | 1 | right |

With the fix: right: 10, wrong: 0, cannot tell: 0; with no fix: right: 9, wrong: 0, cannot tell: 1.

With the current version (`results/fixes/third.txt`):

|  | server and fix | the old build's number | with the public fix | answer | the old build's number, asked again | the old build, given as a fix | answer |
|---|---|---|---|---|---|---|---|
| 7 | [Redis 6.2.6](https://github.com/redis/redis/pull/9577) | -9223372036854675808 | 100000 | right | -9223372036854675808 | -9223372036854675808 | right |
| 8 | [Redis 7.2.6](https://github.com/redis/redis/pull/13338) | 2 | -1 | right | 2 | 2 | right |
| 10 | [Valkey 8.0.1](https://github.com/valkey-io/valkey/pull/1255) | 0 | 240 | right | 0 | 0 | right |
| 11 | [Mosquitto 2.1.4](https://github.com/eclipse-mosquitto/mosquitto/commit/e538da4727d1ed98bc70ad5b3758262f7f538706) | 0 | 19 | right | 0 | 0 | right |
| 12 | [memcached 1.5.22](https://github.com/memcached/memcached/commit/d5b1c3f5f8abc2f51ed493e5a41826d510f95cbb) | - | - | cannot tell | - | - | cannot tell |
| 14 | [beanstalkd 1.4.6](https://github.com/beanstalkd/beanstalkd/commit/69c691b550dd34559674a733e3ed250a46181d5c) | 60000000 | - | cannot tell | 1; 60000000 | 60000000 | cannot tell |
| 15 | [memcached 1.4.33](https://github.com/memcached/memcached/commit/14595cce05304c611e160042c7c5d11f84ff150e) | 947912704 | 5242880000 | right | 947912704 | 947912704 | right |
| 16 | [Redis 7.2.4](https://github.com/redis/redis/pull/13004) | 1798160893480; 1798160893482 | 1798160890481 | right | 1798160893481 | 1798160893481; 1798160893482; 1798160893480 | right |
| 17 | [Redis 4.0.14](https://github.com/redis/redis/commit/d6aeca862cb8a90adb0bf49ff2a002f81606d7e4) | 3 | 1 | right | 3 | 3 | right |
| 18 | [Mosquitto 2.0.16](https://github.com/eclipse-mosquitto/mosquitto/commit/28d96d8ebca9f6bdb7f272f1095760953e62d828) | 1 | 20 | right | 1 | 1 | right |

With the fix: right: 8, wrong: 0, cannot tell: 2; with no fix: right: 8, wrong: 0, cannot tell: 2. In 14 the old build did not go wrong again in one of its copies. In 12 the replay differed from the real server in two words, so whodunit
named no line and nothing was tried: memcached has a thread that moves items from one list to another, and another one that reads without the item's lock which list it is in, and that order
is not recorded. Twelve more recordings of 12 gave the right line ([output](../results/unseen/twelve.txt)). [fixes/](../fixes/README.md) has the details.

The numbers: in 8, -1 is how Redis marks "not known", and XINFO then shows none instead of a wrong one. 14 counts microseconds, and the fix, written for a later version, gives the job 1,000
seconds. 16 is a time of day in milliseconds, with the fix 3 seconds earlier; there the question was whether it is more than 7 seconds after the client began to wait for 5.

## The six bugs it was built on

What failed on these six while whodunit was built was mended, for any server and never for one bug. Ten rounds with build ae76895: a line in 60 of 60 runs,
a wrong one in 0. So this says how it repeats itself on known cases. [history.md](history.md) has every try before that.

| bug | the line whodunit named | the public fix changed | ten runs | the request | answer after, median | rr, one run |
|---|---|---|---|---|---|---|
| 1 | `dictGenericDelete`, dict.c:428 | `touchAllWatchedKeysInDb` | writer only 10 | `FLUSHALL`: right in 10 of 10 | 6.0 s | 24.9 s |
| 2 | `lua_getfield`, lapi.c:552 | `evalGenericCommand` | writer only 10 | `EVAL`: right in 10 of 10 | 8.8 s | 25.2 s |
| 3 | `net__socket_close`, net_mosq.c:252 | `net__socket_close` | pass 10 | `\xe0\x00`: right in 10 of 10 | 7.3 s | 6.2 s |
| 4 | `spopWithCountCommand`, t_set.c:432 | `spopWithCountCommand` | pass 10 | `SPOP`: right in 10 of 10 | 9.0 s | 19.6 s |
| 5 | `configSetCommand`, config.c:1059 | `configSetCommand` | pass 10 | `CONFIG`: right in 10 of 10 | 8.8 s | 26.5 s |
| 6 | `sys_tree__update_clients`, sys_tree.c:84 | `sys_tree__update_clients` | pass 10 | none, it was a timer: right in 10 of 10 | 7.9 s | 10.0 s |

In 1 and 2 the mistake is not where the value is written; the changed function is in the call chain.
The traffic of each bug has one fixed seed, so ten runs repeat one sequence of requests. In all of them other clients read and
write about 500 times a second, a rate at which rr keeps up as well. `bugs/` has the scripts, `results/six/` the output. rr's
time is for one run; in 3, 4 and 6 it is told to run forwards to the condition, because backwards it took minutes.

## Does a copy end as the real server did?

Redis 8.0.2, four clients at once, with connections that come and go. A window is the time between two snapshots; it counts as the same if
every reply byte and every word of the server's writable memory are.

| 4,800 requests a second | the same | packets in the longest | keys expired |
|---|---|---|---|
| a minute, unchanged | 30 of 30 | 166,432 |  |
| the minute again, one byte of one request changed in each | 0 of 30 | 166,432 |  |
| half a minute with keys that expire | 29 of 29 | 16,095 | 4093 |
| 150 seconds, so with old snapshots thinned out | 32 of 32 | 166,573 |  |

After 30 snapshots only the first of them stays, so the longest windows are half a minute. For the second row one byte of one SET request was
changed in every window, and whodunit noticed it in all 30.

Higher rates, 50 connections, the first eight windows of each recording, build ae76895:

| requests a second, asked for | reached | the same | pause at a snapshot, median |
|---|---|---|---|
| 10,000 | 9,888 | 8 of 8 | 63 ms |
| 20,000 | 19,789 | 8 of 8 | 70 ms |
| 30,000 | 29,462 | 8 of 8 | 73 ms |
| 50,000 | 38,127 | 8 of 8 | 74 ms |

## What it costs

|  | SET/s | GET/s | longest wait |
|---|---|---|---|
| plain | 102,459 | 111,545 | 4 ms |
| AddressSanitizer | 70,746 | 83,682 | 11 ms |
| rr 5.10.0 | 1,411 | 1,414 | 156 ms |
| whodunit, every 1h | 68,306 | 75,415 | 15 ms |
| whodunit, every 5s | 69,677 | 66,979 | 140 ms |
| whodunit, every 1s | 42,517 | 33,356 | 125 ms |
| on the host itself: plain | 175,644 | 173,110 | 1 ms |
| on the host itself: rr 5.10.0 | 7,133 | 7,189 | 57 ms |

"Every 1h" is the recording without any snapshot. The longest wait is for one request. The two rows of the host itself have no whodunit in them and are from a run some hours before (`results/speed.txt`).

## The planted bug

`examples/victim.c` copies a name that is too long over the number behind it. About 1,000 requests a second for 28 seconds, set off at three
moments.

| build | whodunit, right line | answers after | rr, one run |
|---|---|---|---|
| ae76895 | 3 of 3 | 16.5 s, 16.5 s, 16.5 s | 25.6 s |
| 47c109a | 1 of 1 | 16.9 s | - |

`make demo` does this once and removes everything again ([output](../results/demo-c911ee2.txt), 158 seconds with the machine): it asks, tries a build in which one line is
fixed, changes one byte of the recording and asks again. So it ran on GitHub's free runners, with virtax on the runner itself, on four kinds of Intel and AMD processors: the right line, the
right request and then `not proven`, each of the eleven times that whodunit ran there ([output of the last one](../results/public-run.txt), [workflow](../.github/workflows/demo.yml)).

## rr and Undo

rr 5.10.0 names the same lines as whodunit: in the planted bug, in the six bugs it was built on and in the ten minutes above. Its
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
| in the copy that stops on its way: bytes of a reply that it had said just before a stop and the real server just after | the next step begins behind them; the memory at the end is compared as always |

Not looked at: what the server sends over UDP, read-only memory, processor registers, the disk, the kernel's own memory, and other processes than the
one whodunit started.
