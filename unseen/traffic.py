# The outside world for one of the cases in list.json: python3 traffic.py ID SECONDS. Four clients read and write all the
# time, about 500 requests a second, with the seed of the case. Halfway another one does what sets off the mistake, and
# prints what it sees of it. It needs a server that has just started. HOST is the server, if it is not under whodunit.
import json
import os
import random
import socket
import struct
import sys
import threading
import time

HOST, PORT = os.environ.get("HOST", "10.9.0.2"), None
kept = []  # connections stay open until the recording is over, unless they are closed on purpose


class Conn:
    def __init__(self):
        self.s = socket.create_connection((HOST, PORT), timeout=5)
        self.f = self.s.makefile("rb")
        kept.append(self)

    def send(self, data):
        self.s.sendall(data)

    def line(self):
        data = self.f.readline()
        if not data:
            raise ConnectionError("server closed the connection")
        return data.rstrip(b"\r\n")

    def read(self, n):
        data = self.f.read(n)
        if len(data) != n:
            raise ConnectionError("server closed the connection")
        return data

    def close(self):
        self.f.close()
        self.s.close()


# ---- Redis / Valkey ----

def resp_read(c):
    line = c.line()
    kind, rest = line[:1], line[1:]
    if kind == b":":
        return int(rest)
    if kind == b"$":
        return None if rest == b"-1" else c.read(int(rest) + 2)[:-2]
    if kind == b"*":
        return None if rest == b"-1" else [resp_read(c) for _ in range(int(rest))]
    return line  # +OK or -ERR ...


def cmd(c, *args, show=True):
    args = [a if isinstance(a, bytes) else str(a).encode() for a in args]
    c.send(b"*%d\r\n" % len(args) + b"".join(b"$%d\r\n%s\r\n" % (len(a), a) for a in args))
    reply = resp_read(c)
    if show:
        print(">", " ".join(repr(a)[2:-1] for a in args))
        print("  ", reply)
    return reply


def decrby():
    c = Conn()
    cmd(c, "SET", "x", 100000)
    cmd(c, "DECRBY", "x", -9223372036854775808)
    got = int(cmd(c, "GET", "x"))
    print("SYMPTOM: 100000 minus a negative number gave %d (expected: larger than 100000, or an overflow error)" % got)


def stream_lag():
    c = Conn()
    for i in range(1, 6):
        cmd(c, "XADD", "s", "%d-0" % i, "f", "v")
    cmd(c, "XGROUP", "CREATE", "s", "g", "0")
    read = ("XREADGROUP", "GROUP", "g", "c", "COUNT", 1, "STREAMS", "s", ">")
    cmd(c, *read)
    cmd(c, "XDEL", "s", "2-0")
    cmd(c, *read)
    group = cmd(c, "XINFO", "GROUPS", "s")[0]
    info = dict(zip(group[::2], group[1::2]))
    left = len(cmd(c, "XRANGE", "s", "(3-0", "+"))
    print("SYMPTOM: entries-read %s, lag %s, but %d entries are left to read" % (info[b"entries-read"], info[b"lag"], left))


def function_memory():
    c = Conn()

    def info():
        text = cmd(c, "INFO", "memory", show=False).decode()
        pairs = dict(l.split(":", 1) for l in text.splitlines() if ":" in l)
        keys = ("number_of_functions", "number_of_libraries", "used_memory_functions")
        print("  ", {k: pairs[k] for k in keys})
        return int(pairs["used_memory_functions"])

    cmd(c, "FUNCTION", "LOAD",
        "#!lua name=lib1\nredis.register_function('f1', function(keys, args) return 1 end)")
    before = info()
    dump = cmd(c, "FUNCTION", "DUMP")
    cmd(c, "FUNCTION", "RESTORE", dump, "REPLACE")
    after = info()
    print("SYMPTOM: used_memory_functions went from %d to %d with the same library loaded" % (before, after))


# ---- Mosquitto (MQTT 3.1.1) ----

def mstr(s):
    return struct.pack(">H", len(s)) + s


def packet(first, body):
    n, size = len(body), b""
    while True:
        n, digit = divmod(n, 128)
        size += bytes([digit | (128 if n else 0)])
        if not n:
            return bytes([first]) + size + body


def mqtt_read(c, wait=5.0):
    """One packet as (type, flags, body), or None when nothing comes within wait seconds."""
    c.s.settimeout(wait)
    try:
        first = c.s.recv(1)
    except socket.timeout:
        return None
    if not first:
        raise ConnectionError("broker closed the connection")
    c.s.settimeout(5)
    size = shift = 0
    while True:
        b = mqtt_exact(c, 1)[0]
        size |= (b & 127) << shift
        shift += 7
        if not b & 128:
            break
    return first[0] >> 4, first[0] & 15, mqtt_exact(c, size)


def mqtt_exact(c, n):
    data = b""
    while len(data) < n:
        part = c.s.recv(n - len(data))
        if not part:
            raise ConnectionError("broker closed the connection")
        data += part
    return data


def expect(c, kind):
    p = mqtt_read(c)
    if p is None or p[0] != kind:
        raise RuntimeError("expected MQTT packet type %d, got %r" % (kind, p))
    return p


def mqtt_connect(client_id, clean):
    c = Conn()
    c.send(packet(0x10, mstr(b"MQTT") + bytes([4, 2 if clean else 0]) + struct.pack(">H", 60) + mstr(client_id)))
    ack = expect(c, 2)
    if ack[2][1] != 0:
        raise RuntimeError("connection refused, code %d" % ack[2][1])
    return c


def mqtt_bye(c):
    c.send(b"\xe0\x00")
    c.s.settimeout(5)
    while c.s.recv(4096):  # until the broker has closed its side
        pass
    c.close()


def send_quota():
    sub = mqtt_connect(b"c", clean=False)
    sub.send(packet(0x82, struct.pack(">H", 1) + mstr(b"t/#") + b"\x01"))
    expect(sub, 9)
    mqtt_bye(sub)
    print("client c subscribed to t/# with QoS 1 and went offline")

    pub = mqtt_connect(b"p", clean=True)
    for i in range(20):
        pub.send(packet(0x30, mstr(b"t/a") + b"zero %d" % i))
    mqtt_bye(pub)
    print("20 QoS 0 messages published")

    sub = mqtt_connect(b"c", clean=False)
    got = 0
    while got < 20 and mqtt_read(sub, 2.0):
        got += 1
    print("client c is back and received %d queued messages" % got)

    pub = mqtt_connect(b"p", clean=True)
    pub.send(packet(0x32, mstr(b"t/a") + struct.pack(">H", 7) + b"one"))
    expect(pub, 4)
    mqtt_bye(pub)
    print("one QoS 1 message published, the broker acknowledged it to the publisher")
    late = mqtt_read(sub, 1.5)
    sub.send(b"\xc0\x00")
    alive = mqtt_read(sub, 1.5)
    print("SYMPTOM: client c received %r for the QoS 1 message (None = nothing); its ping got %r" % (late, alive))


# ---- memcached ----

def mc_stats(c, *names):
    c.send(b"stats\r\n")
    out = {}
    while True:
        line = c.line().decode()
        if line == "END":
            return {n: int(out[n]) for n in names}
        _, key, value = line.split(" ", 2)
        out[key] = value


def rejected():
    idle = [Conn() for _ in range(10)]
    c = Conn()
    s = mc_stats(c, "max_connections", "curr_connections", "total_connections", "rejected_connections")
    print("  ", s)
    print("SYMPTOM: %d open client connections, none turned away, but rejected_connections is %d"
          % (len(idle) + 1, s["rejected_connections"]))


# ---- beanstalkd ----

def ttr():
    c = Conn()
    c.send(b"put 0 0 0 1\r\na\r\n")
    line = c.line().decode()
    print("> put 0 0 0 1\n  ", line)
    job = line.split()[1]
    c.send(b"stats-job %s\r\n" % job.encode())
    size = int(c.line().split()[1])
    stats = dict(l.split(": ", 1) for l in c.read(size + 2).decode().splitlines() if ": " in l)
    print("SYMPTOM: stats-job %s says ttr: %s (the protocol raises 0 to 1)" % (job, stats["ttr"]))


# ---- everybody else ----

def steady(case, i, rnd, until, ready):
    """One of four clients that have nothing to do with the mistake. In Redis they use another database than the case does,
    in beanstalkd another tube, because the questions are about the only key and the only job there."""
    if case in (7, 8, 10):
        c = Conn()
        cmd(c, "SELECT", 1, show=False)
    elif case == 11:
        c = mqtt_connect(b"steady%d" % i, clean=True)
    else:
        c = Conn()
        if case == 14:
            for line in (b"use work", b"watch work", b"ignore default"):
                c.send(line + b"\r\n")
                c.line()
    ready.wait()
    n, began = 0, time.time()
    while time.time() < until:
        key, value = b"k%d" % rnd.randrange(2000), b"v" * rnd.randrange(10, 200)
        if case in (7, 8, 10):
            cmd(c, "GET", key, show=False) if rnd.random() < .5 else cmd(c, "SET", key, value, show=False)
        elif case == 11:
            c.send(packet(0x30, mstr(b"room/%d" % i) + key))
        elif case == 12 and rnd.random() < .5:
            c.send(b"get %s\r\n" % key)
            while c.line() != b"END":
                pass
        elif case == 12:
            c.send(b"set %s 0 0 %d\r\n%s\r\n" % (key, len(value), value))
            c.line()
        else:
            c.send(b"put %d 0 60 %d\r\n%s\r\n" % (rnd.randrange(1000), len(value), value))
            c.line()
            c.send(b"reserve\r\n")
            job = c.line().split()
            c.read(int(job[2]) + 2)
            c.send(b"delete %s\r\n" % job[1])
            c.line()
        n += 1
        time.sleep(max(0, began + n / 125 - time.time()))


BUGS = {7: decrby, 8: stream_lag, 10: function_memory, 11: send_quota, 12: rejected, 14: ttr}

def main(script, bugs, like={}):
    """like: which of the cases above has the same protocol, for the steady clients."""
    global PORT
    number, seconds = int(sys.argv[1]), float(sys.argv[2])
    case = next(c for c in json.load(open(os.path.join(os.path.dirname(os.path.abspath(script)), "list.json"))) if c["id"] == number)
    PORT = case["port"]
    ready, began = threading.Event(), time.time()
    clients = [threading.Thread(target=steady, args=(like.get(number, number), i, random.Random(case["seed"] * 10 + i), began + seconds, ready)) for i in range(4)]
    for c in clients:
        c.start()
        time.sleep(.05)
    ready.set()
    time.sleep(max(0, began + seconds / 2 - time.time()))
    print("set off at", time.strftime("%H:%M:%S"), flush=True)
    bugs[number]()
    sys.stdout.flush()
    for c in clients:
        c.join()
    time.sleep(6)  # everybody stays until the recording is over


if __name__ == "__main__":
    main(__file__, BUGS)
