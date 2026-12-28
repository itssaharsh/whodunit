#!/usr/bin/env python3
"""Makes site/data.js from the recorded outputs in results/, so that every number on the page is one that is there:
python3 site/data.py. With "check" it says instead whether site/data.js is what the outputs give, and fails if not."""
import html.parser
import contextlib, io, json, os, re, sys

here = os.path.dirname(os.path.abspath(__file__))
top = os.path.dirname(here)
sys.path.insert(0, os.path.join(top, "results"))
argv, sys.argv = sys.argv, sys.argv[:1]
with contextlib.redirect_stdout(io.StringIO()):
    import tables  # the same reading of the outputs as the tables of README.md and docs/
sys.argv = argv


def one(pattern, text, kind=str):
    found = re.search(pattern, text, re.M)
    assert found, pattern
    return kind(found[1]) if found.re.groups == 1 else found.groups()


def ten_minutes(name):
    """One recording of ten minutes, as far as the newest program was asked about it."""
    text = tables.read(name).split("== asked again")[0]
    asked = text[text.index("$ whodunit ask"):]
    end = "\nso without that client it is not so"
    answer = asked[:asked.index(end) + len(end)]
    replays = [dict(packets=int(p), connections=int(c), reply_bytes=int(b), seconds=float(s), memory_mb=float(m), words=int(w)) for p, c, b, s, m, w in re.findall(
        r"^replay \d: spopWithCountCommand at t_set\.c:432; (\d+) packets, (\d+) new connections, 0 forced, replies (\d+) of \3 bytes the same, ([\d.]+) s; ([\d.]+) MB of memory, (\d+) words differ$", asked, re.M)]
    assert len(replays) == 3, name
    # one copy goes through half a minute only where the old snapshots were thinned out; elsewhere the question gives the second at once
    walk = "\na copy that stopped " in asked and one(r"^a copy that stopped (\d+) times in between ended as the real machine did: (\d+) packets, (\d+) new connections, 0 forced, replies (\d+) of \4 bytes the same, ([\d.]+) s; ([\d.]+) MB of memory, (\d+) words differ$", asked)
    half = one(r"^server\.dirty > 1000000000 was true from some moment between (\S+) and (\S+) \((\d+) copies, ([\d.]+) s\)$", asked)
    last = one(r"^server\.dirty is (\d+) \((\d+) bytes at (0x[0-9a-f]+)\) at the last snapshot, (\S+)$", asked)
    wrote = one(r"^server\.dirty was set to (\d+) by (\S+) at (\S+)$", asked)
    request = one(r'^that thread was working on: "(.*)" from (\S+), sent at (\S+)$', asked)
    without = one(r"^one more copy got the same packets without the (\d+) of (\S+) and ran by itself: at its end server\.dirty is (\d+)$", asked)
    assert without[1] == request[1], name
    return dict(
        output="results/" + name,
        build=one(r"^whodunit (\w{7})", text),
        began=one(r"^whodunit .*; (\S+)$", text),
        seconds=one(r"^whodunit .*, (\d+) s, set off", text, int),
        set_off_after=one(r"set off after (\d+) s", text, int),
        members=one(r"^SADD (colours .*): :3$", text).split()[1:],
        popped=re.findall(r"^SPOP colours 1000000000: ([a-z]+)$", text, re.M),
        requests=one(r"^(\d+) requests,", text, int),
        a_second=one(r"^\d+ requests, (\d+) a second", text, int),
        snapshots=one(r"^(\d+) snapshots;", text, int),
        packets_in=one(r"^\d+ snapshots; (\d+) packets in", text, int),
        packets_out=one(r"packets in, (\d+) out", text, int),
        pause_ms=one(r"^the server heard nothing for (\d+) ms at a snapshot \(median\)", text, int),
        question=one(r"^\$ (whodunit ask .*)$", asked),
        last=dict(value=int(last[0]), bytes=int(last[1]), address=last[2], at=last[3]),
        half=dict(since=half[0], until=half[1], copies=int(half[2]), seconds=float(half[3])),
        walk=walk and dict(stops=int(walk[0]), packets=int(walk[1]), connections=int(walk[2]), reply_bytes=int(walk[3]), seconds=float(walk[4]), memory_mb=float(walk[5]), words=int(walk[6])),
        second=dict(zip(("since", "until"), re.findall(r"^server\.dirty > 1000000000 was true from some moment between (\S+) and (\S+)$", asked, re.M)[0] if walk else half[:2])),
        replays=replays,
        wrote=dict(value=int(wrote[0]), function=wrote[1], line=wrote[2]),
        stack=re.findall(r"^    (#\d.*)$", asked, re.M),
        request=dict(text=request[0], client=request[1], sent=request[2]),
        checked=dict(replays=one(r"^checked: (\d+) of \1 replays ended", asked, int), seconds=one(r"word for word; ([\d.]+) s in all$", asked, float)),
        without=dict(packets=int(without[0]), client=without[1], value=int(without[2])),
        answer=answer.split("\n"),
    )


def old_mistakes():
    """The ten old mistakes with the current version: what tables.py reads, and the recorded answer itself."""
    texts = {}
    for output in ("unseen/seventh.txt", "fresh/seventh.txt"):
        for found, text in tables.parts(tables.read(output), r"^== case (\d+): .*$"):
            texts[int(found[1])] = (output, text)
    rows = []
    for case, result, line, request, took in tables.current():
        output, text = texts[case["id"]]
        asked = text[text.index("$ whodunit ask"):]
        answer = asked[:asked.index("\n", asked.index("\nchecked: ") + 1)]
        function, where = re.fullmatch(r"`(.*)`, (.*)", line).groups()
        rows.append(dict(
            server=case["server"], mistake=case["mistake"], function=function, line=where, request=request.strip("`"),
            fix=case["fix"], fixed=case["fixed"][0], same={"pass": True, "writer only": False}[result], seconds=took,
            output="results/" + output, answer=answer.split("\n")))
    assert len(rows) == 10
    return rows


def build():
    recordings = lambda *numbers: [ten_minutes("long/spop-%d.txt" % n) for n in numbers]
    times = lambda some: sorted(r["checked"]["seconds"] for r in some)
    five, upgrading, elsewhere = recordings(28, 29, 30, 31, 35), recordings(26, 27), recordings(32, 33, 34)
    run = dict(five[1])  # the page draws this one: here the old snapshots were thinned out, so the way leads through half a minute
    for other in five:
        del other["answer"], other["stack"]
    return dict(run=run, five=five, times=times(five), middle=times(five)[2], upgrading=times(upgrading), elsewhere=times(elsewhere),
                rates=sorted(r["a_second"] for r in elsewhere), ten=old_mistakes())


class Page(html.parser.HTMLParser):
    """The words of every element of the page that carries data-v, the place in the data that it shows."""

    def __init__(self):
        super().__init__()
        self.open, self.found = [], []

    def handle_starttag(self, tag, attrs):
        if tag not in ("meta", "link", "img", "br", "input"):
            self.open.append([dict(attrs).get("data-v"), ""])

    def handle_endtag(self, tag):
        place, words = self.open.pop()
        if place:
            self.found.append((place, words))
        if self.open:
            self.open[-1][1] += words

    def handle_data(self, data):
        if self.open:
            self.open[-1][1] += data


def page_differs(data):
    """The figures and recorded lines written into index.html that are not what the outputs give."""
    page = Page()
    page.feed(open(os.path.join(here, "index.html"), encoding="utf-8").read())
    wrong = []
    for place, words in page.found:
        value = data
        for key in place.split("."):
            value = value[int(key)] if isinstance(value, list) else value[key]
        same = words.replace(",", "") == str(value) if isinstance(value, (int, float)) else words.strip() == str(value).strip()
        if not same:
            wrong.append("%s: the page says %r, the outputs give %r" % (place, words, value))
    assert page.found, "index.html shows no figure"
    return wrong


built = build()
text = "// Made by site/data.py from the recorded outputs in results/. Do not edit.\nwindow.WHODUNIT = %s;\n" % json.dumps(built, indent=1, ensure_ascii=False)
path = os.path.join(here, "data.js")
if sys.argv[1:] == ["check"]:
    same = os.path.exists(path) and open(path, encoding="utf-8").read() == text
    print("site/data.js is what the outputs in results/ give" if same else "site/data.js differs from the outputs in results/: run python3 site/data.py")
    wrong = page_differs(built)
    print("\n".join(wrong) if wrong else "site/index.html: every figure and recorded line in it is what the outputs give")
    sys.exit(not same or bool(wrong))
open(path, "w", encoding="utf-8").write(text)
