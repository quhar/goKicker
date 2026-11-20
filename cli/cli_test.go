package cli

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	pb "kucharczyk.im/goKicker/proto"
)

type fakeRunner struct {
	entries map[string]*pb.Entry
}

func (f *fakeRunner) List(_ context.Context, prefix string) ([]*pb.Entry, error) {
	var out []*pb.Entry
	for k, v := range f.entries {
		if strings.HasPrefix(k, prefix) {
			out = append(out, v)
		}
	}
	return out, nil
}

func (f *fakeRunner) Add(_ context.Context, name, url string) (*pb.Entry, error) {
	e := pb.Entry_builder{
		Name:     proto.String(name),
		Url:      proto.String(url),
		LastUsed: timestamppb.New(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)),
	}.Build()
	f.entries[name] = e
	return e, nil
}

func (f *fakeRunner) Get(_ context.Context, name string) (*pb.Entry, error) {
	return f.entries[name], nil
}

func (f *fakeRunner) Delete(_ context.Context, name string) error {
	delete(f.entries, name)
	return nil
}

func TestDisplayEntries(t *testing.T) {
	validTime := time.Date(2026, 5, 10, 12, 30, 0, 0, time.UTC)
	entries := []*pb.Entry{
		pb.Entry_builder{
			Name:     proto.String("valid"),
			Url:      proto.String("https://example.com/valid"),
			UseCount: proto.Uint64(5),
			LastUsed: timestamppb.New(validTime),
		}.Build(),
		pb.Entry_builder{
			Name:     proto.String("never"),
			Url:      proto.String("https://example.com/never"),
			UseCount: proto.Uint64(0),
		}.Build(),
		pb.Entry_builder{
			Name:     proto.String("badtime"),
			Url:      proto.String("https://example.com/bad"),
			UseCount: proto.Uint64(1),
			LastUsed: &timestamppb.Timestamp{Seconds: 0, Nanos: -1},
		}.Build(),
	}

	var buf bytes.Buffer
	displayEntries(&buf, entries)
	out := buf.String()

	for _, want := range []string{
		"NAME", "URL", "USE COUNT", "LAST USED",
		"valid", "2026-05-10 12:30:00",
		"never", "NEVER",
		"badtime", "BAD TIME",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("displayEntries output missing %q:\n%s", want, out)
		}
	}
}

func TestCommands(t *testing.T) {
	fr := &fakeRunner{entries: map[string]*pb.Entry{}}
	Runner = fr
	var buf bytes.Buffer
	RootCmd.SetOut(&buf)
	t.Cleanup(func() { RootCmd.SetOut(nil) })
	raw = false

	RootCmd.SetArgs([]string{"add", "home", "https://example.com"})
	if err := RootCmd.Execute(); err != nil {
		t.Fatalf("add command failed: %v", err)
	}
	if !strings.Contains(buf.String(), "https://example.com") {
		t.Errorf("add output = %q, want URL", buf.String())
	}

	buf.Reset()
	RootCmd.SetArgs([]string{"get", "--raw", "home"})
	if err := RootCmd.Execute(); err != nil {
		t.Fatalf("get --raw failed: %v", err)
	}
	if !strings.Contains(buf.String(), `name:`) || !strings.Contains(buf.String(), `"home"`) {
		t.Errorf("raw output = %q, want prototext", buf.String())
	}

	buf.Reset()
	raw = false
	RootCmd.SetArgs([]string{"delete", "home"})
	if err := RootCmd.Execute(); err != nil {
		t.Fatalf("delete command failed: %v", err)
	}
	if !strings.Contains(buf.String(), `Deleted "home"`) {
		t.Errorf("delete output = %q, want Deleted message", buf.String())
	}
	if _, exists := fr.entries["home"]; exists {
		t.Errorf("expected 'home' to be deleted from runner")
	}
}
