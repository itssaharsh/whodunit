# What we did to break it, and how it protects the server

`failures/run.sh` does all of this, and [results/failures/](../results/failures/) has its output (in `failures.txt` we put `this-host`
for the private address of our worker; nothing else in results/ is changed). We wrote down what should happen before
the first run. The first runs found five faults, marked in the table; they are fixed, with tests. None of them had led to a wrong line. The fix for lost
packets had a fault of its own, which refused very long windows; that is fixed too. The numbers are from a new run on the final code.

| what we did | what happened |
|---|---|
| killed `whodunit record` in the middle, 5 times | the server ran on (clients outside were cut off, see above); the recording up to then could be asked, right line 5 of 5. **Fault:** `forget` did not know the point that was just being taken, and left it; it finds it now |
| killed the agent beside the server, 5 times at any moment and 3 times while the server stood still for a point | the server answers. **Fault:** in the 3 it stood still for ever; now it runs on by itself |
| stopped `ask` at 18 moments | after Ctrl-C or `kill` no copy is left running (**fault:** one was). After `kill -9` one can be left, and `whodunit forget` removes it |
| killed the agent, the server or the debugger inside a copy, 33 times | 21 times it did not matter and the right line came; 12 times there was an error or "not proven". Never a wrong line |
| between recorder and agent, lost 1% or 5% of the packets, doubled 10%, or held a quarter back for 2 ms so that they came out of order, while recording and while asking | 48 of 48 windows the same, right line 4 of 4, but slowly: the four questions took 504, 570, 54 and 2,363 seconds. **Two faults:** a replay waited for ever when its last packet was lost, and an answer that came twice gave the next point a wrong place, so that nothing could be proven |
| let the log run full | the oldest part goes. Asked about a bug in the part that is gone, it says so and names nothing; about a later one, right line |
| changed the recording by hand: one byte of a request, one byte of what the kernel had answered, two packets swapped, one taken out, 13 times | 11 times "not proven" or "the log has only 1099 of the 1100 packets". 2 times, both in a read request, the change left no trace in memory or replies at the next point, and the line was right |
| recorded a program whose two threads race without a lock, 5 times | 11 of 25 windows the same; no line was named in any of the five |
| started virtax's worker again while recording | the server kept answering, one point was thrown away, 9 of 9 windows the same, right line |
| removed the recorded machine, then asked | right line, 3 of 3 |
| looked at what leaves the host while copies run | nothing of theirs; a copy reaches neither the internet nor the recorded machine. In that time five packets passed the host's network card, four of them to and from its time server |

## Four more faults, found while measuring

All four came from recordings, not from questions, and none led to a wrong line. All are fixed, with tests.

- **No layers left.** A virtax machine's memory has at most 64 layers. When they were used up, each capture waited in vain, and a first
  recording of ten minutes had no points in its last 95 seconds. Now older points are thinned out in time, and in all six recordings that
  count the last point comes after the end of the load.
- **A random number we did not see.** The C library draws one at the first `malloc`, inside itself. If the first point was older than that, one word of
  memory differed in every copy: the planted bug was "not proven" 3 times of 3 ([output](../results/failures/planted-1c30c18.txt)). Now
  that number is drawn before the first point.
- **No points at all, once.** In one recording of 32 seconds every point came too late ([output](../results/failures/planted-342984d.txt)). virtax's log shows
  why: whodunit removed a late point at once, virtax then merged its memory, the next capture waited for that and was late
  too. Now a late point stays until its half minute is over. We could not make this happen again on purpose, with the old code or
  the new, so the fix rests on that log.
- **A killed agent took the past with it.** The thinning out read two missed points as "no layers left" and dropped the last half minute, so that
  nothing could be asked ([output](../results/failures/agent-e72e2eb.txt)). The first row of the agent above is from after the fix.

## It must not hurt the server it watches

- **The way to the server leads through `record`.** While it records, clients reach the server through whodunit. When `record`
  ends or is killed, the server runs on in its machine, but clients outside cannot reach it any more.
- **Its condition variables are replaced** by those of whodunit's library, for as long as the server runs. A thread that waits on one
  cannot be ended with `pthread_cancel`.
- **Storage.** A full virtax pool makes every disk wait, the recorded server's too. whodunit stops taking points while
  there is still room for two, says `NO MORE POINTS`, and the server runs on. We filled a pool up to that mark on
  purpose, and in a second run the worker's own disk: both times points stopped and the server kept answering, flat out,
  with no wait over 240 ms. (That was on an earlier build of 23 December, and its output is not kept. On the code as it is now we filled the pool with five points a
  second: after 926 points they stopped, the server answered all 1,500,000 requests, the slowest after 440 ms, and a question was answered; [output](../results/storage.txt).)
- **The log.** `-log` limits it (4 GB unless you say otherwise). The oldest part goes first, with its point, and `ask`
  says which time is still covered.
- **The first point** copies all the memory in use, which can take seconds. It is taken, and thrown away, before `record`
  says that the server is there; the later ones copy only what has changed.
- **Late points.** If virtax takes a point later than half a second after the gate was shut, the gate opens anyway and the
  point is thrown away.
- **A server that dies** waits for its last point, at most 3 seconds, before its own handler gets the signal.
- **The wait at a point is longer in long recordings.** With one point a second the median was 62 to 75 ms in recordings of 15 seconds and 96 to 110 ms in those of ten minutes; the longest was half a second.
- virtax wants 20 GiB free on the worker's own disk, and whodunit 4 more, or there are no points.
- A server that uses fault signals for its own work, as a Java machine does, would be taken for one that dies.
