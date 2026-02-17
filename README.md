# Go Filesize CLI

A lightweight, zero-dependency command-line tool to analyze disk usage, written in Go.

*Para leer la documentación en Español, consulte [README_ES.md](README_ES.md)*

## Algorithms and Design Decisions

To meet the goal of being "as lightweight and fast as possible", the following algorithms and data structures were selected:

1.  **Min-Heap for Top-N Selection**:
    *   **Why**: Instead of storing all files in memory and sorting them at the end ($O(M \log M)$), we maintain a fixed-size Min-Heap of size $N$ (e.g., 10 elements).
    *   **Complexity**: $O(M \log N)$ time, $O(1)$ auxiliary memory (only storing N elements). This allows scanning millions of files with negligible RAM usage.

2.  **Streaming Traversal (`filepath.WalkDir`)**:
    *   **Why**: Go's `WalkDir` avoids unnecessary `lstat` system calls by reusing directory entry information (`DirEntry`). It is significantly faster and lighter than the old `filepath.Walk` or manual recursive implementations.
    *   **Memory**: Minimal and constant stack usage, avoiding deep recursion that could overflow the stack in very deep file systems.

3.  **Hash-Map Grouping (`map[string]int64`)**:
    *   **Why**: For folder grouping, we use a hash map to accumulate sizes in real-time.
    *   **Efficiency**: Constant time insertion and update $O(1)$. Only directory paths containing files are stored, optimizing memory usage compared to full object trees.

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

### Delete Files (New!)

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
