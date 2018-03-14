package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"strings"
)

func buildCommandByRemoteVariables(remoteVariables remoteVariables, target bool) *exec.Cmd {

	if remoteVariables.mode == 1 {
		command := "mysqldump"
		if target == true {
			command = "mysql"
		}
		arguments := []string{}
		arguments = append(arguments, buildDatabaseCommandArgumentsWithDatabase(remoteVariables.database)...)

		if isVerboseEnabled() {
			fmt.Println("Executing: " + command + " " + strings.Join(arguments, " "))
		}
		return exec.Command(command, arguments...)
	}

	command := "ssh"
	arguments := getDefaultArguments()
	arguments = append(arguments, remoteVariables.user+"@"+remoteVariables.host)

	subCommand := []string{"mysql"}
	if !target {
		subCommand[0] = subCommand[0] + "dump"
	}
	subCommand = append(subCommand, buildDatabaseCommandArgumentsWithDatabase(remoteVariables.database)...)

	if isVerboseEnabled() {
		fmt.Println("Executing: " + command + " " + strings.Join(append(arguments, strings.Join(subCommand, " ")), " "))
	}
	return exec.Command(command, append(arguments, strings.Join(subCommand, " "))...)
}

func createDatabaseIfNotExists(remoteVariables remoteVariables) {

	createDbString := "CREATE DATABASE IF NOT EXISTS " + remoteVariables.database.name + ";"
	executeSQLOnRemote(remoteVariables, createDbString)

}

func countTablesInDatabase(remoteVariables remoteVariables) string {

	countQuery := "SELECT COUNT(*) FROM information_schema.TABLES WHERE TABLE_SCHEMA = '" + remoteVariables.database.name + "';"
	result := executeSQLOnRemote(remoteVariables, countQuery)
	var re = regexp.MustCompile(`(\d.)`)
	for _, match := range re.FindAllString(result, -1) {
		return match
	}

	return "0"
}

func executeSQLOnRemote(remoteVariables remoteVariables, sql string) string {
	if remoteVariables.mode == 1 {
		sql = "--execute=" + sql
		arguments := buildDatabaseCommandArguments(remoteVariables.database)
		arguments = append(arguments, sql)

		if isVerboseEnabled() {
			fmt.Println("Executing: mysql " + strings.Join(arguments, " "))
		}

		cmd := exec.Command("mysql", arguments...)
		cmdOutput := &bytes.Buffer{}
		cmd.Stdout = cmdOutput
		cmd.Stderr = os.Stderr
		if cmd.Run() != nil {
			fmt.Println("ERROR: could not execute mysql " + strings.Join(arguments, " "))
			os.Exit(1)
		}
		defer cmd.Wait()

		return cmdOutput.String()
	}

	sql = "--execute=" + "\"" + sql + "\""
	arguments := []string{"mysql"}
	arguments = append(arguments, buildDatabaseCommandArguments(remoteVariables.database)...)
	arguments = append(arguments, sql)

	return executeSSH(remoteVariables, arguments)
}

func buildDatabaseCommandArguments(database DbConnectionData) []string {
	subCommand := []string{}
	subCommand = append(subCommand, "--default-character-set=utf8")
	subCommand = append(subCommand, "-h"+database.host)
	subCommand = append(subCommand, "-u"+database.user)
	subCommand = append(subCommand, "-p"+database.password)

	return subCommand
}

func buildDatabaseCommandArgumentsWithDatabase(database DbConnectionData) []string {
	subCommand := buildDatabaseCommandArguments(database)
	subCommand = append(subCommand, database.name)

	return subCommand
}

func executePipedCommands(sourceCommand *exec.Cmd, targetCommand *exec.Cmd) {
	reader, writer := io.Pipe()
	sourceCommand.Stdout = writer
	targetCommand.Stdin = reader
	sourceCommand.Start()
	targetCommand.Start()
	sourceCommand.Wait()
	writer.Close()
	targetCommand.Wait()
	reader.Close()
}
