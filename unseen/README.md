# Six mistakes that the tool was not built on

This list was committed before whodunit was run on any of them. Each is an old, public mistake in a released server that
makes it report a wrong number or keep a wrong setting, and each has a public fix. Another agent picked them from the
projects' release notes and issue lists; nobody who worked on the tool had tried them. (1 to 6 are the bugs that the tool was built on. 9 and 13 were taken off the list
before any run: they are closer to memory errors than to a wrong number.)

**The rule.** One recording of 24 seconds for each, with traffic of its own seed, the mistake set off once in the middle, and one
question. That run counts, whatever it shows. The tool is not changed for any of them. The results have the names that the first six bugs have:

- **pass**: the function in whodunit's answer is one that the public fix changed
- **writer only**: it is not, but the changed function is in the call chain that is printed
- **not named**: no line, for whatever reason
- **wrong**: a line, and the changed function is not in its call chain either

**Known before the run.** All six servers were built (`build.sh`) and run without whodunit (`run.sh check`): the wrong number shows
in each, and plain gdb understands each question. For case 8 the first wording of the question was not one gdb knows; it was
corrected then. From reading the source we expect what the table says.

| | server | the mistake | the public fix changed | the value is written in | we expect | seed |
|---|---|---|---|---|---|---|
| 7 | Redis 6.2.6 | DECRBY x -9223372036854775808 on a key that holds 100000 is answered with a number far below zero | `decrbyCommand` ([public fix](https://github.com/redis/redis/pull/9577)) | `incrDecrCommand` | writer only | 7011 |
| 8 | Redis 7.2.6 | after an entry was deleted from a stream, XINFO GROUPS says that 3 entries are left to read; 2 are | `streamReplyWithRange`, `streamRangeHasTombstones`, `streamEstimateDistanceFromFirstEverEntry` ([public fix](https://github.com/redis/redis/pull/13338)) | the same | pass | 8022 |
| 10 | Valkey 8.0.1 | after FUNCTION RESTORE ... REPLACE with the same library, INFO says that functions use less memory than before | `functionsLibCtxClear` ([public fix](https://github.com/valkey-io/valkey/pull/1255)) | the same | pass | 10033 |
| 11 | Mosquitto 2.1.4 | a client that got 20 queued messages of QoS 0 never gets a message of QoS 1 again: its send quota is used up | `db__message_dequeue_first` ([public fix](https://github.com/eclipse-mosquitto/mosquitto/commit/e538da4727d1ed98bc70ad5b3758262f7f538706)) | the same | pass | 11044 |
| 12 | memcached 1.5.22 | stats counts every connection that was accepted as rejected | `drive_machine` ([public fix](https://github.com/memcached/memcached/commit/d5b1c3f5f8abc2f51ed493e5a41826d510f95cbb)) | the same | pass | 12055 |
| 14 | beanstalkd 1.4.6 | a job that is put with 0 seconds to run should get 1 second; stats-job says 0 | `dispatch_cmd` ([public fix](https://github.com/beanstalkd/beanstalkd/commit/69c691b550dd34559674a733e3ed250a46181d5c)) | `make_job_with_id` | writer only | 14066 |

**What came out**, 23 December, 20:48 UTC, build of commit 983dbb3: 7 writer only, 8 pass, 10 not named, 11 not named, 12 pass, 14 writer only; no
wrong line. [docs/measurements.md](../docs/measurements.md#every-run-of-these-ten-first-tries-too) has the table, `../results/unseen/run.txt` the output. For 7, 8, 12 and 14 that is what we had expected; for 10 and 11
we had expected a pass. There the value was 0 at the first snapshot, went up, and was wrongly 0 again at the end, and whodunit looks
only for a change that lasted. `-at` with a moment in between is made for that; we did not try it, because each case has one
run. **This run is the result.**

**More runs, after changes of the tool.** They are not unseen any more. [docs/measurements.md](../docs/measurements.md#ten-old-mistakes-in-released-servers) has them.

- 24 December, 06:12 UTC, build of commit 0a04e53, which names the request and looks for a value that went away and came back at the snapshots in
  between: 8 pass, 7 and 14 writer only, 10, 11 and 12 not named ([output](../results/unseen/second.txt)). In 10 and 11 the value was gone for less than a second,
  so no snapshot shows it. 12 had passed before: a thread that is woken by another could stop a copy, which depends on chance.
- 24 December, 09:04 UTC, build of commit f79a79a, which replays the time between the snapshots too and has the fault of 12 mended:
  8, 10, 11 and 12 pass, 7 and 14 writer only ([output](../results/unseen/third.txt)).
- 24 December, 14:22 UTC, build of commit 07abb88, after a code review: the same as before ([output](../results/unseen/fourth.txt)).
- 24 December, 19:45 UTC, build of commit 38d0532, which has `ask -try`: the same as before ([output](../results/unseen/fifth.txt)).
- 24 December, 22:42 UTC, build of commit 25bc80f, which answers faster about a moment long ago: the same as before ([output](../results/unseen/sixth.txt)). Then once more with
  a snapshot every 200 ms (`EVERY=200ms`), so that the snapshots around the mistake are gone when the question comes: the same lines ([output](../results/unseen/often.txt)).
- 28 December, 10:52 UTC, build of commit d596c0b, on virtax 0.1.24 and a boxd machine: the same as before ([output](../results/unseen/seventh.txt)).

The questions are in `list.json`. Some are long, because gdb has to be told the way to a key's value through Redis' tables.
11: the fix of 3 December 2026 is in the project's public repository and in no release yet. It is not our find.
