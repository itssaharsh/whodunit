# All limits

- **How long an answer takes depends on how far back the second is.** The newest snapshots, at most 30, are a second apart. Older ones are
  half a minute apart, because a virtax machine's memory has at most 64 layers. After about 11 minutes at a snapshot per second
  everything older becomes one step. We tried it with five snapshots a second until virtax's storage was full: the oldest 165 seconds were one step then, and a
  question into it took 160 seconds and got the right line and request ([output](../results/storage.txt)).
- **How long it can record.** In the recordings of ten minutes each snapshot kept about 75 MiB of virtax's storage (44 GiB for 604). It is free again only
  when the machine is removed, not after `whodunit forget`, so a few dozen short recordings in one machine fill the pool too (this spoiled
  [a run of ours](../fresh/README.md)). Of a pool of 160 GiB
  virtax keeps 64 GiB in reserve; 96 GiB / 75 MiB is about 1,300 snapshots, so 21 minutes at one a second. Then they stop, and the server
  runs on. `-every 10s` makes that about three and a half hours; we have not tried it that long. The packets are kept up to 4 GB, and then
  the oldest go; the recordings of ten minutes needed 6 GB, so there we gave `-log 14`.
- **Not recorded:** `select`, `ppoll`, `recvfrom`, `recvmsg`, `readv`, `io_uring`, read-write locks, semaphores, spin locks, atomics, and system
  calls made without the C library. `record` says which of these calls your server can make. Where one matters, a copy ends
  differently and no line is named. An event of an edge-triggered `epoll` that comes too early in a copy is lost, with the same end.
- **Threads that share memory without locks** make a copy end differently. We tried Redis with `--io-threads 2`, and
  memcached with four threads flat out: [no line, "not proven"](failures.md). At 500 requests a second memcached could be replayed.
- **The request** is named only if the thread that wrote had read it itself. A server that first reads from several clients and then works for all
  of them, in one call of one function, could be told the wrong one of these; we know of none that we tried.
- **Two threads that write the value at the same moment** are noticed, and then no line is named.
- **A value that went away and came back** is looked for in 32 snapshots, and then by replaying the steps between them, the newest first, 32 of them or five
  minutes at most. If it is not in there, `ask` says how far it looked; `-at` helps.
- **`-without`** is not proven by anything, because no real server ran without that client. The other clients still send what they had sent, even if
  they would have got other replies.
- You can ask while the recording runs, but it thins out its older snapshots, and a question can meet one that is just gone. Then ask again.
- A thread that waits on a condition variable cannot be ended with `pthread_cancel` while whodunit records.
- Only the first process of a server is recorded. Servers that open connections themselves are not tested.
- The variable must be 1, 2, 4 or 8 aligned bytes.
- The machine is Debian 13. A server built on a newer system may ask for a newer C library than it has; then build it in the machine.
