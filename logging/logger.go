package logging

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"
)

// Checks if logging is enabled through env variables
func isLoggingActive() bool {
	loggingEnabled, ok := os.LookupEnv("ZENCHESS_LOGGING")
	return ok && loggingEnabled == "true"
}

// A simple function for logging an event
//
// Logger is who raised the error, e.g. websocket
func Log(logger, message string) {
	if !isLoggingActive() {
		return
	}

	logTime := time.Now()
	year, month, day := logTime.Date()
	hour, minute, second := logTime.Clock()
	date := time.Date(year, month, day, hour, minute, second, logTime.Nanosecond(), time.Local)

	logStr := fmt.Sprintf(
		"%v [%v] %v",
		logger,
		date.Format(time.UnixDate),
		message,
	)

	go WriteToStdErr(logStr)
	go WriteLogToFile(logStr)
}

// Writes to stderr, does not append an endline
func WriteToStdErr(v string) {
	l := log.New(os.Stderr, "", 0)
	l.Println(v)
}

// Writes the given log to the designated log file
//
// NOTE: If the env var `ZENCHESS_LOGFILE` is not defined, then no logfile is written to
func WriteLogToFile(logStr string) {
	logfile := os.Getenv("ZENCHESS_LOGFILE")

	if len(logfile) == 0 {
		return
	}

	file, err := os.OpenFile(logfile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0740) // Need to fix permission code
	if err != nil {
		Log("file", fmt.Sprintf("unable to open logfile %v", err.Error()))
		return
	}
	defer file.Close()

	_, err = file.Write([]byte(fmt.Sprintf("%v\n", strings.TrimSuffix(logStr, "\n")))) // adding a new line if it doesn't exist
	if err != nil {
		Log("file", fmt.Sprintf("unable to write logfile %v", err.Error()))
	}

}
