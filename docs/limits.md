# What is recorded and supported

## What it records

- **Every packet** that goes to the server and every one that it sends.
- **What the kernel and the C library tell the server:** the time, which connections are ready, how much was read or written, random numbers, the
  ends of sleeps, and which thread got a mutex first. [how.md](how.md) has the list of calls. When `record` starts it names the calls beyond that list that
  it finds in your server (`select`, `recvmsg`, `io_uring` and more), and `whodunit prove` shows whether they matter.
- **A snapshot of the whole machine**, memory and disk, each second or as often as `-every` says.

## What it was run on

- Redis 4.0 to 8.0, Valkey 8.0, Mosquitto 1.5 to 2.1, memcached 1.4 and 1.5, beanstalkd 1.4, and the example server; in a virtax machine with Debian 13 on
  x86-64, 2 processors and 1 GiB.
- Your server needs debug symbols and must load shared libraries. Build it in the machine if it asks for a newer C library than Debian 13 has.
- The server's first process is recorded, with all its threads. The order in which they get their locks is written down, not that of memory they share without one.
  memcached with four threads, at 500 requests a second: 20 of 23 windows the same, and [the right line](failures.md).
- Up to 63 threads in the life of the server, also those that have ended. `record` warns at the 63rd.
- What is compared are the replies over TCP and the writable memory. A server that answers over UDP is checked by its memory alone. A thread whose stack
  lies in the heap, as with coroutines, leaves the heap below it out; the list under each answer says how many bytes were left out.
- `whodunit prove` replays every stretch of a recording between two snapshots and compares. So you see at once whether yours replays exactly.

## What you can ask

- Any whole number, flag or pointer of 1, 2, 4 or 8 aligned bytes (not `float` or `double`), written as in gdb, with a condition or without, about the end or, with `-at`, about a moment.
- The answer is the last change that whodunit sees. It looks 1, 3, 7 and so on snapshots back from the end and then in between, so a change that was undone
  between two looks can be missed; `-at` asks about an earlier moment.
- A value that went away and came back: whodunit looks at 32 snapshots, and then replays the steps between them, the newest first, 32 of them or for
  five minutes. It says how far it looked.
- The request is named when the thread that wrote the value had read it itself. For a timer, or a thread that works for others, `ask` says so. Shown is what
  that thread read last: if a client sends several requests at once, they can all be in it.
- With `-without`, one more copy runs without the packets of that client. The other clients send what they had sent. You get the number it ends with.
- With `-try FILE`, the server starts anew in two copies, the old build and yours, and gets all packets up to the snapshot where the number is wrong. FILE takes
  the place of the program that the server's first process runs, so build it for the machine, with `-g`. The clients send what they had sent, also when
  your build answers otherwise. You get both numbers of three runs; if the old build does not go wrong again in each of them, or the runs of yours do not agree, `ask`
  says that nothing can be said. Ask with a condition (`> 1000`) when the wrong number is another one each time, such as a time of day. The recording must reach back
  to what made the number wrong, best to the server's start.
- If two threads write the value at the same moment, or a copy ends differently, no line is named.

## How long an answer takes

- All snapshots of a recording are a second apart, as long as virtax's storage has room. With about 500 requests a second an answer took 5 to 10 seconds, 17 with 1,000.
  At the end of ten minutes at 20,000 requests a second it took 64.6, 76.2 and 80.9 seconds on our AWS machine.
- When the storage runs short, the oldest are thinned out to one for every half minute. One copy goes through that half minute and finds the second in it, and only that is replayed three times.
  At 20,000 requests a second, with about 600,000 packets in the half minute, such an answer took 58 to 62 seconds on virtax 0.1.19, where that was so for all but the newest 30, and 115.2 and 128.2 on 0.1.24.
- `-try` adds six times the time from the first snapshot to the wrong number, because the copies run at the pace of then, and keeps those packets in memory. `-times 1`
  makes it one run of each build, and one replay.
- When there is no room even for the thinned-out ones, the snapshots stop, the server runs on, and all that comes after is one step. On virtax 0.1.19 we filled the storage with five snapshots a second:
  a question into a step of 165 seconds got the right line and request after 160 ([output](../results/storage.txt)).

## How long it can record

- Measured: ten minutes of Redis at 15,000 to 20,000 requests a second, thirty-five times. On virtax 0.1.24 the six hundred snapshots of a recording take 75 to 80 GiB of virtax's storage, about
  130 MiB each, and the packets 4 to 6 GB (`-log 14`; without it the newest 4 GB are kept).
- Calculated from that, for a pool of 160 GiB of which virtax keeps 40 GiB in reserve: about 900 snapshots, so a quarter of an hour at one a second, or two and a half hours with `-every 10s`.
  Then the oldest are thinned out and the recording goes on. virtax also wants 20 GiB of the host's own disk free.
- The storage is free again when the machine is removed. For a new series of recordings, take a new machine.
- You can ask while the recording runs.
