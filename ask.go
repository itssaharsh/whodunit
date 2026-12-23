package main

import (
	"cmp"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"net"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/unix"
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
		fmt.Println("nowhere")
		return nil
	}
	fmt.Println(hex.EncodeToString(b))
	return nil
}

// errNowhere: the server had no memory at that address then.
var errNowhere = errors.New("the server has no memory there")

func (f *fork) peek(v variable) (uint64, error) {
	out, err := inside(f.id, program, "peek", fmt.Sprintf("%#x", v.at), strconv.Itoa(v.size))
	if err != nil {
		return 0, err
	}
	if strings.TrimSpace(out) == "nowhere" {
		return 0, errNowhere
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
	at     uint64
	size   int
	signed bool
	pid    string
}

// show writes the variable's value as the program means it.
func (v variable) show(x uint64) string {
	if v.signed {
		return strconv.FormatInt(v.number(x), 10)
	}
	if v.number(x) < 0 && v.size < 8 {
		return fmt.Sprintf("%d (%d with a sign)", x, v.number(x))
	}
	return strconv.FormatUint(x, 10)
}

func (v variable) number(x uint64) int64 { return int64(x<<(64-8*v.size)) >> (64 - 8*v.size) }

var condition = regexp.MustCompile(`^(.+?)\s*(==|!=|<=|>=|<|>)\s*(-?(?:0[xX][0-9a-fA-F]+|\d+))$`)

// holds gives the test in a question such as "server.dirty > 1000000". The variable is the question's left side.
func (v variable) holds(operator, number string) (func(uint64) bool, error) {
	n, err := strconv.ParseInt(number, 0, 64)
	if err != nil {
		return nil, err
	}
	if equal := operator == "==" || operator == "!="; !v.signed && !equal && (n < 0 || n == 0 && operator == "<") {
		return nil, errors.New("the program keeps this number without a sign, so it is never below 0: ask == -1, or > 1000000000")
	}
	return func(x uint64) bool {
		c := cmp.Compare(x, uint64(n))
		if v.signed || n < 0 {
			c = cmp.Compare(v.number(x), n)
		}
		return map[string]bool{"==": c == 0, "!=": c != 0, "<": c < 0, "<=": c <= 0, ">": c > 0, ">=": c >= 0}[operator]
	}, nil
}

func (v variable) ctype() string {
	return map[int]string{1: "unsigned char", 2: "unsigned short", 4: "unsigned int", 8: "unsigned long"}[v.size]
}

// find asks the debugger where an expression of the program lives, in a fork, so the live server is never stopped. If
// the server died at this point, the expression means what it means in the function that failed; where says which.
func (f *fork) find(expression string, died bool) (v variable, where string, err error) {
	pid, err := inside(f.id, "cat", pidFile)
	if err != nil {
		return v, "", err
	}
	v.pid = strings.TrimSpace(pid)
	script := fmt.Sprintf(`set debuginfod enabled off
python
def failed():
  for t in gdb.selected_inferior().threads():
    t.switch()
    f = gdb.newest_frame()
    while f:
      if f.type() == gdb.SIGTRAMP_FRAME and f.older():
        return f.older()
      f = f.older()
if %d and (f := failed()):
  f.select()
  at = f.find_sal()
  print("FAILED %%s at %%s:%%d" %% (f.name(), at.symtab and at.symtab.filename, at.line))
def inlined(m): # the debugger does not know function::variable when the function is only inside others
  for at in gdb.decode_line(m[1])[1] or ():
    block = gdb.block_for_pc(at.pc)
    while block:
      for s in block:
        if s.name == m[2] and s.addr_class == gdb.SYMBOL_LOC_STATIC:
          gdb.set_convenience_variable("whodunit", s.value().address)
          return "(*$whodunit)"
      block = block.superblock
  return m[0]
question = %q
try:
  v = gdb.parse_and_eval(question)
except gdb.error:
  import re
  v = gdb.parse_and_eval(re.sub(r"(\w+)::(\w+)", inlined, question, count=1))
zero = gdb.Value(0).cast(v.type)
print("FOUND %%d %%d %%d" %% (int(v.address), v.type.sizeof, gdb.Value(-1).cast(v.type) < zero))
end
`, map[bool]int{true: 1}[died], expression)
	if err := put(f.id, runDir+"/find.gdb", "644", strings.NewReader(script)); err != nil {
		return v, "", err
	}
	out, err := inside(f.id, "gdb", "-p", v.pid, "-batch", "-x", runDir+"/find.gdb")
	if m := regexp.MustCompile(`(?m)^FAILED (.*)$`).FindStringSubmatch(out); m != nil {
		where = m[1]
	}
	m := regexp.MustCompile(`(?m)^FOUND (\d+) (\d+) (\d)$`).FindStringSubmatch(out)
	if m == nil {
		return v, where, fmt.Errorf("the debugger does not know %q: %v\n%s", expression, err, tail(out, 6))
	}
	v.at, _ = strconv.ParseUint(m[1], 10, 64)
	v.size, _ = strconv.Atoi(m[2])
	v.signed = m[3] == "1"
	if v.ctype() == "" || v.at%uint64(v.size) != 0 {
		return v, where, fmt.Errorf("%s is %d bytes at %#x; a debug register watches 1, 2, 4 or 8 aligned bytes: ask about one field of it", expression, v.size, v.at)
	}
	return v, where, nil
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
python
import struct
def wrote():
  print("GIVEN %%d" %% struct.unpack("<Q", open("%s", "rb").read())[0])
  pc = gdb.newest_frame().pc() - 1 # a debug register stops the thread after the write
  at, block = gdb.find_pc_line(pc), gdb.block_for_pc(pc)
  while block and not block.function:
    block = block.superblock
  if at.symtab and block:
    print("AT %%s %%s:%%d" %% (block.function.print_name, at.symtab.filename, at.line))
end
watch -l %s
commands
silent
printf "WRITE %%lu\n", (unsigned long)%s
python wrote()
bt 8
echo END\n
continue
end
echo READY\n
continue
`, lastFile, place, place)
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
	var at []string // the function and the line of the write itself
	for _, line := range strings.Split(out, "\n") {
		switch {
		case strings.HasPrefix(line, "WRITE "):
			w, at = &write{}, nil
			w.value, _ = strconv.ParseUint(line[6:], 10, 64)
		case w == nil:
		case strings.HasPrefix(line, "GIVEN "):
			w.given, _ = strconv.ParseUint(line[6:], 10, 64)
		case strings.HasPrefix(line, "AT "):
			at = strings.Fields(line[3:])
		case line == "END":
			w.place(at)
			all, w = append(all, *w), nil
		case strings.HasPrefix(line, "#"):
			w.stack = append(w.stack, strings.TrimSpace(line))
		case len(w.stack) > 0 && strings.TrimSpace(line) != "": // a long frame goes on in the next line
			w.stack[len(w.stack)-1] += " " + strings.TrimSpace(line)
		}
	}
	return all
}

// place puts the write's own line in place of the line the thread had come to. If the write is in a function that the
// compiler put into another one, that function may be over already: then it becomes a frame of its own.
func (w *write) place(at []string) {
	if len(at) != 2 || len(w.stack) == 0 {
		return
	}
	if m := source.FindStringSubmatch(w.stack[0]); m != nil && m[1] == at[0] {
		w.stack[0] = strings.TrimSuffix(w.stack[0], m[2]) + at[1]
	} else {
		w.stack = append([]string{fmt.Sprintf("#0  %s () at %s", at[0], at[1])}, w.stack...)
	}
}

// until leaves the points up to the first one after a moment.
// shortcut: the moment is on the day of the last point; take a date too when recordings go over midnight.
func until(all []place, moment string) ([]place, error) {
	day := time.Unix(0, all[len(all)-1].at).Format("2006-01-02 ")
	t, err := time.ParseInLocation("2006-01-02 15:04:05", day+moment, time.Local)
	if err != nil {
		return nil, fmt.Errorf("%q is not a time such as 14:03:05", moment)
	}
	i := slices.IndexFunc(all, func(p place) bool { return p.at >= t.UnixNano() })
	if i < 1 {
		return nil, fmt.Errorf("%s is not between the first point, %s, and the last, %s", moment, clockTime(all[0].at), clockTime(all[len(all)-1].at))
	}
	return all[:i+1], nil
}

func clockTime(t int64) string { return time.Unix(0, t).Format("15:04:05.000") }

// newest finds the last packet up to the nth that said anything: a bare acknowledgement does not.
func newest(log []entry, n uint64) (last entry) {
	for _, x := range log {
		if s, ok := parse(x.body, false); x.kind == 'I' && x.n <= n && ok && (s.payload > 0 || s.flags&(syn|fin|rst) != 0) {
			last = x
		}
	}
	return last
}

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
	what := fmt.Sprintf("%q", body)
	if len(body) == 0 && s.flags&syn != 0 {
		what = "a new connection"
	} else if len(body) == 0 {
		what = "the end of the connection"
	}
	return fmt.Sprintf("%s from %s:%d", what, net.IP(s.addr[:]), s.port)
}

func askMain(args []string) error {
	fs := flag.NewFlagSet("ask", flag.ExitOnError)
	dir := fs.String("dir", "recording", "the recording")
	times := fs.Int("times", 3, "how many replays must agree")
	check := fs.String("check", "", "a command that prints the server's state; replay and real machine must print the same")
	moment := fs.String("at", "", "the moment to ask about, HH:MM:SS, if not the end of the recording")
	fs.Parse(args)
	if fs.NArg() != 1 {
		return errors.New("usage: whodunit ask [flags] QUESTION, such as 'sessions[17].quota' or 'server.dirty > 1000000'")
	}
	name, asked := fs.Arg(0), condition.FindStringSubmatch(fs.Arg(0))
	if asked != nil {
		name = asked[1]
	}
	began := time.Now()
	rec, all, err := openRecording(*dir)
	if err != nil {
		return err
	}
	sweepWhenStopped(all)
	if all, err = usable(all); err != nil {
		return err
	}
	when, covered, parts := "the last point", "the recording", rec.parts()
	if len(all) < 2 {
		return fmt.Errorf("two points are needed to look between, and %d are there (%d parts of the log are left)", len(all), len(parts))
	}
	if parts[0] != rec.part(1) {
		covered = "what is left of the recording (its log is at its limit, the oldest part is gone)"
		fmt.Printf("covered: %s to %s; what came before is gone, because the log has a limit\n", clockTime(all[0].at), clockTime(all[len(all)-1].at))
	}
	if *moment != "" {
		when = "the first point after " + *moment
		if all, err = until(all, *moment); err != nil {
			return err
		}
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
	v, where, err := f.find(name, last.Died != 0)
	if last.Died != 0 {
		fmt.Printf("the server died of %s in %s\n", unix.SignalName(unix.Signal(last.Died)), where)
	}
	if err != nil {
		f.drop()
		return err
	}
	bad, err := f.peek(v)
	f.drop()
	if err != nil {
		return err
	}
	fmt.Printf("%s is %s (%d bytes at %#x) at %s, %s\n", name, v.show(bad), v.size, v.at, when, clockTime(last.at))
	what := "it was " + v.show(bad)
	holds := func(x uint64) bool { return x == bad }
	if asked != nil {
		what = fs.Arg(0) + " was true"
		if holds, err = v.holds(asked[2], asked[3]); err != nil {
			return err
		}
		if !holds(bad) {
			return fmt.Errorf("%s is not true at %s: there is nothing to explain; -at asks about another moment", fs.Arg(0), when)
		}
	}
	valueAt := func(p place) (uint64, error) {
		f, err := newFork(p.ID, network)
		if err != nil {
			return 0, err
		}
		defer f.drop()
		return f.peek(v)
	}
	first, err := valueAt(all[0])
	if err != nil && err != errNowhere {
		return err
	}
	low, high, forks := 0, len(all)-1, 2
	if err == nil && holds(first) && (last.Died != 0 || *moment != "") {
		fmt.Printf("%s at the first point too: only the time since the point before is looked at\n", what)
		low = high - 1
	} else if err == nil && holds(first) {
		return fmt.Errorf("%s at the first point too, %s: the change is older than %s, or it went away and came back; -at HH:MM:SS asks about a moment in between", what, clockTime(all[0].at), covered)
	}
	for high-low > 1 {
		middle := (low + high) / 2
		value, err := valueAt(all[middle])
		if err != nil && err != errNowhere {
			return err
		}
		forks++
		if err == nil && holds(value) {
			high, bad = middle, value
		} else {
			low = middle
		}
	}
	from, to := all[low], all[high]
	fmt.Printf("%s from some moment between %s and %s on (%d forks, %.1f s)\n", what, clockTime(from.at), clockTime(to.at), forks, time.Since(began).Seconds())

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
		w, o, m, err := replayWatched(rec, window, network, v, holds, bad, truth)
		if err != nil {
			return fmt.Errorf("not proven: replay %d of %d: %w (%s)", i, *times, err, o)
		}
		fmt.Printf("replay %d: %s; %s; %s\n", i, w.line(), o, m)
		found = append(found, w)
		left.also(m.Left)
	}
	w := found[0]
	for _, x := range found[1:] {
		if x.line() != w.line() || x.value != w.value {
			return errors.New("not proven: the replays do not agree")
		}
		w.given = min(w.given, x.given) // a server that need not answer can be some packets behind, in each replay another number
	}
	fmt.Printf("\n%s was set to %s by %s\n", name, v.show(w.value), w.line())
	for _, s := range w.stack {
		fmt.Println("   ", s)
	}
	if x := newest(window.log, w.given); x.n != 0 {
		fmt.Printf("the newest packet the server had then: %d, sent at %s: %s\n", x.n, clockTime(x.time), words(x.body))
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
func replayWatched(rec recording, window *window, network string, v variable, holds func(uint64) bool, end uint64, t truth) (w write, o outcome, m *memoryVerdict, err error) {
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
	if value != end {
		return w, o, m, fmt.Errorf("the replay left %s, the real machine %s", v.show(value), v.show(end))
	}
	all, err := f.writes()
	if err != nil {
		return w, o, m, err
	}
	if m, err = f.against(t, o, rec.Token); err != nil {
		return w, o, m, err
	}
	i := since(all, holds)
	if i == len(all) {
		return w, o, m, errors.New("no write of it was caught here: the kernel or another process wrote it, or it was so already")
	}
	return all[i], o, m, nil
}

// since finds the write from which on it has been so: the first of the last writes that all make it true.
func since(all []write, holds func(uint64) bool) int {
	i := len(all)
	for i > 0 && holds(all[i-1].value) {
		i--
	}
	return i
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
	sweepWhenStopped(all)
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
