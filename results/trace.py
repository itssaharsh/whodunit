# For measure.sh: for every window that ended the same although a byte was changed in it, what became of the changed key before
# the window ended? Reads recording/ and spoil.txt, what "whodunit prove -spoil" said.
import glob, json, re, struct

points, given = [], {}
for name in sorted(glob.glob("recording/log-*")):
    log, at = open(name, "rb").read(), 0
    while at + 29 <= len(log):
        kind, _, n, _, size = struct.unpack_from("<cqQQI", log, at)
        body, at = log[at + 29:at + 29 + size], at + 29 + size
        if kind == b"P":
            points.append((n, json.loads(body)))
        elif kind == b"I":
            head = (body[0] & 15) * 4
            given[n] = body[head + (body[head + 12] >> 4) * 4:int.from_bytes(body[2:4], "big")]
points = [p for p in points if p[1].get("still", p[1].get("Still"))]
lines = open("spoil.txt").read().split("\n")

def sets(body):
    return re.findall(rb"\*(?:3|5)\r\n\$3\r\nSET\r\n\$\d+\r\n([^\r]+)\r\n", body)

noticed = again = 0
for before, line in zip(lines, lines[1:]):
    window = re.match(r" *(\d+) -> +(\d+):", line)
    changed = re.match(r"changed packet (\d+)", before)
    if not window or not changed:
        if window:
            print("window", window[1], "had no request to change")
        continue
    n, end = int(changed[1]), points[int(window[2])][0]
    key = (sets(given[n]) or [None])[-1]
    later = [m for m in range(n + 1, end + 1) if key in sets(given.get(m, b""))]
    if "SAME" in line:
        print("window", window[1], "is the same: changed packet", n, "key", key, "; the same key was SET again by packets", later)
    else:
        noticed, again = noticed + 1, again + bool(later)
print("noticed:", noticed, "; of these the key was SET again later in", again)
