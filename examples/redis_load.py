# Traffic for Redis: python3 redis_load.py SEED SECONDS RATE [ttl]. With ttl some keys expire. Prints how long the answers took.
import json, os, random, socket, sys, time

rnd, seconds, rate, ttl = random.Random(int(sys.argv[1])), float(sys.argv[2]), int(sys.argv[3]), len(sys.argv) > 4
took = []

def connect():
    s = socket.create_connection((os.environ.get("HOST", "10.9.0.2"), 6379), timeout=5)
    s.setsockopt(socket.IPPROTO_TCP, socket.TCP_NODELAY, 1)
    return s

def ask(s, *words):
    words = [str(w).encode() for w in words]
    message = b"*%d\r\n" % len(words) + b"".join(b"$%d\r\n%s\r\n" % (len(w), w) for w in words)
    began = time.perf_counter()
    s.sendall(message)
    s.recv(65536)
    took.append((time.perf_counter() - began) * 1000)

clients = [connect() for _ in range(8)]
for k in range(0, 20000, 4):
    ask(clients[0], "SET", "s%d" % k, "v" * 400)
took.clear()
began, n, reconnects = time.time(), 0, 0
while time.time() - began < seconds:
    i, r, k = rnd.randrange(8), rnd.random(), rnd.randrange(20000)
    s = clients[i]
    if r < .3:
        ask(s, "SET", "s%d" % k, "v" * rnd.randrange(50, 900))
    elif r < .5:
        ask(s, "INCR", "c%d" % (k % 500))
    elif r < .65:
        ask(s, "RPUSH", "l%d" % (k % 300), n)
    elif r < .75:
        ask(s, "LPOP", "l%d" % (k % 300))
    elif r < .80:
        ask(s, "SPOP", "set%d" % (k % 50))
    elif r < .85:
        ask(s, "SADD", "set%d" % (k % 50), n)
    elif r < .88 and ttl:
        ask(s, "SET", "t%d" % k, "x", "PX", rnd.randrange(200, 3000))
    elif r < .99:
        ask(s, "GET", "s%d" % k)
    else:
        s.close()
        clients[i] = connect()
        reconnects += 1
    n += 1
    time.sleep(max(0, began + n / rate - time.time()))
took.sort()
print(json.dumps({"requests": n, "reconnects": reconnects, "rate": round(n / (time.time() - began)),
                  "ms_p50_p99_max": [round(took[int(len(took) * p)], 2) for p in (.5, .99, .99999)]}))
