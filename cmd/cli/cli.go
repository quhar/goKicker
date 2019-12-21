package main

import (
	"context"
	"fmt"
	"os"

	"google.golang.org/grpc"

	"kucharczyk.im/goKicker/cli"
	pb "kucharczyk.im/goKicker/proto"
)

var address string

type runner struct {
	c pb.KickerClient
}

func newRunner(addr string) *runner {
	conn, err := grpc.Dial(addr, grpc.WithInsecure())
	if err != nil {
		fmt.Println("Failed to connect to Whiskers service: ", err)
		os.Exit(1)
	}
	return &runner{c: pb.NewKickerClient(conn)}
}

func (r *runner) List(ctx context.Context, prefix string) ([]*pb.Entry, error) {
	req := &pb.ListRequest{
		Prefix: prefix,
	}
	resp, err := r.c.List(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp.GetEntries(), nil
}

func (r *runner) Add(ctx context.Context, name, url string) (*pb.Entry, error) {
	req := &pb.AddRequest{
		Name: name,
		Url:  url,
	}
	resp, err := r.c.Add(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp.GetEntry(), nil
}

func (r *runner) Get(ctx context.Context, name string) (*pb.Entry, error) {
	req := &pb.GetRequest{
		Name: name,
	}
	resp, err := r.c.Get(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp.GetEntry(), nil
}

func main() {
	cli.Runner = newRunner(address)
	if err := cli.RootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	cli.RootCmd.PersistentFlags().StringVarP(&address, "address", "a", "localhost:8977", "Address of Kicker GRPC service")
}
