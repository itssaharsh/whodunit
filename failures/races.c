// Two threads race for a variable without a lock. Nothing that whodunit writes down says who comes first.
#include <pthread.h>
#include <time.h>

volatile long winner, rounds[3];

static void *run(void *me) {
  for (;;) {
    for (int i = 0; i < 200000; i++) {
      winner = (long)me;
      rounds[(long)me]++;
    }
    nanosleep(&(struct timespec){0, 1000000}, 0);
  }
}

int main(void) {
  pthread_t t;
  pthread_create(&t, 0, run, (void *)1);
  run((void *)2);
}
