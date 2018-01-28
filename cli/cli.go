package main

import (
	"context"
	"fmt"
	"os"

	"github.com/gogo/protobuf/proto"
	"github.com/golang/protobuf/ptypes"
	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"
	"google.golang.org/grpc"

	pb "kucharczyk.im/goKicker/proto"
)

var (
	address string
	raw     bool
)

var RootCmd = &cobra.Command{
	Use:   "kicker",
	Short: "kicker is a CLI tool to manage goKicker",
}

var listCmd = &cobra.Command{
	Use:   "list [prefix]",
	Short: "Displays all entires matching prefix",
	Run: func(cmd *cobra.Command, args []string) {
		c := Connect()
		ctx := context.Background()
		var prefix string
		if len(args) > 0 {
			prefix = args[0]
		}
		req := &pb.ListRequest{
			Prefix: prefix,
		}
		resp, err := c.List(ctx, req)
		if err != nil {
			fmt.Println("Failed to query entries: ", err)
			os.Exit(1)
		}
		if raw {
			fmt.Println(proto.MarshalTextString(resp))
			return
		}
		displayEntries(resp.GetEntries())
	},
}

var addCmd = &cobra.Command{
	Use:   "add [name] [url]",
	Short: "Adds url to the entries",
	Args:  cobra.MinimumNArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		c := Connect()
		ctx := context.Background()
		req := &pb.AddRequest{
			Name: args[0],
			Url:  args[1],
		}
		resp, err := c.Add(ctx, req)
		if err != nil {
			fmt.Println("Failed to add entries: ", err)
			os.Exit(1)
		}
		if raw {
			fmt.Println(proto.MarshalTextString(resp))
			return
		}
		displayEntries([]*pb.Entry{resp.GetEntry()})
	},
}

var getCmd = &cobra.Command{
	Use:   "get [name]",
	Short: "Displays entry with provided name",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		c := Connect()
		ctx := context.Background()
		req := &pb.GetRequest{
			Name: args[0],
		}
		resp, err := c.Get(ctx, req)
		if err != nil {
			fmt.Println("Failed to query entries: ", err)
			os.Exit(1)
		}
		if raw {
			fmt.Println(proto.MarshalTextString(resp))
			return
		}
		displayEntries([]*pb.Entry{resp.GetEntry()})
	},
}

func init() {
	RootCmd.PersistentFlags().StringVarP(&address, "address", "a", "localhost:8977", "Address of Kicker GRPC service")

	RootCmd.PersistentFlags().BoolVarP(&raw, "raw", "r", false, "Show raw proto results")

	RootCmd.AddCommand(listCmd)
	RootCmd.AddCommand(addCmd)
	RootCmd.AddCommand(getCmd)
}

func Connect() pb.KickerClient {
	conn, err := grpc.Dial(address, grpc.WithInsecure())
	if err != nil {
		fmt.Println("Failed to connect to Whiskers service: ", err)
		os.Exit(1)
	}
	return pb.NewKickerClient(conn)
}

var header = []string{"Name", "URL", "Use count", "Last used"}

func displayEntries(ents []*pb.Entry) {
	var values [][]string
	for _, e := range ents {
		var tst string
		t, err := ptypes.Timestamp(e.GetLastUsed())
		if err != nil {
			tst = "BAD TIME"
		}
		tst = fmt.Sprintf("%v", t)
		v := []string{
			e.GetName(),
			e.GetUrl(),
			fmt.Sprintf("%d", e.GetUseCount()),
			tst,
		}
		values = append(values, v)
	}
	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader(header)
	table.AppendBulk(values)
	table.Render()

}

func main() {
	if err := RootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
