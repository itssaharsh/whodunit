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

def unseen():
    cases = {c["id"]: c for c in json.load(open(os.path.join(top, "unseen/list.json")))}
    rows, count = [], {}
    for m, text in parts(read("unseen/run.txt"), r"^== case (\d+): .*$"):
        c = cases[int(m[1])]
        result, line, took = verdict(text, c["fixed"])
        count[result] = count.get(result, 0) + 1
        rows.append((c["id"], c["server"], c["mistake"], line, "[`%s`](%s)" % (c["fixed"][0], c["fix"]), result, seconds(took)))
    table("Six mistakes that the tool was not built on, one run each", ("", "server", "the mistake", "the line whodunit named", "the public fix changed", "result", "answer after"), rows)
    print("\n" + ", ".join("%s: %d" % x for x in count.items()))

FIXED = {"1": "touchAllWatchedKeysInDb", "2": "evalGenericCommand", "3": "net__socket_close", "4": "spopWithCountCommand", "5": "configSetCommand", "6": "sys_tree__update_clients"}

def six():
    got, rr = {}, {}
    for name in glob.glob(os.path.join(here, "six/round-*.txt")):
        for m, text in parts(read(name), r"^== bug (\d): (.*)$"):
            got.setdefault(m[1], []).append(verdict(text, [FIXED[m[1]]]))
    for m, text in parts(read("six/rr.txt"), r"^== bug (\d) with rr$"):
        took = re.search(r"rr answered in (\d+) ms", text)
        rr[m[1]] = int(took[1]) / 1000 if took else None
    rows = []
    for bug, all in sorted(got.items()):
        kinds = sorted({r for r, _, _ in all})
        lines = sorted({line for _, line, _ in all})
        rows.append((bug, "; ".join(lines), "`%s`" % FIXED[bug], ", ".join("%s %d" % (k, sum(r == k for r, _, _ in all)) for k in kinds), seconds(statistics.median(t for _, _, t in all if t)), seconds(rr.get(bug))))
    table("The six bugs that the tool was built on, ten runs each", ("bug", "the line whodunit named", "the public fix changed", "ten runs", "answer after, median", "rr, one run"), rows)
    named = sum(r != "not named" for all in got.values() for r, _, _ in all)
    wrong = sum(r == "**wrong**" for all in got.values() for r, _, _ in all)
    print("\nnamed a line in %d of %d runs, a wrong one in %d" % (named, sum(map(len, got.values())), wrong))

def long():
    rows = []
    for name in sorted(glob.glob(os.path.join(here, "long/whodunit-*.txt"))):
        text = read(name)
        load = re.search(r"^(\d+) requests, (\d+) a second; answers took (\S+) \(median\), (\S+) \(99%\), (\S+) at worst", text, re.M)
        points = re.search(r"^(\d+) points; ", text, re.M)
        ended, last = re.search(r"the load ended at (\S+)", text), re.search(r"at the last point, (\S+)", text)
        _, line, took = verdict(text, ["configSetCommand"])
        differ = {int(n) for n in re.findall(r"of memory, (\d+) words differ", text)}
        rows.append((os.path.basename(name)[9:-4], re.match(r"whodunit (\w{7})", text)[1], number(load[1]), number(load[2]), points[1], last and last[1], ended[1], line, max(differ) if differ else "-", seconds(took)))
    table("Ten minutes at 20,000 requests a second", ("run", "build", "requests", "a second", "points", "the last one", "the load ended", "the line whodunit named", "words different", "answer after"), rows)
    text = read("long/rr.txt")
    load, size = re.search(r"^(\d+) requests, (\d+) a second", text, re.M), re.search(r"(\d+) MB of trace", text)
    def asked(text):
        line = re.search(r"^(?:\(rr\) )*#0 .*?(\w+) \(.* at (\S+:\d+)", text, re.M)
        return line and "`%s`, %s" % line.groups(), seconds(int(re.search(r"rr ended with 0 after (\d+) ms", text)[1]) / 1000)
    table("The same with rr", ("requests it let through", "a second", "trace", "the line rr named", "backwards from the end", "forwards from the start"),
          [(number(load[1]), number(load[2]), size[1] + " MB") + asked(text) + asked(read("long/rr-forwards.txt"))[1:]])

def windows():
    rows = []
    text = read("windows.txt")
    for m, part in parts(text, r"^(?:=== (windows|expiring|chapters);|-- (one byte changed)).*$"):
        same = re.search(r"^(\d+) of (\d+) windows the same", part, re.M)
        none = re.search(r"^(\d+) of these had no request", part, re.M)
        what = {"windows": "a minute, unchanged", "expiring": "half a minute with keys that expire", "chapters": "150 seconds, so with old points thinned out"}.get(m[1], "the minute again, one byte of one request changed in each")
        sizes = [int(n) for n in re.findall(r"^ *\d+ -> +\d+: (\d+) packets", part, re.M)]
        extra = re.search(r"keys that expired: (\d+)", part)
        rows.append((what, "%s of %d" % (same[1], int(same[2]) - (int(none[1]) if none else 0)), number(max(sizes)), extra[1] if extra else ""))
    table("Windows between two points that end the same: memory and replies", ("4,800 requests a second", "the same", "packets in the longest", "keys expired"), rows)
    rows = []
    for m, part in parts(read("rates.txt"), r"^-- asked for (\d+) a second$"):
        same = re.search(r"^(\d+) of (\d+) windows the same", part, re.M)
        rows.append((number(m[1]), number(re.search(r"requests, (\d+) a second", part)[1]), "%s of %s" % same.groups(), re.search(r"heard nothing for (\d+) ms at a point", part)[1] + " ms"))
    table("The same at higher rates", ("requests a second, asked for", "reached", "the same", "pause at a point, median"), rows)

def speed():
    got = {}
    for name, what, rate, wait in re.findall(r"^(\S.*?) +(SET|GET) +(\d+) req/s .* max (\S+) ms$", read("speed.txt"), re.M):
        got.setdefault(name, {}).setdefault(what, []).append((float(rate), float(wait)))
    middle = lambda all: number(statistics.median(r for r, _ in all))
    table("redis-benchmark flat out, 50 connections, median of three", ("", "SET/s", "GET/s", "longest wait"),
          [(n, middle(g["SET"]), middle(g["GET"]), "%.0f ms" % max(w for all in g.values() for _, w in all)) for n, g in got.items()])
    right = [float(t) for _, t in re.findall(r"was set to 16961 by (rename_session) at victim.c:15[\s\S]*?; ([\d.]+) s in all", read("planted.txt"))]
    took = re.search(r"rr answered in (\d+) ms", read("planted.txt"))
    table("The planted bug", ("whodunit, right line", "answers after", "rr, one run"), [("%d of 3" % len(right), ", ".join(map(seconds, right)), seconds(int(took[1]) / 1000))])

def main():
    for make in (unseen, long, six, windows, speed):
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
