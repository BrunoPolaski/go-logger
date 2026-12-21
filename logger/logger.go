package logger

import (
	"log"
	"os"
	"strings"
)

var (
	Logger   *log.Logger
	LogLevel string
)

func InitLogger() {
	if os.Getenv("LOG_LEVEL") != "" {
		LogLevel = strings.ToLower(os.Getenv("LOG_LEVEL"))
	}

	Logger = log.New(os.Stdout, "", log.Lshortfile)
}

func output(prefix, message string) {
	Logger.Output(3, prefix+message)
}

func Debug(message string) {
	if LogLevel == "debug" || LogLevel == "" {
		output("[DEBUG] ", message)
	}
}

func Info(message string) {
	if LogLevel == "info" || LogLevel == "debug" || LogLevel == "" {
		output("[INFO] ", message)
	}
}

func Warn(message string) {
	if LogLevel == "warn" || LogLevel == "info" || LogLevel == "debug" || LogLevel == "" {
		output("[WARNING] ", message)
	}
}

func Error(message string) {
	if LogLevel == "error" || LogLevel == "info" || LogLevel == "warn" || LogLevel == "debug" || LogLevel == "" {
		output("[ERROR] ", message)
	}
}
