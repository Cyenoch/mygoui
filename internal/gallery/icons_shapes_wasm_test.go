//go:build js && wasm

package gallery

import (
	"math"
	"slices"
	"strings"
	"syscall/js"
	"testing"
	"time"

	"github.com/Cyenoch/mygoui/internal/gallery/iconmatch"
)

func TestShapeWorker(t *testing.T) {
	global := js.Global()
	for _, k := range []string{"Worker", "OffscreenCanvas", "Path2D", "instance", "URL"} {
		old := global.Get(k)
		t.Cleanup(func() { global.Set(k, old) })
	}
	global.Set("Worker", global.Get("Function").New(`return class {
 constructor(src){if (URL.blocked) throw new Error('CSP'); globalThis.instance=this; this.src=src}
 postMessage(data){this.sent=data}
 terminate(){this.stopped=!this.onmessage && !this.onerror && !this.onmessageerror}
 reply(){this.onmessage({data:{indices:new Uint8Array(4), descriptors:new Uint8Array(65).fill(1),fallbackIndices:new Uint8Array([1,0,0,0])}})}
 }`).Invoke())
	global.Set("Path2D", global.Get("Function"))
	pack := &iconPack{Prefix: "test", Icons: map[string]iconData{"a": {Body: `<rect width="8" height="8"/>`}, "b": {Body: `<defs><circle id="c" r="4" cx="8" cy="8"/></defs><use href="#c"/>`}}}
	c := pack.index()
	for _, mode := range []string{"unsupported", "blocked", "cancel", "error", "mixed"} {
		t.Run(mode, func(t *testing.T) {
			urls := global.Get("Function").New(`return {
 revoked:[], createObjectURL(){return 'blob:shapes'}, revokeObjectURL(src){this.revoked.push(src)}
 }`).Invoke()
			urls.Set("blocked", mode == "blocked")
			global.Set("URL", urls)
			revoked := urls.Get("revoked")
			global.Set("OffscreenCanvas", global.Get("Function"))
			if mode == "unsupported" {
				global.Set("OffscreenCanvas", js.Undefined())
			}
			j := &shapeJob{iconStudio: &iconStudio{iconIndex: c}, index: iconmatch.NewDynamic(2, strings.Repeat("a", 64)), pending: []int{0, 1}, progress: func(bool) {}}
			started := j.start()
			if started != (mode != "unsupported" && mode != "blocked") {
				t.Fatal("wrong capability selection")
			}
			if started && revoked.Length() != 0 {
				t.Fatal("worker script revoked before loading")
			}
			if mode == "blocked" && (revoked.Length() != 1 || revoked.Index(0).String() != "blob:shapes") {
				t.Fatal("constructor failure leaked worker script")
			}
			frame := func() { j.step(time.Now().Add(time.Second)) }
			frame()
			if started {
				w := global.Get("instance")
				if w.Get("sent").Length() != 4 {
					t.Fatal("missing batch")
				}
				switch mode {
				case "mixed":
					w.Call("reply")
				case "error":
					w.Call("onerror")
				case "cancel":
					j.cancel()
				}
				if revoked.Length() != 1 || !revoked.Index(0).Equal(w.Get("src")) {
					t.Fatal("first reply or shutdown must revoke the worker script")
				}
				if mode != "cancel" {
					frame()
				}
				j.cancel()
				if revoked.Length() != 1 {
					t.Fatal("worker script revoked twice")
				}
				if !w.Get("stopped").Bool() {
					t.Fatal("worker terminated with active listeners")
				}
			}
			if mode != "cancel" {
				if j.index.ReadyCount() != 2 || j.index.Skipped() != 0 {
					t.Fatal("fallback lost descriptors")
				}
				if (j.index.Bytes()[71] == 1) != (mode == "mixed") {
					t.Fatal("worker descriptor replaced or lost")
				}
			}
		})
	}
}

func TestShapeWorkerWideIndices(t *testing.T) {
	data := js.Global().Get("Uint32Array").New([]any{65535, 65536, 70001})
	got := workerIndices(js.Global().Get("Uint8Array").New(data.Get("buffer")))
	if !slices.Equal(got, []int{65535, 65536, 70001}) {
		t.Fatalf("worker indices truncated: %v", got)
	}
}

// Serve unmodified Iconify json/{prefix}.json snapshots next to the browser
// test runner and set window.shapeFixtures to that directory URL.
func TestBrowserShapeParity(t *testing.T) {
	base := js.Global().Get("shapeFixtures")
	if !base.Truthy() {
		t.Skip("requires browser and Iconify fixtures")
	}
	for _, prefix := range []string{"heroicons", "tabler", "mdi"} {
		t.Run(prefix, func(t *testing.T) {
			response, err := await(js.Global().Call("fetch", base.String()+prefix+".json"))
			if err != nil {
				t.Fatal(err)
			}
			text, err := await(response.Call("text"))
			if err != nil {
				t.Fatal(err)
			}
			p, err := decodePack(prefix, []byte(text.String()))
			if err != nil {
				t.Fatal(err)
			}
			const n = 128
			all := p.index().ids
			c := &iconIndex{pack: p}
			var pending []int
			for i := range n {
				c.ids = append(c.ids, all[i*len(all)/n])
				pending = append(pending, i)
			}
			idx := iconmatch.NewDynamic(n, strings.Repeat("0", 64))
			j := &shapeJob{iconStudio: &iconStudio{iconIndex: c}, index: idx, pending: pending, progress: func(worker bool) {
				if !worker {
					t.Fatal("worker failed")
				}
			}}
			if !j.start() {
				t.Fatal("worker unavailable")
			}
			defer j.cancel()
			for until := time.Now().Add(10 * time.Second); idx.ReadyCount() < n; {
				if time.Now().After(until) {
					t.Fatal("worker timed out")
				}
				j.step(until)
				time.Sleep(time.Millisecond)
			}
			var cosine float64
			hits, overlap := 0, 0
			reference := iconmatch.NewDynamic(n, strings.Repeat("0", 64))
			for i := range n {
				reference.Append([]int{i}, []iconmatch.Descriptor{c.describe(i)})
			}
			for i, id := range c.ids {
				d, err := p.draw(id)
				if err != nil {
					t.Fatal(id, err)
				}
				img := iconmatch.Alpha(d.svg.Image(96, 96, nil))
				goDesc := img.Describe()
				jsDesc := idx.Bytes()[71+i*65:]
				var dot, aa, bb float64
				for k := range 256 {
					a := float64(goDesc[k/4] >> (2 * (k % 4)) & 3)
					b := float64(jsDesc[k/4] >> (2 * (k % 4)) & 3)
					dot += a * b
					aa += a * a
					bb += b * b
				}
				if aa*bb == 0 {
					t.Fatal("empty descriptor", id)
				}
				cosine += dot / math.Sqrt(aa*bb)
				top := idx.Match(&img, nil)[:5]
				if slices.Contains(top, i) {
					hits++
				}
				for _, id := range reference.Match(&img, nil)[:5] {
					if slices.Contains(top, id) {
						overlap++
					}
				}
			}
			t.Logf("mean cosine %.5f, Go query in worker top 5: %d/%d, top-5 overlap %d/%d", cosine/n, hits, n, overlap, 5*n)
			if cosine/n < .97 || hits < n*95/100 || overlap < 4*n {
				t.Error("worker ranking diverged from Go")
			}
		})
	}
}
