//go:build darwin

package skill_test

import (
	"bytes"
	"os"
	"syscall"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"
)

func openTestPTY(t *testing.T) (*os.File, *os.File) {
	t.Helper()
	master, err := os.OpenFile("/dev/ptmx", os.O_RDWR, 0)
	require.NoError(t, err)
	grant := func(request uintptr, argument uintptr) {
		_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, master.Fd(), request, argument)
		require.Zero(t, errno, "pty ioctl %#x failed", request)
	}
	grant(uintptr(unix.TIOCPTYGRANT), 0)
	grant(uintptr(unix.TIOCPTYUNLK), 0)
	var name [128]byte
	grant(uintptr(unix.TIOCPTYGNAME), uintptr(unsafe.Pointer(&name[0])))
	end := bytes.IndexByte(name[:], 0)
	if end < 0 {
		end = len(name)
	}
	slave, err := os.OpenFile(string(name[:end]), os.O_RDWR, 0)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = slave.Close()
		_ = master.Close()
	})
	return master, slave
}
