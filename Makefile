whodunit: shim/shim.so watch.py $(wildcard *.go)
	CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o $@ .

shim/shim.so: shim/shim.c
	gcc -shared -fPIC -O2 -Wall -Wextra -Wno-unused-parameter -ffreestanding -fno-stack-protector -fno-builtin \
	  -fvisibility=hidden -nostdlib -Wl,-soname,whodunit-shim.so -o $@ $<

test: shim/shim.so
	go vet ./... && go test ./...

demo: whodunit
	bash examples/demo.sh

.PHONY: test demo
