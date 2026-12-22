//go:build !linux

package scan

import "syscall"

// blockSize ist die Einheit, in der Statfs zählt. Außerhalb von Linux (zum
// Beispiel beim Entwickeln auf dem Mac) gibt es nur f_bsize.
func blockSize(st *syscall.Statfs_t) int64 {
	return int64(st.Bsize)
}
