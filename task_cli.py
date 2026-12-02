#!/usr/bin/env python3
"""Task Tracker CLI - Gestor simple de tareas por línea de comandos."""

from __future__ import annotations

import json
import os
import sys
import tempfile
from datetime import datetime
from typing import Any

TASKS_FILENAME = "tasks.json"
VALID_STATUSES = ("todo", "in-progress", "done")
STATUS_LABELS = {
    "todo": "Por hacer (todo)",
    "in-progress": "En progreso (in-progress)",
    "done": "Realizada (done)",
}


class TaskTrackerError(Exception):
    """Error controlado de la aplicación Task Tracker."""


def get_tasks_file_path() -> str:
    """Devuelve la ruta al archivo tasks.json en el directorio actual."""
    return os.path.join(os.getcwd(), TASKS_FILENAME)


def current_timestamp() -> str:
    """Genera una marca de tiempo ISO 8601 con zona horaria local."""
    return datetime.now().astimezone().isoformat(timespec="seconds")


def ensure_tasks_file(file_path: str) -> None:
    """Crea el archivo JSON con una lista vacía si no existe."""
    if not os.path.exists(file_path):
        try:
            with open(file_path, "w", encoding="utf-8") as f:
                json.dump([], f, indent=2, ensure_ascii=False)
                f.write("\n")
        except OSError as exc:
            raise TaskTrackerError(
                f"No se pudo crear el archivo '{file_path}': {exc}"
            ) from exc


def load_tasks(file_path: str) -> list[dict[str, Any]]:
    """Carga y valida las tareas desde el archivo JSON."""
    ensure_tasks_file(file_path)

    if os.path.isdir(file_path):
        raise TaskTrackerError(
            f"La ruta '{file_path}' es un directorio, no un archivo JSON."
        )

    try:
        with open(file_path, "r", encoding="utf-8") as f:
            raw = f.read()
    except OSError as exc:
        raise TaskTrackerError(
            f"No se pudo leer el archivo '{file_path}': {exc}"
        ) from exc

    if not raw.strip():
        return []

    try:
        data = json.loads(raw)
    except json.JSONDecodeError as exc:
        raise TaskTrackerError(
            f"El archivo '{file_path}' contiene JSON inválido (línea {exc.lineno}, columna {exc.colno})."
        ) from exc

    if not isinstance(data, list):
        raise TaskTrackerError(
            f"Formato inválido en '{file_path}': se esperaba una lista JSON de tareas."
        )

    for index, item in enumerate(data):
        task_id = item.get("id") if isinstance(item, dict) else None
        if (
            not isinstance(item, dict)
            or isinstance(task_id, bool)
            or not isinstance(task_id, int)
            or task_id <= 0
            or not isinstance(item.get("description"), str)
            or item.get("status") not in VALID_STATUSES
        ):
            raise TaskTrackerError(
                f"Formato inválido en '{file_path}': la tarea en la posición {index} es incorrecta."
            )

    return data


def save_tasks(file_path: str, tasks: list[dict[str, Any]]) -> None:
    """Guarda las tareas en el archivo JSON de forma atómica."""
    directory = os.path.dirname(os.path.abspath(file_path)) or os.getcwd()
    temp_path = None
    try:
        fd, temp_path = tempfile.mkstemp(
            prefix=".tasks_", suffix=".tmp", dir=directory
        )
        with os.fdopen(fd, "w", encoding="utf-8") as f:
            json.dump(tasks, f, indent=2, ensure_ascii=False)
            f.write("\n")
        os.replace(temp_path, file_path)
    except OSError as exc:
        if temp_path and os.path.exists(temp_path):
            try:
                os.remove(temp_path)
            except OSError:
                pass
        raise TaskTrackerError(
            f"No se pudo guardar en '{file_path}': {exc}"
        ) from exc


def parse_task_id(raw_id: str) -> int:
    """Valida y convierte un argumento de ID a entero positivo."""
    try:
        task_id = int(raw_id)
    except ValueError as exc:
        raise TaskTrackerError(
            f"ID inválido '{raw_id}': debe ser un número entero positivo."
        ) from exc

    if task_id <= 0:
        raise TaskTrackerError(
            f"ID inválido '{raw_id}': debe ser mayor que cero."
        )
    return task_id


def validate_description(description: str) -> str:
    """Valida que la descripción de la tarea no esté vacía."""
    cleaned = description.strip()
    if not cleaned:
        raise TaskTrackerError("La descripción de la tarea no puede estar vacía.")
    return cleaned


def find_task_by_id(
    tasks: list[dict[str, Any]], task_id: int
) -> tuple[int, dict[str, Any]]:
    """Busca una tarea por ID y devuelve su índice y diccionario."""
    for idx, task in enumerate(tasks):
        if task.get("id") == task_id:
            return idx, task
    raise TaskTrackerError(f"No se encontró ninguna tarea con ID {task_id}.")


def next_task_id(tasks: list[dict[str, Any]]) -> int:
    """Calcula el siguiente ID único disponible."""
    if not tasks:
        return 1
    return max(int(task["id"]) for task in tasks) + 1


def cmd_add(args: list[str], file_path: str) -> int:
    """Agrega una nueva tarea."""
    if len(args) != 1:
        raise TaskTrackerError('Uso: add "<descripción>"')

    description = validate_description(args[0])
    tasks = load_tasks(file_path)
    now = current_timestamp()
    task_id = next_task_id(tasks)

    new_task = {
        "id": task_id,
        "description": description,
        "status": "todo",
        "createdAt": now,
        "updatedAt": now,
    }
    tasks.append(new_task)
    save_tasks(file_path, tasks)
    print(f"Tarea agregada correctamente (ID: {task_id})")
    return 0


def cmd_update(args: list[str], file_path: str) -> int:
    """Actualiza la descripción de una tarea existente."""
    if len(args) != 2:
        raise TaskTrackerError('Uso: update <id> "<nueva descripción>"')

    task_id = parse_task_id(args[0])
    description = validate_description(args[1])

    tasks = load_tasks(file_path)
    _, task = find_task_by_id(tasks, task_id)
    task["description"] = description
    task["updatedAt"] = current_timestamp()

    save_tasks(file_path, tasks)
    print(f"Tarea {task_id} actualizada correctamente.")
    return 0


def cmd_delete(args: list[str], file_path: str) -> int:
    """Elimina una tarea por su ID."""
    if len(args) != 1:
        raise TaskTrackerError("Uso: delete <id>")

    task_id = parse_task_id(args[0])
    tasks = load_tasks(file_path)
    idx, _ = find_task_by_id(tasks, task_id)
    tasks.pop(idx)

    save_tasks(file_path, tasks)
    print(f"Tarea {task_id} eliminada correctamente.")
    return 0


def cmd_mark_status(args: list[str], file_path: str, status: str) -> int:
    """Marca una tarea con un nuevo estado ('in-progress' o 'done')."""
    command_name = f"mark-{status}"
    if len(args) != 1:
        raise TaskTrackerError(f"Uso: {command_name} <id>")

    task_id = parse_task_id(args[0])
    tasks = load_tasks(file_path)
    _, task = find_task_by_id(tasks, task_id)

    task["status"] = status
    task["updatedAt"] = current_timestamp()

    save_tasks(file_path, tasks)
    print(f"Tarea {task_id} marcada como '{status}'.")
    return 0


def format_task_line(task: dict[str, Any]) -> str:
    """Formatea una tarea para su visualización en consola."""
    task_id = task.get("id", "?")
    status = task.get("status", "todo")
    description = task.get("description", "")
    created_at = task.get("createdAt", "-")
    updated_at = task.get("updatedAt", "-")
    return (
        f"[{task_id}] ({status}) {description}\n"
        f"    Creada: {created_at} | Actualizada: {updated_at}"
    )


def cmd_list(args: list[str], file_path: str) -> int:
    """Lista todas las tareas o las filtra por estado."""
    if len(args) > 1:
        raise TaskTrackerError("Uso: list [todo|in-progress|done]")

    status_filter = args[0] if args else None
    if status_filter is not None and status_filter not in VALID_STATUSES:
        valid = ", ".join(VALID_STATUSES)
        raise TaskTrackerError(
            f"Estado inválido '{status_filter}'. Estados válidos: {valid}."
        )

    tasks = load_tasks(file_path)
    if status_filter is not None:
        filtered = [t for t in tasks if t.get("status") == status_filter]
    else:
        filtered = tasks

    if not filtered:
        if status_filter:
            print(f"No hay tareas con estado '{status_filter}'.")
        else:
            print("No hay tareas registradas.")
        return 0

    header = (
        f"Tareas ({STATUS_LABELS[status_filter]}): {len(filtered)}"
        if status_filter
        else f"Todas las tareas: {len(filtered)}"
    )
    print(header)
    print("-" * len(header))
    for task in filtered:
        print(format_task_line(task))
    return 0


def print_usage() -> None:
    """Imprime la ayuda de uso del CLI."""
    usage = """Task Tracker CLI - Administrador de tareas

Uso:
  python task_cli.py <comando> [argumentos]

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
"""
    print(usage.strip())


def run_cli(argv: list[str], file_path: str | None = None) -> int:
    """Punto de entrada lógico del CLI."""
    target_file = file_path or get_tasks_file_path()

    if not argv or argv[0] in ("help", "-h", "--help"):
        print_usage()
        return 0

    command = argv[0]
    args = argv[1:]

    commands = {
        "add": lambda a: cmd_add(a, target_file),
        "update": lambda a: cmd_update(a, target_file),
        "delete": lambda a: cmd_delete(a, target_file),
        "mark-in-progress": lambda a: cmd_mark_status(a, target_file, "in-progress"),
        "mark-done": lambda a: cmd_mark_status(a, target_file, "done"),
        "list": lambda a: cmd_list(a, target_file),
    }

    handler = commands.get(command)
    if handler is None:
        print(
            f"Error: comando desconocido '{command}'.",
            file=sys.stderr,
        )
        print_usage()
        return 1

    try:
        return handler(args)
    except TaskTrackerError as exc:
        print(f"Error: {exc}", file=sys.stderr)
        return 1


def main() -> int:
    for stream in (sys.stdout, sys.stderr):
        if hasattr(stream, "reconfigure"):
            stream.reconfigure(encoding="utf-8", errors="replace")
    return run_cli(sys.argv[1:])


if __name__ == "__main__":
    sys.exit(main())
