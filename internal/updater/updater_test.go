package updater

import "testing"

func TestIntPtrEqual(t *testing.T) {
	one, alsoOne, two := 1, 1, 2
	if !intPtrEqual(nil, nil) {
		t.Error("nil == nil")
	}
	if intPtrEqual(&one, nil) || intPtrEqual(nil, &one) {
		t.Error("nil != value")
	}
	if !intPtrEqual(&one, &alsoOne) {
		t.Error("equal values")
	}
	if intPtrEqual(&one, &two) {
		t.Error("different values")
	}
}
