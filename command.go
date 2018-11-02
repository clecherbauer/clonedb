package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"strings"
)

func buildCommandByRemoteVariables(remoteVariables remoteVariables, target bool) *exec.Cmd {

	if target && !isForceEnabled() && strings.Contains(strings.ToLower(remoteVariables.database.name), "master") {
		fmt.Println("\033[31m" + "WARNING: Detected \"master\" in targets database name - " + remoteVariables.database.name + "!" + "\033[39m")
		if !askForConfirmation("This could cause data loss!") {
			fmt.Print(" Abort.")
			os.Exit(0)
		}
	}

	if remoteVariables.mode == MODE_FILE && target == true {
		return buildLocalFileCatCommand(remoteVariables.filename)
	}

	if remoteVariables.mode == MODE_DATABASE {
		command := mysqlDumpBinary
		if target == true {
			command = mysqlBinary
		}
		arguments := []string{}
		arguments = append(arguments, buildDatabaseCommandArgumentsWithDatabase(remoteVariables.database)...)

		if isVerboseEnabled() {
			fmt.Println("Executing: " + command + " " + strings.Join(arguments, " "))
		}
		return exec.Command(command, arguments...)
	}

	command := sshBinary
	arguments := getDefaultArguments()
	arguments = append(arguments, remoteVariables.user+"@"+remoteVariables.host)

	subCommand := []string{mysqlBinary}
	if !target {
		subCommand[0] = subCommand[0] + "dump"
	}
	subCommand = append(subCommand, buildDatabaseCommandArgumentsWithDatabase(remoteVariables.database)...)

	if isVerboseEnabled() {
		fmt.Println("Executing: " + command + " " + strings.Join(append(arguments, strings.Join(subCommand, " ")), " "))
	}
	return exec.Command(command, append(arguments, strings.Join(subCommand, " "))...)
}

func dropDatabaseIfExists(remoteVariables remoteVariables) {

	dropDbString := "DROP DATABASE IF EXISTS " + remoteVariables.database.name + ";"
	executeSQLCommandOnRemote(remoteVariables, dropDbString, false)

}

func createDatabaseIfNotExists(remoteVariables remoteVariables) {

	createDbString := "CREATE DATABASE IF NOT EXISTS " + remoteVariables.database.name + ";"
	executeSQLCommandOnRemote(remoteVariables, createDbString, false)

}

func countTablesInDatabase(remoteVariables remoteVariables) string {

	countQuery := "SELECT COUNT(*) FROM information_schema.TABLES WHERE TABLE_SCHEMA = '" + remoteVariables.database.name + "';"
	result := executeSQLCommandOnRemote(remoteVariables, countQuery, false)
	var re = regexp.MustCompile(`(\d.)`)
	for _, match := range re.FindAllString(result, -1) {
		return match
	}

	return "0"
}

func executeSQLCommandOnRemote(remoteVariables remoteVariables, sql string, silent bool) string {
	if remoteVariables.mode == MODE_DATABASE {
		sql = "--execute=" + sql
		arguments := buildDatabaseCommandArguments(remoteVariables.database)
		arguments = append(arguments, sql)
		if silent {
			arguments = append(arguments, "-sN")
		}

		if isVerboseEnabled() {
			fmt.Println("Executing: " + mysqlBinary + " " + strings.Join(arguments, " "))
		}

		cmd := exec.Command(mysqlBinary, arguments...)
		cmdOutput := &bytes.Buffer{}
		cmd.Stdout = cmdOutput
		cmd.Stderr = os.Stderr
		if cmd.Run() != nil {
			fmt.Println("ERROR: could not execute " + mysqlBinary + " " + strings.Join(arguments, " "))
			os.Exit(1)
		}
		defer cmd.Wait()

		return cmdOutput.String()
	}

	sql = "--execute=" + "\"" + sql + "\""
	arguments := []string{mysqlBinary}
	arguments = append(arguments, buildDatabaseCommandArguments(remoteVariables.database)...)
	arguments = append(arguments, sql)

	return executeSSH(remoteVariables, arguments)
}

func buildLocalFileCatCommand(sqlFile string) *exec.Cmd {
	return exec.Command("cat", sqlFile)
}

func pipeSQLFileToRemote(remoteVariables remoteVariables, sqlFile string) {
	executePipedCommands(buildLocalFileCatCommand(sqlFile), buildCommandByRemoteVariables(remoteVariables, true))
}

func checksumTables(sourceRemoteVariables remoteVariables, targetRemoteVariables remoteVariables) {
	query := "SELECT TABLE_NAME FROM information_schema.TABLES WHERE TABLE_SCHEMA = '" + sourceRemoteVariables.database.name + "';"
	tables := strings.Split(executeSQLCommandOnRemote(sourceRemoteVariables, query, true), "\n")
	for _, table := range tables {
		if table != "" {
			sourceSum := getTableChecksum(sourceRemoteVariables, table)
			targetSum := getTableChecksum(targetRemoteVariables, table)
			if sourceSum != targetSum {
				fmt.Print("FAIL	")
			} else {
				fmt.Print("OK	")
			}
			fmt.Println(sourceSum + " | " + targetSum + " " + table)
		}
	}
}

func getTableChecksum(remoteVariables remoteVariables, tableName string) string {
	query := "CHECKSUM TABLE " + remoteVariables.database.name + "." + tableName + ";"

	result := executeSQLCommandOnRemote(remoteVariables, query, true)
	var re = regexp.MustCompile(`(\d+)`)
	for _, match := range re.FindAllString(result, -1) {
		return match
	}

	return "0"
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
	targetCommand.Stderr = os.Stderr
	sourceCommand.Start()
	targetCommand.Start()
	sourceCommand.Wait()
	writer.Close()
	targetCommand.Wait()
	reader.Close()
}

func executeCommandAndPipeOutputToFile(sourceCommand *exec.Cmd, targetRemoteVariables remoteVariables) {
	outfile, err := os.Create(targetRemoteVariables.filename)

	if err != nil {
		panic(err)
	}
	defer outfile.Close()
	stdoutPipe, err := sourceCommand.StdoutPipe()
	writer := bufio.NewWriter(outfile)
	defer writer.Flush()

	err = sourceCommand.Start()
	if err != nil {
		panic(err)
	}
	go io.Copy(writer, stdoutPipe)
	sourceCommand.Wait()
}
