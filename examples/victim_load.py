# Traffic for victim.c: python3 victim_load.py SEED SECONDS WHEN. Eight clients, about 1,000 requests a second; WHEN seconds
# in, one of them sends the name that is too long. At the end it reads all quotas and prints the one that is wrong.
import json, os, random, socket, sys, time

rnd, seconds, when = random.Random(int(sys.argv[1])), float(sys.argv[2]), float(sys.argv[3])

def connect():
    s = socket.create_connection((os.environ.get("HOST", "10.9.0.2"), 7777), timeout=5)
    s.setsockopt(socket.IPPROTO_TCP, socket.TCP_NODELAY, 1)
    return s

def ask(s, line):
    s.sendall(line.encode() + b"\n")
    answer = b""
    while not answer.endswith(b"\n"):
        answer += s.recv(4096)
    return answer.decode().strip()

clients = [connect() for _ in range(8)]
began, n, reconnects, sent_at = time.time(), 0, 0, None
while time.time() - began < seconds:
    i, r, k = rnd.randrange(8), rnd.random(), "k%d" % rnd.randrange(50000)
    if r < .45:
        ask(clients[i], "S %s %s" % (k, "v" * rnd.randrange(8, 60)))
    elif r < .9:
        ask(clients[i], "G " + k)
    elif r < .95:
        ask(clients[i], "H %d" % rnd.randrange(64))
    elif r < .98:
        ask(clients[i], "N %d user%d" % (rnd.randrange(64), rnd.randrange(10**6)))
    else:
        clients[i].close()
        clients[i] = connect()
        reconnects += 1
    if not sent_at and time.time() - began > when:
        ask(clients[i], "N 17 " + "x" * 32 + "AB")
        sent_at = time.time()
    n += 1
    time.sleep(max(0, began + n / 1000 - time.time()))
wrong = {q: v for q in range(64) if (v := ask(clients[0], "Q %d" % q)) != "=100"}
print(json.dumps({"requests": n, "reconnects": reconnects, "wrong_quota": wrong, "sent_at": sent_at}))
