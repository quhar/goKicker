package cli

import (
	"context"
	"fmt"
	"os"

	"github.com/gogo/protobuf/proto"
	"github.com/golang/protobuf/ptypes"
	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"

	pb "kucharczyk.im/goKicker/proto"
)

var (
	raw    bool
	Runner runner
)

type runner interface {
	List(context.Context, string) ([]*pb.Entry, error)
	Add(context.Context, string, string) (*pb.Entry, error)
	Get(context.Context, string) (*pb.Entry, error)
}

var RootCmd = &cobra.Command{
	Use:   "kicker",
	Short: "kicker is a CLI tool to manage goKicker",
}

var listCmd = &cobra.Command{
	Use:   "list [prefix]",
	Short: "Displays all entires matching prefix",
	Run: func(cmd *cobra.Command, args []string) {
		ctx := context.Background()
		var prefix string
		if len(args) > 0 {
			prefix = args[0]
		}
		resp, err := Runner.List(ctx, prefix)
		if err != nil {
			fmt.Println("Failed to query entries: ", err)
			os.Exit(1)
		}
		if raw {
			for _, r := range resp {
				fmt.Println(proto.MarshalTextString(r))
			}
			return
		}
		displayEntries(resp)
	},
}

var addCmd = &cobra.Command{
	Use:   "add [name] [url]",
	Short: "Adds url to the entries",
	Args:  cobra.MinimumNArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		ctx := context.Background()
		resp, err := Runner.Add(ctx, args[0], args[1])
		if err != nil {
			fmt.Println("Failed to add entries: ", err)
			os.Exit(1)
		}
		if raw {
			fmt.Println(proto.MarshalTextString(resp))
			return
		}
		displayEntries([]*pb.Entry{resp})
	},
}

var getCmd = &cobra.Command{
	Use:   "get [name]",
	Short: "Displays entry with provided name",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		ctx := context.Background()
		resp, err := Runner.Get(ctx, args[0])
		if err != nil {
			fmt.Println("Failed to query entries: ", err)
			os.Exit(1)
		}
		if raw {
			fmt.Println(proto.MarshalTextString(resp))
			return
		}
		displayEntries([]*pb.Entry{resp})
	},
}

func init() {
	RootCmd.PersistentFlags().BoolVarP(&raw, "raw", "r", false, "Show raw proto results")

	RootCmd.AddCommand(listCmd)
	RootCmd.AddCommand(addCmd)
	RootCmd.AddCommand(getCmd)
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
