# the world: 8 connections, about 1000 requests a second, one poisoned request at a time nobody notes for us
import os,socket,time,random,sys,json
rnd=random.Random(int(sys.argv[1])); dur=float(sys.argv[2]); poison=float(sys.argv[3])
def conn(): s=socket.create_connection((os.environ.get("HOST","10.9.0.2"),7777),timeout=5); s.setsockopt(socket.IPPROTO_TCP,socket.TCP_NODELAY,1); return s
L=[]
def ask(s,m):
    _a=time.perf_counter(); s.sendall(m.encode()+b"\n"); b=b""
    while not b.endswith(b"\n"): b+=s.recv(4096)
    L.append((time.perf_counter()-_a)*1000); return b.decode().strip()
cs=[conn() for _ in range(8)]; t0=time.time(); n=0; done=False; bad=None; reconn=0
while time.time()-t0<dur:
    i=rnd.randrange(8); r=rnd.random(); k="k%d"%rnd.randrange(50000)
    if r<.45: ask(cs[i],"S %s %s"%(k,"v"*rnd.randrange(8,60)))
    elif r<.9: ask(cs[i],"G "+k)
    elif r<.95: ask(cs[i],"H %d"%rnd.randrange(64))
    elif r<.98: ask(cs[i],"N %d user%d"%(rnd.randrange(64),rnd.randrange(10**6)))
    else: cs[i].close(); cs[i]=conn(); reconn+=1
    if not done and time.time()-t0>poison: ask(cs[i],"N 17 "+"x"*32+"AB"); done=True; pt=time.time()
    n+=1; time.sleep(max(0,t0+n/1000-time.time()))
for q in range(64):
    v=ask(cs[0],"Q %d"%q)
    if v!="=100": bad=(q,v)
print(json.dumps({"requests":n,"reconnects":reconn,"rate":round(n/(time.time()-t0)),"ms_p50_p99_max":[round(sorted(L)[int(len(L)*p)],2) for p in (.5,.99,.99999)],"wrong_quota":bad,"truth_poison_time":pt}))
