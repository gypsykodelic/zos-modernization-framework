# String Search Tool

Herramienta de búsqueda masiva de cadenas en miles de ficheros, optimizada para alto rendimiento.

## Características

- Procesamiento paralelo con goroutines
- Búsqueda múltiple en un solo pase
- Early exit por cadena encontrada
- Logging completo y manejo robusto de errores
- Salida CSV simple

## Compilación

```bash
go build -o searchtool.exe
```

## Uso

### Crear archivo de cadenas a buscar

Crea un archivo `cadenas.txt` con una cadena por línea:

```
PAYMENT_PROC
CUST_UPDATE
INVOICE_GEN
# Las líneas con # son comentarios
ORDER_STATUS
```

### Ejecutar la búsqueda

```bash
# Uso básico (workers automático)
searchtool.exe -dir C:\proyectos\fuentes

# Especificar todos los parámetros
searchtool.exe -dir C:\proyectos\fuentes -strings cadenas.txt -output resultados.csv -workers 8

# Ver ayuda
searchtool.exe -help
```

## Parámetros

- `-dir`: Directorio raíz a escanear **(requerido)**
- `-strings`: Archivo con cadenas a buscar (default: `cadenas.txt`)
- `-output`: Archivo CSV de salida (default: `resultados.csv`)
- `-workers`: Número de workers paralelos (default: automático = NumCPU * 2)

## Archivos generados

### resultados.csv
Formato: `cadena,fichero`

```csv
cadena,fichero
PAYMENT_PROC,C:\data\src\module1.cob
PAYMENT_PROC,C:\data\src\module5.cob
CUST_UPDATE,C:\data\jcl\job123.jcl
```

### consola.log
Log completo de ejecución con información, warnings y errores.

### errores.log
Solo warnings y errores para revisión rápida.

## Ejemplo de salida

```
[INFO] 2025-10-17 14:23:01 - === Iniciando búsqueda de cadenas ===
[INFO] 2025-10-17 14:23:01 - Directorio: C:\data
[INFO] 2025-10-17 14:23:01 - Cadenas cargadas: 15
[INFO] 2025-10-17 14:23:01 - Workers: 8
[INFO] 2025-10-17 14:23:02 - Procesados: 1000 ficheros
[WARN] 2025-10-17 14:23:05 - Error procesando file.dat: access denied
[INFO] 2025-10-17 14:25:30 - Procesados: 45000 ficheros
[INFO] 2025-10-17 14:25:30 - === Procesamiento completado ===
[INFO] 2025-10-17 14:25:30 - Ficheros procesados: 45000
[INFO] 2025-10-17 14:25:30 - Ficheros con errores: 3
[INFO] 2025-10-17 14:25:30 - Coincidencias encontradas: 347
[INFO] 2025-10-17 14:25:30 - Tiempo total: 2m29s

=== RESUMEN ===
Ficheros procesados: 45000
Ficheros con errores: 3
Coincidencias encontradas: 347
Tiempo total: 2m29s
Ver detalles en: consola.log
Ver errores en: errores.log
```

## Optimizaciones implementadas

1. **Worker Pool Pattern**: Procesamiento paralelo controlado
2. **Early Exit**: Stop de búsqueda al encontrar todas las cadenas
3. **Buffered Reading**: Lectura eficiente con bufio.Scanner
4. **No Duplicados**: Cada par cadena-fichero aparece una sola vez
5. **Atomic Operations**: Estadísticas thread-safe
6. **Buffer aumentado**: Manejo de líneas muy largas (hasta 1MB)

## Requisitos

- Go 1.21 o superior
- Windows (rutas con backslash)

## Estructura del proyecto

```
searchtool/
├── main.go       # Entry point y orquestación
├── config.go     # Configuración y validación
├── logger.go     # Sistema de logging thread-safe
├── scanner.go    # Escaneo recursivo de directorios
├── worker.go     # Pool de workers y búsqueda
├── go.mod        # Módulo Go
└── README.md     # Esta documentación
```
