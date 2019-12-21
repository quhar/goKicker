// Package bdb interacts with local database.
package bdb

import (
	"bytes"
	"context"

	"github.com/boltdb/bolt"
	"github.com/golang/protobuf/proto"
	"github.com/golang/protobuf/ptypes"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "kucharczyk.im/goKicker/proto"
)

var bucket = []byte("urls")

// bDB implements all required database operations using BoltDB.
type bDB struct {
	db *bolt.DB
}

// New creates new DB.
func New(path string) (*bDB, error) {
	b, err := bolt.Open(path, 0600, nil)
	if err != nil {
		return nil, err
	}
	if err := b.Update(func(tx *bolt.Tx) error {
		if _, err := tx.CreateBucketIfNotExists(bucket); err != nil {
			return err
		}
		return nil
	}); err != nil {
		return nil, err
	}
	return &bDB{db: b}, nil
}

// Close closes database.
func (d *bDB) Close() error {
	return d.db.Close()
}

// Get returns entry with provided name.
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

// GetAndRecord returns entry with provided name and saves usage count and last used timestamp.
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
		ret = e
		e.UseCount += 1
		e.LastUsed = ptypes.TimestampNow()
		data, err := proto.Marshal(e)
		if err != nil {
			return status.Errorf(codes.Internal, "failed to marshal entry: %v", err)
		}
		return b.Put([]byte(e.GetName()), data)
	}); err != nil {
		return nil, err
	}
	return ret, nil
}

// List returns entries matching prefix (or all of them if prefix is empty.
func (d *bDB) List(_ context.Context, prefix string) ([]*pb.Entry, error) {
	var ret []*pb.Entry
	if err := d.db.View(func(tx *bolt.Tx) error {
		c := tx.Bucket(bucket).Cursor()
		bPrefix := []byte(prefix)
		for k, v := c.Seek(bPrefix); bytes.HasPrefix(k, bPrefix); k, v = c.Next() {
			if k == nil {
				break
			}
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

// Add adds entry to the database.
func (d *bDB) Add(_ context.Context, e *pb.Entry) (*pb.Entry, error) {
	if err := d.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket(bucket)
		e.LastUsed = ptypes.TimestampNow()
		data, err := proto.Marshal(e)
		if err != nil {
			return status.Errorf(codes.Internal, "failed to marshal entry: %v", err)
		}
		return b.Put([]byte(e.GetName()), data)
	}); err != nil {
		return nil, err
	}
	return e, nil
}
