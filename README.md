# Task Tracker CLI (Go)

Aplicación de línea de comandos (CLI) escrita en Go usando únicamente la biblioteca estándar (`os`, `path/filepath`, `encoding/json`, `time`, `strconv`, `strings`, `errors`, `fmt`, `io`) para gestionar tareas almacenadas en `tasks.json` dentro del directorio actual.

## Requisitos

- Go 1.21 o superior (sin dependencias externas).

## Compilación y ejecución

```bash
# Compilar el binario
go build -o task-cli.exe .

# O ejecutar directamente sin compilar manualmente
go run . add "Comprar víveres"
```

## Comandos disponibles

```bash
# Agregar una tarea
./task-cli.exe add "Comprar víveres"

# Actualizar una tarea por ID
./task-cli.exe update 1 "Comprar víveres y cocinar la cena"

# Eliminar una tarea por ID
./task-cli.exe delete 1

# Marcar una tarea como en progreso o realizada
./task-cli.exe mark-in-progress 1
./task-cli.exe mark-done 1

# Listar tareas
./task-cli.exe list
./task-cli.exe list done
./task-cli.exe list todo
./task-cli.exe list in-progress

# Mostrar ayuda
./task-cli.exe help
```

## Estructura de `tasks.json`

```json
[
  {
    "id": 1,
    "description": "Comprar víveres",
    "status": "todo",
    "createdAt": "2026-12-05T21:20:00-04:00",
    "updatedAt": "2026-12-05T21:20:00-04:00"
  }
]
```

## Ejecutar pruebas

```bash
go test -v ./...
```
