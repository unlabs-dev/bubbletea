//go:build darwin || dragonfly || freebsd || linux || netbsd || openbsd || solaris || aix

package tea

// maxDrainFlushes bounds how many poll+flush iterations drainInput performs.
// Terminal capability responses fit in one or two flushes; the cap exists only
// to guarantee shutdown can never be stalled by a terminal that streams input
// indefinitely.
const maxDrainFlushes = 8
