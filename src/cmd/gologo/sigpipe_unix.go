//go:build unix

package main

import (
	"os/signal"
	"syscall"
)

// sans ca, ecrire dans un tube ferme (stdout, stderr) tue le processus
func ignoreSigpipe() { signal.Ignore(syscall.SIGPIPE) }
