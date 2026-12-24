package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"time"
)

// vx runs virtax's own command, which knows the cluster and the caller's key. When virtax is short of room or a point
// has too many layers, the command would wait for ever; whodunit does not.
func vx(in io.Reader, args ...string) (string, error) {
	ctx, stop := context.WithTimeout(context.Background(), time.Minute)
	defer stop()
	c := exec.CommandContext(ctx, "vx", args...)
	var out, bad bytes.Buffer
	c.Stdin, c.Stdout, c.Stderr = in, &out, &bad
	c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} // Ctrl-C is for whodunit, which cleans up with this very command
	if err := c.Run(); err != nil {
		return out.String(), fmt.Errorf("vx %s: %w: %s", strings.Join(args[:min(3, len(args))], " "), err, strings.TrimSpace(bad.String()))
	}
	return out.String(), nil
}

func vxJSON(into any, args ...string) error {
	out, err := vx(nil, append(args, "--json")...)
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(out), into)
}

type named struct {
	ID     string            `json:"id"`
	Name   string            `json:"name"`
	Labels map[string]string `json:"labels"`
}

// label is on all that whodunit makes: on a point it names the recording, on a fork and its disk their point.
const label = "whodunit"

// inside runs a command in a machine and gives back what it wrote.
func inside(machine string, command ...string) (string, error) {
	return vx(nil, append([]string{"machine", "exec", "--no-terminal", machine, "--"}, command...)...)
}

// put writes a file in a machine.
func put(machine, path, mode string, from io.Reader) error {
	_, err := vx(from, "machine", "exec", "--no-terminal", "--input", machine, "--", "sh", "-c", `cat > "$0.new" && chmod `+mode+` "$0.new" && mv "$0.new" "$0"`, path)
	return err
}

var tenth = regexp.MustCompile(`"address"\s*:\s*"(10\.[0-9.]+)`)

func addressOf(machine string) (string, error) {
	out, err := vx(nil, "machine", "get", machine, "--json")
	if err != nil {
		return "", err
	}
	m := tenth.FindStringSubmatch(out)
	if m == nil {
		return "", errors.New("the machine has no address on a network: " + machine)
	}
	return m[1], nil
}

// pastNetwork is where forks live: a network with nobody else on it. What a fork says goes to the replayer only.
const pastName = "whodunit-past"

func pastNetwork() (string, error) {
	var all struct {
		Networks []named `json:"networks"`
	}
	if err := vxJSON(&all, "network", "list"); err != nil {
		return "", err
	}
	for _, n := range all.Networks {
		if n.Name == pastName {
			return n.ID, nil
		}
	}
	var made named
	err := vxJSON(&made, "network", "create", "--name", pastName)
	return made.ID, err
}

// A fork is the machine as it was at a point, running on its own, its gate shut.
type fork struct{ id, address string }

// changing is held while a fork is made or dropped. A question that is stopped takes it for good, so no fork is made
// after the sweep.
var changing sync.Mutex

func newFork(point, network string) (*fork, error) {
	changing.Lock()
	defer changing.Unlock()
	var p struct {
		Disks []struct {
			Disk string `json:"disk"`
		} `json:"disks"`
	}
	if err := vxJSON(&p, "point", "get", point); err != nil {
		return nil, err
	}
	if len(p.Disks) == 0 {
		return nil, errors.New("the snapshot has no disk: " + point)
	}
	var disk, made named
	if err := vxJSON(&disk, "disk", "copy", p.Disks[0].Disk, "--name", "whodunit-fork", "--label", label+"="+point); err != nil {
		return nil, err
	}
	if _, err := vx(nil, "disk", "wait", disk.ID); err != nil {
		return nil, err
	}
	if err := vxJSON(&made, "machine", "create", disk.ID, "--point", point, "--name", "whodunit-fork", "--label", label+"="+point, "--net", "eth0="+network, "--egress", "eth0=none", "--wait"); err != nil {
		vx(nil, "disk", "remove", disk.ID)
		return nil, err
	}
	address, err := addressOf(made.ID)
	if err != nil {
		(&fork{id: made.ID}).remove()
		return nil, err
	}
	return &fork{made.ID, address}, nil
}

func (f *fork) drop() {
	changing.Lock()
	defer changing.Unlock()
	f.remove()
}

func (f *fork) remove() {
	if _, err := vx(nil, "machine", "stop", f.id, "--force", "--wait"); err != nil {
		fmt.Fprintln(os.Stderr, "whodunit: a copy is left behind:", err)
		return
	}
	if _, err := vx(nil, "machine", "remove", f.id, "--disks", "boot"); err != nil {
		fmt.Fprintln(os.Stderr, "whodunit: a copy is left behind:", err)
	}
}

// sweep removes the forks of these points, the points taken of forks, the forks of those, and the disks that were to be one's: what a
// killed question leaves behind.
func sweep(points []place) {
	of := map[string]bool{}
	for _, p := range points {
		of[p.ID] = true
	}
	var there struct {
		Points   []named `json:"points"`
		Machines []named `json:"machines"`
		Disks    []named `json:"disks"`
	}
	if err := vxJSON(&there, "point", "list"); err != nil {
		fmt.Fprintln(os.Stderr, "whodunit:", err)
	}
	var copies []string
	for _, p := range there.Points {
		if of[p.Labels[label]] {
			copies = append(copies, p.ID)
		}
	}
	for _, p := range copies {
		of[p] = true
	}
	if err := vxJSON(&there, "machine", "list"); err != nil {
		fmt.Fprintln(os.Stderr, "whodunit:", err)
	}
	for _, m := range there.Machines {
		if of[m.Labels[label]] {
			(&fork{id: m.ID}).remove()
		}
	}
	if err := vxJSON(&there, "disk", "list"); err != nil {
		fmt.Fprintln(os.Stderr, "whodunit:", err)
	}
	for _, d := range there.Disks {
		if of[d.Labels[label]] {
			vx(nil, "disk", "remove", d.ID)
		}
	}
	removePoints(copies)
}

// sweepWhenStopped is for Ctrl-C, kill and a terminal that is closed: they end a question, and its forks must go with it.
func sweepWhenStopped(points []place) {
	told := make(chan os.Signal, 1)
	signal.Notify(told, os.Interrupt, syscall.SIGTERM)
	if !signal.Ignored(syscall.SIGHUP) { // nohup
		signal.Notify(told, syscall.SIGHUP)
	}
	go func() {
		<-told
		changing.Lock()
		sweep(points)
		os.Exit(130)
	}()
}

// thaw lets the server in a fork run. It has been frozen since the fork began, so that time does not change it.
func (f *fork) thaw(token []byte) error {
	c, err := dial(f.address)
	if err != nil {
		return err
	}
	defer c.Close()
	_, err = ask(c, token, message{kind: 'T'}, 'T', 10*time.Second)
	return err
}
