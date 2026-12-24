# What we did to break it, and how the server is protected

`failures/run.sh` does all of this, and [results/failures/](../results/failures/) has its output (in `failures.txt` we put
`this-host` for the private address of our host). The table is from build ae76895, and its last row from the current version (`second-record-47c109a.txt`); the other three files there that carry a build
in their name are from older ones.
whodunit never named a wrong line. When a copy did not end as the real server did, there was an error or "not proven", and no line.

| what we did | what whodunit did |
|---|---|
| killed `whodunit record` in the middle, 5 times | the server ran on, and what was recorded could be asked: right line 4 times; in the fifth the setting is older than the recording, which whodunit says |
| killed the agent beside the server, 5 times at any moment and 3 times while the server stood still for a snapshot | the server runs on by itself and answers; the recording of the 5 could be asked, with the same result as above |
| stopped `ask` at 18 moments | after Ctrl-C or `kill` no copy is left running; after `kill -9` one can be, and `whodunit forget` removes it |
| killed the agent, the server or the debugger inside a copy, 33 times | the right line 19 times, an error or "not proven" 14 times |
| between recorder and agent, lost 1% or 5% of the packets, doubled 10%, or held a quarter back for 2 ms so that they came out of order | 48 of 48 windows the same, right line 4 of 4, after 47 to 2,338 seconds |
| let the log run full | the oldest part goes. Asked about that part, it says that it is gone; about a later one, right line |
| changed the recording by hand: one byte of a request, one byte of what the kernel had answered, two packets swapped, one taken out, 13 times | noticed 11 times, no line named; 2 times the change, in a read request, had no effect on memory or replies, and the line was right |
| recorded a program whose two threads race without a lock, 5 times | no line named, 5 of 5 |
| recorded servers whose threads share memory | memcached 1.5.22 with four threads at 500 requests a second: 20 of 23 windows the same, right line. [Flat out](../results/failures/memcached-threads.txt), 3 times, and Redis 6.0.9 with `--io-threads 2`: "not proven", no line |
| started virtax's worker again while recording | the server kept answering, one snapshot was thrown away, 9 of 9 windows the same, right line |
| removed the recorded machine, then asked | right line |
| looked at what leaves the host while copies run | nothing of theirs; a copy reaches neither the internet nor the recorded machine |
| recorded a second server in the machine in which the first one still ran | refused while the first one's agent runs; after that was killed, recorded, right line. The first server answered throughout |

A window is the time between two snapshots. It is the same if every reply and every word of the server's writable memory are.

## How the server is protected

- **`ask` never touches it.** All questions go to copies, on a network of their own.
- **It runs on.** When `record` ends or is killed, the server keeps running in its machine. Its clients come in through whodunit, so
  they are cut off then: use a test server, or one of several that do the same work.
- **A snapshot holds it for about a tenth of a second.** The median was 62 to 75 ms in recordings of 15 seconds, 87 to 106 ms in those of ten minutes, and the
  longest half a second. If virtax takes longer than that, the gate opens and the snapshot is thrown away.
- **Full storage does not stop it.** When there is room for only two more snapshots, whodunit stops taking them, says `NO MORE SNAPSHOTS`, and the server
  runs on. We filled the pool with five snapshots a second: after 924 they stopped, the server answered all 1,500,000 requests, the slowest after
  488 ms, and a question was answered ([output](../results/storage.txt)). Snapshots are taken only while the host's own disk has 24 GiB free.
- **The log has a limit**, 4 GB or what `-log` says. The oldest part goes first, and `ask` says which time is covered.
- **The first snapshot**, which copies all memory in use, is taken before `record` says that the server is there. The later ones copy only what
  has changed.
- **Your program is not changed.** whodunit loads a small library into it, which puts its own condition variables in the place of the C library's (so do not end a thread that
  waits on one with `pthread_cancel`). A server that dies of a fault waits for its last snapshot, at most 3 seconds, before its own handler gets the signal; one that
  uses fault signals for its own work, as a Java machine does, is not for whodunit.
