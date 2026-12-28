#!/usr/bin/env python3
"""Makes the tables of README.md and docs/ from the raw output in this directory: python3 results/tables.py. With "check" it
says instead which line of them is in neither, and fails: a number in the text must be one that is here."""
import glob, json, os, re, statistics, sys

here = os.path.dirname(os.path.abspath(__file__))
top = os.path.dirname(here)

def read(name):
    return open(os.path.join(here, name), errors="replace").read()

def parts(text, head):
    """The text cut at the lines that match head, as (match, what follows)."""
    at = list(re.finditer(head, text, re.M))
    return [(m, text[m.end():n]) for m, n in zip(at, [m.start() for m in at[1:]] + [len(text)])]

def verdict(text, fixed):
    """What whodunit said, held against the functions that the public fix changed. The rule is in unseen/README.md."""
    said = re.search(r"^\S.* was set to .* by (\S+) at (\S+)$", text, re.M)
    took = re.search(r"checked: (\d+) of \1 replays ended .*; ([\d.]+) s in all", text)
    if not said or not took:
        return "not named", "none", None
    chain = re.findall(r"^\s+#\d+\s+(?:0x\w+ in )?([\w.]+)", text, re.M)
    result = "pass" if said[1] in fixed else "writer only" if set(fixed) & set(chain) else "**wrong**"
    return result, "`%s`, %s" % (said[1], os.path.basename(said[2])), float(took[2])

def table(name, head, rows):
    print("\n%s\n" % name)
    print("| " + " | ".join(head) + " |")
    print("|" + "---|" * len(head))
    for row in rows:
        print("| " + " | ".join(str(x) for x in row) + " |")

def seconds(t):
    return "%.1f s" % t if t is not None else "-"

def number(n):
    return format(int(n), ",")

def request(text):
    """The request that whodunit named, or nothing."""
    said = re.search(r"^that thread was working on: (.*?)(?:, sent at \S+)?$", text, re.M)
    return said and said[1].replace("|", "\\|")

# In the first run of the fresh list the storage of our machine was full, and the snapshots of case 16 ended before the mistake. By the
# rule the function that whodunit named is a pass, but it is an earlier, right write of the same number, so it does not count as one.
EARLY = {("fresh/run.txt", 16): "not named (a write before the mistake)"}

def plain(said):
    """A request as one would type it: without the counts that Redis' protocol puts before each word."""
    if not said or said[0] != '"':
        return said and said.split(" from ")[0] or "none"
    text = re.sub(r"(?:^|(?<=\\n))[*$]\d+\\r\\n", "", re.match(r'"(.*)" (?:\(the first of|from )', said)[1])
    text = text.replace("\\r\\n", " ").strip()
    return "`%s`" % (text if len(text) < 60 else text[:40] + "...")

def cases(where, output):
    """What came out for each case of a list: the case, the result, the line, the request and the seconds."""
    if not os.path.exists(os.path.join(here, output)):
        return []
    known = {c["id"]: c for c in json.load(open(os.path.join(top, where, "list.json")))}
    out = []
    for m, text in parts(read(output), r"^== case (\d+): .*$"):
        c = known[int(m[1])]
        result, line, took = verdict(text, c["fixed"])
        out.append((c, EARLY.get((output, c["id"]), result), line, plain(request(text)), took))
    return out

def count(rows):
    kinds = [r[1].split(" (")[0].strip("*") for r in rows]
    return ", ".join("%s: %d" % (k, kinds.count(k)) for k in ("pass", "writer only", "not named", "wrong"))

def unseen():
    first = cases("unseen", "unseen/run.txt")
    fix = lambda c: "[`%s`](%s)" % (c["fixed"][0], c["fix"])
    table("Six mistakes that the tool was not built on, one run each", ("server", "the mistake", "the line whodunit named", "the public fix changed", "result", "answer after"),
          [(c["server"], c["mistake"], line, fix(c), result, seconds(took)) for c, result, line, _, took in first])
    print("\n" + count(first))
    second, third = cases("unseen", "unseen/second.txt"), cases("unseen", "unseen/third.txt")
    if third:
        table("The same six again", ("server", "first run, the one that counts", "second run", "third run", "the request it named"),
              [(a[0]["server"],) + tuple(x[1] + (", " + seconds(x[4]) if x[4] else "") for x in (a, b, c)) + (c[3],) for a, b, c in zip(first, second, third)])
        print("\n" + "; ".join(map(count, (first, second, third))))
    first, second = cases("fresh", "fresh/run.txt"), cases("fresh", "fresh/second.txt")
    table("Four more mistakes that the tool was not built on", ("server", "the mistake", "the public fix changed", "first run, the one that counts", "second run", "the line it named then", "the request it named then"),
          [(a[0]["server"], a[0]["mistake"], fix(a[0]), a[1], b[1] + ", " + seconds(b[4]), b[2], b[3]) for a, b in zip(first, second)])
    print("\n" + "; ".join(map(count, (first, second))))

def current():
    """All ten with the current version: the newest output of each list."""
    newest = lambda where, *outputs: next(filter(None, (cases(where, output) for output in outputs)))
    return newest("unseen", "unseen/seventh.txt", "unseen/sixth.txt") + newest("fresh", "fresh/seventh.txt", "fresh/fifth.txt")

def often():
    """The ten again with a snapshot every 200 ms: those around the mistake are gone when the question comes."""
    rows = []
    for before, (where, output) in zip((current()[:6], current()[6:]), (("unseen", "unseen/often.txt"), ("fresh", "fresh/often.txt"))):
        texts = [text for _, text in parts(read(output), r"^== case (\d+): .*$")]
        for (_, _, was, _, _), (c, _, line, said, took), text in zip(before, cases(where, output), texts):
            whole, stops = re.search(r"^a copy that stopped (\d+) times in between .*?: (\d+) packets", text, re.M), "no shorter step is found" in text
            packets = re.search(r"^replay 1: .*?; (\d+) packets", text, re.M)
            how = "the whole step: the value came back in it" if stops else "one step of %s in %s" % (number(packets[1]), number(whole[2])) if whole else "a step of 0.2 s, not thinned yet"
            rows.append((c["server"], line, said, "yes" if line == was else "**no**", how, seconds(took)))
    table("The ten with a snapshot every 200 ms", ("server", "the line whodunit named", "the request it named", "the same line as above", "what was replayed three times, in packets", "answer after"), rows)

def ten():
    table("The ten with the current version, one run each", ("server", "the mistake", "the line whodunit named", "the public fix changed", "the same function", "answer after"),
          [(c["server"], c["mistake"], line, "[`%s`](%s)" % (c["fixed"][0], c["fix"]), {"pass": "yes", "writer only": "no, in the call chain"}.get(result, result), seconds(took)) for c, result, line, _, took in current()])

# What the client that sets off each bug sends. Number 6 is a timer's work, so no request must be named.
ASKED = {"1": "FLUSHALL", "2": "EVAL", "3": r'"\xe0\x00"', "4": "SPOP", "5": "CONFIG", "6": None}
FIXED = {"1": "touchAllWatchedKeysInDb", "2": "evalGenericCommand", "3": "net__socket_close", "4": "spopWithCountCommand", "5": "configSetCommand", "6": "sys_tree__update_clients"}

def fixes():
    known = {c["id"]: c for where in ("unseen", "fresh") for c in json.load(open(os.path.join(top, where, "list.json")))}
    for title, name in (("Does the fix help? The first run, the one that counts: each build started once", "fixes/run.txt"), ("The same again, each build started three times", "fixes/second.txt"),
                        ("The same with faster answers", "fixes/third.txt"), ("The same on virtax 0.1.24", "fixes/fourth.txt")):
        if not os.path.exists(os.path.join(here, name)):
            continue
        rows, tally = [], {}
        for m, text in parts(read(name), r"^== case (\d+): .*$"):
            c, row = known[int(m[1])], []
            for build, right in (("with-the-fix", "is not so"), ("without-it", "is the same")):
                said = next((t for a, t in parts(text, r"^\$ whodunit ask -try \./(\S+) .*$") if a[1] == build), "")
                old, new = ("; ".join(dict.fromkeys(re.findall(r"^(?:run \d: )?with %s it is (.*)$" % b, said, re.M))) or "-" for b in ("the old build", r"\./" + build))
                says = re.search(r"^so with \./\S+ it (.*)$", said, re.M)
                result = "cannot tell" if not says else "right" if says[1] == right else "**wrong**"
                tally.setdefault(build, []).append(result.strip("*"))
                row += [old, new, result]
            rows.append((c["id"], "[%s](%s)" % (c["server"], c["fix"])) + tuple(row))
        table(title, ("", "server and fix", "the old build's number", "with the public fix", "answer", "the old build's number, asked again", "the old build, given as a fix", "answer"), rows)
        print("\n" + "; ".join("%s: %s" % (what, ", ".join("%s: %d" % (k, tally[build].count(k)) for k in ("right", "wrong", "cannot tell"))) for what, build in (("the fix", "with-the-fix"), ("no fix", "without-it"))))

def six():
    got, rr = {}, {}
    for name in glob.glob(os.path.join(here, "six/round-*.txt")):
        for m, text in parts(read(name), r"^== bug (\d): (.*)$"):
            said, want = request(text), ASKED[m[1]]
            got.setdefault(m[1], []).append(verdict(text, [FIXED[m[1]]]) + (said is None if want is None else said is not None and want in said,))
    for m, text in parts(read("six/rr.txt"), r"^== bug (\d) with rr$"):
        took = re.search(r"rr answered in (\d+) ms", text)
        rr[m[1]] = int(took[1]) / 1000 if took else None
    rows = []
    for bug, all in sorted(got.items()):
        kinds = sorted({x[0] for x in all})
        lines = sorted({x[1] for x in all})
        what = "`%s`" % ASKED[bug].strip('"') if ASKED[bug] else "none, it was a timer"
        rows.append((bug, "; ".join(lines), "`%s`" % FIXED[bug], ", ".join("%s %d" % (k, sum(x[0] == k for x in all)) for k in kinds), "%s: right in %d of %d" % (what, sum(x[3] for x in all), len(all)), seconds(statistics.median(x[2] for x in all if x[2])), seconds(rr.get(bug))))
    table("The six bugs that the tool was built on, ten runs each", ("bug", "the line whodunit named", "the public fix changed", "ten runs", "the request", "answer after, median", "rr, one run"), rows)
    named = sum(x[0] != "not named" for all in got.values() for x in all)
    wrong = sum(x[0] == "**wrong**" for all in got.values() for x in all)
    print("\nnamed a line in %d of %d runs, a wrong one in %d" % (named, sum(map(len, got.values())), wrong))

def long():
    rows = []
    for name in sorted(glob.glob(os.path.join(here, "long/spop-*.txt")), key=lambda n: int(re.search(r"(\d+)\.txt", n)[1])):
        text = read(name).partition("\n== asked again")[0]
        load = re.search(r"^(\d+) requests, (\d+) a second", text, re.M)
        _, line, took = verdict(text, ["spopWithCountCommand"])
        said, port = request(text) or "", re.search(r"^set off at \S+ from port (\S+)$", text, re.M)[1]
        right = said.startswith('"SPOP colours') and said.endswith(" from " + port)
        less = re.search(r"^one more copy got .* is (-?\d+)$", text, re.M)
        differ = {int(n) for n in re.findall(r"of memory, (\d+) words differ", text)}
        rows.append((re.search(r"(\d+)\.txt", name)[1], text[9:16], number(load[1]), number(load[2]), re.search(r"^(\d+) snapshots; ", text, re.M)[1], re.search(r"at the last snapshot, (\S+)", text)[1],
                     re.search(r"the load ended at (\S+)", text)[1], line, plain(said) + (", right" if right else ", **wrong**"), number(less[1]) if less else "-", max(differ, default="-"), seconds(took)))
    table("Ten minutes at 20,000 requests a second", ("run", "build", "requests", "a second", "snapshots", "the last one", "the load ended", "the line whodunit named", "the request it named",
          "the number without that client", "words different", "answer after"), rows)
    rows = []
    for name in sorted(glob.glob(os.path.join(here, "long/spop-*.txt"))):
        new, again, old = read(name).partition("\n== asked again")
        if not again:
            continue
        step, whole = (re.search(what, new, re.M) for what in (r"^replay 1: .*?; (\d+) packets", r"^a copy that stopped \d+ times in between .*?: (\d+) packets"))
        sides = [(verdict(text, ["spopWithCountCommand"])[1:], request(text), max(map(int, re.findall(r"of memory, (\d+) words differ", text)), default="-")) for text in (new, old)]
        same = sides[0][0][0] == sides[1][0][0] != "none" and sides[0][1] == sides[1][1] is not None
        rows.append((re.search(r"(\d+)\.txt", name)[1], number(whole[1]) if whole else "-", number(step[1]) if step else "-", "yes" if same else "**no**", sides[0][2], sides[1][2], seconds(sides[0][0][1]), seconds(sides[1][0][1])))
    table("The same recording asked by both programs", ("run", "packets in the half minute", "in the second that is replayed three times", "both name the same line and request", "words different, new program", "words different, build 573b8b4", "answer after, new program", "answer after, build 573b8b4"), rows)
    text = read("long/rr-spop.txt")
    load, size, line = re.search(r"^(\d+) requests, (\d+) a second", text, re.M), re.search(r"(\d+) MB of trace", text), re.search(r"^(?:\(rr\) )*#0 .*?(\w+) \(.* at (\S+:\d+)", text, re.M)
    table("The same with rr", ("requests it let through", "a second", "trace", "the line rr named", "answer after, asked from the start"),
          [(number(load[1]), number(load[2]), size[1] + " MB", "`%s`, %s" % line.groups(), seconds(int(re.search(r"rr ended with 0 after (\d+) ms", text)[1]) / 1000))])

def windows():
    rows = []
    text = read("windows-1fb81cc.txt")
    for m, part in parts(text, r"^(?:=== (windows|expiring|chapters|coarse);|-- (one byte changed)).*$"):
        same = re.search(r"^(\d+) of (\d+) windows the same", part, re.M)
        none = re.search(r"^(\d+) of these had no request", part, re.M)
        what = {"windows": "a minute, unchanged", "expiring": "half a minute with keys that expire", "chapters": "150 seconds, so with old snapshots thinned out", "coarse": "150 seconds, a snapshot every half minute"}.get(m[1], "the minute again, one byte of one request changed in each")
        sizes = [int(n) for n in re.findall(r"^ *\d+ -> +\d+: (\d+) packets", part, re.M)]
        extra = re.search(r"keys that expired: (\d+)", part)
        rows.append((what, "%s of %d" % (same[1], int(same[2]) - (int(none[1]) if none else 0)), number(max(sizes)), extra[1] if extra else ""))
    table("Windows between two snapshots that end the same: memory and replies", ("4,800 requests a second", "the same", "packets in the longest", "keys expired"), rows)
    rows = []
    for m, part in parts(read("rates.txt"), r"^-- asked for (\d+) a second$"):
        same = re.search(r"^(\d+) of (\d+) windows the same", part, re.M)
        rows.append((number(m[1]), number(re.search(r"requests, (\d+) a second", part)[1]), "%s of %s" % same.groups(), re.search(r"heard nothing for (\d+) ms at a (?:point|snapshot)", part)[1] + " ms"))
    table("The same at higher rates", ("requests a second, asked for", "reached", "the same", "pause at a snapshot, median"), rows)

def speed():
    got = {}
    text = read("speed-47c109a.txt") + read("speed.txt").partition("=== rr_outside")[2] # whodunit has no part in the numbers on the host itself
    for name, what, rate, wait in re.findall(r"^(\S.*?) +(SET|GET) +(\d+) req/s .* max (\S+) ms$", text, re.M):
        got.setdefault(name, {}).setdefault(what, []).append((float(rate), float(wait)))
    middle = lambda all: number(statistics.median(r for r, _ in all))
    table("redis-benchmark flat out, 50 connections, median of three", ("", "SET/s", "GET/s", "longest wait"),
          [(n.replace("on the worker", "on the host itself"), middle(g["SET"]), middle(g["GET"]), "%.0f ms" % max(w for all in g.values() for _, w in all)) for n, g in got.items()])
    rows = []
    for name in ["planted.txt"] + sorted(glob.glob(os.path.join(here, "planted-*.txt"))):
        text = read(name)
        right = [float(t) for _, t in re.findall(r"was set to 16961 by (rename_session) at \S*victim.c:\d+\n[\s\S]*?; ([\d.]+) s in all", text)]
        took = re.search(r"rr answered in (\d+) ms", text)
        rows.append((re.search(r"whodunit (\w{7})", text)[1], "%d of %d" % (len(right), len(re.findall("^-- set off", text, re.M))), ", ".join(map(seconds, right)) or "-", seconds(int(took[1]) / 1000) if took else "-"))
    table("The planted bug", ("build", "whodunit, right line", "answers after", "rr, one run"), rows)

def main():
    for make in (unseen, ten, often, fixes, long, six, windows, speed):
        make()

if sys.argv[1:] == ["check"]:
    import contextlib, io
    out = io.StringIO()
    with contextlib.redirect_stdout(out):
        main()
    texts = "\n".join(open(f).read() for f in [os.path.join(top, "README.md")] + glob.glob(os.path.join(top, "docs/*.md")))
    missing = [line for line in out.getvalue().split("\n") if line.startswith("| ") and line not in texts]
    print("\n".join(["not in README.md or docs/:"] + missing) if missing else "every row of the tables is in README.md or docs/")
    sys.exit(bool(missing))
main()
