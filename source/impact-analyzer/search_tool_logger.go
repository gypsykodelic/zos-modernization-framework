package main

import (
	"fmt"
	"os"
	"sync"
	"time"
)

// Logger maneja el logging thread-safe
type Logger struct {
	consoleFile *os.File
	errorFile   *os.File
	mu          sync.Mutex
}

// NewLogger crea un nuevo logger
func NewLogger(consoleLogPath, errorLogPath string) (*Logger, error) {
	consoleFile, err := os.Create(consoleLogPath)
	if err != nil {
		return nil, fmt.Errorf("error creando archivo de log: %w", err)
	}

	errorFile, err := os.Create(errorLogPath)
	if err != nil {
		consoleFile.Close()
		return nil, fmt.Errorf("error creando archivo de errores: %w", err)
	}

	return &Logger{
		consoleFile: consoleFile,
		errorFile:   errorFile,
	}, nil
}

// Info registra un mensaje informativo
func (l *Logger) Info(format string, args ...interface{}) {
	l.log("INFO", format, args...)
}

// Warn registra una advertencia
func (l *Logger) Warn(format string, args ...interface{}) {
	msg := l.log("WARN", format, args...)
	l.logToErrorFile(msg)
}

// Error registra un error
func (l *Logger) Error(format string, args ...interface{}) {
	msg := l.log("ERROR", format, args...)
	l.logToErrorFile(msg)
}

// log escribe un mensaje en el log de consola (thread-safe)
func (l *Logger) log(level, format string, args ...interface{}) string {
	l.mu.Lock()
	defer l.mu.Unlock()

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	message := fmt.Sprintf(format, args...)
	logLine := fmt.Sprintf("[%s] %s - %s\n", level, timestamp, message)

	// Escribir a archivo
	l.consoleFile.WriteString(logLine)

	// Escribir a stdout para seguimiento en tiempo real
	fmt.Print(logLine)

	return logLine
}

// logToErrorFile escribe en el archivo de errores
func (l *Logger) logToErrorFile(message string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.errorFile.WriteString(message)
}

// Close cierra los archivos de log
func (l *Logger) Close() {
	l.consoleFile.Close()
	l.errorFile.Close()
}
