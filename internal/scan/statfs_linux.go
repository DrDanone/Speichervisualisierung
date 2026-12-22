package scan

import "syscall"

// blockSize ist die Einheit, in der Statfs zählt. Linux nennt sie f_frsize;
// df rechnet ebenso damit und nur ersatzweise mit f_bsize.
func blockSize(st *syscall.Statfs_t) int64 {
	if st.Frsize > 0 {
		return st.Frsize
	}
	return st.Bsize
}
