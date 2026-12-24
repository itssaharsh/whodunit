# The six bugs that the tool was built on, and every try

These six were used while whodunit was built: what failed on them was mended, for any server and never for one bug, and then all
six were run again. So the last rounds say how the tool repeats itself on known cases. It does not say how it does on others;
[unseen/](../unseen/README.md) is for that.

We wrote down the bug, the version, the public fix, the right function and the question before the first try. There is no
commit that shows it, because the scripts came into the repository only with the third try. The names of the results are explained in
[unseen/README.md](../unseen/README.md).

| try | 1 | 2 | 3 | 4 | 5 | 6 |
|---|---|---|---|---|---|---|
| first, plain questions | not named | writer only | pass | not proven | pass | not named |
| second, conditions in 3, 4 and 6 | not named | not proven | not proven | pass | pass | not named |
| third, `-at` in 1 and 6 | writer only | writer only | pass | pass | pass | not named, then pass |
| fourth, on a new machine | writer only | writer only | pass | pass | pass | pass |
| fifth, the README's steps of that time from an empty clone | writer only | writer only | not named | pass | pass | pass |
| sixth, the same again | writer only | writer only | not named | pass | pass | pass |
| seventh, on a new machine | writer only | writer only | pass | pass | pass | pass |
| eighth to tenth, one after the other | writer only | writer only | pass | pass | pass | pass |
| ten rounds, before the last fix | writer only 10 | writer only 10 | pass 10 | pass 10 | pass 10 | pass 9, not named 1 |
| ten rounds, 23 December, evening | writer only 10 | writer only 10 | pass 10 | pass 10 | pass 10 | pass 10 |

Why they failed: the server crashed and left no snapshot after the bug (1, first); a copy had another host name, which Redis
reads (4); a thread was held one call away from where a copy stops (2); replays had to agree on something that need not be
the same (3); gdb does not know names in a function that the compiler put into another (6, first); the value was right
again by the end (1 and 6, second); we asked for less than zero of a number without a sign (6, third); and the recording
began too late, so the count was below zero at its first snapshot (3, fifth and sixth: first because virtax copies all the
memory in use for a machine's first snapshot, then because the first kept snapshot came a second after the start). In the first
try our own traffic script also failed to set off bug 4.

**Ten rounds on the code as it is now**, 24 December:

| bug | the line whodunit named | the public fix changed | ten runs | the request | answer after, median | rr, one run |
|---|---|---|---|---|---|---|
| 1 | `dictGenericDelete`, dict.c:428 | `touchAllWatchedKeysInDb` | writer only 10 | `FLUSHALL`: right in 10 of 10 | 6.0 s | 24.9 s |
| 2 | `lua_getfield`, lapi.c:552 | `evalGenericCommand` | writer only 10 | `EVAL`: right in 10 of 10 | 8.8 s | 25.2 s |
| 3 | `net__socket_close`, net_mosq.c:252 | `net__socket_close` | pass 10 | `\xe0\x00`: right in 10 of 10 | 7.3 s | 6.2 s |
| 4 | `spopWithCountCommand`, t_set.c:432 | `spopWithCountCommand` | pass 10 | `SPOP`: right in 10 of 10 | 9.0 s | 19.6 s |
| 5 | `configSetCommand`, config.c:1059 | `configSetCommand` | pass 10 | `CONFIG`: right in 10 of 10 | 8.8 s | 26.5 s |
| 6 | `sys_tree__update_clients`, sys_tree.c:84 | `sys_tree__update_clients` | pass 10 | none, it was a timer: right in 10 of 10 | 7.9 s | 10.0 s |

In 1 and 2 the mistake is not where the value is written, and whodunit cannot know that; the changed function is in the call chain.
The traffic of each bug has one fixed seed, so ten runs repeat one sequence of requests. In all of them other clients read and
write about 500 times a second, a rate at which rr keeps up as well. `bugs/` has the scripts, `results/six/` the output. rr's
time is for one run; in 3, 4 and 6 it is told to run forwards to the condition, because backwards it took minutes.
