package gallery

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"iter"
	"sync"
	"time"

	"github.com/Cyenoch/mygostack/ai"
	"github.com/egoist/mygo"
)

type gallerySSEChunk struct {
	raw   []byte
	delay time.Duration
}

type gallerySSEReader struct {
	ctx    context.Context
	chunks []gallerySSEChunk
	idx    int
	off    int
}

func (r *gallerySSEReader) Read(p []byte) (int, error) {
	if r.idx >= len(r.chunks) {
		return 0, io.EOF
	}
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	cur := r.chunks[r.idx]
	if r.off == 0 && cur.delay > 0 {
		timer := time.NewTimer(cur.delay)
		select {
		case <-r.ctx.Done():
			timer.Stop()
			return 0, r.ctx.Err()
		case <-timer.C:
		}
	}
	n := copy(p, cur.raw[r.off:])
	r.off += n
	if r.off >= len(cur.raw) {
		r.idx++
		r.off = 0
	}
	return n, nil
}

func encodeGallerySSEEvent(id string, ev ai.Event) []byte {
	payload, err := json.Marshal(ev)
	if err != nil {
		panic(err)
	}
	var buf bytes.Buffer
	if id != "" {
		buf.WriteString("id: ")
		buf.WriteString(id)
		buf.WriteByte('\n')
	}
	buf.WriteString("data: ")
	buf.Write(payload)
	buf.WriteString("\n\n")
	return buf.Bytes()
}

func streamGallerySSE(ctx context.Context, chunks []gallerySSEChunk) iter.Seq2[ai.Event, error] {
	return ai.DecodeSSEEvents(ai.ReadSSE(ctx, &gallerySSEReader{
		ctx:    ctx,
		chunks: chunks,
	}))
}

type galleryStreamMode struct {
	stepDelay time.Duration
	headless  bool
}

var (
	galleryStreamOverrideMu sync.RWMutex
	galleryStreamOverrideFn func() (galleryStreamMode, bool)
)

// captureGalleryStreamMode reads mygo.CurrentWindow() once on the UI main thread
// during view setup so background transport goroutines never query it off-thread.
func captureGalleryStreamMode() galleryStreamMode {
	galleryStreamOverrideMu.RLock()
	fn := galleryStreamOverrideFn
	galleryStreamOverrideMu.RUnlock()
	if fn != nil {
		if mode, ok := fn(); ok {
			return mode
		}
	}
	if mygo.CurrentWindow() == nil {
		return galleryStreamMode{stepDelay: 0, headless: true}
	}
	return galleryStreamMode{stepDelay: 14 * time.Millisecond, headless: false}
}

func (m galleryStreamMode) settle(sess *ai.Session) {
	if m.headless && sess != nil {
		_ = sess.Wait(context.Background())
	}
}
