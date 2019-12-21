// Package database interacts with local database.
package database

import (
	"context"

	pb "kucharczyk.im/goKicker/proto"
)

type DB interface {
	Get(ctx context.Context, name string) (*pb.Entry, error)
	GetAndRecord(ctx context.Context, name string) (*pb.Entry, error)
	List(ctx context.Context, prefix string) ([]*pb.Entry, error)
	Add(ctx context.Context, e *pb.Entry) (*pb.Entry, error)
	Close() error
}
