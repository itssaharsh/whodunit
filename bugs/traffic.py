# The outside world for one of the old bugs: python3 traffic.py BUG SECONDS. Clients read and write all the time, about 500
# requests a second, and halfway one of them does what sets off the bug. Then it prints what a user can see of it.
import os, random, socket, sys, time

bug, seconds, again = int(sys.argv[1].rstrip("d")), float(sys.argv[2]), 50 if sys.argv[1] == "1d" else 1
host, rnd = os.environ.get("HOST", "10.9.0.2"), random.Random(bug)

def connect(port):
    s = socket.create_connection((host, port), timeout=5)
    s.setsockopt(socket.IPPROTO_TCP, socket.TCP_NODELAY, 1)
    return s

def redis(s, *words):
    s.sendall(b"*%d\r\n" % len(words) + b"".join(b"$%d\r\n%s\r\n" % (len(w), w) for w in (str(w).encode() for w in words)))
    b = s.recv(65536)
    if not b:
        raise ConnectionError
    while b[:1] == b"$" and b[:2] != b"$-" and len(b) < b.index(b"\n") + 3 + int(b[1:b.index(b"\r")]):  # a long answer
        b += s.recv(65536)
    return b.decode()

def mqtt(kind, body):  # every packet here is shorter than 128 bytes
    return bytes([kind, len(body)]) + body

def text(s):
    return len(s).to_bytes(2, "big") + s.encode()

def client(name):
    s = connect(1883)
    s.sendall(mqtt(0x10, text("MQTT") + bytes([4, 2, 0, 60]) + text(name)))
    assert s.recv(4) == b"\x20\x02\x00\x00"
    return s

def steady(until):
    n, began = 0, time.time()
    while time.time() < until:
        i, k = rnd.randrange(4), "k%d" % rnd.randrange(2000)
        if bug in (3, 6):
            clients[i].sendall(mqtt(0x30, text("room/%d" % i) + k.encode()))
            if n % 50 == 0:  # somebody comes and goes
                client("guest%d" % n).sendall(mqtt(0xE0, b""))
        elif rnd.random() < .5:
            redis(clients[i], "GET", k)
        else:
            redis(clients[i], "SET", k, "v" * rnd.randrange(10, 200))
        n += 1
        time.sleep(max(0, began + n / 500 - time.time()))

def redis_10519(s):
    redis(s, "CONFIG", "SET", "maxmemory", 1)
    said = [redis(s, "EVAL", "#!lua\nreturn 1", 0) for _ in range(10)]
    redis(s, "CONFIG", "SET", "maxmemory", 0)
    return "10 scripts refused: " + said[-1].strip()

def info(s, field):
    return [l for l in redis(s, "INFO").split("\r\n") if l.startswith(field)][0]

def set_off():
    if bug == 2:
        return redis_10519(connect(6379))
    if bug in (1, 4, 5):
        s = connect(6379)
    if bug == 1:
        for i in range(again):
            s, a, b = (connect(6379), "a%d" % i, "b%d" % i) if i else (s, "a", "b")
            said = [redis(s, "MSET", a, a, b, b), redis(s, "WATCH", b, a), redis(s, "FLUSHALL"), redis(s, "PING")]
        return said
    if bug == 4:
        before = info(s, "rdb_changes_since_last_save")
        redis(s, "SADD", "colours", "red", "green", "blue")
        redis(s, "SPOP", "colours", 1000000)
        return before + ", then " + info(s, "rdb_changes_since_last_save")
    if bug == 5:
        return [redis(s, "CONFIG", "SET", "timeout", 4294967297), redis(s, "CONFIG", "GET", "timeout")]
    if bug == 6:
        clients.extend(connect(1883) for _ in range(7))  # they never say who they are

def published():  # what the broker says of its clients
    s, seen = client("reader"), {}
    s.sendall(mqtt(0x82, b"\0\1" + text("$SYS/broker/clients/#") + b"\0"))
    time.sleep(.5)
    b = s.recv(65536)
    while b:
        n = int.from_bytes(b[2:4], "big")
        if b[0] & 0xF0 == 0x30:
            seen[b[4:4 + n].decode()] = b[4 + n:2 + b[1]].decode()
        b = b[2 + b[1]:]
    return seen

clock = lambda t: time.strftime("%H:%M:%S", time.localtime(t)) + ".%03d" % (t % 1 * 1000)
clients = [client("steady%d" % i) if bug in (3, 6) else connect(6379) for i in range(4)]
half = time.time() + seconds / 2
steady(half)
at = time.time()
try:
    seen, then = set_off(), time.time()
    steady(half + seconds / 2)
    if bug in (3, 6):
        seen, then = published(), time.time()
except OSError:
    seen, then = "the server is gone", time.time()
print("set off at", clock(at), "| seen at", clock(then), seen, flush=True)
time.sleep(1.5)  # the clients stay for a moment
