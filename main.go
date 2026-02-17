package main

import (
	"bufio"
	"container/heap"
	"embed"
	"encoding/gob"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// --- Configuration & i18n ---

//go:embed locales/*.json
var localeFS embed.FS

type Config struct {
	Language string `json:"language"`
}

var currentMessages map[string]string

func loadMessages(lang string) {
	// Intentar cargar el archivo de idioma solicitado
	content, err := localeFS.ReadFile(fmt.Sprintf("locales/%s.json", lang))
	if err != nil {
		// Fallback a inglés si falla (ej. idioma no existe)
		content, _ = localeFS.ReadFile("locales/en.json")
	}

	if len(content) > 0 {
		json.Unmarshal(content, &currentMessages)
	}
}

func getMsg(key string, args ...interface{}) string {
	msg, ok := currentMessages[key]
	if !ok {
		return key // Devuelve la clave si no encuentra traducción
	}
	if len(args) > 0 {
		return fmt.Sprintf(msg, args...)
	}
	return msg
}

func loadConfig() {
	// Default language
	lang := "en"

	file, err := os.Open("config.json")
	if err == nil {
		defer file.Close()
		var config Config
		decoder := json.NewDecoder(file)
		if decoder.Decode(&config) == nil && config.Language != "" {
			lang = config.Language
		}
	}

	loadMessages(lang)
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
	// Load config and messages first
	loadConfig()

	// Flags
	dirPtr := flag.String("path", ".", "Directory to analyze")
	nPtr := flag.Int("n", 10, "Number of items to show")
	allPtr := flag.Bool("all", false, "Process all files (ignores -n)")
	groupPtr := flag.Bool("group", false, "Group by folder (sums total size)")
	extPtr := flag.String("ext", "", "Filter by extension (comma separated, e.g., .log,.mp4)")
	deletePtr := flag.Bool("delete", false, "Delete found files (with safety confirmation)")
	flag.Parse()

	rootDir := *dirPtr
	topN := *nPtr
	processAll := *allPtr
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
	// Always use Heap for summary/preview, even in -all mode
	fileHeap := &FileHeap{}
	heap.Init(fileHeap)

	// For -all mode, use a temporary file instead of RAM slice
	var tempFile *os.File
	var encoder *gob.Encoder

	if processAll {
		var err error
		tempFile, err = os.CreateTemp("", "filesize-cli-*.tmp")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating temp file: %v\n", err)
			os.Exit(1)
		}
		defer os.Remove(tempFile.Name()) // Clean up on exit
		defer tempFile.Close()

		encoder = gob.NewEncoder(tempFile)
	}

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
				// Always maintain Top-N heap for summary
				if fileHeap.Len() < topN {
					heap.Push(fileHeap, FileItem{Path: path, Size: size})
				} else if size > (*fileHeap)[0].Size {
					heap.Pop(fileHeap)
					heap.Push(fileHeap, FileItem{Path: path, Size: size})
				}

				// If processAll, spill to disk
				if processAll {
					err := encoder.Encode(FileItem{Path: path, Size: size})
					if err != nil {
						fmt.Fprintf(os.Stderr, "Error writing to temp file: %v\n", err)
						return err
					}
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
		if processAll {
			limit = len(folders)
		} else if len(folders) < limit {
			limit = len(folders)
		}

		fmt.Printf(getMsg("top_folders", limit))
		fmt.Printf("%-12s %s\n", getMsg("header_size"), getMsg("header_path"))
		fmt.Println(strings.Repeat("-", 60))
		for i := 0; i < limit; i++ {
			fmt.Printf("%-12s %s\n", formatBytes(folders[i].Size), folders[i].Path)
		}

	} else {
		// Extract from Heap and Sort Descending for Preview
		// Note: Even in -all mode, we first show the Top-N from heap as a summary.
		previewFiles := make([]FileItem, 0, fileHeap.Len())
		for fileHeap.Len() > 0 {
			previewFiles = append(previewFiles, heap.Pop(fileHeap).(FileItem))
		}
		// Sort Descending
		sort.Slice(previewFiles, func(i, j int) bool {
			return previewFiles[i].Size > previewFiles[j].Size
		})

		fmt.Printf(getMsg("top_files", len(previewFiles)))
		fmt.Printf("%-12s %s\n", getMsg("header_size"), getMsg("header_path"))
		fmt.Println(strings.Repeat("-", 60))
		for _, f := range previewFiles {
			fmt.Printf("%-12s %s\n", formatBytes(f.Size), f.Path)
		}

		if processAll && fileCount > int64(topN) {
			fmt.Printf("... %s %d %s\n", getMsg("and"), fileCount-int64(topN), getMsg("more_files"))
		}

		if shouldDelete && fileCount > 0 {
			reader := bufio.NewReader(os.Stdin)

			// Optional: View all files
			if processAll && fileCount > int64(topN) {
				fmt.Printf("\n%s (y/N): ", getMsg("view_all_prompt"))
				viewAllConf, _ := reader.ReadString('\n')
				if strings.TrimSpace(strings.ToLower(viewAllConf)) == "y" {
					// Read from temp file and print
					tempFile.Seek(0, 0) // Rewind
					decoder := gob.NewDecoder(tempFile)
					fmt.Println("\n--- All Files ---")
					for {
						var item FileItem
						err := decoder.Decode(&item)
						if err == io.EOF {
							break
						}
						if err != nil {
							fmt.Printf("Error reading temp: %v\n", err)
							break
						}
						fmt.Printf("%-12s %s\n", formatBytes(item.Size), item.Path)
					}
					fmt.Println("-----------------")
				}
			}

			confirmKey := getMsg("delete_confirm_key")
			fmt.Printf(getMsg("delete_warning", fileCount, confirmKey))

			confirmation, _ := reader.ReadString('\n')
			confirmation = strings.TrimSpace(confirmation)

			if confirmation == confirmKey {
				fmt.Println(getMsg("deleting"))
				deletedCount := 0

				if processAll {
					// Delete from temp file list
					tempFile.Seek(0, 0) // Rewind
					decoder := gob.NewDecoder(tempFile)
					for {
						var item FileItem
						err := decoder.Decode(&item)
						if err == io.EOF {
							break
						}
						if err != nil {
							break
						}

						delErr := os.Remove(item.Path)
						if delErr != nil {
							fmt.Printf(getMsg("delete_error", item.Path, delErr))
						} else {
							// Optional: Don't spam stdout for millions of files, maybe progress dot?
							// For now keep verbose as requested.
							fmt.Printf(getMsg("deleted", item.Path))
							deletedCount++
						}
					}
				} else {
					// Delete from heap preview list
					for _, f := range previewFiles {
						err := os.Remove(f.Path)
						if err != nil {
							fmt.Printf(getMsg("delete_error", f.Path, err))
						} else {
							fmt.Printf(getMsg("deleted", f.Path))
							deletedCount++
						}
					}
				}

				fmt.Printf(getMsg("delete_complete", deletedCount))
			} else {
				fmt.Println(getMsg("cancelled"))
			}
		}
	}
}
