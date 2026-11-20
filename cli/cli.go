package cli

import (
	"context"
	"fmt"
	"io"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"
	"google.golang.org/protobuf/encoding/prototext"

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
	Delete(context.Context, string) error
}

var RootCmd = &cobra.Command{
	Use:          "kicker",
	Short:        "kicker is a CLI tool to manage goKicker",
	SilenceUsage: true,
}

var listCmd = &cobra.Command{
	Use:   "list [prefix]",
	Short: "Displays all entries matching prefix",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		var prefix string
		if len(args) > 0 {
			prefix = args[0]
		}
		resp, err := Runner.List(cmd.Context(), prefix)
		if err != nil {
			return fmt.Errorf("failed to query entries: %w", err)
		}
		out := cmd.OutOrStdout()
		if raw {
			for _, r := range resp {
				fmt.Fprintln(out, prototext.Format(r))
			}
			return nil
		}
		displayEntries(out, resp)
		return nil
	},
}

var addCmd = &cobra.Command{
	Use:   "add <name> <url>",
	Short: "Adds or updates a redirect entry",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		resp, err := Runner.Add(cmd.Context(), args[0], args[1])
		if err != nil {
			return fmt.Errorf("failed to add entry: %w", err)
		}
		out := cmd.OutOrStdout()
		if raw {
			fmt.Fprintln(out, prototext.Format(resp))
			return nil
		}
		displayEntries(out, []*pb.Entry{resp})
		return nil
	},
}

var getCmd = &cobra.Command{
	Use:   "get <name>",
	Short: "Displays entry with provided name",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		resp, err := Runner.Get(cmd.Context(), args[0])
		if err != nil {
			return fmt.Errorf("failed to query entry: %w", err)
		}
		out := cmd.OutOrStdout()
		if raw {
			fmt.Fprintln(out, prototext.Format(resp))
			return nil
		}
		displayEntries(out, []*pb.Entry{resp})
		return nil
	},
}

var deleteCmd = &cobra.Command{
	Use:     "delete <name>",
	Aliases: []string{"del", "rm"},
	Short:   "Deletes entry with provided name",
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := Runner.Delete(cmd.Context(), args[0]); err != nil {
			return fmt.Errorf("failed to delete entry: %w", err)
		}
		fmt.Fprintf(cmd.OutOrStdout(), "Deleted %q\n", args[0])
		return nil
	},
}

func init() {
	RootCmd.PersistentFlags().BoolVarP(&raw, "raw", "r", false, "Show raw proto results")

	RootCmd.AddCommand(listCmd)
	RootCmd.AddCommand(addCmd)
	RootCmd.AddCommand(getCmd)
	RootCmd.AddCommand(deleteCmd)
}

func formatTimestamp(e *pb.Entry) string {
	ts := e.GetLastUsed()
	if ts == nil {
		return "NEVER"
	}
	if !ts.IsValid() {
		return "BAD TIME"
	}
	return ts.AsTime().UTC().Format(time.DateTime)
}

func displayEntries(w io.Writer, ents []*pb.Entry) {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "NAME\tURL\tUSE COUNT\tLAST USED")
	for _, e := range ents {
		fmt.Fprintf(tw, "%s\t%s\t%d\t%s\n",
			e.GetName(),
			e.GetUrl(),
			e.GetUseCount(),
			formatTimestamp(e),
		)
	}
	_ = tw.Flush()
}
