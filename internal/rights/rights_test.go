package rights

import (
	"bytes"
	"testing"
)

func TestDateimerkmalErlaubtNurDasLeserecht(t *testing.T) {
	want := []byte{0, 0, 0, 2, 4, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
	if got := FileCapability(); !bytes.Equal(got, want) {
		t.Errorf("Dateimerkmal = %v, erwartet %v", got, want)
	}
}
