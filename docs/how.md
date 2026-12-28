# How it works

1. `record` runs the server under a small agent inside a virtax machine. The agent numbers every packet. Each second it lets
   nothing through for a moment, and virtax takes a snapshot (virtax calls it a *point*).
2. A small library, loaded with `LD_PRELOAD`, writes down what the server is told by these calls: the clock (`clock_gettime`,
   `gettimeofday`, `time`), what is ready (`epoll_wait`, `epoll_pwait`, `poll`), how much was read or sent (`read`, `recv`, `write`,
   `writev`, `send`, `sendmsg`), `accept`, `accept4`, `getrandom`, `getentropy`, `getrusage`, the ends of sleeps (`nanosleep`,
   `clock_nanosleep`, `usleep`), and which thread got a mutex first. **It replaces the server's condition variables with its own**,
   because it cannot see how a wait inside the C library ends.
3. `ask` looks the variable up in a copy of the machine started from a snapshot (virtax calls it a *fork*), never in the live
   server. With more copies it goes back from the last snapshot in steps of 1, 2, 4 and so on until the value is another one, and halves
   that stretch until it has the step in which the value last changed. (A change between two looks that was undone again is not seen; `-at` asks
   about any earlier moment.) If the first snapshot has the same value as the last, it looks at up to 32 in between for one that has another, and if there is none it replays
   the steps themselves, the newest first, because the value can have gone away and come back within one.
4. All snapshots stay, until virtax's storage runs short or a new one keeps the server waiting for more than 80 ms. Then the oldest are thinned out, 30 at a time, to the first of them: one for every half minute. If the step is such a long one, a
   single copy goes through it first, without the watchpoint of step 5, which costs most of the time. It stops at each place where a snapshot was, and there `ask`
   reads the variable. virtax takes a snapshot of the copy at the last place where the value is not there yet, and at the next one. The copy goes on to the
   end of the half minute and is held against the real snapshot there. Then the question is only about the second between the copy's two snapshots. If the value went away
   and came back between two stops, or the copy does not end as the real server did, `ask` says so and goes on with the whole step.
5. It starts a copy from the snapshot before that, puts a hardware watchpoint on the variable (the processor stops the program
   when somebody writes there), and gives the copy the recorded packets and answers again, in the same order.
6. In the copy the library also notes for each thread what it last read, from which client, and where on the stack that was. At the write
   the debugger compares: if the read and the write were made in one call that began after the thread's last wait for work, the
   write belongs to that request. If not, `ask` names no request and says why.
7. The next snapshot is the answer sheet for three such copies: a real one, or that of the copy in step 4, whose own answer sheet was a real one. [What the comparison leaves out](measurements.md#what-the-comparison-leaves-out)
   is fixed beforehand and printed with every answer.
8. `ask -without` starts one more copy and leaves out the packets of the client whose request it was. That copy has its own clock and its own
   order of threads, because the recorded answers do not fit it any more. `ask` prints the number it ends with.
9. `ask -try FILE` starts two more copies, both from the recording's first snapshot. In each the server is ended and its command run again: in the first
   from the program that is there, in the second from FILE, which is put in its place. When the new server waits for clients on the ports of the first one, it gets
   every packet from the first snapshot to the one where the number is wrong, at the pace of the recording, and finds its own answers. Then the debugger
   looks the variable up in that build, and `ask` prints the number. The old build is the control and goes first: only when it goes wrong
   again does the other build run. All of that three times, because each such copy orders its threads and clients anew: when the runs do not agree, `ask` says that
   nothing can be said.
