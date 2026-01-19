# NeoLMS Extractor

Herramienta CLI para extraer datos de actividades desde NeoLMS (Learning Management System).

## Características

- 📚 Listar cursos disponibles
- 📝 Extraer actividades (tareas, quizzes, foros)
- 📊 Obtener calificaciones
- 💾 Exportar en múltiples formatos (JSON, CSV, tabla)
- ⚙️ Configuración flexible (archivo YAML, flags, variables de entorno)

## Instalación

### Desde código fuente

```bash
git clone https://github.com/franck/neolms_extractor.git
cd neolms_extractor
go mod tidy
go build -o neolms_extractor .
```

### Con Go install

```bash
go install github.com/franck/neolms_extractor@latest
```

## Configuración

### 1. Obtener Token de API

1. Ingresa a tu instancia de NeoLMS
2. Ve a **Account** > **Settings** > **New Access Token**
3. Genera un nuevo token y guárdalo

### 2. Configurar la herramienta

Copia el archivo de ejemplo y edítalo:

```bash
cp .neolms_extractor.yaml.example ~/.neolms_extractor.yaml
```

Edita `~/.neolms_extractor.yaml`:

```yaml
url: "https://tu-institucion.neolms.com"
token: "tu-token-de-api"
output: "json"
```

También puedes usar variables de entorno:

```bash
export NEOLMS_URL="https://tu-institucion.neolms.com"
export NEOLMS_TOKEN="tu-token-de-api"
```

## Uso

### Listar cursos

```bash
# Listar todos los cursos
neolms_extractor courses

# Solo cursos activos
neolms_extractor courses --active-only

# Salida en formato tabla
neolms_extractor courses --output table
```

### Extraer actividades

```bash
# Todas las actividades de un curso
neolms_extractor activities --course-id 12345

# Solo tareas (assignments)
neolms_extractor activities --course-id 12345 --type assignment

# Incluir calificaciones
neolms_extractor activities --course-id 12345 --include-grades

# Exportar a CSV
neolms_extractor activities --course-id 12345 --output csv --file actividades.csv
```

### Flags globales

| Flag | Corto | Descripción |
|------|-------|-------------|
| `--url` | `-u` | URL base de NeoLMS |
| `--token` | `-t` | Token de autenticación |
| `--output` | `-o` | Formato de salida (json, csv, table) |
| `--verbose` | `-v` | Modo verbose para debugging |
| `--config` | | Archivo de configuración alternativo |

## Desarrollo

### Requisitos

- Go 1.21+

### Ejecutar tests

```bash
go test ./...
```

### Build

```bash
go build -o neolms_extractor .
```

## Estructura del proyecto

```
neolms_extractor/
├── main.go                 # Punto de entrada
├── cmd/
│   ├── root.go            # Comando raíz y configuración
│   ├── activities.go      # Comando para extraer actividades
│   └── courses.go         # Comando para listar cursos
├── internal/
│   ├── client/
│   │   ├── client.go      # Cliente HTTP para NeoLMS API
│   │   └── client_test.go # Tests del cliente
│   └── models/
│       └── models.go      # Estructuras de datos
└── .neolms_extractor.yaml.example
```

## Licencia

MIT
