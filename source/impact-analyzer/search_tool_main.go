package main

import (
	"flag"
	"fmt"
	"os"
	"time"
)

func main() {
	// Parse argumentos CLI
	dirPath := flag.String("dir", "", "Directorio raíz a escanear (requerido)")
	stringsFile := flag.String("strings", "cadenas.txt", "Archivo con cadenas a buscar")
	outputFile := flag.String("output", "resultados.csv", "Archivo de salida CSV")
	workers := flag.Int("workers", 0, "Número de workers (0 = automático)")
	flag.Parse()

	// Validar argumentos
	if *dirPath == "" {
		fmt.Println("Error: Se requiere el parámetro -dir")
		flag.Usage()
		os.Exit(1)
	}

	// Inicializar logger
	logger, err := NewLogger("consola.log", "errores.log")
	if err != nil {
		fmt.Printf("Error inicializando logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.Close()

	logger.Info("=== Iniciando búsqueda de cadenas ===")
	startTime := time.Now()

	// Cargar configuración
	config, err := LoadConfig(*dirPath, *stringsFile, *outputFile, *workers)
	if err != nil {
		logger.Error("Error en configuración: %v", err)
		os.Exit(1)
	}

	logger.Info("Directorio: %s", config.RootDir)
	logger.Info("Cadenas cargadas: %d", len(config.SearchStrings))
	logger.Info("Workers: %d", config.NumWorkers)
	logger.Info("Archivo salida: %s", config.OutputFile)

	// Escanear directorio
	logger.Info("Escaneando directorio...")
	fileChan, err := ScanDirectory(config.RootDir, logger)
	if err != nil {
		logger.Error("Error escaneando directorio: %v", err)
		os.Exit(1)
	}

	// Procesar ficheros
	logger.Info("Iniciando procesamiento...")
	stats, err := ProcessFiles(fileChan, config, logger)
	if err != nil {
		logger.Error("Error procesando ficheros: %v", err)
		os.Exit(1)
	}

	// Estadísticas finales
	duration := time.Since(startTime)
	logger.Info("=== Procesamiento completado ===")
	logger.Info("Ficheros procesados: %d", stats.FilesProcessed)
	logger.Info("Ficheros con errores: %d", stats.FilesWithErrors)
	logger.Info("Coincidencias encontradas: %d", stats.MatchesFound)
	logger.Info("Resultados escritos en: %s", config.OutputFile)
	logger.Info("Tiempo total: %v", duration)

	fmt.Printf("\n=== RESUMEN ===\n")
	fmt.Printf("Ficheros procesados: %d\n", stats.FilesProcessed)
	fmt.Printf("Ficheros con errores: %d\n", stats.FilesWithErrors)
	fmt.Printf("Coincidencias encontradas: %d\n", stats.MatchesFound)
	fmt.Printf("Tiempo total: %v\n", duration)
	fmt.Printf("Ver detalles en: consola.log\n")
	if stats.FilesWithErrors > 0 {
		fmt.Printf("Ver errores en: errores.log\n")
	}
}
