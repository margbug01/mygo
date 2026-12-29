package video

import (
	"errors"
	"testing"
	"time"
	"unsafe"

	"github.com/egoist/mygo/internal/media"
)

// A stream reports how full its buffer is after it failed too. Pausing the
// failed pipeline then can block in GStreamer for good, with the lock the
// window's thread takes for Position.
func TestGstFailedLeavesPipelineAlone(t *testing.T) {
	oldState, oldPercent, oldStats, oldPosition := gstElementSetState, gstMessageParseBuffering, gstMessageParseBufferingStats, gstElementQueryPosition
	block, done := make(chan struct{}), make(chan struct{})
	gstElementSetState = func(uintptr, int32) int32 { <-block; return 1 }
	gstMessageParseBuffering = func(_ uintptr, p *int32) { *p = 40 }
	gstMessageParseBufferingStats = func(uintptr, *int32, *int32, *int32, *int64) {}
	gstElementQueryPosition = func(uintptr, int32, *int64) bool { return false }
	t.Cleanup(func() {
		close(block)
		<-done
		gstElementSetState, gstMessageParseBuffering, gstMessageParseBufferingStats, gstElementQueryPosition = oldState, oldPercent, oldStats, oldPosition
	})
	e := &gstEngine{prerolled: true, playing: true, wantPlay: true, state: media.Failed, err: errors.New("video: Internal data stream error."), lastPosNs: int64(3 * time.Second)}
	var msg [128]byte
	go func() {
		e.handle(uintptr(unsafe.Pointer(&msg)), gstMessageBuffering)
		close(done)
	}()
	time.Sleep(50 * time.Millisecond)
	at := make(chan time.Duration, 1)
	go func() { e.Seek(9 * time.Second); at <- e.Position() }()
	select {
	case got := <-at:
		if got != 3*time.Second {
			t.Fatalf("position %v, want 3s", got)
		}
	case <-time.After(time.Second):
		t.Error("Position waits for a pause of the failed pipeline")
	}
}
