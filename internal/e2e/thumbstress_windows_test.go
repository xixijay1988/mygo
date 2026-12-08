//go:build windows && (amd64 || arm64)

package e2e

import (
	"bytes"
	"image"
	"image/png"
	"testing"
	"time"

	"github.com/egoist/mygo"
	win "github.com/egoist/mygo/internal/windows"
)

func TestThumbBarStress(t *testing.T) {
	icon := func() []byte {
		var b bytes.Buffer
		img := image.NewRGBA(image.Rect(0, 0, 32, 32))
		for i := range img.Pix {
			img.Pix[i] = 200
		}
		png.Encode(&b, img)
		return b.Bytes()
	}()
	for _, others := range []int{0, 3} {
		var ws []*mygo.Window
		for range others {
			o := mygo.NewWindow(mygo.WindowOptions{Title: "Other", Width: 200, Height: 100})
			o.Show()
			ws = append(ws, o)
		}
		w := mygo.NewWindow(mygo.WindowOptions{Title: "ThumbBar", Width: 300, Height: 200})
		if err := w.SetThumbBar([]mygo.ThumbButton{{Icon: icon, ToolTip: "A"}, {Icon: icon, ToolTip: "B"}}); err != nil {
			t.Fatal(err)
		}
		w.Show()
		live := func() bool {
			var ok bool
			mygo.RunOnMain(func() { ok = win.TestThumbBarLive(w.NativeHandle()) })
			return ok
		}
		probe := func() string {
			var s string
			mygo.RunOnMain(func() { s = win.TestThumbBarProbe(w.NativeHandle()) })
			return s
		}
		eventually(t, "live", live)
		lost := 0
		for i := range 100 {
			w.SetSkipTaskbar(true)
			w.SetSkipTaskbar(false)
			deadline := time.Now().Add(5 * time.Second)
			for !live() && time.Now().Before(deadline) {
				time.Sleep(5 * time.Millisecond)
			}
			if !live() {
				lost++
				t.Logf("others %d iter %d: lost; probe %s", others, i, probe())
				eventually(t, "live after probe", live)
			}
		}
		t.Logf("others %d: lost %d of 100", others, lost)
		w.Destroy()
		for _, o := range ws {
			o.Destroy()
		}
	}
}
