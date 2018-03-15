package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func executeSSH(remoteVariables remoteVariables, command []string) string {
	commandArguments := getDefaultArguments()
	commandArguments = append(commandArguments, remoteVariables.user+"@"+remoteVariables.host)
	commandArguments = append(commandArguments, command...)

	if isVerboseEnabled() {
		fmt.Println("Executing: " + sshBinary + " " + strings.Join(commandArguments, " "))
	}

	cmd := exec.Command(sshBinary, commandArguments...)
	cmdOutput := &bytes.Buffer{}
	cmd.Stdout = cmdOutput

	if cmd.Run() != nil {
		fmt.Println("ERROR: could not execute " + sshBinary + " " + strings.Join(commandArguments, " "))
		os.Exit(1)
	}
	defer cmd.Wait()

	return cmdOutput.String()
}

func getDefaultArguments() []string {
	return []string{
		"-o",
		"StrictHostKeyChecking=no"}
}
