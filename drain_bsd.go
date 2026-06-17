//go:build darwin || dragonfly || freebsd || netbsd || openbsd

package tea

import "golang.org/x/sys/unix"

// drainInput discards any pending input on the TTY. It is called during
// shutdown to remove unsolicited terminal responses (e.g. DECRPM replies to
// mode 2026/2027 queries) that arrived after the input reader was cancelled.
// Without this, those bytes are read by the user's shell after exit and
// printed as garbage characters. See issue #1590.
//
// Only input that has already arrived is discarded. A non-blocking poll gates
// each flush, so a clean shutdown with an empty input buffer returns
// immediately without adding latency.
func (p *Program) drainInput() {
	if p.ttyInput == nil {
		return
	}
	fd := int(p.ttyInput.Fd())
	fds := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}} //nolint:gosec // tty fd never overflows int32

	for i := 0; i < maxDrainFlushes; i++ {
		// Non-blocking check: is anything pending right now? If not, the buffer
		// is empty and there is nothing left to drain.
		n, err := unix.Poll(fds, 0)
		if err != nil || n <= 0 {
			return
		}
		// FREAD (1) tells TIOCFLUSH to discard the read queue only.
		_ = unix.IoctlSetPointerInt(fd, unix.TIOCFLUSH, 1)
	}
}
