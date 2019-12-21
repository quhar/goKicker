package fdb

import (
	"context"

	"cloud.google.com/go/firestore"
	"github.com/golang/protobuf/proto"
	"github.com/golang/protobuf/ptypes"
	"google.golang.org/api/iterator"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "kucharczyk.im/goKicker/proto"
)

const colName = "urls"

type fDB struct {
	db *firestore.Client
}

func New(path string) (*fDB, error) {
	ctx := context.Background()
	client, err := firestore.NewClient(ctx, path)
	if err != nil {
		return nil, err
	}
	return &fDB{db: client}, nil
}

func NewWithClient(c *firestore.Client) *fDB {
	return &fDB{db: c}
}

func (f *fDB) Get(ctx context.Context, name string) (*pb.Entry, error) {
	return f.get(ctx, name, false)
}
func (f *fDB) GetAndRecord(ctx context.Context, name string) (*pb.Entry, error) {
	return f.get(ctx, name, true)
}

func (f *fDB) List(ctx context.Context, prefix string) ([]*pb.Entry, error) {
	var entries []*pb.Entry
	iter := f.db.Collection(colName).Documents(ctx)
	defer iter.Stop()
	for {
		d, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, status.Errorf(codes.Internal, "failed to get next iterator: %v", err)
		}
		data, err := d.DataAt("data")
		if err != nil {
			return nil, status.Errorf(codes.Internal, "failed to get marshled data from document: %v", err)
		}
		bData, ok := data.([]byte)
		if !ok {
			return nil, status.Error(codes.Internal, "failed to cast data to bytes")
		}
		e := &pb.Entry{}
		if err := proto.Unmarshal(bData, e); err != nil {
			return nil, status.Errorf(codes.Internal, "failed to unmarshal entry: %v", err)
		}
		entries = append(entries, e)
	}
	return entries, nil
}

func (f *fDB) Add(ctx context.Context, e *pb.Entry) (*pb.Entry, error) {
	e.LastUsed = ptypes.TimestampNow()
	d, err := proto.Marshal(e)
	if err != nil {
		return nil, err
	}
	cl := f.db.Collection(colName)
	dc := cl.Doc(e.GetName())
	_, err = dc.Set(ctx, map[string][]byte{"data": d})
	if err != nil {
		return nil, err
	}
	return e, nil
}

func (f *fDB) Close() error {
	return f.db.Close()
}

func (f *fDB) get(ctx context.Context, name string, upd bool) (*pb.Entry, error) {
	e := &pb.Entry{}
	return e, f.db.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
		dRef := f.db.Collection(colName).Doc(name)
		d, err := tx.Get(dRef)
		if err != nil {
			return err
		}
		data, err := d.DataAt("data")
		if err != nil {
			return status.Errorf(codes.Internal, "failed to get marshled data from document: %v", err)
		}
		bData, ok := data.([]byte)
		if !ok {
			return status.Error(codes.Internal, "failed to cast data to bytes")
		}
		if err := proto.Unmarshal(bData, e); err != nil {
			return status.Errorf(codes.Internal, "failed to unmarshal entry: %v", err)
		}
		if upd {
			e.UseCount += 1
			e.LastUsed = ptypes.TimestampNow()
			data, err := proto.Marshal(e)
			if err != nil {
				return status.Errorf(codes.Internal, "failed to marshal entry: %v", err)
			}
			if err := tx.Set(dRef, map[string][]byte{"data": data}); err != nil {
				return status.Errorf(codes.Internal, "failed to set docuemnt: %v", err)
			}
		}
		return nil
	})
}
