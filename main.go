package main

import (
	"container/heap"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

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
	// Flags
	dirPtr := flag.String("path", ".", "Directorio a analizar")
	nPtr := flag.Int("n", 10, "Número de items a mostrar")
	groupPtr := flag.Bool("group", false, "Agrupar por carpetas (suma el tamaño total)")
	extPtr := flag.String("ext", "", "Filtrar por extensión (separadas por coma, ej: .log,.mp4)")
	flag.Parse()

	rootDir := *dirPtr
	topN := *nPtr
	groupByFolder := *groupPtr
	extensions := *extPtr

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
		fmt.Fprintf(os.Stderr, "Error accediendo a '%s': %v\n", rootDir, err)
		os.Exit(1)
	}
	if !info.IsDir() {
		fmt.Fprintf(os.Stderr, "'%s' no es un directorio\n", rootDir)
		os.Exit(1)
	}

	fmt.Printf("Analizando '%s'...\n", rootDir)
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
		fmt.Fprintf(os.Stderr, "Error al recorrer: %v\n", err)
	}

	duration := time.Since(startTime)
	fmt.Printf("\n--- Reporte Final ---\n")
	fmt.Printf("Archivos escaneados: %d\n", fileCount)
	fmt.Printf("Tamaño total: %s\n", formatBytes(totalSize))
	fmt.Printf("Tiempo: %s\n\n", duration)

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

		fmt.Printf("Top %d Carpetas más pesadas:\n", limit)
		fmt.Printf("%-12s %s\n", "TAMAÑO", "RUTA")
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

		fmt.Printf("Top %d Archivos más pesados:\n", len(files))
		fmt.Printf("%-12s %s\n", "TAMAÑO", "RUTA")
		fmt.Println(strings.Repeat("-", 60))
		for _, f := range files {
			fmt.Printf("%-12s %s\n", formatBytes(f.Size), f.Path)
		}
	}
}
