package main

import (
	"fmt"
	"os"
	"strings"
)

// version of this tool
const version = "1.0.0"

var sshBinary = "ssh"
var mysqlBinary = "mysql"
var mysqlDumpBinary = "mysqldump"

func main() {

	if len(os.Args) < 3 {
		fmt.Println(os.Args[0] + " requires at least 2 arguments")
		fmt.Println("")
		fmt.Println("Usage: " + os.Args[0] + " SOURCE TARGET [options]")
		fmt.Println("")
		fmt.Println("Available Options:")
		fmt.Println(" --verbose					display verbose messages")
		fmt.Println(" --force					dont ask questions")
		fmt.Println(" --post-sql=post.sql				path to sql which should be executed after cloning")
		fmt.Println(" --checksum-tables				check table consistency (experimental)")
		fmt.Println("")
		fmt.Println("Supported Connection Formats:")
		fmt.Println(" - file			<path-to-file>")
		fmt.Println(" - direct database access			<host-name>:<db-user>:<db-password>:<database>")
		fmt.Println(" - database at remote via ssh			<user>@<host-name>:<db-user>:<db-password>:<database>")
		fmt.Println(" - database at remote via ssh and dotenv	<user>@<host-name>:<dotenv-path>")
		fmt.Println(" - database at container on remote via ssh	<user>@<host-name>:<container-name>")
		fmt.Println("")
		fmt.Println("Supported Container Name Format:		<project>-<branch>-database")
		fmt.Println("")
		fmt.Println("Version: " + version)
		fmt.Println("")
		fmt.Println("Clone database from Source to Target")

		os.Exit(1)
	}
	sourceRemoteVariables := remoteVariableParser(os.Args[1])
	targetRemoteVariables := remoteVariableParser(os.Args[2])

	sourceCommand := buildCommandByRemoteVariables(sourceRemoteVariables, false)
	targetCommand := buildCommandByRemoteVariables(targetRemoteVariables, true)

	fmt.Println("Cloning Database ...")

	if targetRemoteVariables.mode == MODE_FILE {
		executeCommandAndPipeOutputToFile(sourceCommand, targetRemoteVariables)
		os.Exit(0)
	}
	dropDatabaseIfExists(targetRemoteVariables)
	createDatabaseIfNotExists(targetRemoteVariables)
	executePipedCommands(sourceCommand, targetCommand)

	if sourceRemoteVariables.mode != MODE_FILE {
		fmt.Println("Result: " + countTablesInDatabase(targetRemoteVariables) + " of " + countTablesInDatabase(sourceRemoteVariables) + " tables cloned")
		if isChecksumEnabled() {
			checksumTables(targetRemoteVariables, sourceRemoteVariables)
		}
	}

	if shouldExecutePostSQL() {
		pipeSQLFileToRemote(targetRemoteVariables, getPostSQLFilePath())
	}
}

func isVerboseEnabled() bool {
	for _, arg := range os.Args {
		if arg == "--verbose" {
			return true
		}
	}

	return false
}

func shouldExecutePostSQL() bool {
	for _, arg := range os.Args {
		if strings.Contains(arg, "--post-sql") {
			return true
		}
	}

	return false
}

func getPostSQLFilePath() string {
	for _, arg := range os.Args {
		if strings.Contains(arg, "--post-sql=") {
			file := strings.Split(arg, "=")[1]
			return strings.Replace(file, "\"", "", -1)
		}
	}
	return ""
}

func isChecksumEnabled() bool {
	for _, arg := range os.Args {
		if arg == "--checksum" {
			return true
		}
	}

	return false
}

func isForceEnabled() bool {
	for _, arg := range os.Args {
		if arg == "--force" {
			return true
		}
	}

	return false
}

func readInputFromStdin(fieldlabel string) string {
	var value string
	fmt.Printf("%s: ", fieldlabel)
	fmt.Scanln(&value)
	return value
}

func askForConfirmation(message string) bool {
	userConfirmation := readInputFromStdin(message + " Do you want to continue [Y/n]?")
	return strings.ToUpper(userConfirmation) == "Y"
}
