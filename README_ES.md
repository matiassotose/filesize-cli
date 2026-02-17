# Go Filesize CLI (Español)

Una herramienta de línea de comandos ligera y sin dependencias para analizar el uso del disco, escrita en Go.

## Algoritmos y Decisiones de Diseño

Para cumplir con el objetivo de ser "lo más ligero y rápido posible" incluso analizando millones de archivos, se han seleccionado los siguientes algoritmos y estructuras de datos:

### 1. Modo Estándar (Análisis Top-N)
*   **Estructura**: Min-Heap (Montículo de Mínimos / Cola de Prioridad).
*   **Por qué**: En lugar de almacenar todos los archivos en memoria y ordenarlos al final ($O(M \log M)$), mantenemos una estructura de montículo de tamaño fijo $N$.
*   **Complejidad**:
    *   **Tiempo**: $O(M \log N)$, donde $M$ son los archivos totales y $N$ es el límite (ej. 10).
    *   **Memoria**: $O(1)$ (Constante). Solo almacenamos $N$ elementos en RAM. Escanear 100 archivos o 100 millones de archivos usa la misma cantidad mínima de memoria (~KB).

### 2. Modo `-all` (Procesar Todo)
*   **Estructura**: Volcado a Disco (Spill-to-Disk) / Archivo Temporal.
*   **Por qué**: Cuando se procesan **todos** los archivos coincidentes (ej. para borrarlos), guardar millones de rutas en memoria consumiría muchísima RAM ($O(M)$).
*   **Solución**: Escribimos los archivos encontrados en un archivo binario temporal (usando `encoding/gob`) conforme los encontramos.
*   **Complejidad**:
    *   **Tiempo**: Ligeramente mayor I/O debido a la escritura/lectura del temp, pero evita saturar la RAM.
    *   **Memoria**: $O(1)$ (Constante). Nunca cargamos la lista completa en RAM. Leemos el archivo temporal línea por línea para mostrar o borrar.

### 3. Recorrido de Archivos (Streaming)
*   **Método**: `filepath.WalkDir`.
*   **Por qué**: La función `WalkDir` de Go es superior a la antigua `Walk` porque reutiliza la información del sistema de archivos (`DirEntry`), evitando llamadas al sistema `lstat` innecesarias.
*   **Memoria**: Uso de pila (stack) mínimo y constante, evitando la recursión profunda que podría causar desbordamientos.

### 4. Agrupación por Carpetas
*   **Estructura**: Mapa Hash (`map[string]int64`).
*   **Por qué**: Para acumular tamaños por carpeta en tiempo real.
*   **Eficiencia**: Inserción $O(1)$. Solo almacenamos las rutas de directorios que contienen archivos, optimizando el uso de memoria frente a árboles de objetos completos.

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

### Eliminar Archivos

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
