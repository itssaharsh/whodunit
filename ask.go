package main

import (
	"bytes"
	"cmp"
	_ "embed"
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

// A test is the question about one value: does it hold? The debugger has it as an expression.
type test struct {
	holds      func(uint64) bool
	expression string
}

// test gives the test in a question such as "server.dirty > 1000000". The variable is the question's left side.
func (v variable) test(operator, number string) (test, error) {
	n, err := strconv.ParseInt(number, 0, 64)
	if err != nil {
		return test{}, err
	}
	if equal := operator == "==" || operator == "!="; !v.signed && !equal && (n < 0 || n == 0 && operator == "<") {
		return test{}, errors.New("the program keeps this number without a sign, so it is never below 0: ask == -1, or > 1000000000")
	}
	signed := v.signed || n < 0
	return test{func(x uint64) bool {
		c := cmp.Compare(x, uint64(n))
		if signed {
			c = cmp.Compare(v.number(x), n)
		}
		return map[string]bool{"==": c == 0, "!=": c != 0, "<": c < 0, "<=": c <= 0, ">": c > 0, ">=": c >= 0}[operator]
	}, fmt.Sprintf("%s %s (%s)%#x", v.place(signed), operator, ctype(8, signed), uint64(n))}, nil
}

// is gives the test for one value.
func (v variable) is(x uint64) test {
	return test{func(y uint64) bool { return x == y }, fmt.Sprintf("%s == %#x", v.place(false), x)}
}

func ctype(size int, signed bool) string {
	name := map[int]string{1: "char", 2: "short", 4: "int", 8: "long"}[size]
	if name == "" {
		return ""
	}
	return map[bool]string{true: "signed ", false: "unsigned "}[signed] + name
}

// place is the variable for the debugger.
func (v variable) place(signed bool) string {
	return fmt.Sprintf("*(%s*)%#x", ctype(v.size, signed), v.at)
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
if v.type.strip_typedefs().code == gdb.TYPE_CODE_FLT:
  raise gdb.GdbError("it is a number with a fraction, and whodunit compares whole numbers")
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
	if ctype(v.size, false) == "" || v.at%uint64(v.size) != 0 {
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
	input *input // what the thread that wrote was working on
	why   string // why that is not known
	both  bool   // another thread wrote at the same moment, so the value can be the other's
}

// An input is what a thread last read from a client, or a client it accepted.
type input struct {
	kind byte // r or a
	size int64
	who  [6]byte // the client's address and port
	ip   bool    // it has one
	data []byte  // the first bytes
}

// parseInput reads the fields of a FROM line: kind, size, address and bytes.
func parseInput(f []string) (in *input, err error) {
	if len(f) != 4 || len(f[0]) != 1 {
		return nil, fmt.Errorf("%q is no input", f)
	}
	in = &input{kind: f[0][0]}
	if in.size, err = strconv.ParseInt(f[1], 10, 64); err != nil {
		return nil, err
	}
	who, err := hex.DecodeString(f[2])
	if err != nil || len(who) < 28 {
		return nil, fmt.Errorf("%q is no address", f[2])
	}
	if f[3] != "-" {
		if in.data, err = hex.DecodeString(f[3]); err != nil {
			return nil, err
		}
	}
	address := who[4:8]
	switch binary.LittleEndian.Uint16(who) {
	case unix.AF_INET6:
		address = who[20:24]
		in.ip = net.IP(who[8:24]).To4() != nil
	case unix.AF_INET:
		in.ip = true
	}
	copy(in.who[:4], address)
	copy(in.who[4:], who[2:4])
	return in, nil
}

// words says what the input was, from whom, and when it was sent, as far as the packets of the window up to the nth show it.
// shortcut: of two equal requests that a client sent without waiting, the time can be that of the later one. Count the
// bytes of the connection when somebody needs it exact.
func (in *input) words(log []entry, n uint64) string {
	var said stream
	var from []segment
	var at []entry
	var sent int64
	port := binary.BigEndian.Uint16(in.who[4:])
	for _, x := range log {
		s, ok := parse(x.body, false)
		if !in.ip || x.kind != 'I' || x.n > n || !ok || s.addr != [4]byte(in.who[:4]) || s.port != port {
			continue
		}
		if s.flags&syn != 0 {
			said, from, at = stream{}, nil, nil
		}
		if in.kind == 'a' && s.flags&syn != 0 || in.kind == 'r' && in.size == 0 && s.flags&fin != 0 {
			sent = x.time
		}
		said.put(s.seq, payload(x.body, s))
		from, at = append(from, s), append(at, x)
	}
	read := in.data
	if i := bytes.LastIndex(said.data, read); i >= 0 && len(read) > 0 {
		for k, s := range from { // the first packet with these bytes: later ones only say them again
			if first := int(int32(s.seq - said.base)); first <= i && i < first+s.payload {
				sent, read = at[k].time, append(bytes.Clone(said.data[first:i]), read...) // a server can read one request in pieces
				break
			}
		}
	}
	what := fmt.Sprintf("%.120q", read)
	if in.size > 120 {
		what += fmt.Sprintf(" (the first of %d bytes)", in.size)
	}
	switch {
	case in.kind == 'a':
		what = "a new connection"
	case in.size == 0:
		what = "the end of the connection"
	case in.size < 0:
		what = "a connection that broke off, " + unix.ErrnoName(unix.Errno(-in.size))
	}
	if in.ip {
		what += fmt.Sprintf(" from %s:%d", net.IP(in.who[:4]), port)
	}
	if sent != 0 {
		what += ", sent at " + clockTime(sent)
	}
	return what
}

// A name in C++ can have spaces in it.
var source = regexp.MustCompile(`^#\d+\s+(?:0x[0-9a-f]+ in )?(.+?) \(.*\) at (\S+:\d+)`)

// line is the innermost frame with source code of the server's own: the write itself may be inside a library's copy loop, or in a
// function of a system header.
func (w write) line() string {
	for _, f := range w.stack {
		if m := source.FindStringSubmatch(f); m != nil && !strings.HasPrefix(m[2], "../sysdeps") && !strings.HasPrefix(m[2], "./") && !strings.HasPrefix(m[2], "/usr/include/") {
			return m[1] + " at " + m[2]
		}
	}
	if len(w.stack) > 0 {
		return w.stack[0]
	}
	return "nowhere"
}

// watchScript runs in a fork, beside whodunit's agent.
//
//go:embed watch.py
var watchScript string

// commands makes the debugger stop where the test begins or ceases to hold, and print the write that did it. A thread that
// writes the variable all the time is only looked at by the debugger itself, which is quick.
func (v variable) commands(t test, script, area, seen string) string {
	return fmt.Sprintf(`set pagination off
set confirm off
set language c
set debuginfod enabled off
handle all nostop noprint pass
python AREA, SEEN = %[4]q, %[5]q
source %[3]s
set $was = (%[2]s)
watch -l %[1]s if ($now = (%[2]s)) != $was && ($was = $now, 1)
commands
silent
printf "WRITE %%lu\n", (unsigned long)%[1]s
python wrote()
bt 8
echo END\n
continue
end
echo READY\n
continue
`, v.place(false), t.expression, script, area, seen)
}

// watch puts a debug register on the variable. The fork's gate is still shut, so nothing can be missed.
func (f *fork) watch(v variable, t test) error {
	script := runDir + "/watch.py"
	if err := put(f.id, script, "644", strings.NewReader(watchScript)); err != nil {
		return err
	}
	if err := put(f.id, runDir+"/watch.gdb", "644", strings.NewReader(v.commands(t, script, shimArea, lastFile))); err != nil {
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
		case strings.HasPrefix(line, "FROM "):
			if w.input, _ = parseInput(strings.Fields(line[5:])); w.input == nil {
				w.why = "the debugger's word on it cannot be read"
			}
		case strings.HasPrefix(line, "NOT "):
			w.why = line[4:]
		case line == "BOTH":
			w.both = true
		case strings.HasPrefix(line, "AT "):
			at = strings.Split(line[3:], "\t")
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
	if m := source.FindStringSubmatch(w.stack[0]); m != nil && (m[1] == at[0] || strings.HasPrefix(at[0], m[1]+"(")) { // in C++ the debugger's name has the parameters' types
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
		return nil, fmt.Errorf("%s is not between the first snapshot, %s, and the last, %s", moment, clockTime(all[0].at), clockTime(all[len(all)-1].at))
	}
	return all[:i+1], nil
}

func clockTime(t int64) string { return time.Unix(0, t).Format("15:04:05.000") }

// payload is what a packet carries.
func payload(p []byte, s segment) []byte {
	return p[s.head+int(p[s.head+12]>>4)*4:][:s.payload]
}

// spread gives the points between the first and the last of n, each in the middle of a widest gap.
func spread(n int) (order []int) {
	for gaps := [][2]int{{0, n - 1}}; len(gaps) > 0; gaps = gaps[1:] {
		low, high := gaps[0][0], gaps[0][1]
		if middle := (low + high) / 2; middle > low {
			order = append(order, middle)
			gaps = append(gaps, [2]int{low, middle}, [2]int{middle, high})
		}
	}
	return order
}

// lately finds the step between two neighbouring points in which the condition last came to hold: at low it does not, at high it does.
// It goes back from high in steps of 1, 2, 4 and so on until it does not hold, and halves what is left.
// shortcut: a gap between two looks is not seen, and then the step is an older one. Look at each point when that matters more than time.
func lately(low, high int, holds func(int) (bool, error)) (int, int, error) {
	for back := 1; high-back > low; back *= 2 {
		if yes, err := holds(high - back); err != nil {
			return 0, 0, err
		} else if !yes {
			low = high - back
			break
		}
		high -= back
	}
	for high-low > 1 {
		middle := (low + high) / 2
		if yes, err := holds(middle); err != nil {
			return 0, 0, err
		} else if yes {
			high = middle
		} else {
			low = middle
		}
	}
	return low, high, nil
}

// looks is at how many points in between ask looks for a value that went away and came back. Each is a fork, about half a second.
const looks = 32

// longest is how long ask replays one time between snapshots after the other for a value that is the same at all of them.
const longest = 5 * time.Minute

var errNoWrite = errors.New("no write of it was caught here: the kernel or another process wrote it, or it was so already")

func askMain(args []string) error {
	fs := flag.NewFlagSet("ask", flag.ExitOnError)
	dir := fs.String("dir", "recording", "the recording")
	times := fs.Int("times", 3, "how many replays must agree, and with -try how many runs of each build")
	check := fs.String("check", "", "a command that prints the server's state; replay and real machine must print the same")
	without := fs.Bool("without", false, "then run one more copy without the client whose request it was, and print the value it ends with")
	try := fs.String("try", "", "then start this build of the server, and the old one, in two more copies, give both the recorded packets, and print the value each ends with")
	moment := fs.String("at", "", "the moment to ask about, HH:MM:SS, if not the end of the recording")
	fs.Parse(args)
	if fs.NArg() != 1 {
		return errors.New("usage: whodunit ask [flags] QUESTION, such as 'sessions[17].quota' or 'server.dirty > 1000000'")
	}
	name, asked := fs.Arg(0), condition.FindStringSubmatch(fs.Arg(0))
	if asked != nil {
		name = asked[1]
	}
	if *try != "" {
		if _, err := os.Stat(*try); err != nil {
			return err
		}
	}
	began := time.Now()
	rec, every, err := openRecording(*dir)
	if err != nil {
		return err
	}
	sweepWhenStopped(every)
	all, err := usable(every)
	if err != nil {
		return err
	}
	when, covered, parts := "the last snapshot", "the recording", rec.parts()
	if len(all) < 2 {
		return fmt.Errorf("two snapshots are needed to look between, and %d are there (%d parts of the log are left)", len(all), len(parts))
	}
	if parts[0] != rec.part(1) {
		covered = "what is left of the recording (its log is at its limit, the oldest part is gone)"
		fmt.Printf("covered: %s to %s; what came before is gone, because the log has a limit\n", clockTime(all[0].at), clockTime(all[len(all)-1].at))
	}
	if *moment != "" {
		when = "the first snapshot after " + *moment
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
	what, t := "it was "+v.show(bad), v.is(bad)
	if asked != nil {
		what = fs.Arg(0) + " was true"
		if t, err = v.test(asked[2], asked[3]); err != nil {
			return err
		}
		if !t.holds(bad) {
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
	if err == nil && t.holds(first) && (last.Died != 0 || *moment != "") {
		fmt.Printf("%s at the first snapshot too: only the time since the snapshot before is looked at\n", what)
		low = high - 1
	} else if err == nil && t.holds(first) {
		some := spread(len(all))
		some = some[:min(len(some), looks)]
		for _, i := range some {
			value, err := valueAt(all[i])
			if err != nil && err != errNowhere {
				return err
			}
			if forks++; err != nil || !t.holds(value) {
				low = i
				break
			}
		}
		if low == 0 { // it can have gone away and come back between two snapshots, and only a replay shows that
			fmt.Printf("%s at the first snapshot too, and at %d after it: now the time between them is replayed, the newest first\n", what, len(some))
			found := false
			for i := high; i > 0; i-- {
				if tried := high - i; tried == looks || time.Since(began) > longest {
					return fmt.Errorf("%s since %s at least; what came before was not looked at: -at HH:MM:SS asks about a moment there", what, clockTime(all[i].at))
				}
				window, err := between(rec.each, all[i-1], all[i])
				if err != nil {
					return err
				}
				if _, _, _, err = replayWatched(rec, window, network, v, t, 0, nil); err == nil {
					low, high, found = i-1, i, true
					break
				} else if err != errNoWrite {
					return fmt.Errorf("not proven: the time from %s to %s: %w", clockTime(all[i-1].at), clockTime(all[i].at), err)
				}
			}
			if !found {
				return fmt.Errorf("%s all the time from %s on: the change is older than %s", what, clockTime(all[0].at), covered)
			}
			if bad, err = valueAt(all[high]); err != nil {
				return err
			}
			forks++
		} else {
			fmt.Printf("%s at the first snapshot too, but not at %s: it went away and came back\n", what, clockTime(all[low].at))
		}
	}
	low, high, err = lately(low, high, func(i int) (bool, error) {
		value, err := valueAt(all[i])
		if err != nil && err != errNowhere {
			return false, err
		}
		if forks++; err != nil || !t.holds(value) {
			return false, nil
		}
		bad = value
		return true, nil
	})
	if err != nil {
		return err
	}
	from, to := all[low], all[high]
	fmt.Printf("%s from some moment between %s and %s (%d copies, %.1f s)\n", what, clockTime(from.at), clockTime(to.at), forks, time.Since(began).Seconds())

	window, err := between(rec.each, from, to)
	if err != nil {
		return err
	}
	truth, err := answerSheet(rec, to, network, *check)
	if err != nil {
		return err
	}
	ended := "the real machine did"
	if stops := slices.DeleteFunc(slices.Clone(every), func(p place) bool { return !p.Still || p.Astray != "" || p.at <= from.at || p.at >= to.at }); len(stops) > 0 {
		a, b, said, drop, err := finer(rec, window, stops, network, v, t, truth)
		defer drop()
		if err != nil {
			fmt.Printf("no shorter step is found, so all of this one is replayed with the variable watched: %v\n", err)
		} else {
			fmt.Println(said)
			if from, to = a, b; to.copied != nil {
				ended = "that copy stood there"
				if truth, err = answerSheet(rec, to, network, *check); err != nil {
					return err
				}
				if bad, err = valueAt(to); err != nil {
					return err
				}
			}
			if window, err = between(window.each, from, to); err != nil {
				return err
			}
			fmt.Printf("%s from some moment between %s and %s\n", what, clockTime(from.at), clockTime(to.at))
		}
	}
	var found []write
	left := leftOut{}
	for i := 1; i <= *times; i++ {
		w, o, m, err := replayWatched(rec, window, network, v, t, bad, &truth)
		if err != nil {
			return fmt.Errorf("not proven: replay %d of %d: %w (%s)", i, *times, err, o)
		}
		fmt.Printf("replay %d: %s; %s; %s\n", i, w.line(), o, m)
		found = append(found, w)
		left.also(m.Left)
	}
	w := found[0]
	on := func(w write) string {
		if w.input == nil {
			return ""
		}
		return w.input.words(window.log, w.given+1) // the agent counts a packet just after the server can have read it
	}
	for _, x := range found[1:] {
		if x.line() != w.line() || x.value != w.value {
			return errors.New("not proven: the replays do not agree")
		}
		if w.why == "" && x.why != "" || on(x) != on(w) {
			w.input, w.why = nil, "the replays do not agree on it"
		}
	}
	fmt.Printf("\n%s was set to %s by %s\n", name, v.show(w.value), w.line())
	for _, s := range w.stack {
		fmt.Println("   ", s)
	}
	if w.input != nil {
		fmt.Println("that thread was working on:", on(w))
	} else {
		fmt.Println("no request is named:", w.why)
	}
	against := "the same replies and the same writable memory, word for word"
	if *check != "" {
		against = "the same replies, the same writable memory, word for word, and the same answer to the check"
	}
	fmt.Printf("checked: %d of %d replays ended as %s: %s; %.1f s in all\n", *times, *times, ended, against, time.Since(began).Seconds())
	fmt.Print(left)
	if *without && (w.input == nil || !w.input.ip) {
		fmt.Println("no copy without a client: no client is named")
	} else if *without {
		value, gone, err := leaveOut(rec, window, network, v, w.input.who)
		if err != nil {
			return fmt.Errorf("the copy without that client: %w", err)
		}
		who := fmt.Sprintf("%s:%d", net.IP(w.input.who[:4]), binary.BigEndian.Uint16(w.input.who[4:]))
		fmt.Printf("one more copy got the same packets without the %d of %s and ran by itself: at its end %s is %s\n", gone, who, name, v.show(value))
		if t.holds(value) {
			fmt.Println("so without that client it is the same")
		} else {
			fmt.Println("so without that client it is not so")
		}
	}
	if *try != "" && to.Died != 0 {
		fmt.Println("no copy with another build: the server died, and -try compares only numbers")
	} else if *try != "" {
		fmt.Printf("for each of %d runs two more copies start the server anew at %s and get all %d packets up to %s, at the pace of then\n", *times, clockTime(all[0].at), to.n-all[0].n, clockTime(to.at))
		// Whether a number is wrong is asked of each build's own variable: a fix can change its type.
		wrong := func(nv variable, value uint64) (bool, error) {
			if asked == nil {
				return nv.show(value) == v.show(bad), nil
			}
			q, err := nv.test(asked[2], asked[3])
			return err == nil && q.holds(value), err
		}
		if from.ID != all[0].ID {
			if window, err = between(rec.each, all[0], to); err != nil {
				return err
			}
		}
		whole, _ := window.without([6]byte{}) // without nobody: a new server finds its own answers
		says, err := tryBuilds(*try, *times, wrong, func(build string) (variable, uint64, error) { return tryBuild(rec, whole, network, name, build) })
		if err != nil {
			return err
		}
		fmt.Println(says)
	}
	return nil
}

// tryBuilds says what the number is with the old build and with another one. Such copies order their threads and clients anew each time, so
// one run can go wrong or right by chance: all runs must agree. The old build goes first: only when it goes wrong again does the other
// one's number say anything.
func tryBuilds(build string, times int, wrong func(variable, uint64) (bool, error), run func(build string) (variable, uint64, error)) (string, error) {
	nothing, spoiled := "so nothing can be said about "+build+": ", 0
	for i := 1; i <= times; i++ {
		v, value, err := run("")
		if err != nil {
			return "", fmt.Errorf("nothing can be said about %s: the copy with the old build: %w", build, err)
		}
		fmt.Printf("run %d: with the old build it is %s\n", i, v.show(value))
		if bad, err := wrong(v, value); err != nil || !bad {
			return nothing + "the old build did not go wrong again", err
		}
		if v, value, err = run(build); err != nil {
			return "", fmt.Errorf("nothing can be said about %s: its copy: %w", build, err)
		}
		fmt.Printf("run %d: with %s it is %s\n", i, build, v.show(value))
		if bad, err := wrong(v, value); err != nil {
			return "", err
		} else if bad {
			spoiled++
		}
		if spoiled != 0 && spoiled != i {
			return fmt.Sprintf("%sit went wrong in %d of %d runs", nothing, spoiled, i), nil
		}
	}
	if spoiled > 0 {
		return "so with " + build + " it is the same", nil
	}
	return "so with " + build + " it is not so", nil
}

// tryBuild starts the server anew in a copy of the first snapshot, from another file if one is given, plays the window into it and
// gives the variable's value at the end. As in leaveOut, nothing but the value is claimed.
func tryBuild(rec recording, whole *window, network, name, build string) (v variable, value uint64, err error) {
	f, err := newFork(whole.from.ID, network)
	if err != nil {
		return v, 0, err
	}
	defer f.drop()
	if err := f.startAnew(rec.Token, build, whole.from.resumed); err != nil {
		return v, 0, err
	}
	if _, err := play(f, rec.Token, whole, 1); err != nil {
		return v, 0, err
	}
	if v, _, err = f.find(name, false); err != nil {
		return v, 0, err
	}
	value, err = f.peek(v)
	return v, value, err
}

// starting is how long a server may take to start anew and wait for clients.
const starting = 30 * time.Second

// startAnew ends the server in a fork and runs its command again, with a build in the place of its program if one is given.
func (f *fork) startAnew(token []byte, build string, resumed int64) error {
	if err := f.thaw(token); err != nil {
		return err
	}
	if build != "" {
		program, err := inside(f.id, "sh", "-c", `readlink "/proc/$(cat "$0")/exe"`, pidFile)
		if err != nil {
			return err
		}
		b, err := os.Open(build)
		if err != nil {
			return err
		}
		defer b.Close()
		if err := put(f.id, strings.TrimSpace(program), "755", b); err != nil {
			return err
		}
	}
	c, err := dial(f.address)
	if err != nil {
		return err
	}
	defer c.Close()
	if _, err := ask(c, token, message{kind: 'N', c: uint64(resumed)}, 'N', starting); err != nil {
		said, _ := inside(f.id, "tail", "-n", "5", runDir+"/log")
		return fmt.Errorf("the server does not start again: %w\n%s", err, strings.TrimSpace(said))
	}
	return nil
}

// leaveOut plays a window into a copy without one client's packets, and gives the variable's value at its end. There is no real
// machine to hold this copy against, so nothing but the value is claimed.
func leaveOut(rec recording, window *window, network string, v variable, who [6]byte) (value, gone uint64, err error) {
	f, err := newFork(window.from.ID, network)
	if err != nil {
		return 0, 0, err
	}
	defer f.drop()
	if err := f.thaw(rec.Token); err != nil { // from here on it asks its own kernel
		return 0, 0, err
	}
	left, gone := window.without(who)
	if _, err := play(f, rec.Token, left, 1); err != nil {
		return 0, 0, err
	}
	value, err = f.peek(v)
	return value, gone, err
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
// real machine did: same value, same replies, same memory, and the caller's check if there is one. Without a truth it only looks for
// a write.
func replayWatched(rec recording, window *window, network string, v variable, question test, end uint64, t *truth) (w write, o outcome, m *memoryVerdict, err error) {
	f, err := newFork(window.from.ID, network)
	if err != nil {
		return w, o, m, err
	}
	defer f.drop()
	if err := f.watch(v, question); err != nil {
		return w, o, m, err
	}
	if o, err = play(f, rec.Token, window, 1); err != nil {
		return w, o, m, err
	}
	value, err := f.peek(v)
	if err != nil {
		return w, o, m, err
	}
	if t != nil && value != end {
		return w, o, m, fmt.Errorf("the replay left %s, the real machine %s", v.show(value), v.show(end))
	}
	all, err := f.writes()
	if err != nil {
		return w, o, m, err
	}
	if t != nil {
		if m, err = f.against(*t, o, rec.Token); err != nil {
			return w, o, m, err
		}
	}
	i := since(all, question.holds)
	if i == len(all) {
		return w, o, m, errNoWrite
	}
	if all[i].both {
		return w, o, m, errors.New("two threads wrote it at the same moment, and nobody can tell which value came from which")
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

// onset is the last step in which a condition begins to hold, as finer comes by its stops one after the other.
type onset struct{ gone, open bool } // it did not hold at some stop; the stop where it holds after that is still to come

// counts says whether a stop is a new beginning of that step, or its end.
func (s *onset) counts(holds bool) bool {
	was := *s
	s.gone, s.open = s.gone || !holds, !holds
	return !holds || was.open
}

// finer looks into a long step, whose points in between are gone. It replays the step in one copy, without watching the variable, and stops at
// each place where a point was. There it reads the variable, and virtax takes a point of the copy: of the last place where the condition does
// not hold, and of the next one. These two are what ask goes on with. They are worth what the copy is worth, so the copy goes on to the
// end of the step and must be there what the real machine was.
func finer(rec recording, w *window, stops []place, network string, v variable, t test, end truth) (from, to place, said string, drop func(), err error) {
	from, to = w.from, w.to
	var points []string
	drop = func() { removePoints(points) }
	f, err := newFork(w.from.ID, network)
	if err != nil {
		return from, to, "", drop, err
	}
	defer f.drop()
	memory, err := memoryOf(f.id)
	if err != nil {
		return from, to, "", drop, err
	}
	so := func() (bool, error) {
		value, err := f.peek(v)
		if err == errNowhere {
			return false, nil
		}
		return t.holds(value), err
	}
	holds, err := so() // it can have gone away and come back between two stops
	if err != nil {
		return from, to, "", drop, err
	}
	s := onset{gone: !holds, open: !holds}
	began, here, all := time.Now(), w.from, outcome{}
	here.copied = &copied{w.from.e, w.sides}
	for _, next := range append(stops, w.to) {
		step, err := between(w.each, here, next)
		if err != nil {
			return from, to, "", drop, err
		}
		o, err := play(f, rec.Token, step, 1)
		all.add(o)
		if err != nil {
			return from, to, "", drop, fmt.Errorf("the copy that stops at %s: %w (%s)", clockTime(next.at), err, o)
		}
		if next.ID == w.to.ID {
			break
		}
		holds, err := so()
		if err != nil {
			return from, to, "", drop, err
		}
		next.copied = &o.left
		if s.counts(holds) {
			if why, err := tight(room(memory)); err != nil {
				return from, to, "", drop, err
			} else if why != "" {
				return from, to, "", drop, errors.New(why)
			}
			if !holds { // the ones before are of no use any more, and virtax holds only so many layers of a machine's memory
				removePoints(points)
				points = nil
			}
			if next.ID, err = takePoint(f.id, w.from.ID); err != nil {
				return from, to, "", drop, err
			}
			points = append(points, next.ID)
			if holds {
				to = next
			} else {
				from, to = next, w.to
			}
		}
		here = next
	}
	if !s.gone {
		return from, to, "", drop, errors.New("it went away and came back between two stops")
	}
	m, err := f.against(end, all, rec.Token)
	if err != nil {
		return from, to, "", drop, err
	}
	all.Took = time.Since(began)
	return from, to, fmt.Sprintf("a copy that stopped %d times in between ended as the real machine did: %s; %s", len(stops), all, m), drop, nil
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
		fmt.Printf("%d snapshots are not used: the server did not stand still there\n", moving)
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
	was := string(payload(b, s))
	b[len(b)-3] ^= 1
	binary.BigEndian.PutUint16(b[s.head+16:], 0)
	binary.BigEndian.PutUint16(b[s.head+16:], checksum(b, s.head))
	return fmt.Sprintf("packet %d of %s:%d from %.120q to %.120q", w.log[longest].n, net.IP(s.addr[:]), s.port, was, payload(b, s)), true
}
