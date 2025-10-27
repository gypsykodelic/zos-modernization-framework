package main

import (
	"os"
	"path/filepath"
)

// ScanDirectory escanea un directorio recursivamente y envía las rutas de ficheros a un canal
func ScanDirectory(rootDir string, logger *Logger) (<-chan string, error) {
	fileChan := make(chan string, 100)

	go func() {
		defer close(fileChan)

		err := filepath.Walk(rootDir, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				logger.Warn("Error accediendo a: %s - %v", path, err)
				return nil // Continuar con otros ficheros
			}

			// Solo procesar ficheros (no directorios)
			if !info.IsDir() {
				fileChan <- path
			}

			return nil
		})

		if err != nil {
			logger.Error("Error escaneando directorio: %v", err)
		}
	}()

	return fileChan, nil
}
