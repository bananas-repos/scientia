package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	Helper "scientia/lib"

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

func init() {
	rootCmd.AddCommand(editCmd)
}

var editCmd = &cobra.Command {
	Use: "edit ID",
	Short: "Modify an entry by its ID",
	Long: "Edit an existing entry. Get the ID from the list command.",
	Run: func(cmd *cobra.Command, args []string) {
		var entryId string

		if len(args) == 1 {
			entryId = args[0]
		} else {
			cmd.Help()
			os.Exit(0)
		}

		response := getEndpointRequest("?p=entry&id=" + entryId);

		body := response.Data[0].Body
		ident := response.Data[0].Ident

		fh, err := os.CreateTemp("", ident)
		Helper.ErrorCheck(err, "Can not create tmp file for editing.")
		_, err = fmt.Fprintf(fh, body)

		// default editor
		var editor = "vim"

		if e := os.Getenv("VISUAL"); e != "" {
			editor = e
		} else if e := os.Getenv("EDITOR"); e != "" {
			editor = e
		}

		editCmd := exec.Command(editor, fh.Name())
		editCmd.Stdin = os.Stdin
		editCmd.Stdout = os.Stdout
		editCmd.Stderr = os.Stderr
		err = editCmd.Start()
		Helper.ErrorCheck(err, "Can not open tmp file")

		fmt.Println("Waiting for command to finish...")
		err = editCmd.Wait()
		Helper.ErrorCheck(err, "Command finished with error")
		fmt.Println("Done.")

		// now read and PUT it onto the server
		var newContent string
		if FlagVerbose {
			fmt.Println("Read the updated tmp file")
		}
		bytes, err := os.ReadFile(fh.Name())
		Helper.ErrorCheck(err, "Error opening file")
		newContent = string(bytes)
		defer os.Remove(fh.Name())

		if FlagDebug {
			fmt.Printf("New content: %s\n", newContent)
		}

		fmt.Printf("Update server with new data...\n")
		updateResponse := update(newContent, entryId)

		// print the result and link to the pasty
		fmt.Printf("Status: %d\n", updateResponse.Status)
		fmt.Printf("Message: %s\n", updateResponse.Message)
	},
}


type UpdatePayloadJson struct {
	Asl  string `json:"asl"`
	Data UpdateDataJson `json:"data"`
}
type UpdateDataJson struct {
	Body string `json:"body"`
	Ident string `json:"ident"`
}

// build the payload and execute a PUT request against ScientiaConfig.Endpoint.Edit and return a Response struct
func update(body string, ident string) Response {
	if FlagVerbose {
		fmt.Println("Starting to update data")
	}
	if FlagDebug {
		fmt.Println("DEBUG print ident:\n" + ident)
		fmt.Println("DEBUG print body:\n" + body)
	}
	if len(body) == 0 || len(ident) == 0 {
		log.Fatal("Missing update data?")
	}

	payloadStruct := UpdatePayloadJson {
		Asl:  ScientiaConfig.Endpoint.Secret,
		Data: UpdateDataJson{Body: body, Ident: ident},
	}

	jsonData, err := json.Marshal(payloadStruct)
	Helper.ErrorCheck(err, "Can not create json payload")

	req, err := http.NewRequest(http.MethodPut, ScientiaConfig.Endpoint.Edit, bytes.NewBuffer(jsonData))
	Helper.ErrorCheck(err, "Can not create http request")
	// We need to set the content type from the writer, it includes necessary boundary as well
	req.Header.Set("Content-Type", "application/json; charset=UTF-8")
	req.Header.Set("User-Agent", "scientiaAgent/1.0")

	// Do the request
	client := &http.Client{}
	response, err := client.Do(req)
	Helper.ErrorCheck(err, "PUT request failed")

	responseBody, err := io.ReadAll(response.Body)
	Helper.ErrorCheck(err, "Can not read response body")
	defer response.Body.Close()

	if FlagVerbose {
		fmt.Println("Request done")
	}
	if FlagDebug {
		fmt.Printf("DEBUG Response status code: %d\n", response.StatusCode)
		fmt.Printf("DEBUG Response headers: %#v\n", response.Header)
		fmt.Println("DEBUG Response body:\n", string(responseBody))
	}

	returnResponse := Response{}
	if response.StatusCode != 200 {
		returnResponse = Response {
			Message: "Invalid response status. Use --debug for more information.",
			Status: response.StatusCode,
		}
	} else {
		err := json.Unmarshal([]byte(responseBody), &returnResponse)
		Helper.ErrorCheck(err, "Can not parse return json")
	}

	return returnResponse
}
