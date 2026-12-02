Puedes ejecutar el programa directamente con Python o mediante `task-cli.bat` en Windows.

### Comandos 

```bash
# Agregar una tarea
python task_cli.py add "Comprar víveres"

# Actualizar una tarea por ID
python task_cli.py update 1 "Comprar víveres y cocinar la cena"

# Eliminar una tarea por ID
python task_cli.py delete 1

# Marcar una tarea como en progreso o realizada
python task_cli.py mark-in-progress 1
python task_cli.py mark-done 1

# Listar tareas
python task_cli.py list
python task_cli.py list done
python task_cli.py list todo
python task_cli.py list in-progress

# Mostrar ayuda
python task_cli.py help
```

