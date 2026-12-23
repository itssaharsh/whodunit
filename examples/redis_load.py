import os,socket,time,random,sys,json
rnd=random.Random(int(sys.argv[1])); dur=float(sys.argv[2]); rate=int(sys.argv[3]); ttl=len(sys.argv)>4
def conn(): s=socket.create_connection((os.environ.get("HOST","10.9.0.2"),6379),timeout=5); s.setsockopt(socket.IPPROTO_TCP,socket.TCP_NODELAY,1); return s
L=[]
def ask(s,*a):
    m=b"*%d\r\n"%len(a)+b"".join(b"$%d\r\n%s\r\n"%(len(x),x) for x in (str(y).encode() for y in a)); t=time.perf_counter(); s.sendall(m); r=s.recv(65536); L.append((time.perf_counter()-t)*1000); return r
cs=[conn() for _ in range(8)]
for k in range(0,20000): ask(cs[0],"SET","s%d"%k,"v"*400) if k%4==0 else None
L.clear(); t0=time.time(); n=0; rec=0
while time.time()-t0<dur:
    i=rnd.randrange(8); r=rnd.random(); k=rnd.randrange(20000)
    if r<.3: ask(cs[i],"SET","s%d"%k,"v"*rnd.randrange(50,900))
    elif r<.5: ask(cs[i],"INCR","c%d"%(k%500))
    elif r<.65: ask(cs[i],"RPUSH","l%d"%(k%300),n)
    elif r<.75: ask(cs[i],"LPOP","l%d"%(k%300))
    elif r<.85: ask(cs[i],"SPOP","set%d"%(k%50)) if r<.80 else ask(cs[i],"SADD","set%d"%(k%50),n)
    elif r<.88 and ttl: ask(cs[i],"SET","t%d"%k,"x","PX",rnd.randrange(200,3000))
    elif r<.99: ask(cs[i],"GET","s%d"%k)
    else: cs[i].close(); cs[i]=conn(); rec+=1
    n+=1; time.sleep(max(0,t0+n/rate-time.time()))
q=sorted(L); print(json.dumps({"requests":n,"reconnects":rec,"rate":round(n/(time.time()-t0)),"ms_p50_p99_max":[round(q[int(len(q)*p)],2) for p in (.5,.99,.99999)]}))
