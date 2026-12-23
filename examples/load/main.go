// Heavy traffic for Redis: load SEED SECONDS RATE [CONNECTIONS]. Each connection asks, waits for the answer and asks again;
// now and then one is closed and opened anew. Prints how many requests it made and how long the answers took.
package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

func request(rnd *rand.Rand, n int) string {
	k := rnd.Intn(20000)
	var words []string
	switch r := rnd.Float64(); {
	case r < .3:
		words = []string{"SET", fmt.Sprint("s", k), strings.Repeat("v", 50+rnd.Intn(850))}
	case r < .5:
		words = []string{"INCR", fmt.Sprint("c", k%500)}
	case r < .65:
		words = []string{"RPUSH", fmt.Sprint("l", k%300), fmt.Sprint(n)}
	case r < .8:
		words = []string{"LPOP", fmt.Sprint("l", k%300)}
	case r < .85:
		words = []string{"SPOP", fmt.Sprint("set", k%50)}
	case r < .9:
		words = []string{"SADD", fmt.Sprint("set", k%50), fmt.Sprint(n)}
	default:
		words = []string{"GET", fmt.Sprint("s", k)}
	}
	s := fmt.Sprintf("*%d\r\n", len(words))
	for _, w := range words {
		s += fmt.Sprintf("$%d\r\n%s\r\n", len(w), w)
	}
	return s
}

// answer reads one whole answer that is a line or a string.
func answer(r *bufio.Reader) error {
	line, err := r.ReadString('\n')
	if err != nil {
		return err
	}
	if n, _ := strconv.Atoi(strings.TrimSpace(line[1:])); line[0] == '$' && n >= 0 {
		_, err = io.CopyN(io.Discard, r, int64(n)+2)
	}
	return err
}

func main() {
	var a [4]int
	a[3] = 50
	for i, s := range os.Args[1:] {
		a[i], _ = strconv.Atoi(s)
	}
	seed, seconds, rate, conns := a[0], a[1], a[2], a[3]
	if rate <= 0 || conns <= 0 {
		log.Fatal("usage: load SEED SECONDS RATE [CONNECTIONS]")
	}
	host := os.Getenv("HOST")
	if host == "" {
		host = "10.9.0.2"
	}
	var all []time.Duration
	var mu sync.Mutex
	var wait sync.WaitGroup
	began := time.Now()
	for i := range conns {
		wait.Add(1)
		go func() {
			defer wait.Done()
			rnd := rand.New(rand.NewSource(int64(seed*1000 + i)))
			var took []time.Duration
			var c net.Conn
			var r *bufio.Reader
			for n := 0; time.Since(began) < time.Duration(seconds)*time.Second; n++ {
				if c == nil || rnd.Float64() < .001 {
					if c != nil {
						c.Close()
					}
					var err error
					if c, err = net.DialTimeout("tcp", host+":6379", 5*time.Second); err != nil {
						log.Fatal(err)
					}
					r = bufio.NewReader(c)
				}
				asked := time.Now()
				c.SetDeadline(asked.Add(10 * time.Second))
				if _, err := io.WriteString(c, request(rnd, n)); err != nil {
					log.Fatal(err)
				}
				if err := answer(r); err != nil {
					log.Fatal(err)
				}
				took = append(took, time.Since(asked))
				time.Sleep(time.Until(began.Add(time.Duration(n+1) * time.Second * time.Duration(conns) / time.Duration(rate))))
			}
			c.Close()
			mu.Lock()
			all = append(all, took...)
			mu.Unlock()
		}()
	}
	wait.Wait()
	slices.Sort(all)
	at := func(p float64) time.Duration { return all[int(float64(len(all)-1)*p)].Round(10 * time.Microsecond) }
	fmt.Printf("%d requests, %d a second; answers took %v (median), %v (99%%), %v at worst\n", len(all), len(all)/seconds, at(.5), at(.99), at(1))
}
