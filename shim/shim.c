/* whodunit's shim is loaded into the recorded server (LD_PRELOAD). A server learns about the world outside its memory
 * through a few calls: the clock, and system calls that say what is ready and how much was read. While recording,
 * the shim writes down each answer. In a fork it gives the server the recorded answers again, and waits where needed
 * until the fork's own kernel can keep them. So the server does the same work in the same order as it did.
 *
 * It uses no library: the server's own errno, and one malloc at the start, are all it asks for. And it runs on stacks of its own, because
 * what it does in a fork is not what it did in the recording, and the server's stack must not show it.
 * All answers of all threads are numbered, and a fork gives them in that order. Taking a mutex is an answer too, so
 * threads that share their data under mutexes meet in the same order again.
 * shortcut: the order in which threads touch atomics, read-write locks and spin locks is not recorded; such servers
 * can end differently, and the check of their memory says so. Record pthread_rwlock_* when one needs it.
 * shortcut: two threads that start at the same moment can trade places. Give out slots in pthread_create then. */
#define _GNU_SOURCE
#include <elf.h>
#include <errno.h>
#include <fcntl.h>
#include <linux/futex.h>
#include <poll.h>
#include <pthread.h>
#include <signal.h>
#include <stddef.h>
#include <stdint.h>
#include <sys/auxv.h>
#include <sys/epoll.h>
#include <sys/mman.h>
#include <sys/resource.h>
#include <sys/select.h>
#include <sys/socket.h>
#include <sys/stat.h>
#include <sys/syscall.h>
#include <sys/time.h>
#include <sys/uio.h>
#include <time.h>
#include <ucontext.h>

enum { OFF, RECORD, HOLD, REPLAY, FREEZE };
enum { SLOTS = 63, RING = 1 << 20, STACK = 1 << 16 };

/* A slot is one thread. pos counts the bytes of answers it has had, in the recording and in a fork alike; limit is how
 * far the agent has read them (recording) or written them (replay). Keep in step with shim.go. */
struct slot {
  uint64_t pos, limit;
  uint32_t tid, parked, lost, asked;
  /* What a comparison of memories leaves out: */
  uint64_t frame;     /* the stack below this address, which is the shim's */
  uint64_t cpu;       /* 32 bytes where the kernel writes the number of the processor (rseq) */
  uint64_t out, size; /* what the kernel had already put down for the call under way at the capture: the next answer */
};
struct shared {
  uint32_t magic, mode, used, owner;
  uint64_t turn;   /* the number of the next answer */
  uint64_t stacks; /* where the shim's stacks are, one for each slot; the lower half is for the handler of a dying thread */
  uint32_t died;   /* the signal the server dies of */
  uint32_t let_go; /* it may */
  uint32_t agent;  /* the server's parent, for as long as there is one to let it go on */
  uint32_t unused[5];
  struct slot slot[SLOTS];
};
#define MAGIC 0x57484f31
/* A note says, of one thread in a fork, what it last read or accepted, or its last wait, and how the server's stack stood then.
 * With them the debugger tells which request a write belongs to (watch.py). The live server writes none. Keep in step
 * with shim.go and watch.py. */
struct note {
  uint64_t pos, sp; /* sp is where the return address of the server's call is, the first word of stack */
  int64_t size;
  uint32_t kind;
  uint16_t got, polled; /* bytes of stack; polled: the socket does not wait, so something else says when to read */
  char who[32], data[128], stack[8000];
};
enum { INPUT, WAIT };
_Static_assert(sizeof(struct note) == 8192, "shim.go and watch.py count on it");
#define AREA_SIZE (sizeof(struct shared) + (uint64_t)SLOTS * (RING + 2 * sizeof(struct note)))
#ifndef AREA
#define AREA "/run/whodunit/shim"
#endif
_Static_assert(sizeof(struct shared) == 4096, "shim.go counts on it");

static struct shared *all;
extern void *dlsym(void *, const char *);
static uint32_t *mine; /* a page that a fork() of the server finds empty: children are not recorded */
static int (*real_clock)(clockid_t, struct timespec *);
extern const ptrdiff_t __rseq_offset __attribute__((weak));
extern const unsigned __rseq_size __attribute__((weak));
static __thread struct slot *self __attribute__((tls_model("initial-exec")));
__thread char *own_stack __attribute__((tls_model("initial-exec"))); /* its end; the last word is the server's stack pointer while in use */

static inline long sys(long n, long a, long b, long c, long d, long e, long f) {
  long r;
  register long r10 __asm__("r10") = d, r8 __asm__("r8") = e, r9 __asm__("r9") = f;
  __asm__ volatile("syscall" : "=a"(r) : "a"(n), "D"(a), "S"(b), "d"(c), "r"(r10), "r"(r8), "r"(r9) : "rcx", "r11", "memory");
  return r;
}
#define S0(n) sys(n, 0, 0, 0, 0, 0, 0)
#define S1(n, a) sys(n, (long)(a), 0, 0, 0, 0, 0)
#define S2(n, a, b) sys(n, (long)(a), (long)(b), 0, 0, 0, 0)
#define S3(n, a, b, c) sys(n, (long)(a), (long)(b), (long)(c), 0, 0, 0)
#define S4(n, a, b, c, d) sys(n, (long)(a), (long)(b), (long)(c), (long)(d), 0, 0)
#define S6(n, a, b, c, d, e, f) sys(n, (long)(a), (long)(b), (long)(c), (long)(d), (long)(e), (long)(f))

static long ret(long r) {
  if (r < 0 && r > -4096) {
    errno = (int)-r;
    return -1;
  }
  return r;
}
static void nap(long ns) {
  struct timespec t = {0, ns};
  S2(SYS_nanosleep, &t, 0);
}
static int same(const char *a, const char *b) {
  while (*a && *a == *b) a++, b++;
  return *a == *b;
}
static void copy(void *to, const void *from, uint64_t n) { __asm__ volatile("rep movsb" : "+D"(to), "+S"(from), "+c"(n) : : "memory"); }

static int kernel_clock(clockid_t c, struct timespec *t) { return (int)S2(SYS_clock_gettime, c, t); }

/* The kernel's fast clock lives in a small library it maps into every program. */
static void find_clock(void) {
  real_clock = kernel_clock;
  const char *base = (const char *)getauxval(AT_SYSINFO_EHDR);
  if (!base) return;
  const Elf64_Ehdr *e = (const void *)base;
  const Elf64_Phdr *p = (const void *)(base + e->e_phoff);
  const Elf64_Dyn *d = 0;
  uint64_t shift = 0;
  for (int i = 0; i < e->e_phnum; i++) {
    if (p[i].p_type == PT_LOAD) shift = (uint64_t)base + p[i].p_offset - p[i].p_vaddr;
    if (p[i].p_type == PT_DYNAMIC) d = (const void *)(base + p[i].p_offset);
  }
  const Elf64_Sym *syms = 0;
  const char *names = 0;
  const uint32_t *hash = 0, *gnu = 0;
  for (; d && d->d_tag; d++) {
    const void *at = (const void *)(d->d_un.d_ptr + shift);
    if (d->d_tag == DT_SYMTAB) syms = at;
    if (d->d_tag == DT_STRTAB) names = at;
    if (d->d_tag == DT_HASH) hash = at;
    if (d->d_tag == DT_GNU_HASH) gnu = at;
  }
  if (!syms || !names) return;
  uint32_t count = hash ? hash[1] : 0;
  if (!count && gnu) { /* the highest symbol of any bucket, then on to the end of its chain */
    const uint32_t *bucket = gnu + 4 + gnu[2] * 2, *chain = bucket + gnu[0];
    for (uint32_t i = 0; i < gnu[0]; i++)
      if (bucket[i] > count) count = bucket[i];
    if (count >= gnu[1]) {
      while (!(chain[count - gnu[1]] & 1)) count++;
      count++;
    }
  }
  for (uint32_t i = 0; i < count; i++)
    if (syms[i].st_shndx && same(names + syms[i].st_name, "__vdso_clock_gettime")) real_clock = (void *)(syms[i].st_value + shift);
}

static void watch_death(void);
void *malloc(size_t);
void free(void *);
__attribute__((constructor)) static void attach(void) {
  if (real_clock) return;
  find_clock();
  long fd = S3(SYS_open, AREA, O_RDWR | O_CLOEXEC, 0);
  if (fd < 0) return;
  struct shared *s = (void *)S6(SYS_mmap, 0, AREA_SIZE, PROT_READ | PROT_WRITE, MAP_SHARED, fd, 0);
  S1(SYS_close, fd);
  uint32_t *m = (void *)S6(SYS_mmap, 0, 4096, PROT_READ | PROT_WRITE, MAP_PRIVATE | MAP_ANONYMOUS, -1, 0);
  if ((long)s < 0 && (long)s > -4096) return;
  uint32_t nobody = 0, me = (uint32_t)S0(SYS_getpid);
  if (s->magic != MAGIC || S3(SYS_madvise, m, 4096, MADV_WIPEONFORK) < 0) return;
  /* The first program is the server, also when it becomes another program (sh -c 'exec ...'). */
  if (!__atomic_compare_exchange_n(&s->owner, &nobody, me, 0, __ATOMIC_SEQ_CST, __ATOMIC_SEQ_CST) && nobody != me) return;
  for (uint32_t i = 0; i < s->used && i < SLOTS; i++) s->slot[i].cpu = s->slot[i].size = s->slot[i].parked = 0; /* its memory is gone */
  s->stacks = (uint64_t)S6(SYS_mmap, 0, SLOTS * STACK, PROT_READ | PROT_WRITE, MAP_PRIVATE | MAP_ANONYMOUS, -1, 0);
  *m = 1;
  mine = m;
  __atomic_store_n(&all, s, __ATOMIC_RELEASE);
  watch_death();
  free(malloc(1)); /* glibc draws a random key at the first malloc, unseen from here: now, and not after the first point */
}

static inline uint32_t mode(void) { return __atomic_load_n(&all->mode, __ATOMIC_ACQUIRE); }

/* A frozen thread waits here for the agent. If the agent is gone nobody will let the server go on, so it goes on by
 * itself, and nothing more is written down. */
static void await_agent(void) {
  nap(1000000);
  if ((uint32_t)S0(SYS_getppid) != all->agent) __atomic_store_n(&all->mode, OFF, __ATOMIC_RELEASE);
}

/* take_stack gives a thread its slot and its stack, at its first call. */
__attribute__((used)) void take_stack(void) {
  if (!real_clock) attach();
  if (!all || !*mine || self || __atomic_load_n(&all->used, __ATOMIC_ACQUIRE) >= SLOTS) return;
  uint32_t n = __atomic_fetch_add(&all->used, 1, __ATOMIC_SEQ_CST);
  if (n >= SLOTS) return;
  struct slot *s = &all->slot[n];
  s->tid = (uint32_t)S0(SYS_gettid);
  if (&__rseq_size && __rseq_size) s->cpu = (uint64_t)__builtin_thread_pointer() + __rseq_offset;
  own_stack = (char *)all->stacks + (n + 1) * STACK;
  stack_t was, ours = {own_stack - STACK, 0, STACK / 2};
  if (S2(SYS_sigaltstack, 0, &was) == 0 && was.ss_flags & SS_DISABLE) S2(SYS_sigaltstack, &ours, 0);
  self = s;
}

/* Each function for the server enters here, with its body in rax. A signal's handler may call one while the thread is in
 * another: then the shim's stack is in use and the body runs where the handler runs. */
__asm__(".text\n.type on_own_stack,@function\non_own_stack:\n"
        "  mov own_stack@gottpoff(%rip), %r11\n"
        "  mov %fs:(%r11), %r11\n"
        "  test %r11, %r11\n"
        "  jz 2f\n"
        "1: cmpq $0, -8(%r11)\n"
        "  jne 3f\n"
        "  mov %rsp, -8(%r11)\n"
        "  lea -16(%r11), %rsp\n"
        "  call *%rax\n"
        "  mov 8(%rsp), %r11\n"
        "  movq $0, 8(%rsp)\n"
        "  mov %r11, %rsp\n"
        "  ret\n"
        "2: push %rdi\n  push %rsi\n  push %rdx\n  push %rcx\n  push %r8\n  push %r9\n  push %rax\n"
        "  call take_stack\n"
        "  pop %rax\n  pop %r9\n  pop %r8\n  pop %rcx\n  pop %rdx\n  pop %rsi\n  pop %rdi\n"
        "  mov own_stack@gottpoff(%rip), %r11\n"
        "  mov %fs:(%r11), %r11\n"
        "  test %r11, %r11\n"
        "  jnz 1b\n"
        "3: jmp *%rax\n.size on_own_stack,.-on_own_stack\n");
#define EXPORT(type, name)                                                                                     \
  __asm__(".text\n.globl " #name "\n.type " #name ",@function\n" #name ":\n  lea shim_" #name                  \
          "(%rip), %rax\n  jmp on_own_stack\n.size " #name ",.-" #name "\n");                                  \
  __attribute__((used)) type shim_##name

/* enter says what to do in this call, and waits while a capture is under way. While the threads are held each goes on to
 * its next call and waits here, which is where a fork stops too. Then they are frozen: nothing more is written down. */
static uint32_t enter(void) {
  if (!self || !*mine) return OFF;
  self->frame = *(uint64_t *)(own_stack - 8) + 8;
  self->size = 0;
  uint32_t m;
  while ((m = mode()) == HOLD || m == FREEZE) {
    __atomic_store_n(&self->parked, 1, __ATOMIC_RELEASE);
    await_agent();
  }
  __atomic_store_n(&self->parked, 0, __ATOMIC_RELEASE);
  return m;
}

static char *ring(void) { return (char *)(all + 1) + (uint64_t)(self - all->slot) * RING; }

static void put(uint64_t *at, const void *from, uint64_t n) {
  uint64_t o = *at % RING, first = n < RING - o ? n : RING - o;
  copy(ring() + o, from, first);
  copy(ring(), (const char *)from + first, n - first);
  *at += n;
}
struct head { char kind; uint64_t turn; } __attribute__((packed));

static void note(char kind, const void *a, uint64_t an, const void *b, uint64_t bn) {
  uint64_t at = self->pos;
  /* The server never waits for its recorder. What does not fit is lost, and the recording says so. */
  if (at + sizeof(struct head) + an + bn - __atomic_load_n(&self->limit, __ATOMIC_ACQUIRE) > RING) {
    self->lost = 1;
    return;
  }
  struct head h = {kind, __atomic_fetch_add(&all->turn, 1, __ATOMIC_SEQ_CST)};
  put(&at, &h, sizeof h);
  put(&at, a, an);
  put(&at, b, bn);
  __atomic_store_n(&self->pos, at, __ATOMIC_RELEASE);
}

/* block and back stand around a system call that may wait. A call that ends while the threads are frozen belongs after
 * the point: back waits, and then notes the answer in the live server, or says REPLAY in a fork, where the answer must be
 * the recording's. */
static void block(void) { __atomic_store_n(&self->parked, 1, __ATOMIC_RELEASE); }
static uint32_t back(char kind, const void *a, uint64_t an, const void *b, uint64_t bn, const void *out, int64_t size) {
  self->out = (uint64_t)out;
  self->size = size > 0 ? size : 0;
  uint32_t m;
  while ((m = mode()) == FREEZE) await_agent();
  __atomic_store_n(&self->parked, 0, __ATOMIC_RELEASE);
  if (m != RECORD && m != HOLD) return m;
  note(kind, a, an, b, bn);
  return RECORD;
}

/* stray: the fork asks for something the real server did not ask for here. It must go no further. */
static void stray(char asked) {
  self->asked = (unsigned char)asked;
  __atomic_store_n(&self->parked, 1, __ATOMIC_RELEASE);
  while (mode() == REPLAY) nap(1000000);
}
/* late is true once a fork has waited three seconds for what the recording says must come, or need not wait any more. */
static int late(int64_t *since) {
  struct timespec t;
  real_clock(CLOCK_MONOTONIC, &t);
  if (!*since) *since = t.tv_sec;
  if (t.tv_sec - *since > 3 || mode() != REPLAY) return 1;
  nap(20000);
  return 0;
}
static int need(uint64_t n) {
  for (int spins = 0; __atomic_load_n(&self->limit, __ATOMIC_ACQUIRE) < self->pos + n; spins++) {
    if (mode() != REPLAY) return 0;
    if (spins < 2000) {
      __builtin_ia32_pause();
      continue;
    }
    __atomic_store_n(&self->parked, 1, __ATOMIC_RELEASE);
    nap(20000);
  }
  __atomic_store_n(&self->parked, 0, __ATOMIC_RELEASE);
  return 1;
}
static void get(uint64_t *at, void *to, uint64_t n) {
  uint64_t o = *at % RING, first = n < RING - o ? n : RING - o;
  copy(to, ring() + o, first);
  copy((char *)to + first, ring(), n - first);
  *at += n;
}
/* told waits for the thread's turn and reads the next answer: its kind must be the one asked for. The position moves
 * only when the whole answer has been read, by done(): a fork that stands still stands between answers. 0 when the
 * replay is over. */
static int told(char kind, uint64_t *at, void *to, uint64_t n) {
  struct head h;
  if (!need(sizeof h)) return 0;
  *at = self->pos;
  get(at, &h, sizeof h);
  if (h.kind != kind) {
    stray(kind);
    return 0;
  }
  if (!need(sizeof h + n)) return 0;
  while (__atomic_load_n(&all->turn, __ATOMIC_ACQUIRE) != h.turn) {
    if (mode() != REPLAY) return 0;
    nap(20000);
  }
  get(at, to, n);
  return 1;
}
static int more(uint64_t *at, void *to, uint64_t n) {
  if (!need(*at - self->pos + n)) return 0;
  get(at, to, n);
  return 1;
}
static void done(uint64_t at) {
  __atomic_store_n(&self->pos, at, __ATOMIC_RELEASE);
  __atomic_fetch_add(&all->turn, 1, __ATOMIC_SEQ_CST);
}
static void jot(int what, char kind, uint64_t at, int fd, const void *data, int64_t size) {
  struct note *n = (struct note *)((char *)(all + 1) + (uint64_t)SLOTS * RING) + 2 * (self - all->slot) + what;
  uint64_t sp = self->frame - 8, page = 4096 - sp % 4096;
  struct iovec to = {n->stack, sizeof n->stack}, from[] = {{(void *)sp, page}, {(void *)(sp + page), 4096}, {(void *)(sp + page + 4096), sizeof n->stack}};
  if (page + 4096 >= sizeof n->stack) from[1].iov_len = sizeof n->stack - page, from[2].iov_len = 0;
  else from[2].iov_len -= page + 4096;
  long got = S6(SYS_process_vm_readv, S0(SYS_getpid), &to, 1, from, 3, 0); /* the stack may end sooner */
  uint32_t room = sizeof n->who;
  n->pos = at, n->sp = sp, n->size = size, n->kind = (unsigned char)kind, n->got = got > 0 ? got : 0, n->who[0] = n->who[1] = 0;
  if (what == WAIT) return;
  n->polled = (S2(SYS_fcntl, fd, F_GETFL) & O_NONBLOCK) != 0;
  if (kind == 'a') copy(n->who, data, sizeof n->who);
  else S3(SYS_getpeername, fd, n->who, &room);
  if (kind == 'r' && size > 0) copy(n->data, data, size < (int64_t)sizeof n->data ? size : (int64_t)sizeof n->data);
}
/* input notes what a thread was given to work on: bytes, or the end of a connection. */
static void input(uint64_t at, int fd, const void *data, int64_t r) {
  if (r >= 0 || (r != -EAGAIN && r != -EINTR)) jot(INPUT, 'r', at, fd, data, r);
}

/* The clock. */
static long clock_answer(uint32_t m, char kind, clockid_t c, int64_t *ns) {
  uint64_t at;
  struct { int32_t clock, result; int64_t ns; } __attribute__((packed)) x;
  if (m == REPLAY && told(kind, &at, &x, sizeof x)) {
    if (x.clock != c) stray(kind);
    done(at);
    *ns = x.ns;
    return x.result;
  }
  struct timespec t = {0, 0};
  x.clock = c;
  x.result = real_clock(c, &t);
  *ns = x.ns = t.tv_sec * 1000000000L + t.tv_nsec;
  if (m == RECORD) note(kind, &x, sizeof x, 0, 0);
  return x.result;
}
EXPORT(int, clock_gettime)(clockid_t c, struct timespec *t) {
  int64_t ns;
  long r = clock_answer(enter(), 'c', c, &ns);
  if (!r) t->tv_sec = ns / 1000000000, t->tv_nsec = ns % 1000000000;
  return (int)ret(r);
}
EXPORT(int, gettimeofday)(struct timeval *restrict t, void *restrict zone) {
  int64_t ns;
  clock_answer(enter(), 'c', CLOCK_REALTIME, &ns);
  t->tv_sec = ns / 1000000000, t->tv_usec = ns % 1000000000 / 1000;
  return 0;
}
EXPORT(time_t, time)(time_t *t) {
  int64_t ns;
  clock_answer(enter(), 'c', CLOCK_REALTIME, &ns);
  if (t) *t = ns / 1000000000;
  return ns / 1000000000;
}

/* What is ready. */
static int epoll(uint32_t m, int fd, struct epoll_event *ev, int most, int timeout, const void *mask) {
  if (m != REPLAY) {
    if (m == RECORD) block();
    long r = S6(SYS_epoll_pwait, fd, ev, most, timeout, mask, 8);
    if (m == OFF) return (int)ret(r);
    int32_t n = (int32_t)r;
    int64_t size = n > 0 ? n * (int64_t)sizeof *ev : 0;
    if (back('e', &n, sizeof n, ev, size, ev, size) != REPLAY) return (int)ret(r);
  }
  uint64_t at;
  int32_t n;
  if (!told('e', &at, &n, sizeof n) || (n > 0 && (n > most || !more(&at, ev, n * sizeof *ev)))) return 0;
  /* The recorded sockets must be ready here too before the server hears so. Others that are ready wait their turn.
   * shortcut: for edge-triggered servers an event that comes too early is not kept, keep them when one needs it. */
  for (int i = 0; i < n; i++) {
    struct epoll_event now[64];
    int64_t since = 0;
    for (int found = 0; !found;) {
      long r = S6(SYS_epoll_pwait, fd, now, 64, 0, 0, 8);
      for (long k = 0; k < r; k++) found |= now[k].data.u64 == ev[i].data.u64 && (now[k].events & ev[i].events) == ev[i].events;
      if (!found && late(&since)) {
        stray('e');
        break;
      }
    }
  }
  jot(WAIT, 'e', at, fd, 0, 0);
  done(at);
  return (int)ret(n);
}
EXPORT(int, epoll_wait)(int fd, struct epoll_event *ev, int most, int timeout) { return epoll(enter(), fd, ev, most, timeout, 0); }
EXPORT(int, epoll_pwait)(int fd, struct epoll_event *ev, int most, int timeout, const sigset_t *mask) {
  return epoll(enter(), fd, ev, most, timeout, mask);
}
static int poll_(uint32_t m, struct pollfd *p, nfds_t n, int timeout) {
  if (m != REPLAY) {
    if (m == RECORD) block();
    long r = S3(SYS_poll, p, n, timeout);
    if (m == OFF) return (int)ret(r);
    int32_t x = (int32_t)r;
    if (back('p', &x, sizeof x, p, n * sizeof *p, p, n * sizeof *p) != REPLAY) return (int)ret(r);
  }
  uint64_t at;
  int32_t r;
  if (!told('p', &at, &r, sizeof r) || !more(&at, p, n * sizeof *p)) return 0;
  for (nfds_t i = 0; r > 0 && i < n; i++) {
    struct pollfd q = {p[i].fd, p[i].revents, 0};
    int64_t since = 0;
    while (p[i].revents && (S3(SYS_poll, &q, 1, 0) < 0 || (q.revents & p[i].revents) != p[i].revents))
      if (late(&since)) {
        stray('p');
        break;
      }
  }
  jot(WAIT, 'p', at, 0, 0, 0);
  done(at);
  return (int)ret(r);
}
EXPORT(int, poll)(struct pollfd *p, nfds_t n, int timeout) { return poll_(enter(), p, n, timeout); }
EXPORT(int, __poll_chk)(struct pollfd *p, nfds_t n, int timeout, size_t size) { return poll_(enter(), p, n, timeout); }
/* What these answer is not recorded, but a fork notes that the thread has waited: else the debugger would take a timer's write for
 * the last request's. The note stands after all that was read before the wait. */
static int only_wait(uint32_t m, long call, long a, long b, long c, long d, long e, long f) {
  if (m != OFF) block();
  long r = sys(call, a, b, c, d, e, f);
  if (m == OFF) return (int)ret(r);
  while ((m = mode()) == FREEZE) await_agent();
  __atomic_store_n(&self->parked, 0, __ATOMIC_RELEASE);
  if (m == REPLAY) jot(WAIT, 'o', self->pos + 1, 0, 0, 0);
  return (int)ret(r);
}
EXPORT(int, select)(int n, fd_set *r, fd_set *w, fd_set *x, struct timeval *t) {
  return only_wait(enter(), SYS_select, n, (long)r, (long)w, (long)x, (long)t, 0);
}
EXPORT(int, pselect)(int n, fd_set *r, fd_set *w, fd_set *x, const struct timespec *t, const sigset_t *mask) {
  uint32_t m = enter();
  struct timespec most = t ? *t : (struct timespec){0, 0}; /* the kernel writes what is left of it */
  long how[] = {(long)mask, 8};
  return only_wait(m, SYS_pselect6, n, (long)r, (long)w, (long)x, t ? (long)&most : 0, (long)how);
}
static int ppoll_(uint32_t m, struct pollfd *p, nfds_t n, const struct timespec *t, const sigset_t *mask) {
  struct timespec most = t ? *t : (struct timespec){0, 0};
  return only_wait(m, SYS_ppoll, (long)p, (long)n, t ? (long)&most : 0, (long)mask, 8, 0);
}
EXPORT(int, ppoll)(struct pollfd *p, nfds_t n, const struct timespec *t, const sigset_t *mask) { return ppoll_(enter(), p, n, t, mask); }
EXPORT(int, __ppoll_chk)(struct pollfd *p, nfds_t n, const struct timespec *t, const sigset_t *mask, size_t size) { return ppoll_(enter(), p, n, t, mask); }
EXPORT(int, epoll_pwait2)(int fd, struct epoll_event *ev, int most, const struct timespec *t, const sigset_t *mask) {
  return only_wait(enter(), SYS_epoll_pwait2, fd, (long)ev, most, (long)t, (long)mask, 8);
}

/* What is read. Of a socket only the length is written down, since its bytes are in the packets. Of anything else
 * (a file under /proc, the random device, a pipe) the bytes are kept too. */
static long read_some(int fd, char *to, size_t n, int flags) {
  long r = S6(SYS_recvfrom, fd, to, n, flags, 0, 0);
  return r == -ENOTSOCK ? S3(SYS_read, fd, to, n) : r;
}
static long read_(uint32_t m, int fd, char *to, size_t n, int flags) {
  if (m == OFF) return ret(read_some(fd, to, n, flags));
  if (m != REPLAY) {
    block();
    int64_t r = S6(SYS_recvfrom, fd, to, n, flags, 0, 0);
    int file = r == -ENOTSOCK;
    if (file) r = S3(SYS_read, fd, to, n);
    if (back(file ? 'f' : 'r', &r, sizeof r, to, file && r > 0 ? r : 0, to, r) != REPLAY) return ret(r);
    if (r > 0 && !file) { /* it began in the live server and took bytes in the fork */
      uint64_t at;
      int64_t was;
      if (!told('r', &at, &was, sizeof was)) return 0;
      if (was != r) stray('r');
      input(at, fd, to, r);
      done(at);
      return ret(r);
    }
  }
  uint64_t at;
  int64_t r;
  char next;
  if (!need(1)) return 0;
  at = self->pos;
  get(&at, &next, 1);
  if (!told(next == 'f' ? 'f' : 'r', &at, &r, sizeof r)) return 0;
  if (next == 'f') {
    uint64_t sum = 0, was = 0;
    struct stat what;
    int other = S2(SYS_fstat, fd, &what) == 0 && !S_ISREG(what.st_mode);
    long k = S3(SYS_read, fd, to, r > 0 ? r : 0); /* the file's position moves as it did */
    if (k == sizeof sum && r == sizeof sum) copy(&sum, to, sizeof sum);
    if (r > 0 && !more(&at, to, r)) return 0;
    if (sum && !(what.st_mode & S_IFMT)) { /* an eventfd gives all that was put in: what came too early goes back */
      copy(&was, to, sizeof was);
      if (other && sum > was && (sum -= was)) S3(SYS_write, fd, &sum, sizeof sum);
    }
    if (other) jot(WAIT, 'f', at, fd, 0, 0); /* word from another thread, perhaps */
    done(at);
    return ret(r);
  }
  int peek = flags & MSG_PEEK;
  for (int64_t have = 0, since = 0; r >= 0 && (have < r || r == 0);) {
    long k = S6(SYS_recvfrom, fd, to + (peek ? 0 : have), r ? r - (peek ? 0 : have) : 1, (flags & ~MSG_WAITALL) | MSG_DONTWAIT, 0, 0);
    if (k == 0 && r == 0) break;
    if (k > 0 && r > 0) {
      have = peek ? k : have + k;
      if (have >= r) break;
    } else if (k >= 0 || (k != -EAGAIN && k != -EINTR)) {
      stray('r');
      break;
    }
    if (k < 0 && late(&since)) {
      stray('r');
      break;
    }
  }
  input(at, fd, to, r);
  done(at);
  return ret(r);
}
EXPORT(ssize_t, read)(int fd, void *to, size_t n) { return read_(enter(), fd, to, n, 0); }
EXPORT(ssize_t, recv)(int fd, void *to, size_t n, int flags) { return read_(enter(), fd, to, n, flags); }
EXPORT(ssize_t, __read_chk)(int fd, void *to, size_t n, size_t size) { return read_(enter(), fd, to, n, 0); }
EXPORT(ssize_t, __recv_chk)(int fd, void *to, size_t n, size_t size, int flags) { return read_(enter(), fd, to, n, flags); }

/* What is written: how much the kernel took. */
static void write_out(int fd, const struct iovec *v, int n, int flags, int64_t r) {
  int64_t have = 0, before = 0, since = 0;
  for (int i = 0; i < n && have < r;) {
    if (have - before >= (int64_t)v[i].iov_len) {
      before += v[i++].iov_len;
      continue;
    }
    size_t want = v[i].iov_len - (have - before);
    if ((int64_t)want > r - have) want = r - have;
    const char *from = (const char *)v[i].iov_base + (have - before);
    long k = S6(SYS_sendto, fd, from, want, flags | MSG_NOSIGNAL | (have + (int64_t)want < r ? MSG_MORE : 0), 0, 0);
    if (k == -ENOTSOCK) k = S3(SYS_write, fd, from, want);
    if (k > 0) have += k;
    else if ((k != -EAGAIN && k != -EINTR) || late(&since)) {
      stray('w');
      break;
    }
  }
}
static long write_(uint32_t m, int fd, const struct iovec *v, int n, int flags) {
  struct msghdr h = {0};
  h.msg_iov = (void *)v;
  h.msg_iovlen = n;
  if (m == OFF || m == RECORD) {
    if (m == RECORD) block();
    int64_t r = S3(SYS_sendmsg, fd, &h, flags);
    if (r == -ENOTSOCK) r = S3(SYS_writev, fd, v, n);
    if (m == OFF) return ret(r);
    if (back('w', &r, sizeof r, 0, 0, 0, 0) != REPLAY) return ret(r);
    uint64_t at;
    int64_t was;
    if (!told('w', &at, &was, sizeof was)) return 0;
    if (was != r) stray('w');
    done(at);
    return ret(r);
  }
  uint64_t at;
  int64_t r;
  struct head next;
  struct stat what;
  /* A pipe wakes another thread, and that thread can have written its answer down before this one did. So the bytes go out before
   * the turn has come: nobody hears of them too early, because what is ready is an answer too. */
  int early = S2(SYS_fstat, fd, &what) == 0 && (S_ISFIFO(what.st_mode) || !(what.st_mode & S_IFMT));
  if (early) {
    if (!need(sizeof next + sizeof r)) return 0;
    at = self->pos;
    get(&at, &next, sizeof next);
    get(&at, &r, sizeof r);
    if (next.kind == 'w') write_out(fd, v, n, flags, r);
  }
  if (!told('w', &at, &r, sizeof r)) return 0;
  if (!early) write_out(fd, v, n, flags, r);
  done(at);
  return ret(r);
}
EXPORT(ssize_t, write)(int fd, const void *from, size_t n) {
  struct iovec v = {(void *)from, n};
  return write_(enter(), fd, &v, 1, 0);
}
EXPORT(ssize_t, writev)(int fd, const struct iovec *v, int n) { return write_(enter(), fd, v, n, 0); }
EXPORT(ssize_t, send)(int fd, const void *from, size_t n, int flags) {
  struct iovec v = {(void *)from, n};
  return write_(enter(), fd, &v, 1, flags);
}
EXPORT(ssize_t, sendmsg)(int fd, const struct msghdr *h, int flags) {
  uint32_t m = enter();
  if (m == OFF || h->msg_name || h->msg_controllen) return ret(S3(SYS_sendmsg, fd, h, flags));
  return write_(m, fd, h->msg_iov, (int)h->msg_iovlen, flags);
}

/* A new connection: its number, and who it is. */
static int accept_(uint32_t m, int fd, struct sockaddr *who, socklen_t *size, int flags) {
  struct { int32_t result; uint32_t size; char who[128]; } __attribute__((packed)) x = {0};
  long began = -1; /* a connection that a call from before the point got in the fork */
  if (m != REPLAY) {
    if (m == RECORD) block();
    x.size = sizeof x.who;
    long r = S4(SYS_accept4, fd, x.who, &x.size, flags);
    x.result = (int32_t)r;
    if (r < 0) x.size = 0;
    if (m != OFF && (m = back('a', &x, 8, x.who, x.size, 0, 0)) == REPLAY) began = r;
  }
  if (m == REPLAY) {
    uint64_t at;
    if (!told('a', &at, &x, 8) || x.size > sizeof x.who || !more(&at, x.who, x.size)) return 0;
    if (began >= 0 && began != x.result) stray('a');
    for (int64_t since = 0; x.result >= 0 && began < 0;) {
      struct pollfd p = {fd, POLLIN, 0};
      long r = S3(SYS_poll, &p, 1, 0) > 0 ? S4(SYS_accept4, fd, 0, 0, flags) : -EAGAIN;
      if (r == x.result) break;
      if (r >= 0 || late(&since)) {
        stray('a');
        break;
      }
    }
    if (x.result >= 0) jot(INPUT, 'a', at, fd, x.who, 0);
    done(at);
  }
  if (x.result >= 0 && who && size) {
    copy(who, x.who, x.size < *size ? x.size : *size);
    *size = x.size;
  }
  return (int)ret(x.result);
}
EXPORT(int, accept)(int fd, struct sockaddr *who, socklen_t *size) { return accept_(enter(), fd, who, size, 0); }
EXPORT(int, accept4)(int fd, struct sockaddr *who, socklen_t *size, int flags) { return accept_(enter(), fd, who, size, flags); }

/* Answers that are only bytes: random numbers, and what the server has used so far. */
static long bytes_(uint32_t m, long call, long a, long b, long c, char kind, void *to, uint64_t n) {
  int64_t r;
  uint64_t at;
  if (m == REPLAY && told(kind, &at, &r, sizeof r) && (r < 0 || more(&at, to, n))) {
    done(at);
    return ret(r);
  }
  r = S3(call, a, b, c);
  if (m == RECORD) note(kind, &r, sizeof r, to, r < 0 ? 0 : n);
  return ret(r);
}
EXPORT(ssize_t, getrandom)(void *to, size_t n, unsigned flags) {
  uint32_t m = enter();
  if (n > 256) n = 256; /* what the kernel gives at once without being cut short */
  return bytes_(m, SYS_getrandom, (long)to, n, flags, 'x', to, n);
}
EXPORT(int, getentropy)(void *to, size_t n) {
  uint32_t m = enter();
  if (n > 256) return (int)ret(-EIO);
  return bytes_(m, SYS_getrandom, (long)to, n, 0, 'x', to, n) < 0 ? -1 : 0;
}
EXPORT(int, getrusage)(__rusage_who_t who, struct rusage *to) { return (int)bytes_(enter(), SYS_getrusage, who, (long)to, 0, 'u', to, sizeof *to); }

/* Sleeping: a fork need not wait. */
static int sleep_(uint32_t m, clockid_t c, int flags, const struct timespec *t, struct timespec *left) {
  int32_t r;
  uint64_t at;
  if (m != REPLAY) {
    if (m == RECORD) block();
    r = (int32_t)S4(SYS_clock_nanosleep, c, flags, t, left);
    if (m == OFF) return r;
    if (back('s', &r, sizeof r, 0, 0, 0, 0) != REPLAY) return r;
  }
  if (!told('s', &at, &r, sizeof r)) return 0;
  jot(WAIT, 's', at, 0, 0, 0);
  done(at);
  return r;
}
EXPORT(int, nanosleep)(const struct timespec *t, struct timespec *left) { return (int)ret(sleep_(enter(), CLOCK_REALTIME, 0, t, left)); }
EXPORT(int, clock_nanosleep)(clockid_t c, int flags, const struct timespec *t, struct timespec *left) { return -sleep_(enter(), c, flags, t, left); }
EXPORT(int, usleep)(useconds_t us) {
  struct timespec t = {us / 1000000, us % 1000000 * 1000};
  return (int)ret(sleep_(enter(), CLOCK_REALTIME, 0, &t, 0));
}

/* A server that dies. The shim's handler comes first: the thread stands still where it failed until the recorder has taken
 * a point of it. Then the signal goes where it would have gone, to the server's own handler or to the end. A fork
 * stops at the same place. The server may set its handlers as ever; the shim keeps them until then. */
static const int fatal[] = {SIGSEGV, SIGBUS, SIGFPE, SIGILL, SIGABRT};
enum { FATAL = sizeof fatal / sizeof *fatal };
static struct sigaction theirs[FATAL];
static uint32_t over; /* the shim is out of the way */
static int (*real_action)(int, const struct sigaction *, struct sigaction *);
static __sighandler_t (*real_signal)(int, __sighandler_t);

static struct sigaction *kept(int sig) {
  if (!all || !*mine || over) return 0;
  for (int i = 0; i < FATAL; i++)
    if (fatal[i] == sig) return &theirs[i];
  return 0;
}
static void dying(int sig, siginfo_t *why, void *context) {
  if (self && *mine && mode() != OFF) {
    uint32_t nobody = 0;
    /* In a call into the shim the server's stack ends where it was called. */
    if (!*(uint64_t *)(own_stack - 8)) self->frame = (uint64_t)((ucontext_t *)context)->uc_mcontext.gregs[REG_RSP] - 128;
    self->size = 0;
    __atomic_store_n(&self->parked, 1, __ATOMIC_RELEASE);
    __atomic_compare_exchange_n(&all->died, &nobody, (uint32_t)sig, 0, __ATOMIC_SEQ_CST, __ATOMIC_SEQ_CST);
    while (!__atomic_load_n(&all->let_go, __ATOMIC_ACQUIRE) && mode() != OFF) await_agent();
  }
  over = 1;
  for (int i = 0; i < FATAL; i++) real_action(fatal[i], &theirs[i], 0);
  if (why->si_code <= 0) S3(SYS_tgkill, S0(SYS_getpid), S0(SYS_gettid), sig); /* it was sent, not caused: it will not come again */
}
static void find_action(void) {
  real_signal = (__sighandler_t (*)(int, __sighandler_t))dlsym((void *)-1L, "signal");
  real_action = (int (*)(int, const struct sigaction *, struct sigaction *))dlsym((void *)-1L, "sigaction");
}
static void watch_death(void) {
  struct sigaction ours = {.sa_sigaction = dying, .sa_flags = SA_SIGINFO | SA_ONSTACK};
  find_action();
  for (int i = 0; i < FATAL; i++) real_action(fatal[i], &ours, &theirs[i]);
}
EXPORT(int, sigaction)(int sig, const struct sigaction *to, struct sigaction *was) {
  struct sigaction *t = kept(sig);
  if (!real_action) find_action();
  if (!t) return real_action(sig, to, was);
  struct sigaction before = *t;
  if (to) *t = *to;
  if (was) *was = before;
  return 0;
}
EXPORT(__sighandler_t, signal)(int sig, __sighandler_t to) {
  struct sigaction *t = kept(sig);
  if (!real_signal) find_action();
  if (!t) return real_signal(sig, to);
  __sighandler_t before = t->sa_handler;
  *t = (struct sigaction){.sa_handler = to, .sa_flags = SA_RESTART};
  return before;
}

/* Mutexes: who had one when. */
static int (*real_lock)(pthread_mutex_t *), (*real_try)(pthread_mutex_t *);
static void find_mutex(void) {
  real_try = (int (*)(pthread_mutex_t *))dlsym((void *)-1L, "pthread_mutex_trylock"); /* RTLD_NEXT */
  __atomic_store_n(&real_lock, (int (*)(pthread_mutex_t *))dlsym((void *)-1L, "pthread_mutex_lock"), __ATOMIC_RELEASE);
}
EXPORT(int, pthread_mutex_lock)(pthread_mutex_t *mutex) {
  uint32_t m = enter();
  int32_t r;
  uint64_t at;
  if (!__atomic_load_n(&real_lock, __ATOMIC_ACQUIRE)) find_mutex();
  if (m == RECORD) {
    if ((r = real_try(mutex)) != EBUSY) {
      note('l', &r, sizeof r, 0, 0);
      return r;
    }
    block();
    r = real_lock(mutex);
    if ((m = back('l', &r, sizeof r, 0, 0, 0, 0)) != REPLAY) return r;
    pthread_mutex_unlock(mutex); /* got in a fork, perhaps before its turn */
  }
  int turn = m == REPLAY && told('l', &at, &r, sizeof r);
  r = real_lock(mutex);
  if (turn) done(at);
  return r;
}
EXPORT(int, pthread_mutex_trylock)(pthread_mutex_t *mutex) {
  uint32_t m = enter();
  int32_t r;
  uint64_t at;
  if (!__atomic_load_n(&real_lock, __ATOMIC_ACQUIRE)) find_mutex();
  if (m == REPLAY && told('y', &at, &r, sizeof r)) {
    if (!r) real_lock(mutex);
    done(at);
    return r;
  }
  r = real_try(mutex);
  if (m == RECORD) note('y', &r, sizeof r, 0, 0);
  return r;
}

/* Condition variables. The C library waits for them inside itself, where the shim cannot see how a wait ends, so the
 * shim has its own: a number that every signal raises. A signal is an answer too, for its place in the order.
 * shortcut: a thread that waits here cannot be cancelled with pthread_cancel; let the wait be cut short when one must. */
struct cond { uint32_t signals; clockid_t clock; };

static int wait_(uint32_t m, pthread_cond_t *cond, pthread_mutex_t *mutex, clockid_t clock, const struct timespec *until) {
  struct cond *c = (void *)cond;
  uint32_t seen = __atomic_load_n(&c->signals, __ATOMIC_SEQ_CST);
  int32_t r = 0;
  uint64_t at;
  pthread_mutex_unlock(mutex);
  if (m != REPLAY) {
    if (m == RECORD) block();
    int how = FUTEX_WAIT_BITSET | (clock == CLOCK_REALTIME ? FUTEX_CLOCK_REALTIME : 0);
    if (S6(SYS_futex, c, how, seen, until, 0, FUTEX_BITSET_MATCH_ANY) == -ETIMEDOUT) r = ETIMEDOUT;
    if (m != OFF) m = back('t', &r, sizeof r, 0, 0, 0, 0);
  }
  if (m == REPLAY && told('t', &at, &r, sizeof r)) {
    jot(WAIT, 't', at, 0, 0, 0);
    done(at);
  }
  shim_pthread_mutex_lock(mutex);
  return r;
}
static int wake_(uint32_t m, pthread_cond_t *cond, int most) {
  struct cond *c = (void *)cond;
  uint64_t at;
  if (m == RECORD) note('n', 0, 0, 0, 0);
  if (m == REPLAY && told('n', &at, 0, 0)) done(at);
  __atomic_fetch_add(&c->signals, 1, __ATOMIC_SEQ_CST);
  S3(SYS_futex, c, FUTEX_WAKE, most);
  return 0;
}
EXPORT(int, pthread_cond_init)(pthread_cond_t *cond, const pthread_condattr_t *how) {
  struct cond c = {0, CLOCK_REALTIME};
  if (how) pthread_condattr_getclock(how, &c.clock);
  *(struct cond *)cond = c;
  return 0;
}
EXPORT(int, pthread_cond_destroy)(pthread_cond_t *cond) { return 0; }
EXPORT(int, pthread_cond_signal)(pthread_cond_t *cond) { return wake_(enter(), cond, 1); }
EXPORT(int, pthread_cond_broadcast)(pthread_cond_t *cond) { return wake_(enter(), cond, 0x7fffffff); }
EXPORT(int, pthread_cond_wait)(pthread_cond_t *cond, pthread_mutex_t *mutex) { return wait_(enter(), cond, mutex, 0, 0); }
EXPORT(int, pthread_cond_timedwait)(pthread_cond_t *cond, pthread_mutex_t *mutex, const struct timespec *until) {
  return wait_(enter(), cond, mutex, ((struct cond *)cond)->clock, until);
}
EXPORT(int, pthread_cond_clockwait)(pthread_cond_t *cond, pthread_mutex_t *mutex, clockid_t clock, const struct timespec *until) {
  return wait_(enter(), cond, mutex, clock, until);
}
