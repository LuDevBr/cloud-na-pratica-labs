//go:build windows

package main

import "syscall"

// O console do Windows PowerShell 5.1 usa uma página de código que não é UTF-8 e estraga os acentos.
// A página é trocada para UTF-8 durante a execução e restaurada na saída.
var (
	kernel32    = syscall.NewLazyDLL("kernel32.dll")
	getOutputCP = kernel32.NewProc("GetConsoleOutputCP")
	setOutputCP = kernel32.NewProc("SetConsoleOutputCP")
	previousCP  uintptr
)

func initConsole() {
	previousCP, _, _ = getOutputCP.Call()
	if previousCP != 0 && previousCP != 65001 {
		setOutputCP.Call(65001)
	}
}

func restoreConsole() {
	if previousCP != 0 && previousCP != 65001 {
		setOutputCP.Call(previousCP)
	}
}
