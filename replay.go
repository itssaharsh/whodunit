package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"slices"
	"time"
)

// patience is how long a replay waits for the fork to say what the real server had said by then.
const patience = 400 * time.Millisecond

// lost is how often a fork may keep silent before the replay gives up on it.
const lost = 3

// A side is what the replay knows of one connection: what the fork has said on it, and what the recording says.
type side struct {
	said    bool
	sent    uint32 // just after the last byte the fork has said
	first   uint32 // the fork's first number for this connection, once it has said one in the replay
	opened  int    // connections the fork has opened under this name in the replay
	delta   uint32 // the fork's numbers minus the recording's
	echo    uint32 // the fork's last timestamp
	coming  []uint32
	streams []*stream // what the recording says, one for each connection under this name
	passed  int       // connections the recording has opened so far
	need    uint32
	waiting bool
	early   bool // the fork has opened a connection that the recording opens only after the window
}

// A stream is what the real server said on one connection in the window, to hold the fork's words against.
type stream struct {
	base uint32
	has  bool
	data []byte
}

func (s *stream) put(seq uint32, body []byte) {
	if len(body) == 0 {
		return
	}
	if !s.has {
		s.base, s.has = seq, true
	}
	at := int(int32(seq - s.base))
	if at < 0 || at > len(s.data)+1<<20 {
		return
	}
	if need := at + len(body); need > len(s.data) {
		s.data = append(s.data, make([]byte, need-len(s.data))...)
	}
	copy(s.data[at:], body)
}

// compare counts the bytes that are the same and those that are not; bytes outside the recording are neither.
func (s *stream) compare(seq uint32, body []byte) (same, other int) {
	for i, b := range body {
		at := int(int32(seq + uint32(i) - s.base))
		if !s.has || at < 0 || at >= len(s.data) {
			continue
		}
		if s.data[at] == b {
			same++
		} else {
			other++
		}
	}
	return
}

// An outcome is how a replay went.
type outcome struct {
	Packets int           // packets given to the fork
	Opened  int           // connections it opened anew
	Forced  int           // packets given although the fork had not yet said what the real server had
	Same    int           // bytes of its replies that match the recording
	Other   int           // and that do not
	Missing int           // bytes the real server said and the fork did not
	Took    time.Duration //
	Ended   uint64        // the last packet the fork was given
	left    copied        // how the fork stands then
}

// add takes in the replay of the next step.
func (o *outcome) add(next outcome) {
	o.Packets, o.Opened, o.Forced = o.Packets+next.Packets, o.Opened+next.Opened, o.Forced+next.Forced
	o.Same, o.Other, o.Missing, o.Took = o.Same+next.Same, o.Other+next.Other, o.Missing+next.Missing, o.Took+next.Took
}

func (o outcome) faithful() bool { return o.Forced == 0 && o.Other == 0 && o.Missing == 0 }

func (o outcome) String() string {
	return fmt.Sprintf("%d packets, %d new connections, %d forced, replies %d of %d bytes the same, %.1f s",
		o.Packets, o.Opened, o.Forced, o.Same, o.Same+o.Other+o.Missing, o.Took.Seconds())
}

type player struct {
	c     *net.UDPConn
	token []byte
	in    chan message
	sides map[conn]*side
	out   outcome
	given [][]byte // from the first packet of the window on, to give again
	start uint64
	heard uint64    // the last packet of the fork's server that is here; the ones after it are taken in order only
	asked time.Time // when the missing ones were asked for
	gave  time.Time // when packets were given again
	exact bool      // the fork's server gets its answers from the recording
	free  bool      // it was not given all that the real one was, so its replies can be others
	open  bool      // the fork's gate
	at    standing  // of the fork's server
}

func (p *player) side(c conn) *side {
	s := p.sides[c]
	if s == nil {
		s = &side{streams: []*stream{{}}}
		p.sides[c] = s
	}
	return s
}

// opening is how long a fork may take to read the answers of a window before its gate opens: some seconds for a whole chapter.
const opening = time.Minute

// play gives a fork of a window's first point the packets that came after it, up to the window's end, in the order of
// the recording. An incoming packet waits until the fork has said everything the real server had said when
// it was given that packet, so the fork and the real server see the same order of events.
func play(f *fork, token []byte, w *window, speed float64) (outcome, error) {
	from, to := w.from, w.to
	c, err := dial(f.address)
	if err != nil {
		return outcome{}, err
	}
	defer c.Close()
	c.SetReadBuffer(16 << 20)
	hello, err := ask(c, token, message{kind: 'Q'}, 'R', 10*time.Second)
	if err != nil {
		return outcome{}, err
	}
	said := from.e
	if from.copied != nil {
		said = from.copied.e
	}
	if hello.c != 1 {
		return outcome{}, fmt.Errorf("%s is not a copy: nothing is replayed into a live machine", f.id)
	}
	if hello.a != from.n || hello.b != said {
		return outcome{}, fmt.Errorf("the copy is at %d in, %d out; the recording has its snapshot at %d, %d", hello.a, hello.b, from.n, said)
	}
	if to.Astray != "" {
		return outcome{}, errors.New("this window cannot be replayed: " + to.Astray)
	}
	p := &player{c: c, token: token, in: make(chan message, 1<<16), sides: map[conn]*side{}, start: from.n, heard: said}
	for c, s := range w.sides {
		s.streams = []*stream{{}}
		p.sides[c] = &s
	}
	var ins, outs []entry
	for _, x := range w.log {
		switch x.kind {
		case 'I':
			ins = append(ins, x)
		case 'E':
			outs = append(outs, x)
			p.expect(x)
		}
	}
	// With the server's own answers at hand the clock on the wall does not matter: it goes as fast as it can.
	exact := len(to.At) > 0
	p.exact, p.free = exact, w.free
	if exact {
		if err := f.feed(w); err != nil {
			return p.out, err
		}
	}
	c.SetReadDeadline(time.Time{})
	go func() {
		defer close(p.in)
		buf := make([]byte, 65536)
		for {
			n, err := c.Read(buf)
			if err != nil {
				return
			}
			if m, ok := decode(buf[:n], token); ok {
				m.body = append([]byte(nil), m.body...)
				p.in <- m
			}
		}
	}()
	began := time.Now()
	for !p.open {
		if time.Since(began) > opening {
			return p.out, errors.New("the copy's gate does not open")
		}
		if _, err := c.Write(message{kind: 'G', c: uint64(from.resumed)}.encode(token)); err != nil {
			return p.out, err
		}
		p.listen(time.Now().Add(50*time.Millisecond), func() bool { return p.open })
	}
	for _, x := range ins {
		for len(outs) > 0 && outs[0].n < x.n {
			p.pass(outs[0])
			outs = outs[1:]
		}
		if !exact {
			p.listen(began.Add(time.Duration(float64(x.time-from.resumed)/speed)), nil)
		}
		if p.settle(); p.out.Forced > lost || p.at.Astray != "" {
			c.Write(message{kind: 'Q'}.encode(token))
			p.listen(time.Now().Add(100*time.Millisecond), nil)
			return p.out, fmt.Errorf("the copy left the recording near packet %d, %d packets into the window; %s; at %v of %v", x.n, p.out.Packets, p.at.Astray, p.at.At, to.At)
		}
		body := x.body
		if s, ok := parse(body, false); ok {
			side := p.side(s.conn)
			delta := side.delta
			if p.free && side.said && s.flags&syn == 0 { // replies longer or shorter than the recorded ones: all that came is acknowledged
				delta = side.sent - s.ack
			}
			body = retarget(body, s.head, delta, side.echo)
		}
		p.given = append(p.given, body)
		p.out.Packets++
		if _, err := c.Write(message{kind: 'D', a: x.n, body: body}.encode(token)); err != nil {
			return p.out, err
		}
	}
	for _, x := range outs {
		p.pass(x)
	}
	p.settle()
	if exact {
		// The fork stops by itself where the answers end, or where it dies, which is where the real server stood at the next point.
		there := func() bool { return slices.Equal(p.at.At, to.At) && p.at.Died == to.Died }
		for end := time.Now().Add(5 * time.Second); !there() && p.at.Astray == "" && time.Now().Before(end); {
			c.Write(message{kind: 'Q'}.encode(token))
			p.listen(time.Now().Add(5*time.Millisecond), there)
		}
		if !there() {
			return p.out, fmt.Errorf("the copy's server left the recording: its threads stand at %v, the real ones at %v %s (died of signal %d, the real one of %d)", p.at.At, to.At, p.at.Astray, p.at.Died, to.Died)
		}
	} else {
		p.listen(began.Add(time.Duration(float64(to.at-from.resumed)/speed)), nil)
	}
	// Shut the gate again: the fork now stands where the next point stands.
	for try := 0; try < 20 && p.out.Ended != to.n; try++ {
		c.Write(message{kind: 'H'}.encode(token))
		p.listen(time.Now().Add(50*time.Millisecond), func() bool { return p.out.Ended == to.n })
		if p.out.Ended != to.n {
			c.Write(message{kind: 'G'}.encode(token))
			p.listen(time.Now().Add(50*time.Millisecond), nil)
		}
	}
	for end := time.Now().Add(time.Second); p.heard < p.out.left.e && time.Now().Before(end); { // its last words
		p.missing(p.out.left.e)
		p.listen(time.Now().Add(5*time.Millisecond), func() bool { return p.heard >= p.out.left.e })
	}
	p.out.Took, p.out.left.sides = time.Since(began), map[conn]side{}
	for c, s := range p.sides {
		p.out.left.sides[c] = side{said: s.said, sent: s.sent, first: s.first, delta: s.delta, echo: s.echo, early: s.early}
	}
	for _, s := range p.sides {
		for _, t := range s.streams {
			p.out.Missing += len(t.data)
		}
	}
	p.out.Missing -= p.out.Same + p.out.Other
	if p.out.Ended != to.n {
		return p.out, fmt.Errorf("the copy took %d packets of %d", p.out.Ended, to.n)
	}
	return p.out, nil
}

// feed puts the answers the server had in a window into the fork, where the agent finds them.
func (f *fork) feed(w *window) error {
	var b bytes.Buffer
	for _, x := range w.log {
		if x.kind != 'X' {
			continue
		}
		var low uint64
		if x.n < uint64(len(w.from.At)) {
			low = w.from.At[x.n]
		}
		first, last := max(x.e, low), min(x.e+uint64(len(x.body)), w.to.At[x.n])
		if first < last {
			if err := (entry{'X', 0, x.n, first, x.body[first-x.e : last-x.e]}).write(&b); err != nil {
				return err
			}
		}
	}
	return put(f.id, feedFile, "600", &b)
}

// expect learns what the real server said in the window.
func (p *player) expect(x entry) {
	s, ok := parse(x.body, true)
	if !ok || s.flags&rst != 0 {
		return
	}
	d := p.side(s.conn)
	if s.flags&syn != 0 {
		if d.early {
			d.delta, d.early = d.first-s.seq, false
		}
		if n := len(d.coming); n == 0 && d.first != 0 && d.first == s.seq+d.delta {
			return // the fork has opened it before the window
		} else if n == 0 || d.coming[n-1] != s.seq {
			d.coming = append(d.coming, s.seq)
			d.streams = append(d.streams, &stream{})
		}
		return
	}
	at := s.head + int(x.body[s.head+12]>>4)*4
	seq, body := s.seq, x.body[at:at+s.payload]
	if len(d.streams) == 1 && d.said {
		seq, body = unsaid(d.sent-d.delta, seq, body) // said before the window and only said again in it
	}
	d.streams[len(d.streams)-1].put(seq, body)
}

// unsaid leaves out of a packet's bytes those before a number: they were said already.
func unsaid(sent, seq uint32, body []byte) (uint32, []byte) {
	if before(seq, sent) {
		skip := min(int(sent-seq), len(body))
		return seq + uint32(skip), body[skip:]
	}
	return seq, body
}

// pass moves over one thing the real server said: from here on the fork must have said it too. A free fork must only have opened
// the connections.
func (p *player) pass(x entry) {
	s, ok := parse(x.body, true)
	if !ok || s.flags&rst != 0 || p.free && s.flags&syn == 0 {
		return
	}
	d := p.side(s.conn)
	if s.flags&syn != 0 {
		if d.passed < len(d.coming) && d.coming[d.passed] == s.seq {
			d.passed++
			d.need, d.waiting = s.end(), true
		}
		return
	}
	if !d.waiting || before(d.need, s.end()) {
		d.need, d.waiting = s.end(), true
	}
}

func (d *side) settled() bool {
	if !d.waiting || d.opened > d.passed {
		return true
	}
	return d.opened == d.passed && d.said && !before(d.sent, d.need+d.delta)
}

func (p *player) allSettled() bool {
	for _, d := range p.sides {
		if !d.settled() {
			return false
		}
		d.waiting = false
	}
	return true
}

func (p *player) settle() {
	if p.allSettled() {
		return
	}
	ok := p.listen(time.Now().Add(patience), p.allSettled)
	// Something may be lost on the way: the answer to Q tells. And a fork that has its answers may wait a while for its
	// clock to end a wait that began in the real server.
	for i := 0; !ok && (i < 1 || p.exact && i < 10) && p.at.Astray == ""; i++ {
		p.c.Write(message{kind: 'Q'}.encode(p.token))
		ok = p.listen(time.Now().Add(patience), p.allSettled)
	}
	if !ok {
		p.out.Forced++
		for _, d := range p.sides {
			d.waiting = false
		}
	}
}

// listen takes in what the fork says until a time, or until enough says so.
func (p *player) listen(until time.Time, enough func() bool) bool {
	for {
		select { // what is there already comes first
		case m := <-p.in:
			p.hear(m)
			if enough != nil && enough() {
				return true
			}
			continue
		default:
		}
		left := time.Until(until)
		if left <= 0 {
			return false
		}
		t := time.NewTimer(left)
		select {
		case m := <-p.in:
			t.Stop()
			p.hear(m)
			if enough != nil && enough() {
				return true
			}
		case <-t.C:
			return false
		}
	}
}

// missing asks for what the fork's server has said and did not arrive: its packets up to a number should be here.
func (p *player) missing(upto uint64) {
	if upto > p.heard && time.Since(p.asked) > 2*time.Millisecond {
		p.asked = time.Now()
		p.c.Write(message{kind: 'W', a: p.heard}.encode(p.token))
	}
}

// again gives the packets after the nth once more. The fork takes each only once.
func (p *player) again(n uint64) {
	for n++; n > p.start && n-p.start <= uint64(len(p.given)); n++ {
		p.c.Write(message{kind: 'D', a: n, body: p.given[n-p.start-1]}.encode(p.token))
	}
}

func (p *player) hear(m message) {
	switch m.kind {
	case 'O':
		p.open = true
	case 'S':
		p.out.Ended, p.out.left.e = m.a, m.b
	case 'R':
		json.Unmarshal(m.body, &p.at)
		p.missing(m.b)
		if time.Since(p.gave) > 20*time.Millisecond { // when the last one is lost, the fork cannot know
			p.gave = time.Now()
			p.again(m.a)
		}
	case 'L':
		p.again(m.a)
	case 'E':
		if m.a != p.heard+1 {
			p.missing(m.a)
			return
		}
		p.heard++
		s, ok := parse(m.body, true)
		if !ok {
			return
		}
		d := p.side(s.conn)
		if t := saidAt(m.body, s.head); t != 0 {
			d.echo = t
		}
		if s.flags&rst != 0 {
			return
		}
		if s.flags&syn != 0 {
			if d.first != 0 && d.first == s.seq {
				return // said again
			}
			if d.early = d.opened >= len(d.coming); !d.early {
				d.delta = s.seq - d.coming[d.opened]
			}
			d.first, d.sent, d.said = s.seq, s.end(), true
			d.opened++
			p.out.Opened++
			return
		}
		at := s.head + int(m.body[s.head+12]>>4)*4
		if body := m.body[at : at+s.payload]; len(body) > 0 && d.opened < len(d.streams) {
			seq := s.seq
			if d.said {
				seq, body = unsaid(d.sent, seq, body)
			}
			same, other := d.streams[d.opened].compare(seq-d.delta, body)
			p.out.Same += same
			p.out.Other += other
		}
		if !d.said || before(d.sent, s.end()) {
			d.sent, d.said = s.end(), true
		}
	}
}
