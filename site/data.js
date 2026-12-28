// Made by site/data.py from the recorded outputs in results/. Do not edit.
window.WHODUNIT = {
 "run": {
  "output": "results/long/spop-29.txt",
  "build": "1fb81cc",
  "began": "10:41:23",
  "seconds": 600,
  "set_off_after": 95,
  "members": [
   "red",
   "green",
   "blue"
  ],
  "popped": [
   "red",
   "green",
   "blue"
  ],
  "requests": 12000000,
  "a_second": 20000,
  "snapshots": 604,
  "packets_in": 12059924,
  "packets_out": 12067507,
  "pause_ms": 55,
  "question": "whodunit ask -without 'server.dirty > 1000000000'",
  "last": {
   "value": 1010744445,
   "bytes": 8,
   "address": "0x561d870e4400",
   "at": "10:51:26.437"
  },
  "half": {
   "since": "10:42:56.081",
   "until": "10:43:26.103",
   "copies": 17,
   "seconds": 55.6
  },
  "walk": {
   "stops": 29,
   "packets": 603627,
   "connections": 605,
   "reply_bytes": 32502595,
   "seconds": 28.9,
   "memory_mb": 14.1,
   "words": 0
  },
  "second": {
   "since": "10:43:01.085",
   "until": "10:43:02.086"
  },
  "replays": [
   {
    "packets": 20102,
    "connections": 20,
    "reply_bytes": 1101477,
    "seconds": 4.3,
    "memory_mb": 14.0,
    "words": 0
   },
   {
    "packets": 20102,
    "connections": 20,
    "reply_bytes": 1101477,
    "seconds": 4.3,
    "memory_mb": 14.0,
    "words": 0
   },
   {
    "packets": 20102,
    "connections": 20,
    "reply_bytes": 1101477,
    "seconds": 4.4,
    "memory_mb": 14.0,
    "words": 0
   }
  ],
  "wrote": {
   "value": 1001691633,
   "function": "spopWithCountCommand",
   "line": "t_set.c:432"
  },
  "stack": [
   "#0  spopWithCountCommand (c=0x561db94bc690) at t_set.c:432",
   "#1  0x0000561d86fac51f in call (c=c@entry=0x561db94bc690, flags=flags@entry=15) at server.c:3354",
   "#2  0x0000561d86fad094 in processCommand (c=c@entry=0x561db94bc690) at server.c:3783",
   "#3  0x0000561d86fc0b3c in processCommandAndResetClient (c=0x561db94bc690) at networking.c:1857",
   "#4  processInputBuffer (c=0x561db94bc690) at networking.c:1940",
   "#5  0x0000561d87044282 in callHandler (conn=0x561db9d2e9f0, handler=<optimized out>) at /root/bugs/redis-6.0.9/src/connhelpers.h:79",
   "#6  connSocketEventHandler (el=<optimized out>, fd=<optimized out>, clientData=0x561db9d2e9f0, mask=<optimized out>) at connection.c:296",
   "#7  0x0000561d86fa51b0 in aeProcessEvents (eventLoop=eventLoop@entry=0x561db93709c0, flags=flags@entry=27) at ae.c:479"
  ],
  "request": {
   "text": "SPOP colours 1000000000\\r\\n",
   "client": "10.9.0.1:58888",
   "sent": "10:43:01.265"
  },
  "checked": {
   "replays": 3,
   "seconds": 115.2
  },
  "without": {
   "packets": 7,
   "client": "10.9.0.1:58888",
   "value": 1709119
  },
  "answer": [
   "$ whodunit ask -without 'server.dirty > 1000000000'",
   "server.dirty is 1010744445 (8 bytes at 0x561d870e4400) at the last snapshot, 10:51:26.437",
   "server.dirty > 1000000000 was true from some moment between 10:42:56.081 and 10:43:26.103 (17 copies, 55.6 s)",
   "a copy that stopped 29 times in between ended as the real machine did: 603627 packets, 605 new connections, 0 forced, replies 32502595 of 32502595 bytes the same, 28.9 s; 14.1 MB of memory, 0 words differ",
   "server.dirty > 1000000000 was true from some moment between 10:43:01.085 and 10:43:02.086",
   "replay 1: spopWithCountCommand at t_set.c:432; 20102 packets, 20 new connections, 0 forced, replies 1101477 of 1101477 bytes the same, 4.3 s; 14.0 MB of memory, 0 words differ",
   "replay 2: spopWithCountCommand at t_set.c:432; 20102 packets, 20 new connections, 0 forced, replies 1101477 of 1101477 bytes the same, 4.3 s; 14.0 MB of memory, 0 words differ",
   "replay 3: spopWithCountCommand at t_set.c:432; 20102 packets, 20 new connections, 0 forced, replies 1101477 of 1101477 bytes the same, 4.4 s; 14.0 MB of memory, 0 words differ",
   "",
   "server.dirty was set to 1001691633 by spopWithCountCommand at t_set.c:432",
   "    #0  spopWithCountCommand (c=0x561db94bc690) at t_set.c:432",
   "    #1  0x0000561d86fac51f in call (c=c@entry=0x561db94bc690, flags=flags@entry=15) at server.c:3354",
   "    #2  0x0000561d86fad094 in processCommand (c=c@entry=0x561db94bc690) at server.c:3783",
   "    #3  0x0000561d86fc0b3c in processCommandAndResetClient (c=0x561db94bc690) at networking.c:1857",
   "    #4  processInputBuffer (c=0x561db94bc690) at networking.c:1940",
   "    #5  0x0000561d87044282 in callHandler (conn=0x561db9d2e9f0, handler=<optimized out>) at /root/bugs/redis-6.0.9/src/connhelpers.h:79",
   "    #6  connSocketEventHandler (el=<optimized out>, fd=<optimized out>, clientData=0x561db9d2e9f0, mask=<optimized out>) at connection.c:296",
   "    #7  0x0000561d86fa51b0 in aeProcessEvents (eventLoop=eventLoop@entry=0x561db93709c0, flags=flags@entry=27) at ae.c:479",
   "that thread was working on: \"SPOP colours 1000000000\\r\\n\" from 10.9.0.1:58888, sent at 10:43:01.265",
   "checked: 3 of 3 replays ended as that copy stood there: the same replies and the same writable memory, word for word; 115.2 s in all",
   "left out of the comparison, each for a reason known before anything is compared (most bytes in one replay):",
   "  19712 bytes below the end of a thread's stack, where no program may read; 0 words differed there in all",
   "  67100672 bytes in the file and the data of whodunit's shim: the answers it writes down, not the server's memory; not read at all",
   "  16384 bytes on the stacks of whodunit's shim, which are not the server's; 57 words differed there in all",
   "  128 bytes where the kernel writes which processor a thread runs on (rseq); 8 words differed there in all",
   "one more copy got the same packets without the 7 of 10.9.0.1:58888 and ran by itself: at its end server.dirty is 1709119",
   "so without that client it is not so"
  ]
 },
 "five": [
  {
   "output": "results/long/spop-28.txt",
   "build": "1fb81cc",
   "began": "10:18:40",
   "seconds": 600,
   "set_off_after": 95,
   "members": [
    "red",
    "green",
    "blue"
   ],
   "popped": [
    "green",
    "red",
    "blue"
   ],
   "requests": 11991918,
   "a_second": 19986,
   "snapshots": 603,
   "packets_in": 12052615,
   "packets_out": 12064247,
   "pause_ms": 52,
   "question": "whodunit ask -without 'server.dirty > 1000000000'",
   "last": {
    "value": 1010731382,
    "bytes": 8,
    "address": "0x5638f995c400",
    "at": "10:28:43.255"
   },
   "half": {
    "since": "10:20:17.890",
    "until": "10:20:18.891",
    "copies": 19,
    "seconds": 42.2
   },
   "walk": false,
   "second": {
    "since": "10:20:17.890",
    "until": "10:20:18.891"
   },
   "replays": [
    {
     "packets": 20147,
     "connections": 19,
     "reply_bytes": 1147677,
     "seconds": 4.3,
     "memory_mb": 13.9,
     "words": 0
    },
    {
     "packets": 20147,
     "connections": 19,
     "reply_bytes": 1147677,
     "seconds": 4.3,
     "memory_mb": 13.9,
     "words": 0
    },
    {
     "packets": 20147,
     "connections": 19,
     "reply_bytes": 1147677,
     "seconds": 4.3,
     "memory_mb": 13.9,
     "words": 0
    }
   ],
   "wrote": {
    "value": 1001692589,
    "function": "spopWithCountCommand",
    "line": "t_set.c:432"
   },
   "request": {
    "text": "SPOP colours 1000000000\\r\\n",
    "client": "10.9.0.1:43810",
    "sent": "10:20:18.024"
   },
   "checked": {
    "replays": 3,
    "seconds": 64.6
   },
   "without": {
    "packets": 7,
    "client": "10.9.0.1:43810",
    "value": 1710336
   }
  },
  {
   "output": "results/long/spop-29.txt",
   "build": "1fb81cc",
   "began": "10:41:23",
   "seconds": 600,
   "set_off_after": 95,
   "members": [
    "red",
    "green",
    "blue"
   ],
   "popped": [
    "red",
    "green",
    "blue"
   ],
   "requests": 12000000,
   "a_second": 20000,
   "snapshots": 604,
   "packets_in": 12059924,
   "packets_out": 12067507,
   "pause_ms": 55,
   "question": "whodunit ask -without 'server.dirty > 1000000000'",
   "last": {
    "value": 1010744445,
    "bytes": 8,
    "address": "0x561d870e4400",
    "at": "10:51:26.437"
   },
   "half": {
    "since": "10:42:56.081",
    "until": "10:43:26.103",
    "copies": 17,
    "seconds": 55.6
   },
   "walk": {
    "stops": 29,
    "packets": 603627,
    "connections": 605,
    "reply_bytes": 32502595,
    "seconds": 28.9,
    "memory_mb": 14.1,
    "words": 0
   },
   "second": {
    "since": "10:43:01.085",
    "until": "10:43:02.086"
   },
   "replays": [
    {
     "packets": 20102,
     "connections": 20,
     "reply_bytes": 1101477,
     "seconds": 4.3,
     "memory_mb": 14.0,
     "words": 0
    },
    {
     "packets": 20102,
     "connections": 20,
     "reply_bytes": 1101477,
     "seconds": 4.3,
     "memory_mb": 14.0,
     "words": 0
    },
    {
     "packets": 20102,
     "connections": 20,
     "reply_bytes": 1101477,
     "seconds": 4.4,
     "memory_mb": 14.0,
     "words": 0
    }
   ],
   "wrote": {
    "value": 1001691633,
    "function": "spopWithCountCommand",
    "line": "t_set.c:432"
   },
   "request": {
    "text": "SPOP colours 1000000000\\r\\n",
    "client": "10.9.0.1:58888",
    "sent": "10:43:01.265"
   },
   "checked": {
    "replays": 3,
    "seconds": 115.2
   },
   "without": {
    "packets": 7,
    "client": "10.9.0.1:58888",
    "value": 1709119
   }
  },
  {
   "output": "results/long/spop-30.txt",
   "build": "1fb81cc",
   "began": "10:53:39",
   "seconds": 600,
   "set_off_after": 95,
   "members": [
    "red",
    "green",
    "blue"
   ],
   "popped": [
    "blue",
    "green",
    "red"
   ],
   "requests": 12000000,
   "a_second": 20000,
   "snapshots": 604,
   "packets_in": 12060776,
   "packets_out": 12071209,
   "pause_ms": 53,
   "question": "whodunit ask -without 'server.dirty > 1000000000'",
   "last": {
    "value": 1010742673,
    "bytes": 8,
    "address": "0x55f95f7e2400",
    "at": "11:03:42.589"
   },
   "half": {
    "since": "10:55:12.225",
    "until": "10:55:42.250",
    "copies": 17,
    "seconds": 63.7
   },
   "walk": {
    "stops": 29,
    "packets": 603407,
    "connections": 581,
    "reply_bytes": 32638562,
    "seconds": 29.3,
    "memory_mb": 14.1,
    "words": 0
   },
   "second": {
    "since": "10:55:17.230",
    "until": "10:55:18.231"
   },
   "replays": [
    {
     "packets": 20112,
     "connections": 22,
     "reply_bytes": 1095371,
     "seconds": 4.3,
     "memory_mb": 14.0,
     "words": 0
    },
    {
     "packets": 20112,
     "connections": 22,
     "reply_bytes": 1095371,
     "seconds": 4.3,
     "memory_mb": 14.0,
     "words": 0
    },
    {
     "packets": 20112,
     "connections": 22,
     "reply_bytes": 1095371,
     "seconds": 4.4,
     "memory_mb": 14.0,
     "words": 0
    }
   ],
   "wrote": {
    "value": 1001691741,
    "function": "spopWithCountCommand",
    "line": "t_set.c:432"
   },
   "request": {
    "text": "SPOP colours 1000000000\\r\\n",
    "client": "10.9.0.1:45976",
    "sent": "10:55:17.477"
   },
   "checked": {
    "replays": 3,
    "seconds": 128.2
   },
   "without": {
    "packets": 7,
    "client": "10.9.0.1:45976",
    "value": 1708583
   }
  },
  {
   "output": "results/long/spop-31.txt",
   "build": "1fb81cc",
   "began": "11:06:59",
   "seconds": 600,
   "set_off_after": 95,
   "members": [
    "red",
    "green",
    "blue"
   ],
   "popped": [
    "green",
    "blue",
    "red"
   ],
   "requests": 12000000,
   "a_second": 20000,
   "snapshots": 603,
   "packets_in": 12061935,
   "packets_out": 12069668,
   "pause_ms": 52,
   "question": "whodunit ask -without 'server.dirty > 1000000000'",
   "last": {
    "value": 1010746233,
    "bytes": 8,
    "address": "0x5632b2ac3400",
    "at": "11:17:02.956"
   },
   "half": {
    "since": "11:08:37.616",
    "until": "11:08:38.616",
    "copies": 19,
    "seconds": 56.8
   },
   "walk": false,
   "second": {
    "since": "11:08:37.616",
    "until": "11:08:38.616"
   },
   "replays": [
    {
     "packets": 20117,
     "connections": 23,
     "reply_bytes": 1093726,
     "seconds": 4.4,
     "memory_mb": 13.9,
     "words": 0
    },
    {
     "packets": 20117,
     "connections": 23,
     "reply_bytes": 1093726,
     "seconds": 4.3,
     "memory_mb": 13.9,
     "words": 0
    },
    {
     "packets": 20117,
     "connections": 23,
     "reply_bytes": 1093726,
     "seconds": 4.5,
     "memory_mb": 13.9,
     "words": 0
    }
   ],
   "wrote": {
    "value": 1001692141,
    "function": "spopWithCountCommand",
    "line": "t_set.c:432"
   },
   "request": {
    "text": "SPOP colours 1000000000\\r\\n",
    "client": "10.9.0.1:60766",
    "sent": "11:08:37.789"
   },
   "checked": {
    "replays": 3,
    "seconds": 80.9
   },
   "without": {
    "packets": 7,
    "client": "10.9.0.1:60766",
    "value": 1709584
   }
  },
  {
   "output": "results/long/spop-35.txt",
   "build": "1fb81cc",
   "began": "11:18:44",
   "seconds": 600,
   "set_off_after": 95,
   "members": [
    "red",
    "green",
    "blue"
   ],
   "popped": [
    "green",
    "red",
    "blue"
   ],
   "requests": 12000000,
   "a_second": 20000,
   "snapshots": 604,
   "packets_in": 12059728,
   "packets_out": 12066798,
   "pause_ms": 52,
   "question": "whodunit ask -without 'server.dirty > 1000000000'",
   "last": {
    "value": 1010741557,
    "bytes": 8,
    "address": "0x5650a4f1b400",
    "at": "11:28:47.082"
   },
   "half": {
    "since": "11:20:21.743",
    "until": "11:20:22.744",
    "copies": 19,
    "seconds": 52.0
   },
   "walk": false,
   "second": {
    "since": "11:20:21.743",
    "until": "11:20:22.744"
   },
   "replays": [
    {
     "packets": 20167,
     "connections": 23,
     "reply_bytes": 1094464,
     "seconds": 4.3,
     "memory_mb": 13.9,
     "words": 0
    },
    {
     "packets": 20167,
     "connections": 23,
     "reply_bytes": 1094464,
     "seconds": 4.3,
     "memory_mb": 13.9,
     "words": 0
    },
    {
     "packets": 20167,
     "connections": 23,
     "reply_bytes": 1094464,
     "seconds": 4.4,
     "memory_mb": 13.9,
     "words": 0
    }
   ],
   "wrote": {
    "value": 1001690260,
    "function": "spopWithCountCommand",
    "line": "t_set.c:432"
   },
   "request": {
    "text": "SPOP colours 1000000000\\r\\n",
    "client": "10.9.0.1:49922",
    "sent": "11:20:21.918"
   },
   "checked": {
    "replays": 3,
    "seconds": 76.2
   },
   "without": {
    "packets": 7,
    "client": "10.9.0.1:49922",
    "value": 1707786
   }
  }
 ],
 "times": [
  64.6,
  76.2,
  80.9,
  115.2,
  128.2
 ],
 "middle": 80.9,
 "upgrading": [
  110.2,
  129.9
 ],
 "elsewhere": [
  37.4,
  39.5,
  39.8
 ],
 "rates": [
  15242,
  15560,
  16150
 ],
 "ten": [
  {
   "server": "Redis 6.2.6",
   "mistake": "DECRBY x -9223372036854775808 on a key that holds 100000 is answered with a number far below zero",
   "function": "incrDecrCommand",
   "line": "t_string.c:600",
   "request": "DECRBY x -9223372036854775808",
   "fix": "https://github.com/redis/redis/pull/9577",
   "fixed": "decrbyCommand",
   "same": false,
   "seconds": 11.6,
   "output": "results/unseen/seventh.txt",
   "answer": [
    "$ whodunit ask '*(long *)&((robj *)((dictEntry *)((unsigned long)server.db[0].dict->ht[0].table[0] | (unsigned long)server.db[0].dict->ht[0].table[1] | (unsigned long)server.db[0].dict->ht[0].table[2] | (unsigned long)server.db[0].dict->ht[0].table[3]))->v.val)->ptr'",
    "*(long *)&((robj *)((dictEntry *)((unsigned long)server.db[0].dict->ht[0].table[0] | (unsigned long)server.db[0].dict->ht[0].table[1] | (unsigned long)server.db[0].dict->ht[0].table[2] | (unsigned long)server.db[0].dict->ht[0].table[3]))->v.val)->ptr is -9223372036854675808 (8 bytes at 0x5632df5b1158) at the last snapshot, 10:53:15.725",
    "it was -9223372036854675808 from some moment between 10:53:04.715 and 10:53:05.721 (9 copies, 5.5 s)",
    "replay 1: incrDecrCommand at t_string.c:600; 511 packets, 1 new connections, 0 forced, replies 21675 of 21675 bytes the same, 0.2 s; 1.4 MB of memory, 0 words differ",
    "replay 2: incrDecrCommand at t_string.c:600; 511 packets, 1 new connections, 0 forced, replies 21675 of 21675 bytes the same, 0.2 s; 1.4 MB of memory, 0 words differ",
    "replay 3: incrDecrCommand at t_string.c:600; 511 packets, 1 new connections, 0 forced, replies 21675 of 21675 bytes the same, 0.2 s; 1.4 MB of memory, 0 words differ",
    "",
    "*(long *)&((robj *)((dictEntry *)((unsigned long)server.db[0].dict->ht[0].table[0] | (unsigned long)server.db[0].dict->ht[0].table[1] | (unsigned long)server.db[0].dict->ht[0].table[2] | (unsigned long)server.db[0].dict->ht[0].table[3]))->v.val)->ptr was set to -9223372036854675808 by incrDecrCommand at t_string.c:600",
    "    #0  0x00005632b9680081 in incrDecrCommand (c=c@entry=0x5632df5d7380, incr=-9223372036854775808) at t_string.c:600",
    "    #1  0x00005632b9680150 in decrbyCommand (c=0x5632df5d7380) at t_string.c:636",
    "    #2  0x00005632b964d051 in call (c=c@entry=0x5632df5d7380, flags=flags@entry=15) at server.c:3721",
    "    #3  0x00005632b964eef4 in processCommand (c=c@entry=0x5632df5d7380) at server.c:4241",
    "    #4  0x00005632b9662203 in processCommandAndResetClient (c=0x5632df5d7380) at networking.c:2039",
    "    #5  processInputBuffer (c=0x5632df5d7380) at networking.c:2140",
    "    #6  0x00005632b96f97f2 in callHandler (conn=0x5632df582010, handler=<optimized out>) at /root/unseen/redis-6.2.6/src/connhelpers.h:79",
    "    #7  connSocketEventHandler (el=<optimized out>, fd=<optimized out>, clientData=0x5632df582010, mask=<optimized out>) at connection.c:295",
    "that thread was working on: \"*3\\r\\n$6\\r\\nDECRBY\\r\\n$1\\r\\nx\\r\\n$20\\r\\n-9223372036854775808\\r\\n\" from 10.9.0.1:58916, sent at 10:53:04.922",
    "checked: 3 of 3 replays ended as the real machine did: the same replies and the same writable memory, word for word; 11.6 s in all"
   ]
  },
  {
   "server": "Redis 7.2.6",
   "mistake": "after an entry was deleted from a stream, XINFO GROUPS says that 3 entries are left to read; 2 are",
   "function": "streamReplyWithRange",
   "line": "t_stream.c:1708",
   "request": "XREADGROUP GROUP g c COUNT 1 STREAMS s >",
   "fix": "https://github.com/redis/redis/pull/13338",
   "fixed": "streamReplyWithRange",
   "same": true,
   "seconds": 13.5,
   "output": "results/unseen/seventh.txt",
   "answer": [
    "$ whodunit ask '((streamCG *)*(void **)((char *)*(raxNode **)((char *)((stream *)((robj *)((dictEntry *)((unsigned long)server.db[0].dict->ht_table[0][0] | (unsigned long)server.db[0].dict->ht_table[0][1] | (unsigned long)server.db[0].dict->ht_table[0][2] | (unsigned long)server.db[0].dict->ht_table[0][3]))->val)->ptr)->cgroups->head + 8) + 8))->entries_read'",
    "((streamCG *)*(void **)((char *)*(raxNode **)((char *)((stream *)((robj *)((dictEntry *)((unsigned long)server.db[0].dict->ht_table[0][0] | (unsigned long)server.db[0].dict->ht_table[0][1] | (unsigned long)server.db[0].dict->ht_table[0][2] | (unsigned long)server.db[0].dict->ht_table[0][3]))->val)->ptr)->cgroups->head + 8) + 8))->entries_read is 2 (8 bytes at 0x5584bad87f90) at the last snapshot, 10:53:52.812",
    "it was 2 from some moment between 10:53:41.804 and 10:53:42.806 (9 copies, 5.6 s)",
    "replay 1: streamReplyWithRange at /root/unseen/redis-7.2.6/src/t_stream.c:1708; 515 packets, 1 new connections, 0 forced, replies 24573 of 24573 bytes the same, 0.6 s; 1.9 MB of memory, 0 words differ",
    "replay 2: streamReplyWithRange at /root/unseen/redis-7.2.6/src/t_stream.c:1708; 515 packets, 1 new connections, 0 forced, replies 24573 of 24573 bytes the same, 0.7 s; 1.9 MB of memory, 0 words differ",
    "replay 3: streamReplyWithRange at /root/unseen/redis-7.2.6/src/t_stream.c:1708; 515 packets, 1 new connections, 0 forced, replies 24573 of 24573 bytes the same, 0.6 s; 1.9 MB of memory, 0 words differ",
    "",
    "((streamCG *)*(void **)((char *)*(raxNode **)((char *)((stream *)((robj *)((dictEntry *)((unsigned long)server.db[0].dict->ht_table[0][0] | (unsigned long)server.db[0].dict->ht_table[0][1] | (unsigned long)server.db[0].dict->ht_table[0][2] | (unsigned long)server.db[0].dict->ht_table[0][3]))->val)->ptr)->cgroups->head + 8) + 8))->entries_read was set to 2 by streamReplyWithRange at /root/unseen/redis-7.2.6/src/t_stream.c:1708",
    "    #0  streamReplyWithRange (c=c@entry=0x5584bad788d0, s=s@entry=0x5584bad80ca0, start=start@entry=0x7ffda9d75060, end=end@entry=0x0, count=count@entry=1, rev=rev@entry=0, group=0x5584bad87f80, consumer=0x5584bad8e1b0, flags=0, spi=0x7ffda9d75050) at /root/unseen/redis-7.2.6/src/t_stream.c:1708",
    "    #1  0x00005584a39ca8e0 in xreadCommand (c=0x5584bad788d0) at /root/unseen/redis-7.2.6/src/t_stream.c:2392",
    "    #2  0x00005584a38e722d in call (c=c@entry=0x5584bad788d0, flags=flags@entry=3) at /root/unseen/redis-7.2.6/src/server.c:3524",
    "    #3  0x00005584a38e7f7c in processCommand (c=0x5584bad788d0) at /root/unseen/redis-7.2.6/src/server.c:4168",
    "    #4  0x00005584a39028c0 in processCommandAndResetClient (c=0x5584bad788d0) at /root/unseen/redis-7.2.6/src/networking.c:2466",
    "    #5  processInputBuffer (c=c@entry=0x5584bad788d0) at /root/unseen/redis-7.2.6/src/networking.c:2574",
    "    #6  0x00005584a3902df8 in readQueryFromClient (conn=<optimized out>) at /root/unseen/redis-7.2.6/src/networking.c:2713",
    "    #7  0x00005584a39d8982 in callHandler (conn=0x5584bad78880, handler=<optimized out>) at /root/unseen/redis-7.2.6/src/connhelpers.h:79",
    "that thread was working on: \"*9\\r\\n$10\\r\\nXREADGROUP\\r\\n$5\\r\\nGROUP\\r\\n$1\\r\\ng\\r\\n$1\\r\\nc\\r\\n$5\\r\\nCOUNT\\r\\n$1\\r\\n1\\r\\n$7\\r\\nSTREAMS\\r\\n$1\\r\\ns\\r\\n$1\\r\\n>\\r\\n\" from 10.9.0.1:60360, sent at 10:53:42.042",
    "checked: 3 of 3 replays ended as the real machine did: the same replies and the same writable memory, word for word; 13.5 s in all"
   ]
  },
  {
   "server": "Valkey 8.0.1",
   "mistake": "after FUNCTION RESTORE ... REPLACE with the same library, INFO says that functions use less memory than before",
   "function": "functionsLibCtxClear",
   "line": "functions.c:174",
   "request": "FUNCTION RESTORE \\xf5@P#!lua name=lib1\\n...",
   "fix": "https://github.com/valkey-io/valkey/pull/1255",
   "fixed": "functionsLibCtxClear",
   "same": true,
   "seconds": 42.4,
   "output": "results/unseen/seventh.txt",
   "answer": [
    "$ whodunit ask 'curr_functions_lib_ctx->cache_memory'",
    "curr_functions_lib_ctx->cache_memory is 0 (8 bytes at 0x560d84e62670) at the last snapshot, 10:54:31.783",
    "it was 0 at the first snapshot too, and at 20 after it: now the time between them is replayed, the newest first",
    "it was 0 from some moment between 10:54:20.775 and 10:54:21.782 (23 copies, 34.1 s)",
    "replay 1: functionsLibCtxClear at /root/unseen/valkey-8.0.1/src/functions.c:174; 511 packets, 1 new connections, 0 forced, replies 27708 of 27708 bytes the same, 0.7 s; 1.9 MB of memory, 0 words differ",
    "replay 2: functionsLibCtxClear at /root/unseen/valkey-8.0.1/src/functions.c:174; 511 packets, 1 new connections, 0 forced, replies 27708 of 27708 bytes the same, 0.7 s; 1.9 MB of memory, 0 words differ",
    "replay 3: functionsLibCtxClear at /root/unseen/valkey-8.0.1/src/functions.c:174; 511 packets, 1 new connections, 0 forced, replies 27708 of 27708 bytes the same, 0.7 s; 1.9 MB of memory, 0 words differ",
    "",
    "curr_functions_lib_ctx->cache_memory was set to 0 by functionsLibCtxClear at /root/unseen/valkey-8.0.1/src/functions.c:174",
    "    #0  0x0000560d72d795af in functionsLibCtxClear (lib_ctx=lib_ctx@entry=0x560d84edcc80) at /root/unseen/valkey-8.0.1/src/functions.c:174",
    "    #1  0x0000560d72d7c4e6 in libraryJoin (functions_lib_ctx_dst=<optimized out>, functions_lib_ctx_src=0x560d84edcc80, replace=1, err=0x7ffc71f72678) at /root/unseen/valkey-8.0.1/src/functions.c:373",
    "    #2  functionRestoreCommand (c=0x560d84ec5860) at /root/unseen/valkey-8.0.1/src/functions.c:774",
    "    #3  0x0000560d72c5a004 in call (c=c@entry=0x560d84ec5860, flags=flags@entry=3) at /root/unseen/valkey-8.0.1/src/server.c:3515",
    "    #4  0x0000560d72c5aeb5 in processCommand (c=0x560d84ec5860) at /root/unseen/valkey-8.0.1/src/server.c:4149",
    "    #5  0x0000560d72c7ae7c in processCommandAndResetClient (c=c@entry=0x560d84ec5860) at /root/unseen/valkey-8.0.1/src/networking.c:2960",
    "    #6  0x0000560d72c7cdef in processInputBuffer (c=c@entry=0x560d84ec5860) at /root/unseen/valkey-8.0.1/src/networking.c:3088",
    "    #7  0x0000560d72c7e122 in readQueryFromClient (conn=<optimized out>) at /root/unseen/valkey-8.0.1/src/networking.c:3193",
    "that thread was working on: \"*4\\r\\n$8\\r\\nFUNCTION\\r\\n$7\\r\\nRESTORE\\r\\n$93\\r\\n\\xf5@P#!lua name=lib1\\nredis.register_function('f1', function(keys, args) return 1 end)\\v\" (the first of 144 bytes) from 10.9.0.1:58916, sent at 10:54:21.013",
    "checked: 3 of 3 replays ended as the real machine did: the same replies and the same writable memory, word for word; 42.4 s in all"
   ]
  },
  {
   "server": "Mosquitto 2.1.4",
   "mistake": "a client that got 20 queued messages of QoS 0 never gets a message of QoS 1 again: its send quota is used up",
   "function": "db__message_dequeue_first",
   "line": "database.c:411",
   "request": "\\x10\\r\\x00\\x04MQTT\\x04\\x00\\x00<\\x00\\x01c",
   "fix": "https://github.com/eclipse-mosquitto/mosquitto/commit/e538da4727d1ed98bc70ad5b3758262f7f538706",
   "fixed": "db__message_dequeue_first",
   "same": true,
   "seconds": 36.3,
   "output": "results/unseen/seventh.txt",
   "answer": [
    "$ whodunit ask '((struct mosquitto *)((char *)db.contexts_by_id->hh_id.tbl->tail - db.contexts_by_id->hh_id.tbl->hho))->msgs_out.inflight_quota'",
    "((struct mosquitto *)((char *)db.contexts_by_id->hh_id.tbl->tail - db.contexts_by_id->hh_id.tbl->hho))->msgs_out.inflight_quota is 0 (4 bytes at 0x559af86fb218) at the last snapshot, 10:55:39.573",
    "it was 0 at the first snapshot too, and at 20 after it: now the time between them is replayed, the newest first",
    "it was 0 from some moment between 10:55:28.564 and 10:55:29.565 (23 copies, 30.1 s)",
    "replay 1: db__message_dequeue_first at database.c:411; 510 packets, 4 new connections, 0 forced, replies 295 of 295 bytes the same, 0.1 s; 1.0 MB of memory, 0 words differ",
    "replay 2: db__message_dequeue_first at database.c:411; 510 packets, 4 new connections, 0 forced, replies 295 of 295 bytes the same, 0.2 s; 1.0 MB of memory, 0 words differ",
    "replay 3: db__message_dequeue_first at database.c:411; 510 packets, 4 new connections, 0 forced, replies 295 of 295 bytes the same, 0.1 s; 1.0 MB of memory, 0 words differ",
    "",
    "((struct mosquitto *)((char *)db.contexts_by_id->hh_id.tbl->tail - db.contexts_by_id->hh_id.tbl->hho))->msgs_out.inflight_quota was set to 0 by db__message_dequeue_first at database.c:411",
    "    #0  db__message_dequeue_first (context=context@entry=0x559af86fb000, msg_data=msg_data@entry=0x559af86fb1d8) at database.c:411",
    "    #1  0x0000559ae40df1bd in db__fill_inflight_out_from_queue (context=context@entry=0x559af86fb000) at database.c:396",
    "    #2  0x0000559ae40dffc9 in db__message_reconnect_reset_outgoing (context=context@entry=0x559af86fb000) at database.c:1117",
    "    #3  db__message_reconnect_reset (context=context@entry=0x559af86fb000) at database.c:1189",
    "    #4  0x0000559ae40e20d6 in connect__on_authorised (context=context@entry=0x559af86fb000, auth_data_out=auth_data_out@entry=0x0, auth_data_out_len=auth_data_out_len@entry=0) at handle_connect.c:140",
    "    #5  0x0000559ae40e3a27 in handle__connect (context=context@entry=0x559af86fb000) at handle_connect.c:1289",
    "    #6  0x0000559ae40f6c9d in handle__packet (context=context@entry=0x559af86fb000) at read_handle.c:72",
    "    #7  0x0000559ae4103831 in packet__read_single (local__read=<optimized out>, mosq=0x559af86fb000, state=mosq_cs_new) at ../lib/packet_mosq.c:634",
    "that thread was working on: \"\\x10\\r\\x00\\x04MQTT\\x04\\x00\\x00<\\x00\\x01c\" from 10.9.0.1:57366, sent at 10:55:28.856",
    "checked: 3 of 3 replays ended as the real machine did: the same replies and the same writable memory, word for word; 36.3 s in all"
   ]
  },
  {
   "server": "memcached 1.5.22",
   "mistake": "stats counts every connection that was accepted as rejected",
   "function": "drive_machine",
   "line": "memcached.c:6732",
   "request": "a new connection",
   "fix": "https://github.com/memcached/memcached/commit/d5b1c3f5f8abc2f51ed493e5a41826d510f95cbb",
   "fixed": "drive_machine",
   "same": true,
   "seconds": 12.6,
   "output": "results/unseen/seventh.txt",
   "answer": [
    "$ whodunit ask 'stats.rejected_conns'",
    "stats.rejected_conns is 15 (8 bytes at 0x55aa45e93410) at the last snapshot, 10:56:41.403",
    "it was 15 from some moment between 10:56:30.402 and 10:56:31.394 (9 copies, 5.5 s)",
    "replay 1: drive_machine at memcached.c:6732; 523 packets, 11 new connections, 0 forced, replies 27441 of 27441 bytes the same, 0.2 s; 7.2 MB of memory, 0 words differ",
    "replay 2: drive_machine at memcached.c:6732; 523 packets, 11 new connections, 0 forced, replies 27441 of 27441 bytes the same, 0.2 s; 7.2 MB of memory, 0 words differ",
    "replay 3: drive_machine at memcached.c:6732; 523 packets, 11 new connections, 0 forced, replies 27441 of 27441 bytes the same, 0.2 s; 7.2 MB of memory, 0 words differ",
    "",
    "stats.rejected_conns was set to 15 by drive_machine at memcached.c:6732",
    "    #0  0x000055aa45e61559 in drive_machine (c=0x55aa85487520) at memcached.c:6732",
    "    #1  0x00007ff2f1d3a9b7 in ?? () from target:/lib/x86_64-linux-gnu/libevent-2.1.so.7",
    "    #2  0x00007ff2f1d3b1bf in event_base_loop () from target:/lib/x86_64-linux-gnu/libevent-2.1.so.7",
    "    #3  0x000055aa45e56969 in main (argc=<optimized out>, argv=<optimized out>) at memcached.c:9834",
    "that thread was working on: a new connection from 10.9.0.1:44384, sent at 10:56:30.613",
    "checked: 3 of 3 replays ended as the real machine did: the same replies and the same writable memory, word for word; 12.6 s in all"
   ]
  },
  {
   "server": "beanstalkd 1.4.6",
   "mistake": "a job that is put with 0 seconds to run should get 1 second; stats-job says 0",
   "function": "make_job_with_id",
   "line": "job.c:144",
   "request": "put 0 0 0 1 a",
   "fix": "https://github.com/beanstalkd/beanstalkd/commit/69c691b550dd34559674a733e3ed250a46181d5c",
   "fixed": "dispatch_cmd",
   "same": false,
   "seconds": 10.7,
   "output": "results/unseen/seventh.txt",
   "answer": [
    "$ whodunit ask 'default_tube->ready.heap[0]->ttr'",
    "default_tube->ready.heap[0]->ttr is 1 (8 bytes at 0x55a4e0c00c98) at the last snapshot, 10:57:19.470",
    "it was 1 from some moment between 10:57:08.460 and 10:57:09.464 (9 copies, 5.2 s)",
    "replay 1: make_job_with_id at job.c:144; 1514 packets, 1 new connections, 0 forced, replies 73901 of 73901 bytes the same, 0.2 s; 0.2 MB of memory, 0 words differ",
    "replay 2: make_job_with_id at job.c:144; 1514 packets, 1 new connections, 0 forced, replies 73901 of 73901 bytes the same, 0.2 s; 0.2 MB of memory, 0 words differ",
    "replay 3: make_job_with_id at job.c:144; 1514 packets, 1 new connections, 0 forced, replies 73901 of 73901 bytes the same, 0.2 s; 0.2 MB of memory, 0 words differ",
    "",
    "default_tube->ready.heap[0]->ttr was set to 1 by make_job_with_id at job.c:144",
    "    #0  make_job_with_id (pri=0, delay=delay@entry=0, ttr=ttr@entry=1, body_size=body_size@entry=3, tube=0x55a4e0bff2d0, id=id@entry=0) at job.c:144",
    "    #1  0x000055a4cb43382e in dispatch_cmd (c=c@entry=0x55a4e0c033c0) at prot.c:1208",
    "    #2  0x000055a4cb4350d3 in do_cmd (c=0x55a4e0c033c0) at prot.c:1599",
    "    #3  h_conn_data (c=0x55a4e0c033c0) at prot.c:1637",
    "    #4  h_conn (fd=11, which=<optimized out>, c=0x55a4e0c033c0) at prot.c:1750",
    "    #5  h_conn (fd=11, which=<optimized out>, c=0x55a4e0c033c0) at prot.c:1732",
    "    #6  0x00007fa2b8bad9b7 in ?? () from target:/lib/x86_64-linux-gnu/libevent-2.1.so.7",
    "    #7  0x00007fa2b8bae1bf in event_base_loop () from target:/lib/x86_64-linux-gnu/libevent-2.1.so.7",
    "that thread was working on: \"put 0 0 0 1\\r\\na\\r\\n\" from 10.9.0.1:49170, sent at 10:57:08.682",
    "checked: 3 of 3 replays ended as the real machine did: the same replies and the same writable memory, word for word; 10.7 s in all"
   ]
  },
  {
   "server": "memcached 1.4.33",
   "mistake": "cache_memlimit 5000 is answered OK, and the limit is 904 MB",
   "function": "do_slabs_adjust_mem_limit",
   "line": "slabs.c:605",
   "request": "cache_memlimit 5000",
   "fix": "https://github.com/memcached/memcached/commit/14595cce05304c611e160042c7c5d11f84ff150e",
   "fixed": "process_memlimit_command",
   "same": false,
   "seconds": 11.8,
   "output": "results/fresh/seventh.txt",
   "answer": [
    "$ whodunit ask 'settings.maxbytes'",
    "settings.maxbytes is 947912704 (8 bytes at 0x5644fb542a80) at the last snapshot, 10:58:01.042",
    "it was 947912704 from some moment between 10:57:50.035 and 10:57:51.035 (9 copies, 5.1 s)",
    "replay 1: do_slabs_adjust_mem_limit at slabs.c:605; 506 packets, 1 new connections, 0 forced, replies 24211 of 24211 bytes the same, 0.2 s; 6.8 MB of memory, 0 words differ",
    "replay 2: do_slabs_adjust_mem_limit at slabs.c:605; 506 packets, 1 new connections, 0 forced, replies 24211 of 24211 bytes the same, 0.2 s; 6.8 MB of memory, 0 words differ",
    "replay 3: do_slabs_adjust_mem_limit at slabs.c:605; 506 packets, 1 new connections, 0 forced, replies 24211 of 24211 bytes the same, 0.2 s; 6.8 MB of memory, 0 words differ",
    "",
    "settings.maxbytes was set to 947912704 by do_slabs_adjust_mem_limit at slabs.c:605",
    "    #0  do_slabs_adjust_mem_limit (new_mem_limit=947912704) at slabs.c:605",
    "    #1  slabs_adjust_mem_limit (new_mem_limit=947912704) at slabs.c:615",
    "    #2  0x00005644fb51bef3 in process_memlimit_command (c=<optimized out>, tokens=0x7f9afb3edcf0, ntokens=3) at memcached.c:3789",
    "    #3  process_command (c=0x7f9af401e1e0, command=<optimized out>) at memcached.c:4078",
    "    #4  try_read_command (c=0x7f9af401e1e0) at memcached.c:4211",
    "    #5  drive_machine (c=0x7f9af401e1e0) at memcached.c:4624",
    "    #6  0x00007f9b002759b7 in ?? () from target:/lib/x86_64-linux-gnu/libevent-2.1.so.7",
    "    #7  0x00007f9b002761bf in event_base_loop () from target:/lib/x86_64-linux-gnu/libevent-2.1.so.7",
    "that thread was working on: \"cache_memlimit 5000\\r\\n\" from 10.9.0.1:51500, sent at 10:57:50.323",
    "checked: 3 of 3 replays ended as the real machine did: the same replies and the same writable memory, word for word; 11.8 s in all"
   ]
  },
  {
   "server": "Redis 7.2.4",
   "mistake": "a client that waits at most 5 seconds for news waits 8, because a message that is not for it starts its time anew",
   "function": "blockForKeys",
   "line": "blocked.c:373",
   "request": "XADD s * f v",
   "fix": "https://github.com/redis/redis/pull/13004",
   "fixed": "blockForKeys",
   "same": true,
   "seconds": 13.1,
   "output": "results/fresh/seventh.txt",
   "answer": [
    "$ whodunit ask '((client *)((connection *)server.el->events[server.el->maxfd].clientData)->private_data)->bstate.timeout'",
    "((client *)((connection *)server.el->events[server.el->maxfd].clientData)->private_data)->bstate.timeout is 1798455515589 (8 bytes at 0x55868f118728) at the last snapshot, 10:58:38.365",
    "it was 1798455515589 from some moment between 10:58:30.353 and 10:58:31.354 (9 copies, 5.5 s)",
    "replay 1: blockForKeys at /root/unseen/redis-7.2.4/src/blocked.c:373; 502 packets, 0 new connections, 0 forced, replies 24145 of 24145 bytes the same, 0.6 s; 1.8 MB of memory, 0 words differ",
    "replay 2: blockForKeys at /root/unseen/redis-7.2.4/src/blocked.c:373; 502 packets, 0 new connections, 0 forced, replies 24145 of 24145 bytes the same, 0.6 s; 1.8 MB of memory, 0 words differ",
    "replay 3: blockForKeys at /root/unseen/redis-7.2.4/src/blocked.c:373; 502 packets, 0 new connections, 0 forced, replies 24145 of 24145 bytes the same, 0.6 s; 1.8 MB of memory, 0 words differ",
    "",
    "((client *)((connection *)server.el->events[server.el->maxfd].clientData)->private_data)->bstate.timeout was set to 1798455515589 by blockForKeys at /root/unseen/redis-7.2.4/src/blocked.c:373",
    "    #0  0x00005586664c062b in blockForKeys (c=0x55868f118550, btype=5, keys=0x55868f118530, numkeys=1, timeout=1798455515589, unblock_on_nokey=0) at /root/unseen/redis-7.2.4/src/blocked.c:373",
    "    #1  0x00005586664f50c0 in xreadCommand (c=0x55868f118550) at /root/unseen/redis-7.2.4/src/t_stream.c:2428",
    "    #2  0x0000558666411b34 in call (c=c@entry=0x55868f118550, flags=flags@entry=7) at /root/unseen/redis-7.2.4/src/server.c:3519",
    "    #3  0x0000558666412ccc in processCommand (c=0x55868f118550) at /root/unseen/redis-7.2.4/src/server.c:4160",
    "    #4  0x00005586664c180e in processCommandAndResetClient (c=0x55868f118550) at /root/unseen/redis-7.2.4/src/networking.c:2466",
    "    #5  unblockClientOnKey (c=0x55868f118550, key=<optimized out>) at /root/unseen/redis-7.2.4/src/blocked.c:663",
    "    #6  handleClientsBlockedOnKey (rl=0x55868f11d8f0) at /root/unseen/redis-7.2.4/src/blocked.c:588",
    "    #7  handleClientsBlockedOnKeys () at /root/unseen/redis-7.2.4/src/blocked.c:349",
    "that thread was working on: \"*5\\r\\n$4\\r\\nXADD\\r\\n$1\\r\\ns\\r\\n$1\\r\\n*\\r\\n$1\\r\\nf\\r\\n$1\\r\\nv\\r\\n\" from 10.9.0.1:40854, sent at 10:58:30.596",
    "checked: 3 of 3 replays ended as the real machine did: the same replies and the same writable memory, word for word; 13.1 s in all"
   ]
  },
  {
   "server": "Redis 4.0.14",
   "mistake": "after one EXEC with two commands in it, INFO says that EXEC was called three times",
   "function": "call",
   "line": "server.c:2263",
   "request": "EXEC",
   "fix": "https://github.com/redis/redis/commit/d6aeca862cb8a90adb0bf49ff2a002f81606d7e4",
   "fixed": "call",
   "same": true,
   "seconds": 11.2,
   "output": "results/fresh/seventh.txt",
   "answer": [
    "$ whodunit ask 'server.execCommand->calls > 1'",
    "server.execCommand->calls is 3 (8 bytes at 0x560cfd85deb8) at the last snapshot, 10:59:16.875",
    "server.execCommand->calls > 1 was true from some moment between 10:59:05.868 and 10:59:06.871 (9 copies, 5.2 s)",
    "replay 1: call at server.c:2263; 509 packets, 1 new connections, 0 forced, replies 20131 of 20131 bytes the same, 0.1 s; 1.3 MB of memory, 0 words differ",
    "replay 2: call at server.c:2263; 509 packets, 1 new connections, 0 forced, replies 20131 of 20131 bytes the same, 0.1 s; 1.3 MB of memory, 0 words differ",
    "replay 3: call at server.c:2263; 509 packets, 1 new connections, 0 forced, replies 20131 of 20131 bytes the same, 0.1 s; 1.3 MB of memory, 0 words differ",
    "",
    "server.execCommand->calls was set to 2 by call at server.c:2263",
    "    #0  call (c=c@entry=0x560d0b2bb028, flags=<optimized out>) at server.c:2263",
    "    #1  0x0000560cfd7baaeb in execCommand (c=0x560d0b2bb028) at multi.c:161",
    "    #2  0x0000560cfd779063 in call (c=c@entry=0x560d0b2bb028, flags=flags@entry=15) at server.c:2234",
    "    #3  0x0000560cfd779903 in processCommand (c=0x560d0b2bb028) at server.c:2520",
    "    #4  0x0000560cfd78a945 in processInputBuffer (c=0x560d0b2bb028) at networking.c:1369",
    "    #5  0x0000560cfd7728c1 in aeProcessEvents (eventLoop=eventLoop@entry=0x560d0b1f49a8, flags=flags@entry=11) at ae.c:443",
    "    #6  0x0000560cfd77342b in aeProcessEvents (eventLoop=0x560d0b1f49a8, flags=11) at ae.c:363",
    "    #7  aeMain (eventLoop=0x560d0b1f49a8) at ae.c:501",
    "that thread was working on: \"*1\\r\\n$4\\r\\nEXEC\\r\\n\" from 10.9.0.1:38066, sent at 10:59:06.105",
    "checked: 3 of 3 replays ended as the real machine did: the same replies and the same writable memory, word for word; 11.2 s in all"
   ]
  },
  {
   "server": "Mosquitto 2.0.16",
   "mistake": "the broker tells a client that it may have 20 unfinished messages, and keeps a limit of 1",
   "function": "context__init",
   "line": "context.c:86",
   "request": "a new connection",
   "fix": "https://github.com/eclipse-mosquitto/mosquitto/commit/28d96d8ebca9f6bdb7f272f1095760953e62d828",
   "fixed": "context__init",
   "same": true,
   "seconds": 10.8,
   "output": "results/fresh/seventh.txt",
   "answer": [
    "$ whodunit ask '((struct mosquitto *)((char *)db.contexts_by_id->hh_id.tbl->tail - db.contexts_by_id->hh_id.tbl->hho))->msgs_in.inflight_maximum'",
    "((struct mosquitto *)((char *)db.contexts_by_id->hh_id.tbl->tail - db.contexts_by_id->hh_id.tbl->hho))->msgs_in.inflight_maximum is 1 (2 bytes at 0x55644eedf21c) at the last snapshot, 10:59:53.508",
    "it was 1 from some moment between 10:59:42.502 and 10:59:43.505 (9 copies, 5.2 s)",
    "replay 1: context__init at context.c:86; 487 packets, 1 new connections, 0 forced, replies 20 of 20 bytes the same, 0.1 s; 0.1 MB of memory, 0 words differ",
    "replay 2: context__init at context.c:86; 487 packets, 1 new connections, 0 forced, replies 20 of 20 bytes the same, 0.1 s; 0.1 MB of memory, 0 words differ",
    "replay 3: context__init at context.c:86; 487 packets, 1 new connections, 0 forced, replies 20 of 20 bytes the same, 0.1 s; 0.1 MB of memory, 0 words differ",
    "",
    "((struct mosquitto *)((char *)db.contexts_by_id->hh_id.tbl->tail - db.contexts_by_id->hh_id.tbl->hho))->msgs_in.inflight_maximum was set to 1 by context__init at context.c:86",
    "    #0  context__init (sock=10) at context.c:86",
    "    #1  0x000055642be1e2bc in net__socket_accept (listensock=listensock@entry=0x55644eed4830) at net.c:187",
    "    #2  0x000055642be1e0d7 in mux_epoll__handle () at mux_epoll.c:212",
    "    #3  0x000055642be1dc05 in mux__handle (listensock=listensock@entry=0x55644eed4830, listensock_count=listensock_count@entry=1) at mux.c:76",
    "    #4  0x000055642be1d270 in mosquitto_main_loop (listensock=0x55644eed4830, listensock_count=1) at loop.c:205",
    "    #5  0x000055642be0c6b2 in main (argc=<optimized out>, argv=<optimized out>) at mosquitto.c:576",
    "that thread was working on: a new connection from 10.9.0.1:50020, sent at 10:59:42.754",
    "checked: 3 of 3 replays ended as the real machine did: the same replies and the same writable memory, word for word; 10.8 s in all"
   ]
  }
 ]
};
