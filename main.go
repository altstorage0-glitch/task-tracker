package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const tasksFileName = "tasks.json"

const (
	statusTodo       = "todo"
	statusInProgress = "in-progress"
	statusDone       = "done"
)

// Task representa una tarea almacenada en tasks.json.
type Task struct {
	ID          int    `json:"id"`
	Description string `json:"description"`
	Status      string `json:"status"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}

func currentTimestamp() string {
	return time.Now().Format(time.RFC3339)
}

func isValidStatus(status string) bool {
	return status == statusTodo || status == statusInProgress || status == statusDone
}

func statusLabel(status string) string {
	switch status {
	case statusTodo:
		return "Por hacer (todo)"
	case statusInProgress:
		return "En progreso (in-progress)"
	case statusDone:
		return "Realizada (done)"
	default:
		return status
	}
}

func getTasksFilePath() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("no se pudo obtener el directorio actual: %w", err)
	}
	return filepath.Join(cwd, tasksFileName), nil
}

func ensureTasksFile(filePath string) error {
	info, err := os.Stat(filePath)
	if err == nil {
		if info.IsDir() {
			return fmt.Errorf("la ruta '%s' es un directorio, no un archivo JSON", filePath)
		}
		return nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("no se pudo acceder al archivo '%s': %w", filePath, err)
	}

	if err := os.WriteFile(filePath, []byte("[]\n"), 0o644); err != nil {
		return fmt.Errorf("no se pudo crear el archivo '%s': %w", filePath, err)
	}
	return nil
}

func loadTasks(filePath string) ([]Task, error) {
	if err := ensureTasksFile(filePath); err != nil {
		return nil, err
	}

	raw, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("no se pudo leer el archivo '%s': %w", filePath, err)
	}

	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" {
		return []Task{}, nil
	}
	if trimmed == "null" {
		return nil, fmt.Errorf("formato inválido en '%s': se esperaba una lista JSON de tareas", filePath)
	}

	var tasks []Task
	if err := json.Unmarshal(raw, &tasks); err != nil {
		return nil, fmt.Errorf("el archivo '%s' contiene JSON inválido: %w", filePath, err)
	}

	for i, task := range tasks {
		if task.ID <= 0 || strings.TrimSpace(task.Description) == "" || !isValidStatus(task.Status) {
			return nil, fmt.Errorf("formato inválido en '%s': la tarea en la posición %d es incorrecta", filePath, i)
		}
	}

	if tasks == nil {
		tasks = []Task{}
	}
	return tasks, nil
}

func saveTasks(filePath string, tasks []Task) error {
	if tasks == nil {
		tasks = []Task{}
	}

	var sb strings.Builder
	encoder := json.NewEncoder(&sb)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(tasks); err != nil {
		return fmt.Errorf("no se pudieron serializar las tareas: %w", err)
	}

	dir := filepath.Dir(filePath)
	tmpFile, err := os.CreateTemp(dir, ".tasks_*.tmp")
	if err != nil {
		return fmt.Errorf("no se pudo crear archivo temporal en '%s': %w", dir, err)
	}
	tmpPath := tmpFile.Name()

	cleanup := func() {
		_ = os.Remove(tmpPath)
	}

	if _, err := tmpFile.WriteString(sb.String()); err != nil {
		_ = tmpFile.Close()
		cleanup()
		return fmt.Errorf("no se pudo guardar en '%s': %w", filePath, err)
	}
	if err := tmpFile.Close(); err != nil {
		cleanup()
		return fmt.Errorf("no se pudo guardar en '%s': %w", filePath, err)
	}
	if err := os.Rename(tmpPath, filePath); err != nil {
		cleanup()
		return fmt.Errorf("no se pudo guardar en '%s': %w", filePath, err)
	}
	return nil
}

func parseTaskID(rawID string) (int, error) {
	id, err := strconv.Atoi(rawID)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("ID inválido '%s': debe ser un número entero positivo", rawID)
	}
	return id, nil
}

func validateDescription(raw string) (string, error) {
	cleaned := strings.TrimSpace(raw)
	if cleaned == "" {
		return "", errors.New("la descripción de la tarea no puede estar vacía")
	}
	return cleaned, nil
}

func findTaskIndexByID(tasks []Task, id int) (int, error) {
	for i, task := range tasks {
		if task.ID == id {
			return i, nil
		}
	}
	return -1, fmt.Errorf("no se encontró ninguna tarea con ID %d", id)
}

func nextTaskID(tasks []Task) int {
	maxID := 0
	for _, task := range tasks {
		if task.ID > maxID {
			maxID = task.ID
		}
	}
	return maxID + 1
}

func cmdAdd(args []string, filePath string, out io.Writer) error {
	if len(args) != 1 {
		return errors.New(`uso: add "<descripción>"`)
	}

	description, err := validateDescription(args[0])
	if err != nil {
		return err
	}

	tasks, err := loadTasks(filePath)
	if err != nil {
		return err
	}

	now := currentTimestamp()
	taskID := nextTaskID(tasks)
	tasks = append(tasks, Task{
		ID:          taskID,
		Description: description,
		Status:      statusTodo,
		CreatedAt:   now,
		UpdatedAt:   now,
	})

	if err := saveTasks(filePath, tasks); err != nil {
		return err
	}

	_, _ = fmt.Fprintf(out, "Tarea agregada correctamente (ID: %d)\n", taskID)
	return nil
}

func cmdUpdate(args []string, filePath string, out io.Writer) error {
	if len(args) != 2 {
		return errors.New(`uso: update <id> "<nueva descripción>"`)
	}

	taskID, err := parseTaskID(args[0])
	if err != nil {
		return err
	}

	description, err := validateDescription(args[1])
	if err != nil {
		return err
	}

	tasks, err := loadTasks(filePath)
	if err != nil {
		return err
	}

	idx, err := findTaskIndexByID(tasks, taskID)
	if err != nil {
		return err
	}

	tasks[idx].Description = description
	tasks[idx].UpdatedAt = currentTimestamp()

	if err := saveTasks(filePath, tasks); err != nil {
		return err
	}

	_, _ = fmt.Fprintf(out, "Tarea %d actualizada correctamente.\n", taskID)
	return nil
}

func cmdDelete(args []string, filePath string, out io.Writer) error {
	if len(args) != 1 {
		return errors.New("uso: delete <id>")
	}

	taskID, err := parseTaskID(args[0])
	if err != nil {
		return err
	}

	tasks, err := loadTasks(filePath)
	if err != nil {
		return err
	}

	idx, err := findTaskIndexByID(tasks, taskID)
	if err != nil {
		return err
	}

	tasks = append(tasks[:idx], tasks[idx+1:]...)

	if err := saveTasks(filePath, tasks); err != nil {
		return err
	}

	_, _ = fmt.Fprintf(out, "Tarea %d eliminada correctamente.\n", taskID)
	return nil
}

func cmdMarkStatus(args []string, filePath, status string, out io.Writer) error {
	if len(args) != 1 {
		return fmt.Errorf("uso: mark-%s <id>", status)
	}

	taskID, err := parseTaskID(args[0])
	if err != nil {
		return err
	}

	tasks, err := loadTasks(filePath)
	if err != nil {
		return err
	}

	idx, err := findTaskIndexByID(tasks, taskID)
	if err != nil {
		return err
	}

	tasks[idx].Status = status
	tasks[idx].UpdatedAt = currentTimestamp()

	if err := saveTasks(filePath, tasks); err != nil {
		return err
	}

	_, _ = fmt.Fprintf(out, "Tarea %d marcada como '%s'.\n", taskID, status)
	return nil
}

func cmdList(args []string, filePath string, out io.Writer) error {
	if len(args) > 1 {
		return errors.New("uso: list [todo|in-progress|done]")
	}

	var statusFilter string
	if len(args) == 1 {
		statusFilter = args[0]
		if !isValidStatus(statusFilter) {
			return fmt.Errorf(
				"estado inválido '%s'. Estados válidos: %s, %s, %s",
				statusFilter, statusTodo, statusInProgress, statusDone,
			)
		}
	}

	tasks, err := loadTasks(filePath)
	if err != nil {
		return err
	}

	var filtered []Task
	if statusFilter != "" {
		for _, task := range tasks {
			if task.Status == statusFilter {
				filtered = append(filtered, task)
			}
		}
	} else {
		filtered = tasks
	}

	if len(filtered) == 0 {
		if statusFilter != "" {
			_, _ = fmt.Fprintf(out, "No hay tareas con estado '%s'.\n", statusFilter)
		} else {
			_, _ = fmt.Fprintln(out, "No hay tareas registradas.")
		}
		return nil
	}

	var header string
	if statusFilter != "" {
		header = fmt.Sprintf("Tareas (%s): %d", statusLabel(statusFilter), len(filtered))
	} else {
		header = fmt.Sprintf("Todas las tareas: %d", len(filtered))
	}

	_, _ = fmt.Fprintln(out, header)
	_, _ = fmt.Fprintln(out, strings.Repeat("-", len(header)))
	for _, task := range filtered {
		createdAt := task.CreatedAt
		if createdAt == "" {
			createdAt = "-"
		}
		updatedAt := task.UpdatedAt
		if updatedAt == "" {
			updatedAt = "-"
		}
		_, _ = fmt.Fprintf(
			out,
			"[%d] (%s) %s\n    Creada: %s | Actualizada: %s\n",
			task.ID, task.Status, task.Description, createdAt, updatedAt,
		)
	}
	return nil
}

func printUsage(out io.Writer) {
	usage := `Task Tracker CLI - Administrador de tareas

Uso:
  task-cli <comando> [argumentos]

Comandos disponibles:
  add "<descripción>"             Agrega una nueva tarea
  update <id> "<descripción>"     Actualiza la descripción de una tarea
  delete <id>                     Elimina una tarea por su ID
  mark-in-progress <id>           Marca una tarea como en progreso
  mark-done <id>                  Marca una tarea como realizada
  list                            Lista todas las tareas
  list done                       Lista todas las tareas realizadas
  list todo                       Lista todas las tareas pendientes (no realizadas)
  list in-progress                Lista todas las tareas en progreso
  help                            Muestra esta ayuda
`
	_, _ = fmt.Fprint(out, usage)
}

func runCLI(argv []string, filePath string, out, errOut io.Writer) int {
	if len(argv) == 0 || argv[0] == "help" || argv[0] == "-h" || argv[0] == "--help" {
		printUsage(out)
		return 0
	}

	targetFile := filePath
	if targetFile == "" {
		resolved, err := getTasksFilePath()
		if err != nil {
			_, _ = fmt.Fprintf(errOut, "Error: %v\n", err)
			return 1
		}
		targetFile = resolved
	}

	command := argv[0]
	args := argv[1:]

	var err error
	switch command {
	case "add":
		err = cmdAdd(args, targetFile, out)
	case "update":
		err = cmdUpdate(args, targetFile, out)
	case "delete":
		err = cmdDelete(args, targetFile, out)
	case "mark-in-progress":
		err = cmdMarkStatus(args, targetFile, statusInProgress, out)
	case "mark-done":
		err = cmdMarkStatus(args, targetFile, statusDone, out)
	case "list":
		err = cmdList(args, targetFile, out)
	default:
		_, _ = fmt.Fprintf(errOut, "Error: comando desconocido '%s'.\n", command)
		printUsage(out)
		return 1
	}

	if err != nil {
		_, _ = fmt.Fprintf(errOut, "Error: %v\n", err)
		return 1
	}
	return 0
}

func main() {
	os.Exit(runCLI(os.Args[1:], "", os.Stdout, os.Stderr))
}
