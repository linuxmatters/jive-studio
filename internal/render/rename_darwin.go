package render

import "golang.org/x/sys/unix"

func lockExport(fd int) error {
	return unix.Flock(fd, unix.LOCK_EX|unix.LOCK_NB)
}

func move(fd int, from, to string, swap bool) error {
	if swap {
		return unix.RenameatxNp(fd, from, fd, to, unix.RENAME_SWAP)
	}
	return unix.RenameatxNp(fd, from, fd, to, unix.RENAME_EXCL)
}
