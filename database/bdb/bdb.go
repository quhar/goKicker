// Package bdb interacts with the local bbolt database.
package bdb

import (
	"bytes"
	"context"
	"time"

	bolt "go.etcd.io/bbolt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	pb "kucharczyk.im/goKicker/proto"
)

var bucket = []byte("urls")

// bDB implements database.DB using bbolt.
type bDB struct {
	db *bolt.DB
}

// New opens or creates a bbolt database at path.
func New(path string) (*bDB, error) {
	b, err := bolt.Open(path, 0600, &bolt.Options{Timeout: 5 * time.Second})
	if err != nil {
		return nil, err
	}
	if err := b.Update(func(tx *bolt.Tx) error {
		_, err := tx.CreateBucketIfNotExists(bucket)
		return err
	}); err != nil {
		_ = b.Close()
		return nil, err
	}
	return &bDB{db: b}, nil
}

// Close closes the database.
func (d *bDB) Close() error {
	return d.db.Close()
}

// Get returns the entry with the provided name.
func (d *bDB) Get(_ context.Context, name string) (*pb.Entry, error) {
	var ret *pb.Entry
	if err := d.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket(bucket)
		v := b.Get([]byte(name))
		if v == nil {
			return status.Errorf(codes.NotFound, "key %q not found", name)
		}
		e := &pb.Entry{}
		if err := proto.Unmarshal(v, e); err != nil {
			return status.Errorf(codes.Internal, "failed to unmarshal entry: %v", err)
		}
		ret = e
		return nil
	}); err != nil {
		return nil, err
	}
	return ret, nil
}

// GetAndRecord returns the entry with the provided name and updates its usage count and last used timestamp.
func (d *bDB) GetAndRecord(_ context.Context, name string) (*pb.Entry, error) {
	var ret *pb.Entry
	if err := d.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket(bucket)
		v := b.Get([]byte(name))
		if v == nil {
			return status.Errorf(codes.NotFound, "key %q not found", name)
		}
		e := &pb.Entry{}
		if err := proto.Unmarshal(v, e); err != nil {
			return status.Errorf(codes.Internal, "failed to unmarshal entry: %v", err)
		}
		e.SetUseCount(e.GetUseCount() + 1)
		e.SetLastUsed(timestamppb.Now())
		data, err := proto.Marshal(e)
		if err != nil {
			return status.Errorf(codes.Internal, "failed to marshal entry: %v", err)
		}
		if err := b.Put([]byte(name), data); err != nil {
			return status.Errorf(codes.Internal, "failed to save entry: %v", err)
		}
		ret = e
		return nil
	}); err != nil {
		return nil, err
	}
	return ret, nil
}

// List returns entries matching prefix (or all entries if prefix is empty).
func (d *bDB) List(_ context.Context, prefix string) ([]*pb.Entry, error) {
	var ret []*pb.Entry
	if err := d.db.View(func(tx *bolt.Tx) error {
		c := tx.Bucket(bucket).Cursor()
		bPrefix := []byte(prefix)
		for k, v := c.Seek(bPrefix); k != nil && bytes.HasPrefix(k, bPrefix); k, v = c.Next() {
			e := &pb.Entry{}
			if err := proto.Unmarshal(v, e); err != nil {
				return status.Errorf(codes.Internal, "failed to unmarshal entry: %v", err)
			}
			ret = append(ret, e)
		}
		return nil
	}); err != nil {
		return nil, err
	}
	return ret, nil
}

// Add inserts or updates an entry in the database.
// When updating an existing entry, its use count is preserved.
func (d *bDB) Add(_ context.Context, e *pb.Entry) (*pb.Entry, error) {
	stored := proto.Clone(e).(*pb.Entry)
	if err := d.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket(bucket)
		key := []byte(stored.GetName())
		if existing := b.Get(key); existing != nil && !stored.HasUseCount() {
			prev := &pb.Entry{}
			if err := proto.Unmarshal(existing, prev); err != nil {
				return status.Errorf(codes.Internal, "failed to unmarshal existing entry: %v", err)
			}
			stored.SetUseCount(prev.GetUseCount())
		}
		stored.SetLastUsed(timestamppb.Now())
		data, err := proto.Marshal(stored)
		if err != nil {
			return status.Errorf(codes.Internal, "failed to marshal entry: %v", err)
		}
		return b.Put(key, data)
	}); err != nil {
		return nil, err
	}
	return stored, nil
}

// Delete removes the entry with the provided name.
func (d *bDB) Delete(_ context.Context, name string) error {
	return d.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket(bucket)
		key := []byte(name)
		if b.Get(key) == nil {
			return status.Errorf(codes.NotFound, "key %q not found", name)
		}
		return b.Delete(key)
	})
}
