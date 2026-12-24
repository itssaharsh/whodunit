# Twenty clients that ask memcached as fast as they can for ten seconds; in the middle one of them changes a setting. Used by hand for
# results/failures/memcached-threads.txt: record with "memcached -t 4" for 13 s, run this, then whodunit prove and ask settings.verbose.
import socket, threading, time, random
def client(i, stop, special):
    s = socket.create_connection(("10.9.0.2", 11211)); s.setsockopt(6, 1, 1); r = random.Random(i); n = 0
    while time.time() < stop:
        k = "k%d" % r.randrange(1000)
        v = "v" * r.randrange(1, 80)
        s.sendall((("set %s 0 0 %d\r\n%s\r\n" % (k, len(v), v)) if r.random() < .5 else "get %s\r\n" % k).encode())
        b = b""
        while not (b.endswith(b"STORED\r\n") or b.endswith(b"END\r\n")): b += s.recv(4096)
        n += 1
        if special and time.time() > special:
            print("client", i, s.getsockname(), "says verbosity at", time.strftime("%H:%M:%S")); s.sendall(b"verbosity 1\r\n"); s.recv(100); special = None
now = time.time(); t = [threading.Thread(target=client, args=(i, now + 10, now + 5 if i == 13 else None)) for i in range(20)]
[x.start() for x in t]; [x.join() for x in t]
