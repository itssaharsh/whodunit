package main

import (
	"encoding/binary"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"net"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const program = "/usr/local/bin/whodunit" // where the agent is in the machine

// peekMain runs inside a machine: it prints bytes of the server's memory.
func peekMain(args []string) error {
	if len(args) != 2 {
		return errors.New("usage: whodunit peek ADDRESS SIZE")
	}
	at, err := strconv.ParseInt(args[0], 0, 64)
	if err != nil {
		return err
	}
	size, err := strconv.Atoi(args[1])
	if err != nil {
		return err
	}
	pid, err := os.ReadFile(pidFile)
	if err != nil {
		return err
	}
	f, err := os.Open("/proc/" + strings.TrimSpace(string(pid)) + "/mem")
	if err != nil {
		return err
	}
	defer f.Close()
	b := make([]byte, size)
	if _, err := f.ReadAt(b, at); err != nil {
		return err
	}
	fmt.Println(hex.EncodeToString(b))
	return nil
}

func (f *fork) peek(v variable) (uint64, error) {
	out, err := inside(f.id, program, "peek", fmt.Sprintf("%#x", v.at), strconv.Itoa(v.size))
	if err != nil {
		return 0, err
	}
	b, err := hex.DecodeString(strings.TrimSpace(out))
	if err != nil || len(b) != v.size {
		return 0, fmt.Errorf("no memory at %#x: %q", v.at, out)
	}
	return binary.LittleEndian.Uint64(append(b, make([]byte, 8-len(b))...)), nil
}

// check runs the caller's own command in the fork; what it prints is compared with the real machine's.
func (f *fork) check(command string, token []byte) (string, error) {
	if command == "" {
		return "", nil
	}
	if err := f.thaw(token); err != nil {
		return "", err
	}
	out, err := inside(f.id, "sh", "-c", command)
	return strings.TrimSpace(out), err
}

// A variable is a place in the server's memory that a debug register can watch: 1, 2, 4 or 8 bytes.
type variable struct {
	at   uint64
	size int
	pid  string
}

func (v variable) ctype() string {
	return map[int]string{1: "unsigned char", 2: "unsigned short", 4: "unsigned int", 8: "unsigned long"}[v.size]
}

// find asks the debugger where an expression of the program lives, in a fork, so the live server is never stopped.
func (f *fork) find(expression string) (v variable, err error) {
	pid, err := inside(f.id, "cat", pidFile)
	if err != nil {
		return v, err
	}
	v.pid = strings.TrimSpace(pid)
	out, err := inside(f.id, "gdb", "-p", v.pid, "-batch", "-ex", "set debuginfod enabled off",
		"-ex", fmt.Sprintf(`printf "whodunit %%lu %%lu\n", (unsigned long)&(%s), (unsigned long)sizeof(%s)`, expression, expression))
	m := regexp.MustCompile(`(?m)^whodunit (\d+) (\d+)$`).FindStringSubmatch(out)
	if m == nil {
		return v, fmt.Errorf("the debugger does not know %q: %v\n%s", expression, err, tail(out, 6))
	}
	v.at, _ = strconv.ParseUint(m[1], 10, 64)
	v.size, _ = strconv.Atoi(m[2])
	if v.ctype() == "" || v.at%uint64(v.size) != 0 {
		return v, fmt.Errorf("%s is %d bytes at %#x; a debug register watches 1, 2, 4 or 8 aligned bytes: ask about one field of it", expression, v.size, v.at)
	}
	return v, nil
}

func tail(s string, lines int) string {
	all := strings.Split(strings.TrimSpace(s), "\n")
	return strings.Join(all[max(0, len(all)-lines):], "\n")
}

// A write is one change of the variable that the debug register caught in a replay.
type write struct {
	value uint64
	given uint64 // the last packet the server had been given
	stack []string
}

var source = regexp.MustCompile(`(?:^#\d+\s+(?:0x[0-9a-f]+ in )?)(\S+) \(.*\) at (\S+:\d+)`)

// line is the innermost frame with source code: the write itself may be inside a library's copy loop.
func (w write) line() string {
	for _, f := range w.stack {
		if m := source.FindStringSubmatch(f); m != nil && !strings.HasPrefix(m[2], "../sysdeps") && !strings.HasPrefix(m[2], "./") {
			return m[1] + " at " + m[2]
		}
	}
	if len(w.stack) > 0 {
		return w.stack[0]
	}
	return "nowhere"
}

// watch puts a debug register on the variable. The fork's gate is still shut, so nothing can be missed.
func (f *fork) watch(v variable) error {
	place := fmt.Sprintf("*(%s*)%#x", v.ctype(), v.at)
	script := fmt.Sprintf(`set pagination off
set confirm off
set debuginfod enabled off
handle all nostop noprint pass
watch -l %s
commands
silent
printf "WRITE %%lu\n", (unsigned long)%s
python import struct; print("GIVEN %%d" %% struct.unpack("<Q", open("%s", "rb").read())[0])
bt 8
echo END\n
continue
end
echo READY\n
continue
`, place, place, lastFile)
	if err := put(f.id, runDir+"/watch.gdb", "644", strings.NewReader(script)); err != nil {
		return err
	}
	out, err := inside(f.id, "sh", "-c", fmt.Sprintf(`cd %s; setsid gdb -p %s -batch -x watch.gdb >watch.log 2>&1 </dev/null &
i=0; while [ $i -lt 300 ]; do grep -q ^READY %s/watch.log 2>/dev/null && exit 0; i=$((i+1)); sleep 0.05; done; cat %s/watch.log; exit 1`, runDir, v.pid, runDir, runDir))
	if err != nil {
		return fmt.Errorf("the debugger did not get ready: %w\n%s", err, tail(out, 8))
	}
	return nil
}

func (f *fork) writes() ([]write, error) {
	out, err := inside(f.id, "cat", runDir+"/watch.log")
	if err != nil {
		return nil, err
	}
	return parseWrites(out), nil
}

func parseWrites(out string) (all []write) {
	var w *write
	for _, line := range strings.Split(out, "\n") {
		switch {
		case strings.HasPrefix(line, "WRITE "):
			w = &write{}
			w.value, _ = strconv.ParseUint(line[6:], 10, 64)
		case w == nil:
		case strings.HasPrefix(line, "GIVEN "):
			w.given, _ = strconv.ParseUint(line[6:], 10, 64)
		case line == "END":
			all, w = append(all, *w), nil
		case strings.HasPrefix(line, "#"):
			w.stack = append(w.stack, strings.TrimSpace(line))
		case len(w.stack) > 0 && strings.TrimSpace(line) != "": // a long frame goes on in the next line
			w.stack[len(w.stack)-1] += " " + strings.TrimSpace(line)
		}
	}
	return all
}

func clockTime(t int64) string { return time.Unix(0, t).Format("15:04:05.000") }

// words shows the first bytes of what a packet carried.
func words(p []byte) string {
	s, ok := parse(p, false)
	if !ok {
		return ""
	}
	at := s.head + int(p[s.head+12]>>4)*4
	body := p[at : at+s.payload]
	if len(body) > 120 {
		body = body[:120]
	}
	return fmt.Sprintf("%q from %s:%d", body, net.IP(s.addr[:]), s.port)
}

func askMain(args []string) error {
	fs := flag.NewFlagSet("ask", flag.ExitOnError)
	dir := fs.String("dir", "recording", "the recording")
	times := fs.Int("times", 3, "how many replays must agree")
	check := fs.String("check", "", "a command that prints the server's state; replay and real machine must print the same")
	fs.Parse(args)
	if fs.NArg() != 1 {
		return errors.New("usage: whodunit ask [flags] EXPRESSION, such as 'sessions[17].quota'")
	}
	began := time.Now()
	rec, all, err := openRecording(*dir)
	if err != nil {
		return err
	}
	if all, err = usable(all); err != nil {
		return err
	}
	covered, parts := "the recording", rec.parts()
	if len(all) < 2 {
		return fmt.Errorf("two points are needed to look between, and %d are there (%d parts of the log are left)", len(all), len(parts))
	}
	if parts[0] != rec.part(1) {
		covered = "what is left of the recording (its log is at its limit, the oldest part is gone)"
		fmt.Printf("covered: %s to %s; what came before is gone, because the log has a limit\n", clockTime(all[0].at), clockTime(all[len(all)-1].at))
	}
	network, err := pastNetwork()
	if err != nil {
		return err
	}
	last := all[len(all)-1]
	f, err := newFork(last.ID, network)
	if err != nil {
		return err
	}
	v, err := f.find(fs.Arg(0))
	if err != nil {
		f.drop()
		return err
	}
	bad, err := f.peek(v)
	f.drop()
	if err != nil {
		return err
	}
	fmt.Printf("%s is %d (%d bytes at %#x) at the last point, %s\n", fs.Arg(0), bad, v.size, v.at, clockTime(last.at))
	valueAt := func(p place) (uint64, error) {
		f, err := newFork(p.ID, network)
		if err != nil {
			return 0, err
		}
		defer f.drop()
		return f.peek(v)
	}
	first, err := valueAt(all[0])
	if err != nil {
		return err
	}
	if first == bad {
		return fmt.Errorf("it was %d at the first point too, %s: the change is older than %s", bad, clockTime(all[0].at), covered)
	}
	low, high, forks := 0, len(all)-1, 2
	for high-low > 1 {
		middle := (low + high) / 2
		value, err := valueAt(all[middle])
		if err != nil {
			return err
		}
		forks++
		if value == bad {
			high = middle
		} else {
			low = middle
		}
	}
	from, to := all[low], all[high]
	fmt.Printf("it became %d between %s and %s (%d forks, %.1f s)\n", bad, clockTime(from.at), clockTime(to.at), forks, time.Since(began).Seconds())

	window, err := between(rec.each, from, to)
	if err != nil {
		return err
	}
	truth, err := answerSheet(rec, to, network, *check)
	if err != nil {
		return err
	}
	var found []write
	left := leftOut{}
	for i := 1; i <= *times; i++ {
		w, o, m, err := replayWatched(rec, window, network, v, bad, truth)
		if err != nil {
			return fmt.Errorf("not proven: replay %d of %d: %w (%s)", i, *times, err, o)
		}
		fmt.Printf("replay %d: %s; %s; %s\n", i, w.line(), o, m)
		found = append(found, w)
		left.also(m.Left)
	}
	for _, w := range found[1:] {
		if w.line() != found[0].line() || w.given != found[0].given {
			return errors.New("not proven: the replays do not agree")
		}
	}
	w := found[0]
	fmt.Printf("\n%s was set to %d by %s\n", fs.Arg(0), bad, w.line())
	for _, s := range w.stack {
		fmt.Println("   ", s)
	}
	for _, x := range window.log {
		if x.kind == 'I' && x.n == w.given {
			fmt.Printf("while the server had packet %d, sent at %s: %s\n", x.n, clockTime(x.time), words(x.body))
		}
	}
	against := "the same replies and the same writable memory, word for word"
	if *check != "" {
		against = "the same replies, the same writable memory, word for word, and the same answer to the check"
	}
	fmt.Printf("checked: %d of %d replays ended as the real machine did: %s; %.1f s in all\n", *times, *times, against, time.Since(began).Seconds())
	fmt.Print(left)
	return nil
}

// A truth is how the real server stood at a point.
type truth struct {
	memory       *image
	check, state string // the caller's own check, and what it said
}

// answerSheet reads the truth from a fork of the point that nothing is replayed into.
func answerSheet(rec recording, at place, network, check string) (t truth, err error) {
	f, err := newFork(at.ID, network)
	if err != nil {
		return t, err
	}
	defer f.drop()
	t.check = check
	if t.memory, err = f.memory(); err != nil {
		return t, err
	}
	if t.state, err = f.check(check, rec.Token); err != nil {
		return t, fmt.Errorf("the check does not run: %w", err)
	}
	return t, nil
}

// against holds a replay against the truth. No error means the fork ended where the real server did.
func (f *fork) against(t truth, o outcome, token []byte) (*memoryVerdict, error) {
	if !o.faithful() {
		return nil, errors.New("the replay's replies are not the real machine's")
	}
	im, err := f.memory()
	if err != nil {
		return nil, err
	}
	m, err := compare(t.memory, im)
	if err != nil {
		return m, err
	}
	if len(m.Differ) > 0 {
		return m, fmt.Errorf("the replay's memory is not the real machine's: %s", m)
	}
	state, err := f.check(t.check, token)
	if err == nil && state != t.state {
		err = fmt.Errorf("the check says %.20q, on the real machine %.20q", state, t.state)
	}
	return m, err
}

// replayWatched replays one window with the variable watched. It gives a line only when the fork ended where the
// real machine did: same value, same replies, same memory, and the caller's check if there is one.
func replayWatched(rec recording, window *window, network string, v variable, bad uint64, t truth) (w write, o outcome, m *memoryVerdict, err error) {
	f, err := newFork(window.from.ID, network)
	if err != nil {
		return w, o, m, err
	}
	defer f.drop()
	if err := f.watch(v); err != nil {
		return w, o, m, err
	}
	if o, err = play(f, rec.Token, window, 1); err != nil {
		return w, o, m, err
	}
	value, err := f.peek(v)
	if err != nil {
		return w, o, m, err
	}
	if value != bad {
		return w, o, m, fmt.Errorf("the replay left %d, the real machine %d", value, bad)
	}
	all, err := f.writes()
	if err != nil {
		return w, o, m, err
	}
	if m, err = f.against(t, o, rec.Token); err != nil {
		return w, o, m, err
	}
	for i := len(all) - 1; i >= 0; i-- {
		if all[i].value == bad {
			return all[i], o, m, nil
		}
	}
	return w, o, m, errors.New("the value came, but no write was caught: the kernel or another process wrote it")
}

// usable leaves out points that are gone, and those where the server did not stand still.
func usable(all []place) (there []place, err error) {
	var list struct {
		Points []named `json:"points"`
	}
	if err := vxJSON(&list, "point", "list"); err != nil {
		return nil, err
	}
	have := map[string]bool{}
	for _, p := range list.Points {
		have[p.ID] = true
	}
	moving := 0
	for _, p := range all {
		if have[p.ID] && p.Still {
			there = append(there, p)
		} else if have[p.ID] {
			moving++
		}
	}
	if moving > 0 {
		fmt.Printf("%d points are not used: the server did not stand still there\n", moving)
	}
	return there, nil
}

// proveMain replays every window of a recording and holds the end of each against the next real point.
func proveMain(args []string) error {
	fs := flag.NewFlagSet("prove", flag.ExitOnError)
	dir := fs.String("dir", "recording", "the recording")
	check := fs.String("check", "", "a command that prints the server's state")
	most := fs.Int("windows", 0, "stop after this many (0: all)")
	speed := fs.Float64("speed", 1, "how much faster than it was")
	spoil := fs.Bool("spoil", false, "change one byte of one request in each window: then every window must come out different")
	fs.Parse(args)
	rec, all, err := openRecording(*dir)
	if err != nil {
		return err
	}
	if all, err = usable(all); err != nil {
		return err
	}
	network, err := pastNetwork()
	if err != nil {
		return err
	}
	same, tried, untouched := 0, 0, 0
	left := leftOut{}
	for i := 0; i+1 < len(all) && (*most == 0 || tried < *most); i++ {
		tried++
		verdict := "SAME"
		o, err := func() (outcome, error) {
			w, err := between(rec.each, all[i], all[i+1])
			if err != nil {
				return outcome{}, err
			}
			t, err := answerSheet(rec, all[i+1], network, *check)
			if err != nil {
				return outcome{}, err
			}
			f, err := newFork(all[i].ID, network)
			if err != nil {
				return outcome{}, err
			}
			defer f.drop()
			if *spoil {
				what, ok := w.spoil()
				fmt.Println("changed", what)
				if !ok {
					untouched++
				}
			}
			o, err := play(f, rec.Token, w, *speed)
			if err != nil {
				return o, err
			}
			m, err := f.against(t, o, rec.Token)
			if err != nil {
				return o, err
			}
			verdict += ", " + m.String()
			left.also(m.Left)
			return o, nil
		}()
		if err != nil {
			verdict = "DIFFERENT: " + err.Error()
		} else {
			same++
		}
		fmt.Printf("%2d -> %2d: %s; %s\n", i, i+1, o, verdict)
	}
	fmt.Printf("%d of %d windows the same\n", same, tried)
	if untouched > 0 {
		fmt.Printf("%d of these had no request to change a byte in\n", untouched)
	}
	fmt.Print(left)
	return nil
}

// spoil changes one byte near the end of the longest packet for the server in the window's second half, and says which.
// It is false if there was nothing to change.
func (w *window) spoil() (string, bool) {
	longest := -1
	for i, x := range w.log {
		if x.kind == 'I' && x.n > w.from.n+(w.to.n-w.from.n)/2 && (longest < 0 || len(x.body) > len(w.log[longest].body)) {
			longest = i
		}
	}
	if longest < 0 {
		return "nothing", false
	}
	b := w.log[longest].body
	s, ok := parse(b, false)
	if !ok || s.payload < 4 {
		return "nothing: no packet carries anything", false
	}
	was := words(b)
	b[len(b)-3] ^= 1
	binary.BigEndian.PutUint16(b[s.head+16:], 0)
	binary.BigEndian.PutUint16(b[s.head+16:], checksum(b, s.head))
	return fmt.Sprintf("packet %d from %s to %s", w.log[longest].n, was, words(b)), true
}
