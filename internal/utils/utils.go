package utils

import (
	"log"
	"os"
)

// LogInfo logs informational messages
func LogInfo(message string) {
	log.Println("INFO:", message)
}

// LogError logs error messages
func LogError(err error) {
	log.Println("ERROR:", err)
}

// CreateFile creates a new file with the given name and returns the file pointer
func CreateFile(fileName string) (*os.File, error) {
	return os.Create(fileName)
}

// CloseFile closes the given file
func CloseFile(file *os.File) error {
	return file.Close()
}