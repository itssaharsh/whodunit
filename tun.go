package main

import (
	"encoding/binary"
	"fmt"
	"unsafe"

	"golang.org/x/sys/unix"
)

const (
	serverSide = "10.9.0.2" // the recorded server
	worldSide  = "10.9.0.1" // everybody else
	device     = "whodunit0"
)

// openTUN makes the device in the calling thread's network namespace, gives it the address and brings it up.
func openTUN(address string) (int, error) {
	fd, err := unix.Open("/dev/net/tun", unix.O_RDWR|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		return -1, fmt.Errorf("/dev/net/tun: %w", err)
	}
	ifr := func() *unix.Ifreq { r, _ := unix.NewIfreq(device); return r }
	r := ifr()
	r.SetUint16(unix.IFF_TUN | unix.IFF_NO_PI)
	if err := unix.IoctlIfreq(fd, unix.TUNSETIFF, r); err != nil {
		return -1, fmt.Errorf("making %s (root is needed): %w", device, err)
	}
	s, err := unix.Socket(unix.AF_INET, unix.SOCK_DGRAM|unix.SOCK_CLOEXEC, 0)
	if err != nil {
		return -1, err
	}
	defer unix.Close(s)
	var ip [4]byte
	fmt.Sscanf(address, "%d.%d.%d.%d", &ip[0], &ip[1], &ip[2], &ip[3])
	for _, set := range []struct {
		what uint
		fill func(*unix.Ifreq)
	}{
		{unix.SIOCSIFADDR, func(r *unix.Ifreq) { r.SetInet4Addr(ip[:]) }},
		{unix.SIOCSIFNETMASK, func(r *unix.Ifreq) { r.SetInet4Addr([]byte{255, 255, 255, 0}) }},
		{unix.SIOCSIFMTU, func(r *unix.Ifreq) { r.SetUint32(mtu) }},
		{unix.SIOCSIFTXQLEN, func(r *unix.Ifreq) { r.SetUint32(10000) }}, // it has to hold what is said while the gate is shut
		{unix.SIOCSIFFLAGS, func(r *unix.Ifreq) { r.SetUint16(unix.IFF_UP | unix.IFF_RUNNING) }},
	} {
		r := ifr()
		set.fill(r)
		if err := unix.IoctlIfreq(s, set.what, r); err != nil {
			return -1, fmt.Errorf("setting up %s (ioctl %#x): %w", device, set.what, err)
		}
	}
	return fd, nil
}

// loopbackUp brings up lo in a new network namespace.
func loopbackUp() error {
	s, err := unix.Socket(unix.AF_INET, unix.SOCK_DGRAM|unix.SOCK_CLOEXEC, 0)
	if err != nil {
		return err
	}
	defer unix.Close(s)
	r, _ := unix.NewIfreq("lo")
	r.SetUint16(unix.IFF_UP)
	return unix.IoctlIfreq(s, unix.SIOCSIFFLAGS, r)
}

// udpSocket is a non-blocking socket with room for bursts.
func udpSocket(port int) (int, error) {
	fd, err := unix.Socket(unix.AF_INET, unix.SOCK_DGRAM|unix.SOCK_NONBLOCK|unix.SOCK_CLOEXEC, 0)
	if err != nil {
		return -1, err
	}
	for _, o := range [][2]int{{unix.SO_RCVBUFFORCE, unix.SO_RCVBUF}, {unix.SO_SNDBUFFORCE, unix.SO_SNDBUF}} {
		if unix.SetsockoptInt(fd, unix.SOL_SOCKET, o[0], 16<<20) != nil {
			unix.SetsockoptInt(fd, unix.SOL_SOCKET, o[1], 16<<20) // without root: as far as the system allows
		}
	}
	return fd, unix.Bind(fd, &unix.SockaddrInet4{Port: port})
}

// clockWatch is a timer that wakes when somebody sets the clock. virtax sets it each time a machine runs on after
// a capture and each time a machine starts from a point, so it marks the end of a capture on both sides.
func clockWatch() (int, error) {
	fd, err := unix.TimerfdCreate(unix.CLOCK_REALTIME, unix.TFD_NONBLOCK|unix.TFD_CLOEXEC)
	if err != nil {
		return -1, err
	}
	return fd, rearm(fd)
}

func rearm(fd int) error {
	far := unix.ItimerSpec{Value: unix.Timespec{Sec: 1 << 34}}
	if err := unix.TimerfdSettime(fd, unix.TFD_TIMER_ABSTIME|unix.TFD_TIMER_CANCEL_ON_SET, &far, nil); err != nil && err != unix.ECANCELED {
		return err
	}
	var b [8]byte
	unix.Read(fd, b[:]) // forgets a change that came before
	return nil
}

func now(clock int32) int64 {
	var t unix.Timespec
	unix.ClockGettime(clock, &t)
	return t.Nano()
}

// shared maps a small file that others in the machine may read while the agent writes it.
func shared(path string) (*uint64, error) {
	fd, err := unix.Open(path, unix.O_RDWR|unix.O_CREAT|unix.O_TRUNC, 0o644)
	if err != nil {
		return nil, err
	}
	defer unix.Close(fd)
	if err := unix.Ftruncate(fd, 8); err != nil {
		return nil, err
	}
	b, err := unix.Mmap(fd, 0, 8, unix.PROT_READ|unix.PROT_WRITE, unix.MAP_SHARED)
	if err != nil {
		return nil, err
	}
	binary.LittleEndian.PutUint64(b, 0)
	return (*uint64)(unsafe.Pointer(&b[0])), nil
}
