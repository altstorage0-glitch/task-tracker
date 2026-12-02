import io
import json
import os
import subprocess
import sys
import tempfile
import unittest
from contextlib import redirect_stderr, redirect_stdout

PROJECT_DIR = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
if PROJECT_DIR not in sys.path:
    sys.path.insert(0, PROJECT_DIR)

import task_cli


class TestTaskTrackerCLI(unittest.TestCase):
    def setUp(self) -> None:
        self.temp_dir = tempfile.TemporaryDirectory()
        self.tasks_file = os.path.join(self.temp_dir.name, "tasks.json")

    def tearDown(self) -> None:
        self.temp_dir.cleanup()

    def invoke(self, *args: str) -> tuple[int, str, str]:
        stdout = io.StringIO()
        stderr = io.StringIO()
        with redirect_stdout(stdout), redirect_stderr(stderr):
            code = task_cli.run_cli(list(args), file_path=self.tasks_file)
        return code, stdout.getvalue(), stderr.getvalue()

    def read_tasks(self) -> list[dict]:
        with open(self.tasks_file, "r", encoding="utf-8") as f:
            return json.load(f)

    def test_creates_json_file_if_missing_on_list(self) -> None:
        self.assertFalse(os.path.exists(self.tasks_file))
        code, out, err = self.invoke("list")
        self.assertEqual(code, 0)
        self.assertEqual(err, "")
        self.assertIn("No hay tareas registradas", out)
        self.assertTrue(os.path.exists(self.tasks_file))
        self.assertEqual(self.read_tasks(), [])

    def test_add_and_auto_increment_after_delete(self) -> None:
        code, out, _ = self.invoke("add", "Comprar víveres")
        self.assertEqual(code, 0)
        self.assertIn("ID: 1", out)

        code, out, _ = self.invoke("add", "Lavar el coche")
        self.assertEqual(code, 0)
        self.assertIn("ID: 2", out)

        code, _, _ = self.invoke("delete", "1")
        self.assertEqual(code, 0)

        code, out, _ = self.invoke("add", "Leer libro")
        self.assertEqual(code, 0)
        self.assertIn("ID: 3", out)

        tasks = self.read_tasks()
        self.assertEqual([t["id"] for t in tasks], [2, 3])
        self.assertEqual(tasks[0]["status"], "todo")
        self.assertIn("createdAt", tasks[0])
        self.assertIn("updatedAt", tasks[0])

    def test_update_task(self) -> None:
        self.invoke("add", "Tarea inicial")
        code, out, _ = self.invoke("update", "1", "Tarea actualizada")
        self.assertEqual(code, 0)
        self.assertIn("actualizada", out)

        tasks = self.read_tasks()
        self.assertEqual(tasks[0]["description"], "Tarea actualizada")
        self.assertEqual(tasks[0]["status"], "todo")

    def test_mark_in_progress_and_done_and_list_filters(self) -> None:
        self.invoke("add", "Tarea A")
        self.invoke("add", "Tarea B")
        self.invoke("add", "Tarea C")

        self.assertEqual(self.invoke("mark-in-progress", "2")[0], 0)
        self.assertEqual(self.invoke("mark-done", "3")[0], 0)

        code, out_all, _ = self.invoke("list")
        self.assertEqual(code, 0)
        self.assertIn("Tarea A", out_all)
        self.assertIn("Tarea B", out_all)
        self.assertIn("Tarea C", out_all)

        _, out_todo, _ = self.invoke("list", "todo")
        self.assertIn("Tarea A", out_todo)
        self.assertNotIn("Tarea B", out_todo)
        self.assertNotIn("Tarea C", out_todo)

        _, out_prog, _ = self.invoke("list", "in-progress")
        self.assertIn("Tarea B", out_prog)
        self.assertNotIn("Tarea A", out_prog)
        self.assertNotIn("Tarea C", out_prog)

        _, out_done, _ = self.invoke("list", "done")
        self.assertIn("Tarea C", out_done)
        self.assertNotIn("Tarea A", out_done)
        self.assertNotIn("Tarea B", out_done)

    def test_error_handling_and_edge_cases(self) -> None:
        # Sin argumentos -> ayuda
        code, out, _ = self.invoke()
        self.assertEqual(code, 0)
        self.assertIn("Comandos disponibles", out)

        # Comando desconocido
        code, _, err = self.invoke("unknown")
        self.assertEqual(code, 1)
        self.assertIn("comando desconocido", err)

        # Descripción vacía
        code, _, err = self.invoke("add", "   ")
        self.assertEqual(code, 1)
        self.assertIn("vacía", err)

        # Argumentos faltantes / sobrantes
        self.assertEqual(self.invoke("add")[0], 1)
        self.assertEqual(self.invoke("add", "a", "b")[0], 1)
        self.assertEqual(self.invoke("update", "1")[0], 1)
        self.assertEqual(self.invoke("delete")[0], 1)
        self.assertEqual(self.invoke("mark-done")[0], 1)
        self.assertEqual(self.invoke("list", "todo", "extra")[0], 1)

        # ID inválido o inexistente
        for bad_id in ("abc", "0", "-5"):
            code, _, err = self.invoke("delete", bad_id)
            self.assertEqual(code, 1)
            self.assertIn("ID inválido", err)

        code, _, err = self.invoke("mark-done", "99")
        self.assertEqual(code, 1)
        self.assertIn("No se encontró", err)

        # Filtro de estado inválido
        code, _, err = self.invoke("list", "archived")
        self.assertEqual(code, 1)
        self.assertIn("Estado inválido", err)

    def test_corrupted_json_does_not_overwrite_file(self) -> None:
        corrupt_content = "{not valid json"
        with open(self.tasks_file, "w", encoding="utf-8") as f:
            f.write(corrupt_content)

        code, _, err = self.invoke("list")
        self.assertEqual(code, 1)
        self.assertIn("JSON inválido", err)

        with open(self.tasks_file, "r", encoding="utf-8") as f:
            self.assertEqual(f.read(), corrupt_content)

    def test_invalid_json_structure_and_empty_file(self) -> None:
        # Archivo vacío se trata como lista vacía
        with open(self.tasks_file, "w", encoding="utf-8") as f:
            f.write("   \n")
        code, out, _ = self.invoke("list")
        self.assertEqual(code, 0)
        self.assertIn("No hay tareas registradas", out)

        # Objeto en lugar de lista
        with open(self.tasks_file, "w", encoding="utf-8") as f:
            f.write("{}")
        code, _, err = self.invoke("list")
        self.assertEqual(code, 1)
        self.assertIn("lista JSON", err)

        # ID booleano inválido
        with open(self.tasks_file, "w", encoding="utf-8") as f:
            json.dump([{"id": True, "description": "x", "status": "todo"}], f)
        code, _, err = self.invoke("list")
        self.assertEqual(code, 1)
        self.assertIn("Formato inválido", err)

    def test_subprocess_creates_tasks_in_current_working_directory(self) -> None:
        script_path = os.path.join(PROJECT_DIR, "task_cli.py")
        result = subprocess.run(
            [sys.executable, script_path, "add", "Prueba en subproceso"],
            cwd=self.temp_dir.name,
            capture_output=True,
            text=True,
            encoding="utf-8",
        )
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn("ID: 1", result.stdout)
        self.assertTrue(os.path.exists(self.tasks_file))
        tasks = self.read_tasks()
        self.assertEqual(len(tasks), 1)
        self.assertEqual(tasks[0]["description"], "Prueba en subproceso")


if __name__ == "__main__":
    unittest.main()
