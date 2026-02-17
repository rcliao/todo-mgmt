package cli

import (
	"encoding/json"
	"fmt"

	"github.com/rcliao/todo-mgmt/internal/store"
	"github.com/spf13/cobra"
)

func openStore() (*store.Store, error) {
	path := dbPath
	if path == "" {
		path = store.DefaultDBPath()
	}
	return store.New(path)
}

func printJSON(v interface{}) {
	out, _ := json.MarshalIndent(v, "", "  ")
	fmt.Println(string(out))
}

// --- add ---

var addCmd = &cobra.Command{
	Use:   "add <summary>",
	Short: "Add a task",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		s, err := openStore()
		if err != nil {
			return err
		}
		defer s.Close()

		summary := args[0]
		for _, a := range args[1:] {
			summary += " " + a
		}

		task, err := s.Add(summary)
		if err != nil {
			return err
		}
		printJSON(task)
		return nil
	},
}

// --- list ---

var (
	listAll    bool
	listStatus string
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List tasks",
	RunE: func(cmd *cobra.Command, args []string) error {
		s, err := openStore()
		if err != nil {
			return err
		}
		defer s.Close()

		tasks, err := s.List(listStatus, listAll)
		if err != nil {
			return err
		}
		if tasks == nil {
			tasks = []store.Task{}
		}
		printJSON(tasks)
		return nil
	},
}

func init() {
	listCmd.Flags().BoolVar(&listAll, "all", false, "Include done/skipped tasks")
	listCmd.Flags().StringVar(&listStatus, "status", "", "Filter by status: todo, active, done, skipped")
}

// --- next ---

var nextCmd = &cobra.Command{
	Use:   "next",
	Short: "Show the next task to work on",
	RunE: func(cmd *cobra.Command, args []string) error {
		s, err := openStore()
		if err != nil {
			return err
		}
		defer s.Close()

		task, err := s.Next()
		if err != nil {
			return err
		}
		if task == nil {
			fmt.Println("null")
			return nil
		}
		printJSON(task)
		return nil
	},
}

// --- done ---

var doneCmd = &cobra.Command{
	Use:   "done <id>",
	Short: "Mark a task as done",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		s, err := openStore()
		if err != nil {
			return err
		}
		defer s.Close()

		task, err := s.SetStatus(args[0], "done")
		if err != nil {
			return err
		}
		printJSON(task)
		return nil
	},
}

// --- skip ---

var skipCmd = &cobra.Command{
	Use:   "skip <id>",
	Short: "Skip a task",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		s, err := openStore()
		if err != nil {
			return err
		}
		defer s.Close()

		task, err := s.SetStatus(args[0], "skipped")
		if err != nil {
			return err
		}
		printJSON(task)
		return nil
	},
}

// --- note ---

var noteCmd = &cobra.Command{
	Use:   "note <id> <text>",
	Short: "Add a note to a task",
	Args:  cobra.MinimumNArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		s, err := openStore()
		if err != nil {
			return err
		}
		defer s.Close()

		note := args[1]
		for _, a := range args[2:] {
			note += " " + a
		}

		task, err := s.AddNote(args[0], note)
		if err != nil {
			return err
		}
		printJSON(task)
		return nil
	},
}

// --- clear ---

var clearCmd = &cobra.Command{
	Use:   "clear",
	Short: "Remove all done/skipped tasks",
	RunE: func(cmd *cobra.Command, args []string) error {
		s, err := openStore()
		if err != nil {
			return err
		}
		defer s.Close()

		n, err := s.Clear()
		if err != nil {
			return err
		}
		fmt.Printf("Cleared %d tasks\n", n)
		return nil
	},
}
