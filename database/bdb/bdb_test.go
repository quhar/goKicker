package bdb

import (
	"context"
	"io/ioutil"
	"os"
	"testing"

	"github.com/gogo/protobuf/proto"
	"github.com/golang/protobuf/ptypes"
	"github.com/kylelemons/godebug/pretty"
	pb "kucharczyk.im/goKicker/proto"
)

func testDB(t *testing.T) *bDB {
	f, err := ioutil.TempFile("", "goKicker-")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	f.Close()
	db, err := New(f.Name())
	if err != nil {
		t.Fatalf("failed to create new DB: %v", err)
	}
	return db
}

func closeDB(d *bDB) {
	p := d.db.Path()
	d.Close()
	if p != "" {
		os.Remove(p)
	}
}

var fakeEntries = []*pb.Entry{
	{
		Name: "entry1",
		Url:  "http://very.long.url/with/many?strange=parameters&entry=1",
	},
	{
		Name: "other_entry",
		Url:  "http://very.long.url/with/many?strange=parameters&entry=2",
	},
}

func TestGet(t *testing.T) {
	d := testDB(t)
	defer closeDB(d)
	ctx := context.Background()

	e1, err := d.Add(ctx, fakeEntries[0])
	if err != nil {
		t.Errorf("Failed to add entry %v: %v", fakeEntries[0], err)
	}
	e2, err := d.Add(ctx, fakeEntries[1])
	if err != nil {
		t.Errorf("Failed to add entry %v: %v", fakeEntries[1], err)
	}

	l, err := d.List(ctx, "")
	if err != nil {
		t.Errorf("failed to get all entries: %v", err)
	}
	if ll, fl := len(l), len(fakeEntries); ll != fl {
		t.Errorf("unexpected number of entires, got(%d), want (%d)", ll, fl)
	}
	if !proto.Equal(l[0], e1) {
		t.Errorf("unexpected entry 1: %s", pretty.Compare(e1, l[0]))
	}
	if !proto.Equal(l[1], e2) {
		t.Errorf("unexpected entry 2: %s", pretty.Compare(e2, l[1]))
	}

	l, err = d.List(ctx, "ent")
	if err != nil {
		t.Errorf("failed to get all entries: %v", err)
	}
	if ll := len(l); ll != 1 {
		t.Errorf("unexpected number of entires, got(%d), want (%d)", ll, 1)
	}
	if !proto.Equal(l[0], e1) {
		t.Errorf("unexpected entry 1: %s", pretty.Compare(e1, l[0]))
	}

	_, err = d.GetAndRecord(ctx, e1.GetName())
	if err != nil {
		t.Errorf("Failed to get an entry: %s: %v", e1.GetName(), err)
	}

	g1, err := d.Get(ctx, e1.GetName())
	if err != nil {
		t.Errorf("Failed to get an entry: %s: %v", e1.GetName(), err)
	}

	if g1.GetUseCount() <= e1.GetUseCount() {
		t.Errorf("Use count field not updated in %v", e1)
	}
	g1.UseCount = 0
	gt, err := ptypes.Timestamp(g1.GetLastUsed())
	if err != nil {
		t.Fatalf("failed to convert timestamp: %v", err)
	}
	wt, err := ptypes.Timestamp(e1.GetLastUsed())
	if err != nil {
		t.Fatalf("failed to convert timestamp: %v", err)
	}
	if !gt.After(wt) {
		t.Errorf("last used not updated: %v %v", gt, wt)
	}
	g1.LastUsed = e1.GetLastUsed()
	if !proto.Equal(e1, g1) {
		t.Errorf("unexpected entry 1: %s", pretty.Compare(e1, g1))
	}
}
