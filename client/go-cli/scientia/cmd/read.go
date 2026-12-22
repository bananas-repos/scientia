package cmd

import (
	"fmt"
	"os"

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

// to read a specified entry by its id

var readCmd = &cobra.Command {
	Use: "read ID",
	Short: "Read an entry by id",
	Long: "Read an entry by requesting it by its id.",
	Run: func(cmd *cobra.Command, args []string) {
		var entryId string

		if len(args) == 1 {
			entryId = args[0]
		} else {
			cmd.Help()
			os.Exit(0)
		}
		readEntry(entryId)
	},
}

func init() {
	rootCmd.AddCommand(readCmd)
}

func readEntry(entryId string) {
	response := getEndpointRequest("?p=entry&id=" + entryId)
	entry := response.Data[0]

	fmt.Println(entry.Date, entry.Ident)
	fmt.Println(entry.Body)
}
