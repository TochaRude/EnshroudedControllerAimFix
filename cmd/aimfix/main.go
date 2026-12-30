package main

import "C"

import (
	"log/slog"
	"os"
	"path/filepath"

	"github.com/TochaRude/EnshroudedControllerAimFix/console"
	"github.com/TochaRude/EnshroudedControllerAimFix/hook"
	"github.com/TochaRude/EnshroudedControllerAimFix/log"
	"github.com/TochaRude/EnshroudedControllerAimFix/meta"
	"github.com/TochaRude/EnshroudedControllerAimFix/mod/aimfix"
)

const (
	logFileName = "EnshroudedAimFix.log"

	logLevelEnv   = "EAF_LOG_LEVEL"
	logConsoleEnv = "EAF_LOG_CONSOLE"
)

func main() {}

func init() {
	go func() {
		hook.RecoverPanic(serve)
	}()
}

func serve() {
	library, libraryErr := modulePath()

	logFile := ""
	if libraryErr == nil {
		logFile = filepath.Join(filepath.Dir(library), logFileName)
	}

	var consoleErr error
	if os.Getenv(logConsoleEnv) != "" {
		consoleErr = console.Open()
	}

	logLevel := os.Getenv(logLevelEnv)

	_, _, err := log.SetupLogger(logLevel, logFile, "[AimFix] ")
	if err != nil {
		_, _, _ = log.SetupLogger(logLevel, "", "[AimFix] ")

		slog.Error("log file unavailable, logging to the console only", "file", logFile, "err", err)
	}

	if libraryErr != nil {
		slog.Error("own module path lookup failed", "err", libraryErr)
	}

	if consoleErr != nil {
		slog.Error("console unavailable", "err", consoleErr)
	}

	slog.Info("EnshroudedAimFix loaded",
		"pid", os.Getpid(),
		"version", meta.Version,
		"commit", meta.Commit,
		"date", meta.Date,
		"library", library)

	m := aimfix.New()
	logger := slog.With("mod", m.Name())

	if err := m.Install(); err != nil {
		logger.Error("mod install failed", "err", err)
		return
	}

	logger.Info("mod installed")
}
