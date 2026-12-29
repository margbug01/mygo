//go:build linux && !android && (amd64 || arm64)

package gl

import (
	"sync"

	"github.com/ebitengine/purego"
	"github.com/egoist/mygo/internal/scene"
)

func init() {
	var once sync.Once
	var display func() uintptr
	var create func(uintptr, uintptr, uint32, uintptr, *int32) uintptr
	var destroy func(uintptr, uintptr) uint32
	var bind func(uint32, uintptr)
	importNV12 = func(s *scene.Surface, w, h int, t *texture) bool {
		once.Do(func() {
			lib, err := purego.Dlopen("libEGL.so.1", purego.RTLD_NOW)
			if err != nil {
				return
			}
			getProc, _ := purego.Dlsym(lib, "eglGetProcAddress")
			current, _ := purego.Dlsym(lib, "eglGetCurrentDisplay")
			if getProc == 0 || current == 0 {
				return
			}
			var get func(string) uintptr
			purego.RegisterFunc(&get, getProc)
			purego.RegisterFunc(&display, current)
			c, d, b := get("eglCreateImageKHR"), get("eglDestroyImageKHR"), get("glEGLImageTargetTexture2DOES")
			if c == 0 || d == 0 || b == 0 {
				return
			}
			purego.RegisterFunc(&create, c)
			purego.RegisterFunc(&destroy, d)
			purego.RegisterFunc(&bind, b)
		})
		if bind == nil || s.Native == 0 {
			return false
		}
		d := display()
		if d == 0 {
			return false
		}
		// Import the linear MPP allocation as R8 luma and GR88 interleaved UV.
		plane := func(i int, tex uint32, width, height int, format int32) bool {
			const (
				eglWidth       = 0x3057
				eglHeight      = 0x3056
				eglLinuxDMABuf = 0x3270
				eglDRMFourCC   = 0x3271
				eglPlaneFD     = 0x3272
				eglPlaneOffset = 0x3273
				eglPlanePitch  = 0x3274
				eglNone        = 0x3038
			)
			attrs := [...]int32{
				eglWidth, int32(width), eglHeight, int32(height), eglDRMFourCC, format,
				eglPlaneFD, int32(s.Native - 1), eglPlaneOffset, int32(s.DMAOffsets[i]),
				eglPlanePitch, int32(s.Planes[i].Stride), eglNone,
			}
			im := create(d, 0, eglLinuxDMABuf, 0, &attrs[0])
			if im == 0 {
				return false
			}
			glBindTexture(glTexture2D, tex)
			bind(glTexture2D, im)
			t.imported = true
			destroy(d, im)
			return glGetError() == 0
		}
		return plane(0, t.tex, w, h, 0x20203852) && plane(1, t.chroma, (w+1)/2, (h+1)/2, 0x38385247)
	}
}
