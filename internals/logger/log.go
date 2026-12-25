package logger

import (
	"os"
	"strings"
	"time"

	"github.com/fatih/color"
)

func Info(message string) {
	date := time.Now().Format("2006/01/02 15:04:05")
	color.White("%s %s", date, strings.TrimSpace(message))
}

func Success(message string) {
	date := time.Now().Format("2006/01/02 15:04:05")
	color.Green("%s %s\n", date, strings.TrimSpace(message))
}

func Warn(message string) {
	date := time.Now().Format("2006/01/02 15:04:05")
	color.Yellow("%s %s\n", date, strings.TrimSpace(message))
}

func Fatal(message string) {
	date := time.Now().Format("2006/01/02 15:04:05")
	color.Red("%s %s\n", date, strings.TrimSpace(message))
	os.Exit(1)
}
