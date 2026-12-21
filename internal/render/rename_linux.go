package render

import "golang.org/x/sys/unix"

// Players need not take advisory locks. A write lease also detects a
// regular open reader. Closing the descriptor releases both locks.
func lockExport(fd int) error {
	if err := unix.Flock(fd, unix.LOCK_EX|unix.LOCK_NB); err != nil {
		return err
	}
	_, err := unix.FcntlInt(uintptr(fd), unix.F_SETLEASE, unix.F_WRLCK)
	if err == unix.EINVAL || err == unix.EOPNOTSUPP {
		return nil // This filesystem provides only the advisory lock.
	}
	return err
}

func move(fd int, from, to string, swap bool) error {
	if swap {
		return unix.Renameat2(fd, from, fd, to, unix.RENAME_EXCHANGE)
	}
	return unix.Renameat2(fd, from, fd, to, unix.RENAME_NOREPLACE)
}
