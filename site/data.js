// Made by site/data.py from the recorded outputs in results/. Do not edit.
window.WHODUNIT = {
 "run": {
  "output": "results/long/spop-25.txt",
  "build": "c911ee2",
  "began": "00:17:00",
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
  "requests": 11993691,
  "a_second": 19989,
  "snapshots": 604,
  "packets_in": 12056399,
  "packets_out": 12065341,
  "pause_ms": 100,
  "question": "whodunit ask -without 'server.dirty > 1000000000'",
  "last": {
   "value": 1010735115,
   "bytes": 8,
   "address": "0x558d74e51400",
   "at": "00:27:03.098"
  },
  "half": {
   "since": "00:18:32.778",
   "until": "00:19:02.800",
   "copies": 11,
   "seconds": 8.6
  },
  "walk": {
   "stops": 29,
   "packets": 603290,
   "connections": 585,
   "reply_bytes": 32459993,
   "seconds": 28.5,
   "memory_mb": 14.0,
   "words": 0
  },
  "second": {
   "since": "00:18:37.394",
   "until": "00:18:38.396"
  },
  "replays": [
   {
    "packets": 20162,
    "connections": 22,
    "reply_bytes": 1080362,
    "seconds": 3.7,
    "memory_mb": 13.8,
    "words": 0
   },
   {
    "packets": 20162,
    "connections": 22,
    "reply_bytes": 1080362,
    "seconds": 3.7,
    "memory_mb": 13.8,
    "words": 0
   },
   {
    "packets": 20162,
    "connections": 22,
    "reply_bytes": 1080362,
    "seconds": 4.1,
    "memory_mb": 13.8,
    "words": 0
   }
  ],
  "wrote": {
   "value": 1001692085,
   "function": "spopWithCountCommand",
   "line": "t_set.c:432"
  },
  "stack": [
   "#0  spopWithCountCommand (c=0x558dad468930) at t_set.c:432",
   "#1  0x0000558d74d1951f in call (c=c@entry=0x558dad468930, flags=flags@entry=15) at server.c:3354",
   "#2  0x0000558d74d1a094 in processCommand (c=c@entry=0x558dad468930) at server.c:3783",
   "#3  0x0000558d74d2db3c in processCommandAndResetClient (c=0x558dad468930) at networking.c:1857",
   "#4  processInputBuffer (c=0x558dad468930) at networking.c:1940",
   "#5  0x0000558d74db1282 in callHandler (conn=0x558dad992940, handler=<optimized out>) at /root/bugs/redis-6.0.9/src/connhelpers.h:79",
   "#6  connSocketEventHandler (el=<optimized out>, fd=<optimized out>, clientData=0x558dad992940, mask=<optimized out>) at connection.c:296",
   "#7  0x0000558d74d121b0 in aeProcessEvents (eventLoop=eventLoop@entry=0x558dad39a9c0, flags=flags@entry=27) at ae.c:479"
  ],
  "request": {
   "text": "SPOP colours 1000000000\\r\\n",
   "client": "10.9.0.1:41586",
   "sent": "00:18:37.554"
  },
  "checked": {
   "replays": 3,
   "seconds": 59.2
  },
  "without": {
   "packets": 7,
   "client": "10.9.0.1:41586",
   "value": 1709909
  },
  "answer": [
   "$ whodunit ask -without 'server.dirty > 1000000000'",
   "server.dirty is 1010735115 (8 bytes at 0x558d74e51400) at the last snapshot, 00:27:03.098",
   "server.dirty > 1000000000 was true from some moment between 00:18:32.778 and 00:19:02.800 (11 copies, 8.6 s)",
   "a copy that stopped 29 times in between ended as the real machine did: 603290 packets, 585 new connections, 0 forced, replies 32459993 of 32459993 bytes the same, 28.5 s; 14.0 MB of memory, 0 words differ",
   "server.dirty > 1000000000 was true from some moment between 00:18:37.394 and 00:18:38.396",
   "replay 1: spopWithCountCommand at t_set.c:432; 20162 packets, 22 new connections, 0 forced, replies 1080362 of 1080362 bytes the same, 3.7 s; 13.8 MB of memory, 0 words differ",
   "replay 2: spopWithCountCommand at t_set.c:432; 20162 packets, 22 new connections, 0 forced, replies 1080362 of 1080362 bytes the same, 3.7 s; 13.8 MB of memory, 0 words differ",
   "replay 3: spopWithCountCommand at t_set.c:432; 20162 packets, 22 new connections, 0 forced, replies 1080362 of 1080362 bytes the same, 4.1 s; 13.8 MB of memory, 0 words differ",
   "",
   "server.dirty was set to 1001692085 by spopWithCountCommand at t_set.c:432",
   "    #0  spopWithCountCommand (c=0x558dad468930) at t_set.c:432",
   "    #1  0x0000558d74d1951f in call (c=c@entry=0x558dad468930, flags=flags@entry=15) at server.c:3354",
   "    #2  0x0000558d74d1a094 in processCommand (c=c@entry=0x558dad468930) at server.c:3783",
   "    #3  0x0000558d74d2db3c in processCommandAndResetClient (c=0x558dad468930) at networking.c:1857",
   "    #4  processInputBuffer (c=0x558dad468930) at networking.c:1940",
   "    #5  0x0000558d74db1282 in callHandler (conn=0x558dad992940, handler=<optimized out>) at /root/bugs/redis-6.0.9/src/connhelpers.h:79",
   "    #6  connSocketEventHandler (el=<optimized out>, fd=<optimized out>, clientData=0x558dad992940, mask=<optimized out>) at connection.c:296",
   "    #7  0x0000558d74d121b0 in aeProcessEvents (eventLoop=eventLoop@entry=0x558dad39a9c0, flags=flags@entry=27) at ae.c:479",
   "that thread was working on: \"SPOP colours 1000000000\\r\\n\" from 10.9.0.1:41586, sent at 00:18:37.554",
   "checked: 3 of 3 replays ended as that copy stood there: the same replies and the same writable memory, word for word; 59.2 s in all",
   "left out of the comparison, each for a reason known before anything is compared (most bytes in one replay):",
   "  20848 bytes below the end of a thread's stack, where no program may read; 0 words differed there in all",
   "  67100672 bytes in the file and the data of whodunit's shim: the answers it writes down, not the server's memory; not read at all",
   "  16384 bytes on the stacks of whodunit's shim, which are not the server's; 82 words differed there in all",
   "  128 bytes where the kernel writes which processor a thread runs on (rseq); 2 words differed there in all",
   "one more copy got the same packets without the 7 of 10.9.0.1:41586 and ran by itself: at its end server.dirty is 1709909",
   "so without that client it is not so"
  ]
 },
 "five": [
  {
   "output": "results/long/spop-21.txt",
   "build": "c911ee2",
   "began": "22:56:21",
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
   "requests": 11997292,
   "a_second": 19995,
   "snapshots": 604,
   "packets_in": 12060983,
   "packets_out": 12070760,
   "pause_ms": 105,
   "question": "whodunit ask -without -try ./redis-fixed 'server.dirty > 1000000000'",
   "last": {
    "value": 1010743536,
    "bytes": 8,
    "address": "0x55d467332400",
    "at": "23:06:24.855"
   },
   "half": {
    "since": "22:57:53.840",
    "until": "22:58:23.857",
    "copies": 11,
    "seconds": 8.6
   },
   "walk": {
    "stops": 29,
    "packets": 604320,
    "connections": 631,
    "reply_bytes": 32314174,
    "seconds": 29.6,
    "memory_mb": 13.9,
    "words": 0
   },
   "second": {
    "since": "22:57:58.463",
    "until": "22:57:59.463"
   },
   "replays": [
    {
     "packets": 20107,
     "connections": 21,
     "reply_bytes": 1060173,
     "seconds": 4.0,
     "memory_mb": 13.9,
     "words": 0
    },
    {
     "packets": 20107,
     "connections": 21,
     "reply_bytes": 1060173,
     "seconds": 4.1,
     "memory_mb": 13.9,
     "words": 0
    },
    {
     "packets": 20107,
     "connections": 21,
     "reply_bytes": 1060173,
     "seconds": 4.0,
     "memory_mb": 13.9,
     "words": 0
    }
   ],
   "wrote": {
    "value": 1001691444,
    "function": "spopWithCountCommand",
    "line": "t_set.c:432"
   },
   "request": {
    "text": "SPOP colours 1000000000\\r\\n",
    "client": "10.9.0.1:44618",
    "sent": "22:57:59.008"
   },
   "checked": {
    "replays": 3,
    "seconds": 57.9
   },
   "without": {
    "packets": 7,
    "client": "10.9.0.1:44618",
    "value": 1702619
   }
  },
  {
   "output": "results/long/spop-22.txt",
   "build": "c911ee2",
   "began": "23:23:57",
   "seconds": 600,
   "set_off_after": 95,
   "members": [
    "red",
    "green",
    "blue"
   ],
   "popped": [
    "red",
    "blue",
    "green"
   ],
   "requests": 11993830,
   "a_second": 19989,
   "snapshots": 604,
   "packets_in": 12056840,
   "packets_out": 12063894,
   "pause_ms": 103,
   "question": "whodunit ask -without 'server.dirty > 1000000000'",
   "last": {
    "value": 1010736255,
    "bytes": 8,
    "address": "0x55c7c5875400",
    "at": "23:33:59.862"
   },
   "half": {
    "since": "23:25:29.639",
    "until": "23:25:59.657",
    "copies": 11,
    "seconds": 8.5
   },
   "walk": {
    "stops": 29,
    "packets": 604127,
    "connections": 580,
    "reply_bytes": 32241790,
    "seconds": 29.0,
    "memory_mb": 14.0,
    "words": 0
   },
   "second": {
    "since": "23:25:34.267",
    "until": "23:25:35.269"
   },
   "replays": [
    {
     "packets": 20162,
     "connections": 22,
     "reply_bytes": 1067894,
     "seconds": 3.8,
     "memory_mb": 13.9,
     "words": 0
    },
    {
     "packets": 20162,
     "connections": 22,
     "reply_bytes": 1067894,
     "seconds": 3.8,
     "memory_mb": 13.9,
     "words": 0
    },
    {
     "packets": 20162,
     "connections": 22,
     "reply_bytes": 1067894,
     "seconds": 3.8,
     "memory_mb": 13.9,
     "words": 0
    }
   ],
   "wrote": {
    "value": 1001690625,
    "function": "spopWithCountCommand",
    "line": "t_set.c:432"
   },
   "request": {
    "text": "SPOP colours 1000000000\\r\\n",
    "client": "10.9.0.1:49224",
    "sent": "23:25:34.462"
   },
   "checked": {
    "replays": 3,
    "seconds": 61.9
   },
   "without": {
    "packets": 7,
    "client": "10.9.0.1:49224",
    "value": 1708363
   }
  },
  {
   "output": "results/long/spop-23.txt",
   "build": "c911ee2",
   "began": "23:41:34",
   "seconds": 600,
   "set_off_after": 95,
   "members": [
    "red",
    "green",
    "blue"
   ],
   "popped": [
    "blue",
    "red",
    "green"
   ],
   "requests": 11993406,
   "a_second": 19989,
   "snapshots": 603,
   "packets_in": 12057756,
   "packets_out": 12064563,
   "pause_ms": 105,
   "question": "whodunit ask -without 'server.dirty > 1000000000'",
   "last": {
    "value": 1010739541,
    "bytes": 8,
    "address": "0x55ccdc2ce400",
    "at": "23:51:36.826"
   },
   "half": {
    "since": "23:43:06.425",
    "until": "23:43:36.505",
    "copies": 11,
    "seconds": 9.3
   },
   "walk": {
    "stops": 29,
    "packets": 605223,
    "connections": 592,
    "reply_bytes": 32540028,
    "seconds": 28.9,
    "memory_mb": 14.0,
    "words": 0
   },
   "second": {
    "since": "23:43:11.075",
    "until": "23:43:12.076"
   },
   "replays": [
    {
     "packets": 20097,
     "connections": 19,
     "reply_bytes": 1060054,
     "seconds": 3.7,
     "memory_mb": 14.0,
     "words": 0
    },
    {
     "packets": 20097,
     "connections": 19,
     "reply_bytes": 1060054,
     "seconds": 3.9,
     "memory_mb": 14.0,
     "words": 0
    },
    {
     "packets": 20097,
     "connections": 19,
     "reply_bytes": 1060054,
     "seconds": 4.3,
     "memory_mb": 14.0,
     "words": 0
    }
   ],
   "wrote": {
    "value": 1001692637,
    "function": "spopWithCountCommand",
    "line": "t_set.c:432"
   },
   "request": {
    "text": "SPOP colours 1000000000\\r\\n",
    "client": "10.9.0.1:37866",
    "sent": "23:43:11.249"
   },
   "checked": {
    "replays": 3,
    "seconds": 62.3
   },
   "without": {
    "packets": 7,
    "client": "10.9.0.1:37866",
    "value": 1710419
   }
  },
  {
   "output": "results/long/spop-24.txt",
   "build": "c911ee2",
   "began": "23:59:18",
   "seconds": 600,
   "set_off_after": 95,
   "members": [
    "red",
    "green",
    "blue"
   ],
   "popped": [
    "red",
    "blue",
    "green"
   ],
   "requests": 11992889,
   "a_second": 19988,
   "snapshots": 604,
   "packets_in": 12056718,
   "packets_out": 12063754,
   "pause_ms": 101,
   "question": "whodunit ask -without 'server.dirty > 1000000000'",
   "last": {
    "value": 1010739465,
    "bytes": 8,
    "address": "0x5629eca94400",
    "at": "00:09:20.811"
   },
   "half": {
    "since": "00:00:50.637",
    "until": "00:01:20.812",
    "copies": 11,
    "seconds": 8.5
   },
   "walk": {
    "stops": 29,
    "packets": 607516,
    "connections": 611,
    "reply_bytes": 32635407,
    "seconds": 29.4,
    "memory_mb": 14.0,
    "words": 0
   },
   "second": {
    "since": "00:00:55.396",
    "until": "00:00:56.397"
   },
   "replays": [
    {
     "packets": 20132,
     "connections": 26,
     "reply_bytes": 1087512,
     "seconds": 3.7,
     "memory_mb": 13.9,
     "words": 0
    },
    {
     "packets": 20132,
     "connections": 26,
     "reply_bytes": 1087512,
     "seconds": 3.8,
     "memory_mb": 13.9,
     "words": 0
    },
    {
     "packets": 20132,
     "connections": 26,
     "reply_bytes": 1087512,
     "seconds": 3.9,
     "memory_mb": 13.9,
     "words": 0
    }
   ],
   "wrote": {
    "value": 1001694237,
    "function": "spopWithCountCommand",
    "line": "t_set.c:432"
   },
   "request": {
    "text": "SPOP colours 1000000000\\r\\n",
    "client": "10.9.0.1:50582",
    "sent": "00:00:55.554"
   },
   "checked": {
    "replays": 3,
    "seconds": 59.9
   },
   "without": {
    "packets": 7,
    "client": "10.9.0.1:50582",
    "value": 1711984
   }
  },
  {
   "output": "results/long/spop-25.txt",
   "build": "c911ee2",
   "began": "00:17:00",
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
   "requests": 11993691,
   "a_second": 19989,
   "snapshots": 604,
   "packets_in": 12056399,
   "packets_out": 12065341,
   "pause_ms": 100,
   "question": "whodunit ask -without 'server.dirty > 1000000000'",
   "last": {
    "value": 1010735115,
    "bytes": 8,
    "address": "0x558d74e51400",
    "at": "00:27:03.098"
   },
   "half": {
    "since": "00:18:32.778",
    "until": "00:19:02.800",
    "copies": 11,
    "seconds": 8.6
   },
   "walk": {
    "stops": 29,
    "packets": 603290,
    "connections": 585,
    "reply_bytes": 32459993,
    "seconds": 28.5,
    "memory_mb": 14.0,
    "words": 0
   },
   "second": {
    "since": "00:18:37.394",
    "until": "00:18:38.396"
   },
   "replays": [
    {
     "packets": 20162,
     "connections": 22,
     "reply_bytes": 1080362,
     "seconds": 3.7,
     "memory_mb": 13.8,
     "words": 0
    },
    {
     "packets": 20162,
     "connections": 22,
     "reply_bytes": 1080362,
     "seconds": 3.7,
     "memory_mb": 13.8,
     "words": 0
    },
    {
     "packets": 20162,
     "connections": 22,
     "reply_bytes": 1080362,
     "seconds": 4.1,
     "memory_mb": 13.8,
     "words": 0
    }
   ],
   "wrote": {
    "value": 1001692085,
    "function": "spopWithCountCommand",
    "line": "t_set.c:432"
   },
   "request": {
    "text": "SPOP colours 1000000000\\r\\n",
    "client": "10.9.0.1:41586",
    "sent": "00:18:37.554"
   },
   "checked": {
    "replays": 3,
    "seconds": 59.2
   },
   "without": {
    "packets": 7,
    "client": "10.9.0.1:41586",
    "value": 1709909
   }
  }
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
   "seconds": 8.3,
   "output": "results/unseen/sixth.txt",
   "answer": [
    "$ whodunit ask '*(long *)&((robj *)((dictEntry *)((unsigned long)server.db[0].dict->ht[0].table[0] | (unsigned long)server.db[0].dict->ht[0].table[1] | (unsigned long)server.db[0].dict->ht[0].table[2] | (unsigned long)server.db[0].dict->ht[0].table[3]))->v.val)->ptr'",
    "*(long *)&((robj *)((dictEntry *)((unsigned long)server.db[0].dict->ht[0].table[0] | (unsigned long)server.db[0].dict->ht[0].table[1] | (unsigned long)server.db[0].dict->ht[0].table[2] | (unsigned long)server.db[0].dict->ht[0].table[3]))->v.val)->ptr is -9223372036854675808 (8 bytes at 0x55dd475d3e98) at the last snapshot, 22:42:39.993",
    "it was -9223372036854675808 from some moment between 22:42:28.985 and 22:42:29.985 (9 copies, 4.6 s)",
    "replay 1: incrDecrCommand at t_string.c:600; 507 packets, 1 new connections, 0 forced, replies 21359 of 21359 bytes the same, 0.1 s; 1.4 MB of memory, 0 words differ",
    "replay 2: incrDecrCommand at t_string.c:600; 507 packets, 1 new connections, 0 forced, replies 21359 of 21359 bytes the same, 0.1 s; 1.4 MB of memory, 0 words differ",
    "replay 3: incrDecrCommand at t_string.c:600; 507 packets, 1 new connections, 0 forced, replies 21359 of 21359 bytes the same, 0.1 s; 1.4 MB of memory, 0 words differ",
    "",
    "*(long *)&((robj *)((dictEntry *)((unsigned long)server.db[0].dict->ht[0].table[0] | (unsigned long)server.db[0].dict->ht[0].table[1] | (unsigned long)server.db[0].dict->ht[0].table[2] | (unsigned long)server.db[0].dict->ht[0].table[3]))->v.val)->ptr was set to -9223372036854675808 by incrDecrCommand at t_string.c:600",
    "    #0  0x000055dd2b0f7081 in incrDecrCommand (c=c@entry=0x55dd475fcfd0, incr=-9223372036854775808) at t_string.c:600",
    "    #1  0x000055dd2b0f7150 in decrbyCommand (c=0x55dd475fcfd0) at t_string.c:636",
    "    #2  0x000055dd2b0c4051 in call (c=c@entry=0x55dd475fcfd0, flags=flags@entry=15) at server.c:3721",
    "    #3  0x000055dd2b0c5ef4 in processCommand (c=c@entry=0x55dd475fcfd0) at server.c:4241",
    "    #4  0x000055dd2b0d9203 in processCommandAndResetClient (c=0x55dd475fcfd0) at networking.c:2039",
    "    #5  processInputBuffer (c=0x55dd475fcfd0) at networking.c:2140",
    "    #6  0x000055dd2b1707f2 in callHandler (conn=0x55dd475bc270, handler=<optimized out>) at /root/unseen/redis-6.2.6/src/connhelpers.h:79",
    "    #7  connSocketEventHandler (el=<optimized out>, fd=<optimized out>, clientData=0x55dd475bc270, mask=<optimized out>) at connection.c:295",
    "that thread was working on: \"*3\\r\\n$6\\r\\nDECRBY\\r\\n$1\\r\\nx\\r\\n$20\\r\\n-9223372036854775808\\r\\n\" from 10.9.0.1:56832, sent at 22:42:29.252",
    "checked: 3 of 3 replays ended as the real machine did: the same replies and the same writable memory, word for word; 8.3 s in all"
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
   "seconds": 9.4,
   "output": "results/unseen/sixth.txt",
   "answer": [
    "$ whodunit ask '((streamCG *)*(void **)((char *)*(raxNode **)((char *)((stream *)((robj *)((dictEntry *)((unsigned long)server.db[0].dict->ht_table[0][0] | (unsigned long)server.db[0].dict->ht_table[0][1] | (unsigned long)server.db[0].dict->ht_table[0][2] | (unsigned long)server.db[0].dict->ht_table[0][3]))->val)->ptr)->cgroups->head + 8) + 8))->entries_read'",
    "((streamCG *)*(void **)((char *)*(raxNode **)((char *)((stream *)((robj *)((dictEntry *)((unsigned long)server.db[0].dict->ht_table[0][0] | (unsigned long)server.db[0].dict->ht_table[0][1] | (unsigned long)server.db[0].dict->ht_table[0][2] | (unsigned long)server.db[0].dict->ht_table[0][3]))->val)->ptr)->cgroups->head + 8) + 8))->entries_read is 2 (8 bytes at 0x558f0e32f0e0) at the last snapshot, 22:43:14.310",
    "it was 2 from some moment between 22:43:03.301 and 22:43:04.302 (9 copies, 4.5 s)",
    "replay 1: streamReplyWithRange at /root/unseen/redis-7.2.6/src/t_stream.c:1708; 519 packets, 1 new connections, 0 forced, replies 25139 of 25139 bytes the same, 0.4 s; 1.9 MB of memory, 0 words differ",
    "replay 2: streamReplyWithRange at /root/unseen/redis-7.2.6/src/t_stream.c:1708; 519 packets, 1 new connections, 0 forced, replies 25139 of 25139 bytes the same, 0.4 s; 1.9 MB of memory, 0 words differ",
    "replay 3: streamReplyWithRange at /root/unseen/redis-7.2.6/src/t_stream.c:1708; 519 packets, 1 new connections, 0 forced, replies 25139 of 25139 bytes the same, 0.4 s; 1.9 MB of memory, 0 words differ",
    "",
    "((streamCG *)*(void **)((char *)*(raxNode **)((char *)((stream *)((robj *)((dictEntry *)((unsigned long)server.db[0].dict->ht_table[0][0] | (unsigned long)server.db[0].dict->ht_table[0][1] | (unsigned long)server.db[0].dict->ht_table[0][2] | (unsigned long)server.db[0].dict->ht_table[0][3]))->val)->ptr)->cgroups->head + 8) + 8))->entries_read was set to 2 by streamReplyWithRange at /root/unseen/redis-7.2.6/src/t_stream.c:1708",
    "    #0  streamReplyWithRange (c=c@entry=0x558f0e31f9f0, s=s@entry=0x558f0e327dc0, start=start@entry=0x7ffd2b4959b0, end=end@entry=0x0, count=count@entry=1, rev=rev@entry=0, group=0x558f0e32f0d0, consumer=0x558f0e335300, flags=0, spi=0x7ffd2b4959a0) at /root/unseen/redis-7.2.6/src/t_stream.c:1708",
    "    #1  0x0000558ee67248e0 in xreadCommand (c=0x558f0e31f9f0) at /root/unseen/redis-7.2.6/src/t_stream.c:2392",
    "    #2  0x0000558ee664122d in call (c=c@entry=0x558f0e31f9f0, flags=flags@entry=3) at /root/unseen/redis-7.2.6/src/server.c:3524",
    "    #3  0x0000558ee6641f7c in processCommand (c=0x558f0e31f9f0) at /root/unseen/redis-7.2.6/src/server.c:4168",
    "    #4  0x0000558ee665c8c0 in processCommandAndResetClient (c=0x558f0e31f9f0) at /root/unseen/redis-7.2.6/src/networking.c:2466",
    "    #5  processInputBuffer (c=c@entry=0x558f0e31f9f0) at /root/unseen/redis-7.2.6/src/networking.c:2574",
    "    #6  0x0000558ee665cdf8 in readQueryFromClient (conn=<optimized out>) at /root/unseen/redis-7.2.6/src/networking.c:2713",
    "    #7  0x0000558ee6732982 in callHandler (conn=0x558f0e31f9a0, handler=<optimized out>) at /root/unseen/redis-7.2.6/src/connhelpers.h:79",
    "that thread was working on: \"*9\\r\\n$10\\r\\nXREADGROUP\\r\\n$5\\r\\nGROUP\\r\\n$1\\r\\ng\\r\\n$1\\r\\nc\\r\\n$5\\r\\nCOUNT\\r\\n$1\\r\\n1\\r\\n$7\\r\\nSTREAMS\\r\\n$1\\r\\ns\\r\\n$1\\r\\n>\\r\\n\" from 10.9.0.1:52714, sent at 22:43:03.632",
    "checked: 3 of 3 replays ended as the real machine did: the same replies and the same writable memory, word for word; 9.4 s in all"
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
   "seconds": 29.6,
   "output": "results/unseen/sixth.txt",
   "answer": [
    "$ whodunit ask 'curr_functions_lib_ctx->cache_memory'",
    "curr_functions_lib_ctx->cache_memory is 0 (8 bytes at 0x55e027e19670) at the last snapshot, 22:43:50.006",
    "it was 0 at the first snapshot too, and at 20 after it: now the time between them is replayed, the newest first",
    "it was 0 from some moment between 22:43:38.998 and 22:43:39.998 (23 copies, 24.4 s)",
    "replay 1: functionsLibCtxClear at /root/unseen/valkey-8.0.1/src/functions.c:174; 510 packets, 1 new connections, 0 forced, replies 27000 of 27000 bytes the same, 0.4 s; 1.9 MB of memory, 0 words differ",
    "replay 2: functionsLibCtxClear at /root/unseen/valkey-8.0.1/src/functions.c:174; 510 packets, 1 new connections, 0 forced, replies 27000 of 27000 bytes the same, 0.4 s; 1.9 MB of memory, 0 words differ",
    "replay 3: functionsLibCtxClear at /root/unseen/valkey-8.0.1/src/functions.c:174; 510 packets, 1 new connections, 0 forced, replies 27000 of 27000 bytes the same, 0.4 s; 1.9 MB of memory, 0 words differ",
    "",
    "curr_functions_lib_ctx->cache_memory was set to 0 by functionsLibCtxClear at /root/unseen/valkey-8.0.1/src/functions.c:174",
    "    #0  0x000055e0111a65af in functionsLibCtxClear (lib_ctx=lib_ctx@entry=0x55e027e93bd0) at /root/unseen/valkey-8.0.1/src/functions.c:174",
    "    #1  0x000055e0111a94e6 in libraryJoin (functions_lib_ctx_dst=<optimized out>, functions_lib_ctx_src=0x55e027e93bd0, replace=1, err=0x7ffc80959b68) at /root/unseen/valkey-8.0.1/src/functions.c:373",
    "    #2  functionRestoreCommand (c=0x55e027e7c890) at /root/unseen/valkey-8.0.1/src/functions.c:774",
    "    #3  0x000055e011087004 in call (c=c@entry=0x55e027e7c890, flags=flags@entry=3) at /root/unseen/valkey-8.0.1/src/server.c:3515",
    "    #4  0x000055e011087eb5 in processCommand (c=0x55e027e7c890) at /root/unseen/valkey-8.0.1/src/server.c:4149",
    "    #5  0x000055e0110a7e7c in processCommandAndResetClient (c=c@entry=0x55e027e7c890) at /root/unseen/valkey-8.0.1/src/networking.c:2960",
    "    #6  0x000055e0110a9def in processInputBuffer (c=c@entry=0x55e027e7c890) at /root/unseen/valkey-8.0.1/src/networking.c:3088",
    "    #7  0x000055e0110ab122 in readQueryFromClient (conn=<optimized out>) at /root/unseen/valkey-8.0.1/src/networking.c:3193",
    "that thread was working on: \"*4\\r\\n$8\\r\\nFUNCTION\\r\\n$7\\r\\nRESTORE\\r\\n$93\\r\\n\\xf5@P#!lua name=lib1\\nredis.register_function('f1', function(keys, args) return 1 end)\\v\" (the first of 144 bytes) from 10.9.0.1:49102, sent at 22:43:39.268",
    "checked: 3 of 3 replays ended as the real machine did: the same replies and the same writable memory, word for word; 29.6 s in all"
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
   "seconds": 27.2,
   "output": "results/unseen/sixth.txt",
   "answer": [
    "$ whodunit ask '((struct mosquitto *)((char *)db.contexts_by_id->hh_id.tbl->tail - db.contexts_by_id->hh_id.tbl->hho))->msgs_out.inflight_quota'",
    "((struct mosquitto *)((char *)db.contexts_by_id->hh_id.tbl->tail - db.contexts_by_id->hh_id.tbl->hho))->msgs_out.inflight_quota is 0 (4 bytes at 0x55dc717c3218) at the last snapshot, 22:44:45.543",
    "it was 0 at the first snapshot too, and at 20 after it: now the time between them is replayed, the newest first",
    "it was 0 from some moment between 22:44:34.536 and 22:44:35.536 (23 copies, 23.0 s)",
    "replay 1: db__message_dequeue_first at database.c:411; 494 packets, 4 new connections, 0 forced, replies 295 of 295 bytes the same, 0.1 s; 1.0 MB of memory, 0 words differ",
    "replay 2: db__message_dequeue_first at database.c:411; 494 packets, 4 new connections, 0 forced, replies 295 of 295 bytes the same, 0.3 s; 1.0 MB of memory, 0 words differ",
    "replay 3: db__message_dequeue_first at database.c:411; 494 packets, 4 new connections, 0 forced, replies 295 of 295 bytes the same, 0.1 s; 1.0 MB of memory, 0 words differ",
    "",
    "((struct mosquitto *)((char *)db.contexts_by_id->hh_id.tbl->tail - db.contexts_by_id->hh_id.tbl->hho))->msgs_out.inflight_quota was set to 0 by db__message_dequeue_first at database.c:411",
    "    #0  db__message_dequeue_first (context=context@entry=0x55dc717c3000, msg_data=msg_data@entry=0x55dc717c31d8) at database.c:411",
    "    #1  0x000055dc54e7e1bd in db__fill_inflight_out_from_queue (context=context@entry=0x55dc717c3000) at database.c:396",
    "    #2  0x000055dc54e7efc9 in db__message_reconnect_reset_outgoing (context=context@entry=0x55dc717c3000) at database.c:1117",
    "    #3  db__message_reconnect_reset (context=context@entry=0x55dc717c3000) at database.c:1189",
    "    #4  0x000055dc54e810d6 in connect__on_authorised (context=context@entry=0x55dc717c3000, auth_data_out=auth_data_out@entry=0x0, auth_data_out_len=auth_data_out_len@entry=0) at handle_connect.c:140",
    "    #5  0x000055dc54e82a27 in handle__connect (context=context@entry=0x55dc717c3000) at handle_connect.c:1289",
    "    #6  0x000055dc54e95c9d in handle__packet (context=context@entry=0x55dc717c3000) at read_handle.c:72",
    "    #7  0x000055dc54ea2831 in packet__read_single (local__read=<optimized out>, mosq=0x55dc717c3000, state=mosq_cs_new) at ../lib/packet_mosq.c:634",
    "that thread was working on: \"\\x10\\r\\x00\\x04MQTT\\x04\\x00\\x00<\\x00\\x01c\" from 10.9.0.1:47186, sent at 22:44:34.778",
    "checked: 3 of 3 replays ended as the real machine did: the same replies and the same writable memory, word for word; 27.2 s in all"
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
   "seconds": 9.2,
   "output": "results/unseen/sixth.txt",
   "answer": [
    "$ whodunit ask 'stats.rejected_conns'",
    "stats.rejected_conns is 15 (8 bytes at 0x55668ca0c410) at the last snapshot, 22:45:38.710",
    "it was 15 from some moment between 22:45:27.701 and 22:45:28.702 (9 copies, 4.7 s)",
    "replay 1: drive_machine at memcached.c:6732; 525 packets, 11 new connections, 0 forced, replies 27269 of 27269 bytes the same, 0.2 s; 7.2 MB of memory, 0 words differ",
    "replay 2: drive_machine at memcached.c:6732; 525 packets, 11 new connections, 0 forced, replies 27269 of 27269 bytes the same, 0.2 s; 7.2 MB of memory, 0 words differ",
    "replay 3: drive_machine at memcached.c:6732; 525 packets, 11 new connections, 0 forced, replies 27269 of 27269 bytes the same, 0.2 s; 7.2 MB of memory, 0 words differ",
    "",
    "stats.rejected_conns was set to 15 by drive_machine at memcached.c:6732",
    "    #0  0x000055668c9da559 in drive_machine (c=0x55669e190520) at memcached.c:6732",
    "    #1  0x00007f008cd009b7 in ?? () from target:/lib/x86_64-linux-gnu/libevent-2.1.so.7",
    "    #2  0x00007f008cd011bf in event_base_loop () from target:/lib/x86_64-linux-gnu/libevent-2.1.so.7",
    "    #3  0x000055668c9cf969 in main (argc=<optimized out>, argv=<optimized out>) at memcached.c:9834",
    "that thread was working on: a new connection from 10.9.0.1:55318, sent at 22:45:27.990",
    "checked: 3 of 3 replays ended as the real machine did: the same replies and the same writable memory, word for word; 9.2 s in all"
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
   "seconds": 8.3,
   "output": "results/unseen/sixth.txt",
   "answer": [
    "$ whodunit ask 'default_tube->ready.heap[0]->ttr'",
    "default_tube->ready.heap[0]->ttr is 1 (8 bytes at 0x558283935f28) at the last snapshot, 22:46:13.800",
    "it was 1 from some moment between 22:46:02.794 and 22:46:03.795 (9 copies, 4.6 s)",
    "replay 1: make_job_with_id at job.c:144; 1513 packets, 1 new connections, 0 forced, replies 73970 of 73970 bytes the same, 0.1 s; 0.2 MB of memory, 0 words differ",
    "replay 2: make_job_with_id at job.c:144; 1513 packets, 1 new connections, 0 forced, replies 73970 of 73970 bytes the same, 0.2 s; 0.2 MB of memory, 0 words differ",
    "replay 3: make_job_with_id at job.c:144; 1513 packets, 1 new connections, 0 forced, replies 73970 of 73970 bytes the same, 0.1 s; 0.2 MB of memory, 0 words differ",
    "",
    "default_tube->ready.heap[0]->ttr was set to 1 by make_job_with_id at job.c:144",
    "    #0  make_job_with_id (pri=0, delay=delay@entry=0, ttr=ttr@entry=1, body_size=body_size@entry=3, tube=0x5582839342d0, id=id@entry=0) at job.c:144",
    "    #1  0x0000558253f1882e in dispatch_cmd (c=c@entry=0x5582839383c0) at prot.c:1208",
    "    #2  0x0000558253f1a0d3 in do_cmd (c=0x5582839383c0) at prot.c:1599",
    "    #3  h_conn_data (c=0x5582839383c0) at prot.c:1637",
    "    #4  h_conn (fd=11, which=<optimized out>, c=0x5582839383c0) at prot.c:1750",
    "    #5  h_conn (fd=11, which=<optimized out>, c=0x5582839383c0) at prot.c:1732",
    "    #6  0x00007f90b93549b7 in ?? () from target:/lib/x86_64-linux-gnu/libevent-2.1.so.7",
    "    #7  0x00007f90b93551bf in event_base_loop () from target:/lib/x86_64-linux-gnu/libevent-2.1.so.7",
    "that thread was working on: \"put 0 0 0 1\\r\\na\\r\\n\" from 10.9.0.1:40922, sent at 22:46:03.037",
    "checked: 3 of 3 replays ended as the real machine did: the same replies and the same writable memory, word for word; 8.3 s in all"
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
   "seconds": 8.4,
   "output": "results/fresh/fifth.txt",
   "answer": [
    "$ whodunit ask 'settings.maxbytes'",
    "settings.maxbytes is 947912704 (8 bytes at 0x563a6fe72a80) at the last snapshot, 22:46:52.843",
    "it was 947912704 from some moment between 22:46:41.837 and 22:46:42.838 (9 copies, 4.6 s)",
    "replay 1: do_slabs_adjust_mem_limit at slabs.c:605; 506 packets, 1 new connections, 0 forced, replies 24863 of 24863 bytes the same, 0.1 s; 6.8 MB of memory, 0 words differ",
    "replay 2: do_slabs_adjust_mem_limit at slabs.c:605; 506 packets, 1 new connections, 0 forced, replies 24863 of 24863 bytes the same, 0.1 s; 6.8 MB of memory, 0 words differ",
    "replay 3: do_slabs_adjust_mem_limit at slabs.c:605; 506 packets, 1 new connections, 0 forced, replies 24863 of 24863 bytes the same, 0.1 s; 6.8 MB of memory, 0 words differ",
    "",
    "settings.maxbytes was set to 947912704 by do_slabs_adjust_mem_limit at slabs.c:605",
    "    #0  do_slabs_adjust_mem_limit (new_mem_limit=947912704) at slabs.c:605",
    "    #1  slabs_adjust_mem_limit (new_mem_limit=947912704) at slabs.c:615",
    "    #2  0x0000563a6fe4bef3 in process_memlimit_command (c=<optimized out>, tokens=0x7f5cb496ecf0, ntokens=3) at memcached.c:3789",
    "    #3  process_command (c=0x7f5cb001e1e0, command=<optimized out>) at memcached.c:4078",
    "    #4  try_read_command (c=0x7f5cb001e1e0) at memcached.c:4211",
    "    #5  drive_machine (c=0x7f5cb001e1e0) at memcached.c:4624",
    "    #6  0x00007f5cb97f69b7 in ?? () from target:/lib/x86_64-linux-gnu/libevent-2.1.so.7",
    "    #7  0x00007f5cb97f71bf in event_base_loop () from target:/lib/x86_64-linux-gnu/libevent-2.1.so.7",
    "that thread was working on: \"cache_memlimit 5000\\r\\n\" from 10.9.0.1:35652, sent at 22:46:41.995",
    "checked: 3 of 3 replays ended as the real machine did: the same replies and the same writable memory, word for word; 8.4 s in all"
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
   "seconds": 9.6,
   "output": "results/fresh/fifth.txt",
   "answer": [
    "$ whodunit ask '((client *)((connection *)server.el->events[server.el->maxfd].clientData)->private_data)->bstate.timeout'",
    "((client *)((connection *)server.el->events[server.el->maxfd].clientData)->private_data)->bstate.timeout is 1798152444778 (8 bytes at 0x560b49c18848) at the last snapshot, 22:47:27.465",
    "it was 1798152444778 from some moment between 22:47:19.461 and 22:47:20.461 (9 copies, 4.6 s)",
    "replay 1: blockForKeys at /root/unseen/redis-7.2.4/src/blocked.c:373; 502 packets, 0 new connections, 0 forced, replies 22397 of 22397 bytes the same, 0.4 s; 1.8 MB of memory, 0 words differ",
    "replay 2: blockForKeys at /root/unseen/redis-7.2.4/src/blocked.c:373; 502 packets, 0 new connections, 0 forced, replies 22397 of 22397 bytes the same, 0.4 s; 1.8 MB of memory, 0 words differ",
    "replay 3: blockForKeys at /root/unseen/redis-7.2.4/src/blocked.c:373; 502 packets, 0 new connections, 0 forced, replies 22397 of 22397 bytes the same, 0.4 s; 1.8 MB of memory, 0 words differ",
    "",
    "((client *)((connection *)server.el->events[server.el->maxfd].clientData)->private_data)->bstate.timeout was set to 1798152444778 by blockForKeys at /root/unseen/redis-7.2.4/src/blocked.c:373",
    "    #0  0x0000560b4404e62b in blockForKeys (c=0x560b49c18670, btype=5, keys=0x560b49c18650, numkeys=1, timeout=1798152444778, unblock_on_nokey=0) at /root/unseen/redis-7.2.4/src/blocked.c:373",
    "    #1  0x0000560b440830c0 in xreadCommand (c=0x560b49c18670) at /root/unseen/redis-7.2.4/src/t_stream.c:2428",
    "    #2  0x0000560b43f9fb34 in call (c=c@entry=0x560b49c18670, flags=flags@entry=7) at /root/unseen/redis-7.2.4/src/server.c:3519",
    "    #3  0x0000560b43fa0ccc in processCommand (c=0x560b49c18670) at /root/unseen/redis-7.2.4/src/server.c:4160",
    "    #4  0x0000560b4404f80e in processCommandAndResetClient (c=0x560b49c18670) at /root/unseen/redis-7.2.4/src/networking.c:2466",
    "    #5  unblockClientOnKey (c=0x560b49c18670, key=<optimized out>) at /root/unseen/redis-7.2.4/src/blocked.c:663",
    "    #6  handleClientsBlockedOnKey (rl=0x560b49c1d850) at /root/unseen/redis-7.2.4/src/blocked.c:588",
    "    #7  handleClientsBlockedOnKeys () at /root/unseen/redis-7.2.4/src/blocked.c:349",
    "that thread was working on: \"*5\\r\\n$4\\r\\nXADD\\r\\n$1\\r\\ns\\r\\n$1\\r\\n*\\r\\n$1\\r\\nf\\r\\n$1\\r\\nv\\r\\n\" from 10.9.0.1:53504, sent at 22:47:19.781",
    "checked: 3 of 3 replays ended as the real machine did: the same replies and the same writable memory, word for word; 9.6 s in all"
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
   "seconds": 8.5,
   "output": "results/fresh/fifth.txt",
   "answer": [
    "$ whodunit ask 'server.execCommand->calls > 1'",
    "server.execCommand->calls is 3 (8 bytes at 0x555772347eb8) at the last snapshot, 22:48:02.944",
    "server.execCommand->calls > 1 was true from some moment between 22:47:51.936 and 22:47:52.937 (9 copies, 4.6 s)",
    "replay 1: call at server.c:2263; 509 packets, 1 new connections, 0 forced, replies 20079 of 20079 bytes the same, 0.1 s; 1.3 MB of memory, 0 words differ",
    "replay 2: call at server.c:2263; 509 packets, 1 new connections, 0 forced, replies 20079 of 20079 bytes the same, 0.1 s; 1.3 MB of memory, 0 words differ",
    "replay 3: call at server.c:2263; 509 packets, 1 new connections, 0 forced, replies 20079 of 20079 bytes the same, 0.1 s; 1.3 MB of memory, 0 words differ",
    "",
    "server.execCommand->calls was set to 2 by call at server.c:2263",
    "    #0  call (c=c@entry=0x555779774f98, flags=<optimized out>) at server.c:2263",
    "    #1  0x00005557722a4aeb in execCommand (c=0x555779774f98) at multi.c:161",
    "    #2  0x0000555772263063 in call (c=c@entry=0x555779774f98, flags=flags@entry=15) at server.c:2234",
    "    #3  0x0000555772263903 in processCommand (c=0x555779774f98) at server.c:2520",
    "    #4  0x0000555772274945 in processInputBuffer (c=0x555779774f98) at networking.c:1369",
    "    #5  0x000055577225c8c1 in aeProcessEvents (eventLoop=eventLoop@entry=0x5557796ae9a8, flags=flags@entry=11) at ae.c:443",
    "    #6  0x000055577225d42b in aeProcessEvents (eventLoop=0x5557796ae9a8, flags=11) at ae.c:363",
    "    #7  aeMain (eventLoop=0x5557796ae9a8) at ae.c:501",
    "that thread was working on: \"*1\\r\\n$4\\r\\nEXEC\\r\\n\" from 10.9.0.1:45914, sent at 22:47:52.229",
    "checked: 3 of 3 replays ended as the real machine did: the same replies and the same writable memory, word for word; 8.5 s in all"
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
   "seconds": 8.1,
   "output": "results/fresh/fifth.txt",
   "answer": [
    "$ whodunit ask '((struct mosquitto *)((char *)db.contexts_by_id->hh_id.tbl->tail - db.contexts_by_id->hh_id.tbl->hho))->msgs_in.inflight_maximum'",
    "((struct mosquitto *)((char *)db.contexts_by_id->hh_id.tbl->tail - db.contexts_by_id->hh_id.tbl->hho))->msgs_in.inflight_maximum is 1 (2 bytes at 0x55a8d8ae221c) at the last snapshot, 22:48:37.103",
    "it was 1 from some moment between 22:48:26.097 and 22:48:27.098 (9 copies, 4.6 s)",
    "replay 1: context__init at context.c:86; 477 packets, 1 new connections, 0 forced, replies 20 of 20 bytes the same, 0.1 s; 0.1 MB of memory, 0 words differ",
    "replay 2: context__init at context.c:86; 477 packets, 1 new connections, 0 forced, replies 20 of 20 bytes the same, 0.1 s; 0.1 MB of memory, 0 words differ",
    "replay 3: context__init at context.c:86; 477 packets, 1 new connections, 0 forced, replies 20 of 20 bytes the same, 0.1 s; 0.1 MB of memory, 0 words differ",
    "",
    "((struct mosquitto *)((char *)db.contexts_by_id->hh_id.tbl->tail - db.contexts_by_id->hh_id.tbl->hho))->msgs_in.inflight_maximum was set to 1 by context__init at context.c:86",
    "    #0  context__init (sock=10) at context.c:86",
    "    #1  0x000055a8c97c92bc in net__socket_accept (listensock=listensock@entry=0x55a8d8ad7830) at net.c:187",
    "    #2  0x000055a8c97c90d7 in mux_epoll__handle () at mux_epoll.c:212",
    "    #3  0x000055a8c97c8c05 in mux__handle (listensock=listensock@entry=0x55a8d8ad7830, listensock_count=listensock_count@entry=1) at mux.c:76",
    "    #4  0x000055a8c97c8270 in mosquitto_main_loop (listensock=0x55a8d8ad7830, listensock_count=1) at loop.c:205",
    "    #5  0x000055a8c97b76b2 in main (argc=<optimized out>, argv=<optimized out>) at mosquitto.c:576",
    "that thread was working on: a new connection from 10.9.0.1:53986, sent at 22:48:26.405",
    "checked: 3 of 3 replays ended as the real machine did: the same replies and the same writable memory, word for word; 8.1 s in all"
   ]
  }
 ]
};
