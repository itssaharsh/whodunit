# Changes a recording by hand: python3 spoil.py RECORDING WHAT SEED FROM TO [TEXT], with FROM and TO as HH:MM:SS.mmm.
# byte: one byte of what one client sent, and with TEXT the last byte of TEXT where it was sent first;
# answer: one byte of the answers the server got from outside its memory;
# swap: two packets of different clients trade places; cut: one packet is taken out. Always between FROM and TO.
import datetime, glob, random, struct, sys

HEAD = struct.Struct("<cqQQI")  # kind, time, n, e, size: wire.go

def checksum(ip):
    at = (ip[0] & 15) * 4
    ip[at + 16:at + 18] = b"\0\0"
    data = bytes(ip[12:20]) + struct.pack(">HH", 6, len(ip) - at) + bytes(ip[at:])
    total = sum(struct.unpack(">%dH" % ((len(data) + 1) // 2), data + b"\0" * (len(data) % 2)))
    while total >> 16:
        total = (total & 0xffff) + (total >> 16)
    ip[at + 16:at + 18] = struct.pack(">H", ~total & 0xffff)

def payload(ip):
    at = (ip[0] & 15) * 4
    return at + (ip[at + 12] >> 4) * 4

where, what, rnd = sys.argv[1], sys.argv[2], random.Random(int(sys.argv[3]))
day = datetime.date.today().isoformat()
first, last = (datetime.datetime.fromisoformat(day + "T" + t).timestamp() * 1e9 for t in sys.argv[4:6])
entries = []
for path in sorted(glob.glob(where + "/log-*")):
    data, at = open(path, "rb").read(), 0
    while at + HEAD.size <= len(data):
        kind, time, n, e, size = HEAD.unpack_from(data, at)
        entries.append([path, kind, time, n, e, bytearray(data[at + HEAD.size:at + HEAD.size + size])])
        at += HEAD.size + size
inside = [x for x in entries if first < x[2] < last]
sent = [x for x in inside if x[1] == b"I" and len(x[5]) > payload(x[5]) + 3]
if what == "byte":
    x = rnd.choice(sent)
    i = rnd.randrange(payload(x[5]), len(x[5]) - 1)
    if sys.argv[6:]:
        text = sys.argv[6].encode()
        x = next(x for x in sent if text in x[5])
        i = x[5].index(text) + len(text) - 1
    was, x[5][i] = bytes(x[5][payload(x[5]):]), x[5][i] ^ 1
    checksum(x[5])
    print("byte: packet %d, %r is now %r" % (x[3], was, bytes(x[5][payload(x[5]):])))
elif what == "answer":
    x = rnd.choice([x for x in inside if x[1] == b"X" and x[5]])
    i = rnd.randrange(len(x[5]))
    x[5][i] ^= 1
    print("answer: thread %d, byte %d" % (x[3], x[4] + i))
elif what == "swap":
    a = rnd.randrange(len(sent) - 1)
    b = next(i for i in range(a + 1, len(sent)) if sent[i][5][20:22] != sent[a][5][20:22])
    sent[a][5], sent[b][5] = sent[b][5], sent[a][5]
    print("swap: packets %d and %d" % (sent[a][3], sent[b][3]))
elif what == "cut":
    x = rnd.choice(sent)
    entries.remove(x)
    print("cut: packet %d" % x[3])
files = {}
for path, kind, time, n, e, body in entries:
    files.setdefault(path, []).append(HEAD.pack(kind, time, n, e, len(body)) + body)
for path, parts in files.items():
    open(path, "wb").write(b"".join(parts))
