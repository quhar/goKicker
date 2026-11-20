package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/proto"

	"kucharczyk.im/goKicker/cli"
	pb "kucharczyk.im/goKicker/proto"
)

const requestTimeout = 10 * time.Second

var address string

type runner struct {
	conn *grpc.ClientConn
	c    pb.KickerClient
}

func newRunner(addr string) (*runner, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to goKicker gRPC service at %s: %w", addr, err)
	}
	return &runner{conn: conn, c: pb.NewKickerClient(conn)}, nil
}

func (r *runner) Close() error {
	if r.conn != nil {
		return r.conn.Close()
	}
	return nil
}

func (r *runner) List(ctx context.Context, prefix string) ([]*pb.Entry, error) {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	resp, err := r.c.List(ctx, pb.ListRequest_builder{Prefix: proto.String(prefix)}.Build())
	if err != nil {
		return nil, err
	}
	return resp.GetEntries(), nil
}

func (r *runner) Add(ctx context.Context, name, url string) (*pb.Entry, error) {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	resp, err := r.c.Add(ctx, pb.AddRequest_builder{
		Name: proto.String(name),
		Url:  proto.String(url),
	}.Build())
	if err != nil {
		return nil, err
	}
	return resp.GetEntry(), nil
}

func (r *runner) Get(ctx context.Context, name string) (*pb.Entry, error) {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	resp, err := r.c.Get(ctx, pb.GetRequest_builder{Name: proto.String(name)}.Build())
	if err != nil {
		return nil, err
	}
	return resp.GetEntry(), nil
}

func (r *runner) Delete(ctx context.Context, name string) error {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	_, err := r.c.Delete(ctx, pb.DeleteRequest_builder{Name: proto.String(name)}.Build())
	return err
}

func main() {
	var r *runner
	cli.RootCmd.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
		var err error
		r, err = newRunner(address)
		if err != nil {
			return err
		}
		cli.Runner = r
		return nil
	}
	cli.RootCmd.PersistentPostRunE = func(cmd *cobra.Command, args []string) error {
		if r != nil {
			return r.Close()
		}
		return nil
	}
	if err := cli.RootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	cli.RootCmd.PersistentFlags().StringVarP(&address, "address", "a", "localhost:8977", "Address of Kicker gRPC service")
}
