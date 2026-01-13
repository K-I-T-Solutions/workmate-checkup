//go:build linux
// +build linux

package disk

import "syscall"

func getUsage(mountpoint string) (totalGB uint64, freeGB uint64, err error) {
	var stat syscall.Statfs_t
	err = syscall.Statfs(mountpoint, &stat)
	if err != nil {
		return 0, 0, err
	}

	total := stat.Blocks * uint64(stat.Bsize)
	free := stat.Bavail * uint64(stat.Bsize)

	totalGB = total / (1024 * 1024 * 1024)
	freeGB = free / (1024 * 1024 * 1024)

	return totalGB, freeGB, nil
}
