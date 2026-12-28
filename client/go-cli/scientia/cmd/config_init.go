package cmd

import (
	"errors"
	"fmt"
	"os"
	Helper "scientia/lib"

	"github.com/spf13/cobra"
)

/**
 * scientia
 *
 * Copyright 2023 - 2024 Johannes Keßler
 *
 * https://www.bananas-playground.net/projekt/scientia/
 *
 * This program is free software: you can redistribute it and/or modify
 * it under the terms of the GNU General Public License as published by
 * the Free Software Foundation, either version 3 of the License, or
 * (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License
 * along with this program.  If not, see http://www.gnu.org/licenses/gpl-3.0.
 */

// Subcommand of config
// to init the config with default values.

func init() {
	configCmd.AddCommand(configInitCmd)
}

// INIT config file

var configInitCmd = &cobra.Command {
	Use:   "init",
	Short: "Initialize config",
	Long:  `Read, edit and initialize scientia configuration`,
	Run: func(cmd *cobra.Command, args []string) {
		initConfig()
	},
}

// initConfig which creates the default config file
func initConfig() {
	if _, err := os.Stat(ScientiaConfigPath); os.IsNotExist(err) {
		err := os.MkdirAll(ScientiaConfigPath, os.ModePerm);
		Helper.ErrorCheck(err, "No $HOME/.config/scientia directory available?")
	}

	if FlagDebug {
		fmt.Printf("DEBUG Local user config path: %s\n", ScientiaConfigPath)
		fmt.Printf("DEBUG Local user config file: %s\n", ScientiaConfigFile)
	}

	if _, err := os.Stat(ScientiaConfigFile); errors.Is(err, os.ErrNotExist) {
		fmt.Printf("Creating new default config file: %s \n", ScientiaConfigFile)

		newConfig, err := os.Create(ScientiaConfigFile)
		Helper.ErrorCheck(err, "Can not create config file!")
		defer newConfig.Close()

		// yaml package can not write comments yet, so creating it manually
		_, err = fmt.Fprintf(newConfig, "# scientia go client config file.\n")
		Helper.ErrorCheck(err, "Can not write to new config file")
		fmt.Fprintf(newConfig, "# See %s for more details.\n", Helper.Website)
		fmt.Fprintf(newConfig, "# Version: %s\n", Helper.Version)
		fmt.Fprintf(newConfig, "endpoint:\n")
		fmt.Fprintf(newConfig, "  add: \"https://your-scientia-endpoi.nt/add.php\"\n")
		fmt.Fprintf(newConfig, "  read: \"https://your-scientia-endpoi.nt/read.php\"\n")
		fmt.Fprintf(newConfig, "  edit: \"https://your-scientia-endpoi.nt/edit.php\"\n")
		fmt.Fprintf(newConfig, "  secret: \"%s\"\n", Helper.RandStringBytes(50))

		fmt.Println("Created a new default config file. Please use the edit command to update it with your settings.")

	} else {
		fmt.Printf("Config file exists.: %s \n", ScientiaConfigFile)
		fmt.Println("Use 'read' to display or 'edit' to modify the config file.")
	}
}
