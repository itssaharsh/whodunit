# The six bugs that the tool was built on: every try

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

[measurements.md](measurements.md#the-six-bugs-it-was-built-on) has the ten rounds on the code as it is now.
