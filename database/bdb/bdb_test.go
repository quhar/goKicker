package bdb

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"

	pb "kucharczyk.im/goKicker/proto"
)

func testDB(t *testing.T) (*bDB, string) {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "goKicker.db")
	db, err := New(dbPath)
	if err != nil {
		t.Fatalf("failed to create new DB: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Close()
	})
	return db, dbPath
}

func newEntry(name, url string) *pb.Entry {
	return pb.Entry_builder{
		Name: proto.String(name),
		Url:  proto.String(url),
	}.Build()
}

func TestCRUDAndList(t *testing.T) {
	d, _ := testDB(t)
	ctx := context.Background()

	e1, err := d.Add(ctx, newEntry("entry1", "http://very.long.url/with/many?strange=parameters&entry=1"))
	if err != nil {
		t.Fatalf("Add(entry1) failed: %v", err)
	}
	e2, err := d.Add(ctx, newEntry("other_entry", "http://very.long.url/with/many?strange=parameters&entry=2"))
	if err != nil {
		t.Fatalf("Add(other_entry) failed: %v", err)
	}

	all, err := d.List(ctx, "")
	if err != nil {
		t.Fatalf("List('') failed: %v", err)
	}
	if len(all) != 2 {
		t.Fatalf("List('') returned %d entries, want 2", len(all))
	}
	if !proto.Equal(all[0], e1) {
		t.Errorf("entry 0 mismatch:\ngot:  %v\nwant: %v", all[0], e1)
	}
	if !proto.Equal(all[1], e2) {
		t.Errorf("entry 1 mismatch:\ngot:  %v\nwant: %v", all[1], e2)
	}

	prefixed, err := d.List(ctx, "ent")
	if err != nil {
		t.Fatalf("List('ent') failed: %v", err)
	}
	if len(prefixed) != 1 || !proto.Equal(prefixed[0], e1) {
		t.Fatalf("List('ent') = %v, want [%v]", prefixed, e1)
	}

	got, err := d.Get(ctx, "entry1")
	if err != nil {
		t.Fatalf("Get(entry1) failed: %v", err)
	}
	if !proto.Equal(got, e1) {
		t.Errorf("Get(entry1) = %v, want %v", got, e1)
	}

	if err := d.Delete(ctx, "entry1"); err != nil {
		t.Fatalf("Delete(entry1) failed: %v", err)
	}

	if _, err := d.Get(ctx, "entry1"); status.Code(err) != codes.NotFound {
		t.Errorf("Get after Delete code = %v, want NotFound", status.Code(err))
	}
	if err := d.Delete(ctx, "entry1"); status.Code(err) != codes.NotFound {
		t.Errorf("second Delete code = %v, want NotFound", status.Code(err))
	}
}

func TestGetAndRecord(t *testing.T) {
	d, _ := testDB(t)
	ctx := context.Background()

	e1, err := d.Add(ctx, newEntry("docs", "https://example.com/docs"))
	if err != nil {
		t.Fatalf("Add failed: %v", err)
	}

	// Ensure clock advances slightly so LastUsed comparison is deterministic.
	time.Sleep(2 * time.Millisecond)

	recorded, err := d.GetAndRecord(ctx, "docs")
	if err != nil {
		t.Fatalf("GetAndRecord failed: %v", err)
	}
	if recorded.GetUseCount() != 1 {
		t.Errorf("recorded UseCount = %d, want 1", recorded.GetUseCount())
	}

	g1, err := d.Get(ctx, "docs")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if g1.GetUseCount() != 1 {
		t.Errorf("stored UseCount = %d, want 1", g1.GetUseCount())
	}
	if !g1.GetLastUsed().AsTime().After(e1.GetLastUsed().AsTime()) {
		t.Errorf("LastUsed not updated: got %v, initial %v", g1.GetLastUsed().AsTime(), e1.GetLastUsed().AsTime())
	}

	if _, err := d.GetAndRecord(ctx, "missing"); status.Code(err) != codes.NotFound {
		t.Errorf("GetAndRecord(missing) code = %v, want NotFound", status.Code(err))
	}
}

func TestAddPreservesUseCount(t *testing.T) {
	d, _ := testDB(t)
	ctx := context.Background()

	if _, err := d.Add(ctx, newEntry("home", "https://example.com/v1")); err != nil {
		t.Fatalf("initial Add failed: %v", err)
	}
	for i := 0; i < 3; i++ {
		if _, err := d.GetAndRecord(ctx, "home"); err != nil {
			t.Fatalf("GetAndRecord %d failed: %v", i, err)
		}
	}

	updated, err := d.Add(ctx, newEntry("home", "https://example.com/v2"))
	if err != nil {
		t.Fatalf("update Add failed: %v", err)
	}
	if updated.GetUrl() != "https://example.com/v2" {
		t.Errorf("URL = %q, want https://example.com/v2", updated.GetUrl())
	}
	if updated.GetUseCount() != 3 {
		t.Errorf("UseCount = %d, want 3 (preserved)", updated.GetUseCount())
	}
}

func TestPersistenceAcrossReopen(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "persist.db")
	ctx := context.Background()

	d1, err := New(dbPath)
	if err != nil {
		t.Fatalf("New(1) failed: %v", err)
	}
	if _, err := d1.Add(ctx, newEntry("cal", "https://calendar.example.com")); err != nil {
		t.Fatalf("Add failed: %v", err)
	}
	if _, err := d1.GetAndRecord(ctx, "cal"); err != nil {
		t.Fatalf("GetAndRecord failed: %v", err)
	}
	if err := d1.Close(); err != nil {
		t.Fatalf("Close(1) failed: %v", err)
	}

	d2, err := New(dbPath)
	if err != nil {
		t.Fatalf("New(2) failed: %v", err)
	}
	defer d2.Close()

	got, err := d2.Get(ctx, "cal")
	if err != nil {
		t.Fatalf("Get after reopen failed: %v", err)
	}
	if got.GetUrl() != "https://calendar.example.com" || got.GetUseCount() != 1 {
		t.Errorf("got %+v, want url=https://calendar.example.com use_count=1", got)
	}
}
