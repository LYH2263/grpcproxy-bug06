package grpcproxy_test

import (
	"bytes"
	"context"
	"testing"

	"github.com/LYH2263/go-grpcproxy/internal/frame"
)

func TestBug06_ReadFrameLimitedRejectsPartial(t *testing.T) {
	codec := frame.NewCodec(frame.NewPool(), 4096)
	payload := []byte("this-payload-is-too-long-for-limit")
	var buf bytes.Buffer
	_ = codec.Encode(context.Background(), &frame.Frame{StreamID: 1, Seq: 1, Flags: frame.FlagData, Payload: payload}, &buf)
	r := frame.NewReader(codec, bytes.NewReader(buf.Bytes()))
	f, err := r.ReadFrameLimited(context.Background(), 8)
	if err == nil && f != nil && len(f.Payload) == len(payload) {
		t.Fatal("expected error or rejection when payload exceeds maxBytes")
	}
	if err == nil && f != nil && len(f.Payload) < len(payload) {
		t.Fatalf("partial frame returned without error: got %d want error", len(f.Payload))
	}
}
