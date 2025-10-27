package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"sync"
	"sync/atomic"
)

// ProcessingStats contiene estadísticas del procesamiento
type ProcessingStats struct {
	FilesProcessed  int64
	FilesWithErrors int64
	MatchesFound    int64
}

// ProcessFiles procesa los ficheros usando un pool de workers
func ProcessFiles(fileChan <-chan string, config *Config, logger *Logger) (*ProcessingStats, error) {
	stats := &ProcessingStats{}
	var wg sync.WaitGroup

	// Abrir archivo de salida para escritura concurrente
	outputFile, err := os.OpenFile(config.OutputFile, os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, fmt.Errorf("error abriendo archivo de salida: %w", err)
	}
	defer outputFile.Close()

	// Mutex para escritura concurrente al CSV
	var outputMutex sync.Mutex

	// Crear pool de workers
	for i := 0; i < config.NumWorkers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()

			for filePath := range fileChan {
				processedCount := atomic.AddInt64(&stats.FilesProcessed, 1)

				// Log de progreso cada 1000 ficheros
				if processedCount%1000 == 0 {
					logger.Info("Procesados: %d ficheros", processedCount)
				}

				// Procesar fichero
				matches, err := searchInFile(filePath, config.SearchStrings)
				if err != nil {
					atomic.AddInt64(&stats.FilesWithErrors, 1)
					logger.Warn("Error procesando %s: %v", filePath, err)
					continue
				}

				// Escribir resultados si hay coincidencias
				if len(matches) > 0 {
					atomic.AddInt64(&stats.MatchesFound, int64(len(matches)))
					outputMutex.Lock()
					for _, searchStr := range matches {
						fmt.Fprintf(outputFile, "%s,%s\n", searchStr, filePath)
					}
					outputMutex.Unlock()
				}
			}
		}(i)
	}

	// Esperar a que todos los workers terminen
	wg.Wait()

	return stats, nil
}

// searchInFile busca las cadenas en un fichero
// Retorna slice con las cadenas encontradas (sin duplicados)
func searchInFile(filePath string, searchStrings []string) ([]string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	// Map para tracking de cadenas encontradas (early exit)
	found := make(map[string]bool)
	var results []string

	// Leer fichero línea a línea
	scanner := bufio.NewScanner(file)
	// Aumentar buffer para líneas largas (default: 64KB, nuevo: 1MB)
	buf := make([]byte, 0, 1024*1024)
	scanner.Buffer(buf, 1024*1024)

	for scanner.Scan() {
		line := scanner.Text()

		// Buscar todas las cadenas pendientes
		for _, searchStr := range searchStrings {
			// Skip si ya encontrada en este fichero
			if found[searchStr] {
				continue
			}

			// Buscar cadena en la línea
			if strings.Contains(line, searchStr) {
				found[searchStr] = true
				results = append(results, searchStr)

				// Early exit: si encontramos todas, terminar
				if len(results) == len(searchStrings) {
					return results, nil
				}
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return results, err
	}

	return results, nil
}
