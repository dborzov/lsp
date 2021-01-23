// paths.go contains filesystem path parsing and manipulation operations
package main

import (
	"os"
	"os/user"
	"runtime"
	"strings"
)

func presentPath(path string) string {
	homeDir := ""
	usr, err := user.Current()
	if err == nil {
		homeDir = usr.HomeDir
	} else {
		if runtime.GOOS == "windows" {
			homeDir = os.Getenv("HOMEPATH")
		} else {
			homeDir = os.Getenv("HOME")
		}
	}
	if !strings.HasPrefix(path, homeDir) {
		return path
	}
	return strings.Replace(path, homeDir, "~", 1)
}
