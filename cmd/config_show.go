/*
Copyright © 2025 Anurag Pandey <anuragpandey87187@gmail.com>
*/
package cmd

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// showCmd represents the show command
var showCmd = &cobra.Command{
	Use:   "show",
	Short: "Display current configuration settings",
	Long: `Display the current configuration 
	- config path
	- storage mode`,
	Run: func(cmd *cobra.Command, args []string) {
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		defer w.Flush()
		fmt.Fprintf(w,"config path\t%s\n",cfgFile)
		fmt.Fprintf(w,"storage mode\t%s",viper.GetString("storage.mode"))
	},
}

func init() {
	configCmd.AddCommand(showCmd)
}
