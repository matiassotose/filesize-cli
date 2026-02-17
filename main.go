package main

import (
	"bufio"
	"container/heap"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// --- Configuration & i18n ---

type Config struct {
	Language string `json:"language"`
}

var currentLang = "en"

var messages = map[string]map[string]string{
	"en": {
		"analyzing":          "Analyzing '%s'...\n",
		"error_access":       "Error accessing '%s': %v\n",
		"not_dir":            "'%s' is not a directory\n",
		"error_walk":         "Error walking: %v\n",
		"report_header":      "\n--- Final Report ---\n",
		"scanned_files":      "Scanned files: %d\n",
		"total_size":         "Total size: %s\n",
		"time":               "Time: %s\n\n",
		"top_files":          "Top %d Largest Files:\n",
		"top_folders":        "Top %d Largest Folders:\n",
		"header_size":        "SIZE",
		"header_path":        "PATH",
		"delete_warning":     "\nWARNING: Are you sure you want to DELETE these %d files?\nThis action is irreversible. Type '%s' (uppercase) to confirm: ",
		"delete_confirm_key": "YES",
		"deleting":           "\nDeleting files...",
		"deleted":            "Deleted: %s\n",
		"delete_error":       "Error deleting '%s': %v\n",
		"delete_complete":    "\nOperation complete. %d files deleted.\n",
		"cancelled":          "Operation cancelled.",
		"delete_group_error": "Error: The -delete option is not allowed in group mode (-group) for safety.",
		"confirm_prompt":     "Type '%s' to confirm: ",
	},
	"es": {
		"analyzing":          "Analizando '%s'...\n",
		"error_access":       "Error accediendo a '%s': %v\n",
		"not_dir":            "'%s' no es un directorio\n",
		"error_walk":         "Error al recorrer: %v\n",
		"report_header":      "\n--- Reporte Final ---\n",
		"scanned_files":      "Archivos escaneados: %d\n",
		"total_size":         "Tamaño total: %s\n",
		"time":               "Tiempo: %s\n\n",
		"top_files":          "Top %d Archivos más pesados:\n",
		"top_folders":        "Top %d Carpetas más pesadas:\n",
		"header_size":        "TAMAÑO",
		"header_path":        "RUTA",
		"delete_warning":     "\nADVERTENCIA: ¿Estás seguro de que quieres ELIMINAR estos %d archivos?\nEsta acción es irreversible. Escribe '%s' (mayúsculas) para confirmar: ",
		"delete_confirm_key": "SI",
		"deleting":           "\nEliminando archivos...",
		"deleted":            "Eliminado: %s\n",
		"delete_error":       "Error al eliminar '%s': %v\n",
		"delete_complete":    "\nOperación completada. %d archivos eliminados.\n",
		"cancelled":          "Operación cancelada.",
		"delete_group_error": "Error: La opción -delete no está permitida en modo agrupación (-group) por seguridad.",
		"confirm_prompt":     "Escribe '%s' para confirmar: ",
	},
}

func getMsg(key string, args ...interface{}) string {
	langMap, ok := messages[currentLang]
	if !ok {
		langMap = messages["en"]
	}
	msg, ok := langMap[key]
	if !ok {
		return key
	}
	if len(args) > 0 {
		return fmt.Sprintf(msg, args...)
	}
	return msg
}

func loadConfig() {
	file, err := os.Open("config.json")
	if err != nil {
		// If config file doesn't exist, default to English
		return
	}
	defer file.Close()

	var config Config
	decoder := json.NewDecoder(file)
	err = decoder.Decode(&config)
	if err == nil && config.Language != "" {
		if _, ok := messages[config.Language]; ok {
			currentLang = config.Language
		}
	}
}

// --- Min-Heap Implementation for Top-N Files ---

type FileItem struct {
	Path string
	Size int64
}

// FileHeap implements heap.Interface and holds FileItems.
type FileHeap []FileItem

func (h FileHeap) Len() int           { return len(h) }
func (h FileHeap) Less(i, j int) bool { return h[i].Size < h[j].Size } // Min-Heap based on Size
func (h FileHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *FileHeap) Push(x interface{}) {
	*h = append(*h, x.(FileItem))
}

func (h *FileHeap) Pop() interface{} {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

// --- Folder Grouping Logic ---

type FolderItem struct {
	Path string
	Size int64
}

// --- Formatting Helpers ---

func formatBytes(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(b)/float64(div), "KMGTPE"[exp])
}

func main() {
	// Load config first to determine language
	loadConfig()

	// Flags
	dirPtr := flag.String("path", ".", "Directory to analyze")
	nPtr := flag.Int("n", 10, "Number of items to show")
	groupPtr := flag.Bool("group", false, "Group by folder (sums total size)")
	extPtr := flag.String("ext", "", "Filter by extension (comma separated, e.g., .log,.mp4)")
	deletePtr := flag.Bool("delete", false, "Delete found files (with safety confirmation)")
	flag.Parse()

	rootDir := *dirPtr
	topN := *nPtr
	groupByFolder := *groupPtr
	extensions := *extPtr
	shouldDelete := *deletePtr

	// Safety check: Don't allow delete with group mode (too risky for now)
	if shouldDelete && groupByFolder {
		fmt.Fprintln(os.Stderr, getMsg("delete_group_error"))
		os.Exit(1)
	}

	// Parse extensions into a map for O(1) lookup
	allowedExts := make(map[string]bool)
	if extensions != "" {
		parts := strings.Split(extensions, ",")
		for _, ext := range parts {
			allowedExts[strings.ToLower(strings.TrimSpace(ext))] = true
		}
	}

	// Validation
	info, err := os.Stat(rootDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, getMsg("error_access", rootDir, err))
		os.Exit(1)
	}
	if !info.IsDir() {
		fmt.Fprintf(os.Stderr, getMsg("not_dir", rootDir))
		os.Exit(1)
	}

	fmt.Printf(getMsg("analyzing", rootDir))
	startTime := time.Now()

	// Data Structures
	fileHeap := &FileHeap{}
	heap.Init(fileHeap)

	folderMap := make(map[string]int64)
	var totalSize int64
	var fileCount int64

	// Walker
	err = filepath.WalkDir(rootDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			// Skip permission errors or missing files gracefully
			return nil
		}
		if !d.IsDir() {
			// Extension Filter
			if len(allowedExts) > 0 {
				ext := strings.ToLower(filepath.Ext(path))
				if !allowedExts[ext] {
					return nil
				}
			}

			info, err := d.Info()
			if err != nil {
				return nil
			}
			size := info.Size()
			fileCount++
			totalSize += size

			// Logic for Group by Folder
			if groupByFolder {
				dirPath := filepath.Dir(path)
				folderMap[dirPath] += size
			} else {
				// Logic for Top-N Files using Min-Heap
				if fileHeap.Len() < topN {
					heap.Push(fileHeap, FileItem{Path: path, Size: size})
				} else if size > (*fileHeap)[0].Size {
					heap.Pop(fileHeap)
					heap.Push(fileHeap, FileItem{Path: path, Size: size})
				}
			}
		}
		return nil
	})

	if err != nil {
		fmt.Fprintf(os.Stderr, getMsg("error_walk", err))
	}

	duration := time.Since(startTime)
	fmt.Printf(getMsg("report_header"))
	fmt.Printf(getMsg("scanned_files", fileCount))
	fmt.Printf(getMsg("total_size", formatBytes(totalSize)))
	fmt.Printf(getMsg("time", duration))

	if groupByFolder {
		// Convert map to slice for sorting
		folders := make([]FolderItem, 0, len(folderMap))
		for k, v := range folderMap {
			folders = append(folders, FolderItem{Path: k, Size: v})
		}

		// Sort descending by size
		sort.Slice(folders, func(i, j int) bool {
			return folders[i].Size > folders[j].Size
		})

		limit := topN
		if len(folders) < limit {
			limit = len(folders)
		}

		fmt.Printf(getMsg("top_folders", limit))
		fmt.Printf("%-12s %s\n", getMsg("header_size"), getMsg("header_path"))
		fmt.Println(strings.Repeat("-", 60))
		for i := 0; i < limit; i++ {
			fmt.Printf("%-12s %s\n", formatBytes(folders[i].Size), folders[i].Path)
		}

	} else {
		// Extract from Heap and Sort Descending
		files := make([]FileItem, 0, fileHeap.Len())
		for fileHeap.Len() > 0 {
			files = append(files, heap.Pop(fileHeap).(FileItem))
		}
		// The heap pops the smallest first (Min-Heap), so we reverse to get Descending order
		sort.Slice(files, func(i, j int) bool {
			return files[i].Size > files[j].Size
		})

		fmt.Printf(getMsg("top_files", len(files)))
		fmt.Printf("%-12s %s\n", getMsg("header_size"), getMsg("header_path"))
		fmt.Println(strings.Repeat("-", 60))
		for _, f := range files {
			fmt.Printf("%-12s %s\n", formatBytes(f.Size), f.Path)
		}

		if shouldDelete && len(files) > 0 {
			reader := bufio.NewReader(os.Stdin)
			confirmKey := getMsg("delete_confirm_key")
			fmt.Printf(getMsg("delete_warning", len(files), confirmKey))

			confirmation, _ := reader.ReadString('\n')
			confirmation = strings.TrimSpace(confirmation)

			if confirmation == confirmKey {
				fmt.Println(getMsg("deleting"))
				deletedCount := 0
				for _, f := range files {
					err := os.Remove(f.Path)
					if err != nil {
						fmt.Printf(getMsg("delete_error", f.Path, err))
					} else {
						fmt.Printf(getMsg("deleted", f.Path))
						deletedCount++
					}
				}
				fmt.Printf(getMsg("delete_complete", deletedCount))
			} else {
				fmt.Println(getMsg("cancelled"))
			}
		}
	}
}
