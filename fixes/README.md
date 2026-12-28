# Ten public fixes, tried on ten recordings

`whodunit ask -try FILE` answers one more question after it has named the line: is the number still wrong with this build of the server?
It starts the server anew in two copies of the recording's first snapshot, one with the old build and one with FILE, gives both the
packets that the clients really sent, and reads the number in each. The old build is the control.

The ten cases are those of [unseen/](../unseen/README.md) and [fresh/](../fresh/README.md): old, public mistakes in released servers. `build.sh` builds each
server a second time from the same release with its public fix put in. This list and the rule were committed before `-try` was run on any of them.

| | server | the public fix that is put in | files |
|---|---|---|---|
| 7 | Redis 6.2.6 | [pull 9577](https://github.com/redis/redis/pull/9577), commit 6f4f31f | src/t_string.c |
| 8 | Redis 7.2.6 | [pull 13338](https://github.com/redis/redis/pull/13338), commit 93fb83b | src/t_stream.c |
| 10 | Valkey 8.0.1 | [pull 1255](https://github.com/valkey-io/valkey/pull/1255), commit 1c18c80 | src/functions.c |
| 11 | Mosquitto 2.1.4 | [commit e538da4](https://github.com/eclipse-mosquitto/mosquitto/commit/e538da4727d1ed98bc70ad5b3758262f7f538706) | src/database.c |
| 12 | memcached 1.5.22 | [commit d5b1c3f](https://github.com/memcached/memcached/commit/d5b1c3f5f8abc2f51ed493e5a41826d510f95cbb) | memcached.c |
| 14 | beanstalkd 1.4.6 | [commit 69c691b](https://github.com/beanstalkd/beanstalkd/commit/69c691b550dd34559674a733e3ed250a46181d5c) | prot.c |
| 15 | memcached 1.4.33 | [commit 14595cc](https://github.com/memcached/memcached/commit/14595cce05304c611e160042c7c5d11f84ff150e) | memcached.c |
| 16 | Redis 7.2.4 | [pull 13004](https://github.com/redis/redis/pull/13004), commit 492021d | src/blocked.c, module.c, server.c, server.h |
| 17 | Redis 4.0.14 | [commit d6aeca8](https://github.com/redis/redis/commit/d6aeca862cb8a90adb0bf49ff2a002f81606d7e4) | src/server.c |
| 18 | Mosquitto 2.0.16 | [commit 28d96d8](https://github.com/eclipse-mosquitto/mosquitto/commit/28d96d8ebca9f6bdb7f272f1095760953e62d828) | src/context.c |

**The rule.** (Written for the first run; `-try` started each build once then.) One recording of 24 seconds for each, with the traffic and the seed of its own list, and two questions about it:

- **the fix**: FILE is the build with the public fix. The right answer is "it is not so".
- **no fix**: FILE is the old build itself, given as if somebody had mended it. The right answer is "it is the same".

An answer is **right** or **wrong** by that. It is **cannot tell** when the old build does not go wrong again in its own copy, when a copy fails, or when
whodunit names no line and so does not come to the copies. That run counts, whatever it shows, and all of it is published in
[docs/measurements.md](../docs/measurements.md). The question is the one of the case's own list. In 16 the number is a time of day, so there the question is
whether it is too late: more than 7 seconds after a client began to wait for 5.

**Known before the run.** All ten are built, and run without whodunit (`run.sh check`) none of them shows its mistake. For 14 the fix, which was written for a later
version, gives the job 1,000 seconds and not 1, because 1.4.6 counts in microseconds; the mistake, a job with no time, is gone. The way `-try` works was tried on
`examples/victim.c` and on the SPOP mistake of Redis 6.0.9, which are not on this list.

**What came out**, 24 December, 18:43 UTC, build of commit 2ab729b: with the fix 9 right, none wrong, 1 cannot tell; with no fix 10 right
([output](../results/fixes/run.txt)). **This run is the result.** In 14 the old build did not go wrong again: at the end the number was that of another
client's job. The other question about the same recording got the wrong number from both copies.

**What that taught us.** Such a copy runs by itself, and two clients that speak at the same moment can be served in another order than in the real server. In 14 that hit
the control, and whodunit said nothing. Had it hit only the copy with the other build, whodunit would have said that the build helps. So since then `-try` starts
each build three times, as many as there are replays, and says something only if all agree. The list and the rule stay, and the second run is below.

**The second run**, 24 December, 19:04 UTC, build of commit 38d0532, each build started three times: with the fix 10 right; with no fix 9 right, none wrong,
1 cannot tell ([output](../results/fixes/second.txt)). The one is 14 again, now with the other question: in the first of the three runs the old build ended with another client's
job, and whodunit said nothing.

**The third run**, 25 December, 00:45 UTC, build of commit 25bc80f, which [answers faster about a moment long ago](../docs/measurements.md#faster-answers-about-a-moment-long-ago): with the
fix 8 right, with no fix 8 right, none wrong, 2 cannot tell in each ([output](../results/fixes/third.txt)). They are 12 and 14, each with both questions.

- 14 as before: in a copy with the old build two clients were served in another order.
- 12: the replay differed from the real server in two words, so whodunit said `not proven` and named no line, and `-try` did not begin. The two words are memcached's counts of hits in its lists of warm
  and of cold items: one hit was counted as warm in the real server and as cold in the replay. A background thread of memcached moves items between these lists, and the thread that serves the clients reads which list an item is in after it has given
  back the item's lock. whodunit does not record the order of that. We then recorded the same case twelve more times and asked each recording with this program and with the one before:
  the right line in all twelve, with both ([output](../results/unseen/twelve.txt)).

**The fourth run**, 28 December, 11:14 UTC, build of commit d596c0b, the current version, on virtax 0.1.24 and a boxd machine: with the fix 9 right, with no fix 9 right, none wrong, 1 cannot tell in each
([output](../results/fixes/fourth.txt)). It is 14, as before.

