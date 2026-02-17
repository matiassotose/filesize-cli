# Go Filesize CLI (Español)

Una herramienta de línea de comandos ligera y sin dependencias para analizar el uso del disco, escrita en Go.

## Algoritmos y Decisiones de Diseño

Para cumplir con el objetivo de ser "lo más ligero y rápido posible", se han seleccionado los siguientes algoritmos y estructuras de datos:

1.  **Min-Heap (Montículo de Mínimos) para Top-N**:
    *   **Por qué**: En lugar de almacenar todos los archivos en memoria y ordenarlos al final ($O(M \log M)$), mantenemos una estructura de montículo de tamaño fijo $N$ (ej. 10 elementos).
    *   **Complejidad**: $O(M \log N)$ en tiempo, $O(1)$ en memoria auxiliar (solo guardamos N elementos). Esto permite escanear millones de archivos con un consumo de RAM despreciable.

2.  **Streaming Traversal (`filepath.WalkDir`)**:
    *   **Por qué**: La función `WalkDir` de Go evita llamadas al sistema `lstat` innecesarias al reutilizar la información del directorio (`DirEntry`). Es significativamente más rápida y ligera que la antigua `filepath.Walk` o implementaciones recursivas manuales.
    *   **Memoria**: Uso de stack mínimo y constante, evitando la recursión profunda que podría desbordar la pila en sistemas de archivos muy profundos.

3.  **Agrupación Hash-Map (`map[string]int64`)**:
    *   **Por qué**: Para agrupar por carpetas, utilizamos un mapa hash para acumular tamaños en tiempo real.
    *   **Eficiencia**: Inserción y actualización en tiempo constante $O(1)$. Solo se almacenan las rutas de los directorios que contienen archivos, optimizando el uso de memoria frente a árboles de objetos completos.

## Uso

### Compilar
```bash
go build -o filesize-cli main.go
# O usando make
make build
```

### Ejecutar

Analizar el directorio actual (top 10 archivos):
```bash
./filesize-cli
```

Analizar una ruta específica y mostrar top 20:
```bash
./filesize-cli -path /var/log -n 20
```

Filtrar por extensión (ej. solo archivos de video o logs):
```bash
./filesize-cli -ext .mp4,.mkv,.avi
# O case-insensitive (funciona igual)
./filesize-cli -ext .Log
```

Agrupar por carpetas (suma el tamaño de archivos directos):
```bash
./filesize-cli -group
```

### Eliminar Archivos (¡Nuevo!)

Para eliminar los archivos encontrados (funciona en combinación con `-ext` y `-n`):
```bash
./filesize-cli -ext .csv -n 10 -delete
```

Para buscar y eliminar **TODOS** los archivos coincidentes (ignorando el límite top-N):
```bash
./filesize-cli -ext .csv -all -delete
```

**Nota:** El comando mostrará la lista de archivos que se van a eliminar y pedirá una confirmación explícita (escribir "SI" en mayúsculas) antes de borrar nada.
*Esta opción no está disponible en modo `-group` por seguridad.*

## Configuración (Idioma)

Puedes cambiar el idioma (Inglés/Español) creando un archivo `config.json` en el mismo directorio que el ejecutable.

Por defecto (`config.json`):
```json
{
  "language": "en"
}
```

Para cambiar a Español:
```json
{
  "language": "es"
}
```
