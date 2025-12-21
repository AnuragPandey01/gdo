/*
Copyright © 2025 Anurag Pandey <anuragpandey87187@gmail.com>
*/
package cmd

import (
	"fmt"

	"github.com/manifoldco/promptui"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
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

func run(cmd *cobra.Command, args []string){
	prompt := promptui.Select{
		Label: "Select storage method",
		Items: []string{"csv","sqlite"},
	}
	_, result, err := prompt.Run()
	
	if err != nil {
		fmt.Printf("Prompt failed %v\n", err)
		return
	}
	
	viper.Set("storage.mode",result)
}

func init() {
	configCmd.AddCommand(initCmd)
}
