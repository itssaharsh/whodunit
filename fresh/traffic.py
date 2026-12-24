# The outside world for one of the cases in list.json, as in unseen/traffic.py: python3 traffic.py ID SECONDS.
import os
import sys
import time

sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "../unseen"))
import traffic as t  # noqa: E402


def memory_limit():
    c = t.Conn()
    c.send(b"cache_memlimit 5000\r\n")
    print("> cache_memlimit 5000\n  ", c.line())
    c.send(b"stats settings\r\n")
    while (line := c.line().decode()) != "END":
        if line.startswith("STAT maxbytes "):
            print("SYMPTOM: 5000 MB asked for, %d MB kept" % (int(line.split()[2]) >> 20))


def fresh_wait():
    other, waiting = t.Conn(), t.Conn()  # the one that waits is the last that connects
    began = time.time()
    waiting.send(b"XREAD BLOCK 5000 STREAMS s 999999999999999-0\r\n")
    time.sleep(3)
    t.cmd(other, "XADD", "s", "*", "f", "v")
    waiting.s.settimeout(20)
    print("SYMPTOM: XREAD BLOCK 5000 came back with %r after %.1f s" % (t.resp_read(waiting), time.time() - began))


def exec_counted():
    c = t.Conn()
    for words in (["MULTI"], ["SET", "k", "v"], ["INCR", "n"], ["EXEC"]):
        t.cmd(c, *words)
    stats = t.cmd(c, "INFO", "commandstats", show=False).decode()
    print("SYMPTOM: one EXEC was sent;", next(l for l in stats.splitlines() if l.startswith("cmdstat_exec:")))


def one_at_a_time():
    c = t.Conn()
    c.send(t.packet(0x10, t.mstr(b"MQTT") + b"\x05\x02\x00\x3c\x00" + t.mstr(b"p1")))
    print("connected; the broker says it takes 20 unfinished messages:", b"\x21\x00\x14" in t.expect(c, 2)[2])
    for n in (1, 2):
        c.send(t.packet(0x34, t.mstr(b"t") + bytes([0, n]) + b"\x00x"))
        print("message %d of QoS 2:" % n, t.mqtt_read(c))
    print("SYMPTOM: reason 0x97 (151) for the second one means that the limit is reached")


t.main(__file__, {15: memory_limit, 16: fresh_wait, 17: exec_counted, 18: one_at_a_time}, like={15: 12, 16: 7, 17: 7, 18: 11})
