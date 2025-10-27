package main

import (
	"bufio"
	"fmt"
	"os"
	"runtime"
	"strings"
)

// Config contiene la configuración de la aplicación
type Config struct {
	RootDir       string
	SearchStrings []string
	OutputFile    string
	NumWorkers    int
}

// LoadConfig carga y valida la configuración
func LoadConfig(rootDir, stringsFile, outputFile string, numWorkers int) (*Config, error) {
	// Validar directorio raíz
	if _, err := os.Stat(rootDir); os.IsNotExist(err) {
		return nil, fmt.Errorf("el directorio no existe: %s", rootDir)
	}

	// Cargar cadenas a buscar
	searchStrings, err := loadSearchStrings(stringsFile)
	if err != nil {
		return nil, fmt.Errorf("error cargando cadenas: %w", err)
	}

	if len(searchStrings) == 0 {
		return nil, fmt.Errorf("no se encontraron cadenas en el archivo: %s", stringsFile)
	}

	// Determinar número de workers
	if numWorkers <= 0 {
		numWorkers = runtime.NumCPU() * 2
	}

	// Validar que se puede crear el archivo de salida
	f, err := os.Create(outputFile)
	if err != nil {
		return nil, fmt.Errorf("no se puede crear archivo de salida: %w", err)
	}
	f.Close()

	// Escribir encabezado CSV
	f, err = os.OpenFile(outputFile, os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return nil, fmt.Errorf("error abriendo archivo de salida: %w", err)
	}
	_, err = f.WriteString("cadena,fichero\n")
	f.Close()
	if err != nil {
		return nil, fmt.Errorf("error escribiendo encabezado CSV: %w", err)
	}

	return &Config{
		RootDir:       rootDir,
		SearchStrings: searchStrings,
		OutputFile:    outputFile,
		NumWorkers:    numWorkers,
	}, nil
}

// loadSearchStrings carga las cadenas desde un archivo de texto
func loadSearchStrings(filename string) ([]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var strings []string
	scanner := bufio.Scanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" && !strings.HasPrefix(line, "#") {
			strings = append(strings, line)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return strings, nil
}
