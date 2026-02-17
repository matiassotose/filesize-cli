# Go Filesize CLI

A lightweight, zero-dependency command-line tool to analyze disk usage, written in Go.

*Para leer la documentación en Español, consulte [README_ES.md](README_ES.md)*

## Algorithms and Design Decisions

To meet the goal of being "as lightweight and fast as possible" while handling millions of files safely, the following algorithms and data structures were selected:

### 1. Default Mode (Top-N Analysis)
*   **Structure**: Min-Heap (Priority Queue).
*   **Why**: Instead of storing all files in memory and sorting them at the end ($O(M \log M)$), we maintain a fixed-size Min-Heap of size $N$.
*   **Complexity**:
    *   **Time**: $O(M \log N)$, where $M$ is total files and $N$ is the limit (e.g., 10).
    *   **Memory**: $O(1)$ (Constant). We only store $N$ elements in RAM. Scanning 100 files or 100 million files uses the same tiny amount of memory (~few KB).

### 2. `-all` Mode (Process Everything)
*   **Structure**: Spill-to-Disk (Temporary File).
*   **Why**: When processing **all** matching files (e.g., to delete them), storing millions of file paths in a slice would consume massive amounts of RAM ($O(M)$).
*   **Solution**: We stream found files to a temporary binary file on disk (using `encoding/gob`) as they are found.
*   **Complexity**:
    *   **Time**: Slightly higher I/O due to writing/reading the temp file, but avoids swap thrashing.
    *   **Memory**: $O(1)$ (Constant). We never load the full list into RAM. We read the temp file line-by-line for display and deletion.

### 3. File Traversal
*   **Method**: `filepath.WalkDir` (Streaming).
*   **Why**: Go's `WalkDir` is superior to `Walk` because it avoids unnecessary `lstat` system calls by reusing directory entry information.
*   **Memory**: Uses minimal stack space, avoiding recursion depth issues typical in other languages.

### 4. Folder Grouping
*   **Structure**: Hash Map (`map[string]int64`).
*   **Why**: To accumulate sizes per folder in real-time.
*   **Efficiency**: $O(1)$ insertion. We only store paths for directories containing files, which is much lighter than building a full file system tree in memory.

## Usage

### Build
```bash
go build -o filesize-cli main.go
# Or using make
make build
```

### Run

Analyze the current directory (top 10 files):
```bash
./filesize-cli
```

Analyze a specific path and show top 20:
```bash
./filesize-cli -path /var/log -n 20
```

Filter by extension (e.g., only video files or logs):
```bash
./filesize-cli -ext .mp4,.mkv,.avi
# Case-insensitive
./filesize-cli -ext .Log
```

Group by folder (sums the size of direct files):
```bash
./filesize-cli -group
```

### Delete Files

To delete the files found (works in combination with `-ext` and `-n`):
```bash
./filesize-cli -ext .csv -n 10 -delete
```

To find and delete **ALL** matching files (ignoring the top-N limit):
```bash
./filesize-cli -ext .csv -all -delete
```
**Note:** The command will show the list of files to be deleted and ask for explicit confirmation (type "YES" in uppercase) before deleting anything.
*This option is not available in `-group` mode for safety.*

## Configuration (Language)

You can change the language (English/Spanish) by creating a `config.json` file in the same directory as the executable.

Default (`config.json`):
```json
{
  "language": "en"
}
```

To switch to Spanish:
```json
{
  "language": "es"
}
```
