package depute

import (
	"context"
	"io"
	"testing"

	depute "github.com/ipni/depute/api/v0"
	"github.com/multiformats/go-multihash"
	"google.golang.org/grpc"
)

type mockNotifyStream struct {
	grpc.ServerStream
	ctx  context.Context
	reqs []*depute.NotifyContent_Request
	idx  int
	resp *depute.NotifyContent_Response
}

func (m *mockNotifyStream) Context() context.Context { return m.ctx }

func (m *mockNotifyStream) Recv() (*depute.NotifyContent_Request, error) {
	if m.idx >= len(m.reqs) {
		return nil, io.EOF
	}
	req := m.reqs[m.idx]
	m.idx++
	return req, nil
}

func (m *mockNotifyStream) SendAndClose(resp *depute.NotifyContent_Response) error {
	m.resp = resp
	return nil
}

func TestNotifyContentInitializesChunker(t *testing.T) {
	d, err := New(WithHTTPListenAddr("127.0.0.1:0"), WithNoPubsubAnnounce(true))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer func() { _ = d.Shutdown(context.Background()) }()

	mh, err := multihash.Sum([]byte("hello depute"), multihash.SHA2_256, -1)
	if err != nil {
		t.Fatalf("multihash.Sum: %v", err)
	}
	stream := &mockNotifyStream{
		ctx: context.Background(),
		reqs: []*depute.NotifyContent_Request{
			{Multihash: &depute.Multihash{Value: mh}},
		},
	}
	if err := d.NotifyContent(stream); err != nil {
		t.Fatalf("NotifyContent: %v", err)
	}
	if stream.resp == nil || stream.resp.Link == nil {
		t.Fatalf("expected non-nil Link response, got %#v", stream.resp)
	}
}
