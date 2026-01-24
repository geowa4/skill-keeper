package cmd

import "github.com/spf13/cobra"

var linkCmd = &cobra.Command{
	Use:   "link",
	Short: "Link skills to project directory",
	Long:  "Create symlinks to skills in the link directory.",
}

func init() {
	rootCmd.AddCommand(linkCmd)
}
