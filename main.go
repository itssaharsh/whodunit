// whodunit: ask a server that is running who changed a value a minute ago, and get the line of code that did it.
package main

import (
	"fmt"
	"os"
)

func main() {
	commands := map[string]func([]string) error{
		"record": recordMain,
		"ask":    askMain,
		"prove":  proveMain,
		"forget": forgetMain,
		"agent":  agentMain, // these two run inside the machine
		"peek":   peekMain,
		"memory": memoryMain,
	}
	if len(os.Args) > 1 {
		if run := commands[os.Args[1]]; run != nil {
			if err := run(os.Args[2:]); err != nil {
				fmt.Fprintln(os.Stderr, "whodunit:", err)
				os.Exit(1)
			}
			return
		}
	}
	fmt.Fprint(os.Stderr, `whodunit record -machine ID -- SERVER [ARGS]   run a server under whodunit and record it
whodunit ask [-without] EXPRESSION             who gave this variable the value it has? And without that client?
whodunit ask -try FILE EXPRESSION              and with this build of the server, after the same packets?
whodunit prove [-check COMMAND]                replay every second and compare it with what really happened
whodunit forget                                remove the recording and its snapshots
`)
	os.Exit(2)
}
