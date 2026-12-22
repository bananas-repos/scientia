package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

/**
 * scientia
 *
 * Copyright 2023 - 2026 Johannes Keßler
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


// to list all available entries

var listCmd = &cobra.Command {
	Use:   "list",
	Short: "List all available entries",
	Long:  "List all available entries with its ID, date and content preview.",
	Run: func(cmd *cobra.Command, args []string) {
		listEntries()
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}

func listEntries() {
	response := getEndpointRequest("")

	for _, entry := range response.Data {
		leftOfDelimiter, _, _ := strings.Cut(entry.Body, "\n")
		fmt.Println(entry.Ident, entry.Date, leftOfDelimiter)
	}
}
