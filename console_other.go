//go:build !windows

package main

import (
	"io"
	"os"
	"os/exec"
)

type terminalWriter struct{ io.Writer }

func (terminalWriter) Close() error             { return nil }
func openDebugConsole() (io.WriteCloser, error) { return terminalWriter{os.Stdout}, nil }
func closeDebugConsole()                        {}
func hideCommandWindow(cmd *exec.Cmd)           {}
