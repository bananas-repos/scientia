# scienta go cli client

This is a terminal cli client written in go to be used with scientia.
[Project website](https://www.bananas-playground.net/projekt/scientia/)

## Notice

This is a very simple, with limited experience written, go program.
Use at own risk and feel free to improve.

Currently only tested on linux.

# Howto build

Nothing special, just use the provided Makefile or directly `go build -o scientia` 
to use your current os/arch settings.

Or use the Makefile with just `make` to build the binary. 

# Usage

At first usage you need to create the config and the individual secret.
Run `$ scientia config init` to create the default config file.
The path to the config file is printed. Use `scientia config edit` to edit and change the URL to match your scientia
install.

Update your scientia server install with the secret, which is randomly created.

## Create

Read from a file `$ scientia add file.txt` or piped `$ cat file.txt | scientia-cli add`.

## List

To get a complete list use `$ scientia list`. It will return all available entries and their first
100 chars.

## Read an entry

Use `$ scientia read <ID>` to get the complete content of an entry. The ID comes from the result of the `list` command.

## Edit an entry

Use `$ scientia edit <ID>` to download and edit the contents of this entry. It launches your defined `EDITOR`. Save
and close the editor. After that the changed content is uploaded and saved.


# Commandline arguments

```
cognizance, insight, knowledge. A client to scientia.
More information: https://www.bananas-playground.net/projekt/scientia/

Usage:
  scientia [flags]
  scientia [command]

Available Commands:
  add         Add a new entry and get the URL returned
  config      Modify config
  edit        Modify an entry by its ID
  help        Help about any command
  list        List all available entries
  read        Read an entry by id

Flags:
      --debug     Add debug output
  -h, --help      help for scientia
      --verbose   Add verbose output

Use "scientia [command] --help" for more information about a command.
```
