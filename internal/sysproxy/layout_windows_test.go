//go:build windows

package sysproxy

import (
	"testing"
	"unsafe"
)

// The structs are passed straight to wininet.dll, so their layout must match
// the C definitions exactly.
func TestStructLayout(t *testing.T) {
	ptr := unsafe.Sizeof(uintptr(0))
	var o perConnOption
	var l perConnOptionList
	if ptr == 8 {
		if unsafe.Sizeof(o) != 16 || unsafe.Offsetof(o.value) != 8 {
			t.Fatalf("option: size %d offset %d", unsafe.Sizeof(o), unsafe.Offsetof(o.value))
		}
		if unsafe.Sizeof(l) != 32 || unsafe.Offsetof(l.connection) != 8 || unsafe.Offsetof(l.count) != 16 ||
			unsafe.Offsetof(l.errorIndex) != 20 || unsafe.Offsetof(l.options) != 24 {
			t.Fatalf("list layout wrong: size %d", unsafe.Sizeof(l))
		}
	} else {
		if unsafe.Sizeof(o) != 12 || unsafe.Offsetof(o.value) != 4 {
			t.Fatalf("option: size %d offset %d", unsafe.Sizeof(o), unsafe.Offsetof(o.value))
		}
		if unsafe.Sizeof(l) != 20 {
			t.Fatalf("list size %d", unsafe.Sizeof(l))
		}
	}
	var s uint16 = 'x'
	o.setString(&s)
	if o.stringPtr() != &s {
		t.Fatal("pointer round trip failed")
	}
	o.setDWORD(0x12345678)
	if o.dword() != 0x12345678 {
		t.Fatal("dword round trip failed")
	}
}

// TestRoundTrip changes the real proxy settings of the current user and puts
// them back. It runs only when explicitly requested.
func TestRoundTrip(t *testing.T) {
	if testing.Short() {
		t.Skip("short mode")
	}
	before, err := query()
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("before: %+v", before)
	m := NewManager(t.TempDir() + "/backup.json")
	if err := m.Enable("127.0.0.1:18080"); err != nil {
		t.Fatal(err)
	}
	during, err := query()
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("during: %+v", during)
	if during.Server != "127.0.0.1:18080" || during.Flags&FlagProxy == 0 {
		t.Fatalf("not applied: %+v", during)
	}
	if err := m.Disable(); err != nil {
		t.Fatal(err)
	}
	after, err := query()
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("after: %+v", after)
	if after.Server != before.Server || after.Flags&FlagProxy != before.Flags&FlagProxy {
		t.Fatalf("not restored: before %+v after %+v", before, after)
	}
}
