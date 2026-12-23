package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestMissedBy(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "server")
	os.WriteFile(bin+".c", []byte(`#include <sys/select.h>
#include <stdlib.h>
#include <unistd.h>
int main(void) { fd_set s; FD_ZERO(&s); FD_SET(0, &s); return select(1, &s, 0, 0, 0) + read(0, &s, 1) + (int)arc4random(); }`), 0o600)
	if out, err := exec.Command("gcc", "-o", bin, bin+".c").CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	cmd := exec.Command(bin)
	in, _ := cmd.StdinPipe()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(200 * time.Millisecond)
	if all := missedBy(cmd.Process.Pid); !slices.Equal(all, []string{"arc4random", "select"}) { // read is written down
		t.Error("it can call", all)
	}
	in.Close()
	cmd.Wait()
}
