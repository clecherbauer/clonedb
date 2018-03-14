package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {

	if len(os.Args) < 3 {
		fmt.Println(os.Args[0] + " requires at least 2 arguments")
		fmt.Println("")
		fmt.Println("Usage: " + os.Args[0] + " SOURCE TARGET [options]")
		fmt.Println("")
		fmt.Println("Available Options:")
		fmt.Println(" --verbose					display verbose messages")
		fmt.Println(" --post-sql=post.sql				path to sql which should be executed after cloning")
		fmt.Println("")
		fmt.Println("Supported Connection Formats:")
		fmt.Println(" - direct database access			<host-name>:<db-user>:<db-password>:<database>")
		fmt.Println(" - database at remote via ssh			<user>@<host-name>:<db-user>:<db-password>:<database>")
		fmt.Println(" - database at container on remote via ssh	<user>@<host-name>:<container-name>")
		fmt.Println("")
		fmt.Println("Supported Container Name Format:		<project>-<branch>-database")
		fmt.Println("")
		fmt.Println("Clone database from Source to Target")

		os.Exit(1)
	}
	sourceRemoteVariables := remoteVariableParser(1)
	targetRemoteVariables := remoteVariableParser(2)
	createDatabaseIfNotExists(targetRemoteVariables)

	executePipedCommands(
		buildCommandByRemoteVariables(sourceRemoteVariables, false),
		buildCommandByRemoteVariables(targetRemoteVariables, true))

	fmt.Println("Success: " + countTablesInDatabase(targetRemoteVariables) + " of " + countTablesInDatabase(sourceRemoteVariables) + " tables cloned")

	if shouldExecutePostSQL() {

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
			return strings.Split(arg, "=")[1]
		}
	}
	return ""
}
