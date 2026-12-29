//go:build linux && !android && (amd64 || arm64)

package gl

import (
	"github.com/ebitengine/purego"
	"github.com/egoist/mygo/internal/scene"
	"log"
	"sync"
)

func init() {
	var once, okLog, failLog sync.Once
	var display func() uintptr
	var create func(uintptr, uintptr, uint32, uintptr, *int32) uintptr
	var destroy func(uintptr, uintptr) uint32
	var bind func(uint32, uintptr)
	importNV12 = func(s *scene.Surface, w, h int, y, uv uint32) bool {
		once.Do(func() {
			lib, err := purego.Dlopen("libEGL.so.1", purego.RTLD_NOW)
			if err != nil {
				return
			}
			var get func(string) uintptr
			purego.RegisterLibFunc(&get, lib, "eglGetProcAddress")
			purego.RegisterLibFunc(&display, lib, "eglGetCurrentDisplay")
			purego.RegisterFunc(&create, get("eglCreateImageKHR"))
			purego.RegisterFunc(&destroy, get("eglDestroyImageKHR"))
			purego.RegisterFunc(&bind, get("glEGLImageTargetTexture2DOES"))
		})
		if display != nil && s.Native != 0 {
			d := display()
			// Import the linear MPP allocation as R8 luma and GR88 interleaved UV.
			plane := func(i int, tex uint32, width, height int, format int32) bool {
				attrs := [...]int32{0x3057, int32(width), 0x3056, int32(height), 0x3271, format, 0x3272, int32(s.Native - 1), 0x3273, int32(s.DMAOffsets[i]), 0x3274, int32(s.Planes[i].Stride), 0x3038}
				im := create(d, 0, 0x3270, 0, &attrs[0])
				if im == 0 {
					return false
				}
				glBindTexture(glTexture2D, tex)
				bind(glTexture2D, im)
				destroy(d, im)
				return glGetError() == 0
			}
			if plane(0, y, w, h, 0x20203852) && plane(1, uv, (w+1)/2, (h+1)/2, 0x38385247) {
				okLog.Do(func() {
					log.Printf("RK: NV12 DMA-BUF imported %dx%d strides %d/%d", w, h, s.Planes[0].Stride, s.Planes[1].Stride)
				})
				return true
			}
		}
		failLog.Do(func() { log.Printf("RK: CPU upload, native=%d", s.Native) })
		return false
	}
}
