/*
Copyright © 2025 Anurag Pandey <anuragpandey87187@gmail.com>
*/
package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var cfgFile string

var rootCmd = &cobra.Command{
	Use:   "gdo",
	Short: "",
	Long:  ``,
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.gdo.yaml)")
}

// initConfig reads in config file and ENV variables if set.
func initConfig() {
	if cfgFile != "" {
		// Use config file from the flag.
		viper.SetConfigFile(cfgFile)
	} else {
		// Find home directory.
		configDir, err := os.UserConfigDir()
		cobra.CheckErr(err)

		appConfigPath := filepath.Join(configDir, "gdo")

		if err := os.MkdirAll(appConfigPath, 0755); err != nil {
			cobra.CheckErr(err)
		}

		// Search config with name ".gdo" (without extension).
		viper.AddConfigPath(appConfigPath)
		viper.SetConfigType("yaml")
		viper.SetConfigName(".gdo")

		cfgFile = filepath.Join(appConfigPath, ".gdo.yaml")

		//create config file if not exists
		if _, err := os.Stat(cfgFile); err != nil {
			if os.IsNotExist(err) {
				file, err := os.Create(cfgFile)
				if err != nil {
					panic(err)
				}
				defer file.Close()
			}
		}
	}

	viper.AutomaticEnv() // read in environment variables that match

	// If a config file is found, read it in.
	if err := viper.ReadInConfig(); err != nil {
		fmt.Fprintln(os.Stderr, "unable to load config file")
		panic(err)
	}
}
