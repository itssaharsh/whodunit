#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>
#include <sys/epoll.h>
#include <sys/socket.h>
#include <netinet/in.h>
#include <netinet/tcp.h>
#include <fcntl.h>
/* A small line server with one planted bug: rename_session copies without a bound. */
struct session { char name[32]; int quota; int hits; };
struct session sessions[64];
static char store[65536][64];
static unsigned hash(const char *k) { unsigned h = 5381; while (*k) h = h * 33 + (unsigned char)*k++; return h % 65536; }
static void rename_session(int id, const char *name) { strcpy(sessions[id].name, name); }
static void store_value(const char *k, const char *v) { snprintf(store[hash(k)], 64, "%s", v); }
static int handle(char *line, char *out) {
  char a[256] = "", b[1024] = ""; int id;
  switch (line[0]) {
  case 'S': sscanf(line + 2, "%255s %1023s", a, b); store_value(a, b); return sprintf(out, "+OK\n");
  case 'G': sscanf(line + 2, "%255s", a); return sprintf(out, "=%s\n", store[hash(a)]);
  case 'N': sscanf(line + 2, "%d %1023s", &id, b); id &= 63; rename_session(id, b); return sprintf(out, "+OK\n");
  case 'H': id = atoi(line + 2) & 63; sessions[id].hits++; return sprintf(out, "+%d\n", sessions[id].hits);
  case 'Q': id = atoi(line + 2) & 63; return sprintf(out, "=%d\n", sessions[id].quota);
  }
  return sprintf(out, "-ERR\n");
}
struct conn { int fd, n; char buf[4096]; };
int main(void) {
  for (int i = 0; i < 64; i++) sessions[i].quota = 100;
  int l = socket(AF_INET, SOCK_STREAM, 0), one = 1; setsockopt(l, SOL_SOCKET, SO_REUSEADDR, &one, sizeof one);
  struct sockaddr_in a = { .sin_family = AF_INET, .sin_port = htons(7777) }; if (bind(l, (void *)&a, sizeof a)) { perror("bind"); return 1; } listen(l, 64);
  int e = epoll_create1(0); struct epoll_event ev = { .events = EPOLLIN, .data.ptr = 0 }, evs[64]; epoll_ctl(e, EPOLL_CTL_ADD, l, &ev);
  for (;;) { int n = epoll_wait(e, evs, 64, -1);
    for (int i = 0; i < n; i++) { struct conn *c = evs[i].data.ptr;
      if (!c) { int fd = accept(l, 0, 0); if (fd < 0) continue; setsockopt(fd, IPPROTO_TCP, TCP_NODELAY, &one, sizeof one); c = calloc(1, sizeof *c); c->fd = fd; ev.events = EPOLLIN; ev.data.ptr = c; epoll_ctl(e, EPOLL_CTL_ADD, fd, &ev); continue; }
      int r = read(c->fd, c->buf + c->n, sizeof c->buf - 1 - c->n); if (r <= 0) { close(c->fd); free(c); continue; }
      c->n += r; c->buf[c->n] = 0; char *p = c->buf, *nl, out[2048];
      while ((nl = strchr(p, '\n'))) { *nl = 0; int m = handle(p, out); if (write(c->fd, out, m) < 0) {} p = nl + 1; }
      c->n -= p - c->buf; memmove(c->buf, p, c->n); } } }
