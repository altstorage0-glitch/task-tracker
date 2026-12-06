package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func invokeCLI(t *testing.T, filePath string, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := runCLI(args, filePath, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func readTasksFile(t *testing.T, filePath string) []Task {
	t.Helper()
	data, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatalf("no se pudo leer %s: %v", filePath, err)
	}
	var tasks []Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		t.Fatalf("JSON inválido en %s: %v", filePath, err)
	}
	return tasks
}

func TestCreatesJSONFileIfMissingOnList(t *testing.T) {
	tasksFile := filepath.Join(t.TempDir(), "tasks.json")

	if _, err := os.Stat(tasksFile); !os.IsNotExist(err) {
		t.Fatalf("se esperaba que %s no existiera inicialmente", tasksFile)
	}

	code, out, errOut := invokeCLI(t, tasksFile, "list")
	if code != 0 {
		t.Fatalf("código esperado 0, obtenido %d (stderr: %s)", code, errOut)
	}
	if errOut != "" {
		t.Fatalf("stderr esperado vacío, obtenido %q", errOut)
	}
	if !strings.Contains(out, "No hay tareas registradas") {
		t.Fatalf("salida inesperada: %q", out)
	}

	tasks := readTasksFile(t, tasksFile)
	if len(tasks) != 0 {
		t.Fatalf("se esperaba lista vacía, obtenido %d tareas", len(tasks))
	}
}

func TestAddAndAutoIncrementAfterDelete(t *testing.T) {
	tasksFile := filepath.Join(t.TempDir(), "tasks.json")

	code, out, _ := invokeCLI(t, tasksFile, "add", "Comprar víveres")
	if code != 0 || !strings.Contains(out, "ID: 1") {
		t.Fatalf("falló add 1: code=%d out=%q", code, out)
	}

	code, out, _ = invokeCLI(t, tasksFile, "add", "Lavar el coche")
	if code != 0 || !strings.Contains(out, "ID: 2") {
		t.Fatalf("falló add 2: code=%d out=%q", code, out)
	}

	code, _, errOut := invokeCLI(t, tasksFile, "delete", "1")
	if code != 0 {
		t.Fatalf("falló delete 1: code=%d stderr=%q", code, errOut)
	}

	code, out, _ = invokeCLI(t, tasksFile, "add", "Leer libro")
	if code != 0 || !strings.Contains(out, "ID: 3") {
		t.Fatalf("falló add 3: code=%d out=%q", code, out)
	}

	tasks := readTasksFile(t, tasksFile)
	if len(tasks) != 2 || tasks[0].ID != 2 || tasks[1].ID != 3 {
		t.Fatalf("IDs inesperados: %+v", tasks)
	}
	if tasks[0].Status != statusTodo {
		t.Fatalf("estado esperado %q, obtenido %q", statusTodo, tasks[0].Status)
	}
	if tasks[0].CreatedAt == "" || tasks[0].UpdatedAt == "" {
		t.Fatalf("marcas de tiempo faltantes: %+v", tasks[0])
	}
}

func TestUpdateTask(t *testing.T) {
	tasksFile := filepath.Join(t.TempDir(), "tasks.json")

	invokeCLI(t, tasksFile, "add", "Tarea inicial")
	code, out, errOut := invokeCLI(t, tasksFile, "update", "1", "Tarea actualizada")
	if code != 0 {
		t.Fatalf("falló update: code=%d stderr=%q", code, errOut)
	}
	if !strings.Contains(out, "actualizada") {
		t.Fatalf("salida inesperada: %q", out)
	}

	tasks := readTasksFile(t, tasksFile)
	if tasks[0].Description != "Tarea actualizada" {
		t.Fatalf("descripción esperada 'Tarea actualizada', obtenida %q", tasks[0].Description)
	}
	if tasks[0].Status != statusTodo {
		t.Fatalf("el estado no debía cambiar, obtenido %q", tasks[0].Status)
	}
}

func TestMarkStatusAndListFilters(t *testing.T) {
	tasksFile := filepath.Join(t.TempDir(), "tasks.json")

	invokeCLI(t, tasksFile, "add", "Tarea A")
	invokeCLI(t, tasksFile, "add", "Tarea B")
	invokeCLI(t, tasksFile, "add", "Tarea C")

	if code, _, errOut := invokeCLI(t, tasksFile, "mark-in-progress", "2"); code != 0 {
		t.Fatalf("falló mark-in-progress: %s", errOut)
	}
	if code, _, errOut := invokeCLI(t, tasksFile, "mark-done", "3"); code != 0 {
		t.Fatalf("falló mark-done: %s", errOut)
	}

	code, outAll, _ := invokeCLI(t, tasksFile, "list")
	if code != 0 || !strings.Contains(outAll, "Tarea A") || !strings.Contains(outAll, "Tarea B") || !strings.Contains(outAll, "Tarea C") {
		t.Fatalf("list completo inesperado: code=%d out=%q", code, outAll)
	}

	_, outTodo, _ := invokeCLI(t, tasksFile, "list", "todo")
	if !strings.Contains(outTodo, "Tarea A") || strings.Contains(outTodo, "Tarea B") || strings.Contains(outTodo, "Tarea C") {
		t.Fatalf("list todo inesperado: %q", outTodo)
	}

	_, outProg, _ := invokeCLI(t, tasksFile, "list", "in-progress")
	if !strings.Contains(outProg, "Tarea B") || strings.Contains(outProg, "Tarea A") || strings.Contains(outProg, "Tarea C") {
		t.Fatalf("list in-progress inesperado: %q", outProg)
	}

	_, outDone, _ := invokeCLI(t, tasksFile, "list", "done")
	if !strings.Contains(outDone, "Tarea C") || strings.Contains(outDone, "Tarea A") || strings.Contains(outDone, "Tarea B") {
		t.Fatalf("list done inesperado: %q", outDone)
	}
}

func TestErrorHandlingAndEdgeCases(t *testing.T) {
	tasksFile := filepath.Join(t.TempDir(), "tasks.json")

	// Sin argumentos -> muestra ayuda
	code, out, _ := invokeCLI(t, tasksFile)
	if code != 0 || !strings.Contains(out, "Comandos disponibles") {
		t.Fatalf("ayuda esperada sin argumentos: code=%d out=%q", code, out)
	}

	// Comando desconocido
	code, _, errOut := invokeCLI(t, tasksFile, "unknown")
	if code != 1 || !strings.Contains(errOut, "comando desconocido") {
		t.Fatalf("se esperaba error de comando desconocido: code=%d err=%q", code, errOut)
	}

	// Descripción vacía
	code, _, errOut = invokeCLI(t, tasksFile, "add", "   ")
	if code != 1 || !strings.Contains(errOut, "vacía") {
		t.Fatalf("se esperaba error por descripción vacía: code=%d err=%q", code, errOut)
	}

	// Argumentos faltantes o sobrantes
	invalidCalls := [][]string{
		{"add"},
		{"add", "a", "b"},
		{"update", "1"},
		{"delete"},
		{"mark-done"},
		{"list", "todo", "extra"},
	}
	for _, call := range invalidCalls {
		if c, _, _ := invokeCLI(t, tasksFile, call...); c != 1 {
			t.Fatalf("se esperaba código 1 para %v, obtenido %d", call, c)
		}
	}

	// IDs inválidos
	for _, badID := range []string{"abc", "0", "-5"} {
		code, _, errOut = invokeCLI(t, tasksFile, "delete", badID)
		if code != 1 || !strings.Contains(errOut, "ID inválido") {
			t.Fatalf("se esperaba error de ID inválido para %q: code=%d err=%q", badID, code, errOut)
		}
	}

	// ID inexistente
	code, _, errOut = invokeCLI(t, tasksFile, "mark-done", "99")
	if code != 1 || !strings.Contains(strings.ToLower(errOut), "no se encontró") {
		t.Fatalf("se esperaba error de tarea no encontrada: code=%d err=%q", code, errOut)
	}

	// Estado de filtro inválido
	code, _, errOut = invokeCLI(t, tasksFile, "list", "archived")
	if code != 1 || !strings.Contains(errOut, "estado inválido") {
		t.Fatalf("se esperaba error de estado inválido: code=%d err=%q", code, errOut)
	}
}

func TestCorruptedJSONDoesNotOverwriteFile(t *testing.T) {
	tasksFile := filepath.Join(t.TempDir(), "tasks.json")
	corruptContent := "{not valid json"
	if err := os.WriteFile(tasksFile, []byte(corruptContent), 0o644); err != nil {
		t.Fatalf("error escribiendo fixture: %v", err)
	}

	code, _, errOut := invokeCLI(t, tasksFile, "list")
	if code != 1 || !strings.Contains(errOut, "JSON inválido") {
		t.Fatalf("se esperaba error de JSON inválido: code=%d err=%q", code, errOut)
	}

	after, err := os.ReadFile(tasksFile)
	if err != nil {
		t.Fatalf("error leyendo archivo: %v", err)
	}
	if string(after) != corruptContent {
		t.Fatalf("el archivo corrupto fue modificado: %q", string(after))
	}
}

func TestInvalidJSONStructureAndEmptyFile(t *testing.T) {
	tasksFile := filepath.Join(t.TempDir(), "tasks.json")

	// Archivo vacío se trata como lista vacía
	if err := os.WriteFile(tasksFile, []byte("   \n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, _ := invokeCLI(t, tasksFile, "list")
	if code != 0 || !strings.Contains(out, "No hay tareas registradas") {
		t.Fatalf("archivo vacío inesperado: code=%d out=%q", code, out)
	}

	// Objeto JSON en lugar de lista
	if err := os.WriteFile(tasksFile, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, _ = invokeCLI(t, tasksFile, "list"); code != 1 {
		t.Fatalf("se esperaba código 1 para objeto JSON, obtenido %d", code)
	}

	// null en lugar de lista
	if err := os.WriteFile(tasksFile, []byte("null"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, _ = invokeCLI(t, tasksFile, "list"); code != 1 {
		t.Fatalf("se esperaba código 1 para null, obtenido %d", code)
	}

	// Tarea con estado inválido
	if err := os.WriteFile(tasksFile, []byte(`[{"id":1,"description":"x","status":"bad"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, _ = invokeCLI(t, tasksFile, "list"); code != 1 {
		t.Fatalf("se esperaba código 1 para tarea inválida, obtenido %d", code)
	}
}

func TestUsesCurrentWorkingDirectoryWhenFilePathEmpty(t *testing.T) {
	tmpDir := t.TempDir()
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = os.Chdir(origDir)
	}()

	if err := os.Chdir(tmpDir); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	code := runCLI([]string{"add", "Prueba en cwd"}, "", &stdout, &stderr)
	if code != 0 {
		t.Fatalf("error en cwd: code=%d stderr=%s", code, stderr.String())
	}

	expectedFile := filepath.Join(tmpDir, "tasks.json")
	tasks := readTasksFile(t, expectedFile)
	if len(tasks) != 1 || tasks[0].Description != "Prueba en cwd" {
		t.Fatalf("tareas inesperadas en cwd: %+v", tasks)
	}
}
