/* A small line server with one planted bug: rename_session copies without a bound.
 * Build it with: gcc -g -O1 -fno-stack-protector -D_FORTIFY_SOURCE=0 -o victim victim.c */
#include <netinet/in.h>
#include <netinet/tcp.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/epoll.h>
#include <sys/socket.h>
#include <unistd.h>

struct session { char name[32]; int quota; int hits; };
struct conn { int fd, n; char buf[4096]; };

struct session sessions[64];
static char store[65536][64];

static unsigned hash(const char *k) {
  unsigned h = 5381;
  while (*k) h = h * 33 + (unsigned char)*k++;
  return h % 65536;
}

static void rename_session(int id, const char *name) {
  strcpy(sessions[id].name, name);
}

static int handle(char *line, char *out) {
  char a[256] = "", b[1024] = "";
  int id;
  switch (line[0]) {
  case 'S':
    sscanf(line + 2, "%255s %1023s", a, b);
    snprintf(store[hash(a)], sizeof store[0], "%s", b);
    return sprintf(out, "+OK\n");
  case 'G':
    sscanf(line + 2, "%255s", a);
    return sprintf(out, "=%s\n", store[hash(a)]);
  case 'N':
    sscanf(line + 2, "%d %1023s", &id, b);
    rename_session(id & 63, b);
    return sprintf(out, "+OK\n");
  case 'H':
    return sprintf(out, "+%d\n", ++sessions[atoi(line + 2) & 63].hits);
  case 'Q':
    return sprintf(out, "=%d\n", sessions[atoi(line + 2) & 63].quota);
  }
  return sprintf(out, "-ERR\n");
}

/* serve reads what has come and answers each whole line; 0 when the connection is over. It stays a function of its own, because
 * whodunit can tell a request's work from the loop's only if they are not one function. */
__attribute__((noinline)) static int serve(struct conn *c) {
  char out[2048], *line = c->buf, *end;
  int r = read(c->fd, c->buf + c->n, sizeof c->buf - 1 - c->n);
  if (r <= 0) return 0;
  c->n += r;
  c->buf[c->n] = 0;
  for (; (end = strchr(line, '\n')); line = end + 1) {
    *end = 0;
    int n = handle(line, out);
    if (write(c->fd, out, n) != n) return 0;
  }
  c->n -= line - c->buf;
  memmove(c->buf, line, c->n);
  return 1;
}

int main(void) {
  int l = socket(AF_INET, SOCK_STREAM, 0), e = epoll_create1(0), one = 1;
  struct sockaddr_in at = {.sin_family = AF_INET, .sin_port = htons(7777)};
  struct epoll_event ev = {.events = EPOLLIN, .data.ptr = 0}, got[64];
  for (int i = 0; i < 64; i++) sessions[i].quota = 100;
  setsockopt(l, SOL_SOCKET, SO_REUSEADDR, &one, sizeof one);
  if (bind(l, (void *)&at, sizeof at) < 0 || listen(l, 64) < 0) {
    perror("victim");
    return 1;
  }
  epoll_ctl(e, EPOLL_CTL_ADD, l, &ev);
  for (;;) {
    int n = epoll_wait(e, got, 64, -1);
    for (int i = 0; i < n; i++) {
      struct conn *c = got[i].data.ptr;
      if (!c) {
        int fd = accept(l, 0, 0);
        if (fd < 0 || !(c = calloc(1, sizeof *c))) continue;
        setsockopt(fd, IPPROTO_TCP, TCP_NODELAY, &one, sizeof one);
        c->fd = fd;
        ev.data.ptr = c;
        epoll_ctl(e, EPOLL_CTL_ADD, fd, &ev);
      } else if (!serve(c)) {
        close(c->fd);
        free(c);
      }
    }
  }
}
