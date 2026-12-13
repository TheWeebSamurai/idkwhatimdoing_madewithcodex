//go:build unix

package agent

import "syscall"

func init() {
	statfs = func(path string, out *syscallStatfs) error {
		var s syscall.Statfs_t
		if err := syscall.Statfs(path, &s); err != nil {
			return err
		}
		out.Bavail, out.Bsize = s.Bavail, int64(s.Bsize)
		return nil
	}
}
