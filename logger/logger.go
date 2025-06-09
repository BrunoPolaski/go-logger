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

func Debug(message string) {
        if LogLevel == "debug" || LogLevel == "" {
                Logger.SetPrefix("[DEBUG] ")
                Logger.Println(message)
        }
}

func Info(message string) {
	if LogLevel == "info" || LogLevel == "debug" || LogLevel == "" {
		Logger.SetPrefix("[INFO] ")
		Logger.Println(message)
	}
}

func Warn(message string) {
	if LogLevel == "warn" || LogLevel == "info" || LogLevel == "debug" || LogLevel == "" {
		Logger.SetPrefix("[WARNING] ")
		Logger.Println(message)
	}
}

func Error(message string) {
	if LogLevel == "error" || LogLevel == "info" || LogLevel == "warn" || LogLevel == "debug" || LogLevel == "" {
		Logger.SetPrefix("[ERROR] ")
		Logger.Println(message)
	}
}
