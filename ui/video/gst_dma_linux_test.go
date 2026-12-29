//go:build linux && !android && (amd64 || arm64)

package video

import "testing"

func TestGstDMAReleaseDuringImport(t *testing.T) {
	ref, unref := gstMiniObjectRef, gstMiniObjectUnref
	defer func() { gstMiniObjectRef, gstMiniObjectUnref = ref, unref }()
	refs := 1
	gstMiniObjectRef = func(buf uintptr) uintptr { refs++; return buf }
	gstMiniObjectUnref = func(uintptr) { refs-- }
	d := &gstDMAFrame{buf: 1}
	f := gstFrame{dma: d}
	if !d.access(func() bool {
		f.releaseDMA()
		if refs != 1 {
			t.Fatalf("references during import = %d, want 1", refs)
		}
		return true
	}, nil) || refs != 0 {
		t.Fatalf("references after import = %d, want 0", refs)
	}
	f.dma = &gstDMAFrame{buf: 2}
	if d.access(nil, nil) {
		t.Fatal("expired picture accessed a reused slot")
	}
}
