/*
Copyright © 2025 Anurag Pandey <anuragpandey87187@gmail.com>
*/
package cmd

import (
	"github.com/spf13/cobra"
)

// initCmd represents the init command
var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize configuration interactively",
	Long: `Initialize gdo configuration by walking through an interactive setup.

This will prompt you to select storage options and other settings,
then save them to the configuration file`,
	Run: run,
}

func run(cmd *cobra.Command, args []string) {

}

func init() {
	rootCmd.AddCommand(initCmd)
}
