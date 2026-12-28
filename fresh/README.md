# Four more mistakes that the tool was not built on

The first list is in [unseen/](../unseen/README.md): two of its six were not named, because the value had gone away and come back, and
whodunit then learned to look for that (what those six gave afterwards is told there and never counted as unseen). So here is a new list, committed before whodunit was run on any of it, with the same rule: one recording of
24 seconds and one question each, that run counts, and the results have the same names.

Another agent picked them from release notes and merged fixes, without knowing what whodunit can do. It gave six. Two were taken
off before any run: memcached 1.4.13 (TOUCH reads its number from the wrong place in memory, which is close to a memory error) and Valkey 8.0.4
(a client's memory is over-reported by 2 KB, which one sees only by calculating it oneself).

**Known before the run.** We read the wrong write and the fix in the source. All four are built (`build.sh`) and tried without whodunit first
(`CASES=../fresh bash ../unseen/run.sh check 15 16 17 18`), to see that the mistake shows and that gdb understands the question. For
case 16 the first wording asked for the last client in Redis' list; Redis turns that list round all the time, so it was corrected before any run.

| | server | the mistake | the public fix changed | the value is written in | we expect |
|---|---|---|---|---|---|
| 15 | memcached 1.4.33 | `cache_memlimit 5000` is answered OK, and the limit is 904 MB | `process_memlimit_command` ([public fix](https://github.com/memcached/memcached/commit/14595cce05304c611e160042c7c5d11f84ff150e)) | `do_slabs_adjust_mem_limit` | writer only |
| 16 | Redis 7.2.4 | a client that waits at most 5 seconds for news waits 8, because a message that is not for it starts its time anew | `blockForKeys`, `moduleBlockClient`, `call` ([public fix](https://github.com/redis/redis/pull/13004)) | `blockForKeys` | pass |
| 17 | Redis 4.0.14 | after one EXEC with two commands in it, INFO says that EXEC was called three times | `call` ([public fix](https://github.com/redis/redis/commit/d6aeca862cb8a90adb0bf49ff2a002f81606d7e4)) | the same | pass |
| 18 | Mosquitto 2.0.16 | the broker tells a client that it may have 20 unfinished messages, and keeps a limit of 1 | `context__init` ([public fix](https://github.com/eclipse-mosquitto/mosquitto/commit/28d96d8ebca9f6bdb7f272f1095760953e62d828)) | the same | pass |

**What came out**, 24 December, 07:07 UTC, build of commit c98cd43: 15 writer only; 16, 17 and 18 not named; no wrong line. That is the run that
counts ([output](../results/fresh/run.txt)). The reason was our own machine: about thirty trial recordings had filled virtax's storage pool, so
whodunit said `NO MORE SNAPSHOTS` and stopped taking them. For 16 the last snapshot came after the client had begun to wait and before the other message, so
the line it named is the first, right write of the time. By the rule that would be a pass; we do not count it as one. For 17 the snapshots ended before
the mistake, for 18 there were none.

**A second run** on a new machine with room, five minutes later, the same program and the same list: 15 writer only, 16, 17 and 18 pass, each with the request
that set it off ([output](../results/fresh/second.txt), [table](../docs/measurements.md#every-run-of-these-ten-first-tries-too)).

**A third run**, 24 December, 14:26 UTC, build of commit 07abb88, after a code review, and **a fourth**, 19:49 UTC, build of commit 38d0532, which has `ask -try`: the same results as in
the second (output of the [third](../results/fresh/third.txt) and the [fourth](../results/fresh/fourth.txt)). **A fifth and a sixth**, 22:46 and 22:53 UTC, build of commit 25bc80f, which answers
faster about a moment long ago: the same again, with a snapshot every second and with one every 200 ms
([fifth](../results/fresh/fifth.txt), [sixth](../results/fresh/often.txt)). **A seventh**, 28 December, 10:57 UTC, build of commit d596c0b, on virtax 0.1.24 and a boxd machine: the same again
([output](../results/fresh/seventh.txt), [table](../docs/measurements.md#ten-old-mistakes-in-released-servers)).
