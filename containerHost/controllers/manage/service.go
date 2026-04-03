package manage

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/ukilolll/hoster/pkg"
	// "google.golang.org/protobuf/types/known/timestamppb"
)

func listFolader(path string) ([]map[string]any ,error) {
		entries, err := os.ReadDir(path)
		if err != nil {
			return nil,pkg.NewHttpError(400,"folder not found")
		}

		var data []map[string]any
		for _, entry := range entries {
			info, err := entry.Info()
			if err != nil {
				fmt.Printf("Failed to stat %s: %v\n", entry.Name(), err)
				continue
			}
			data = append(data, map[string]any{
				"name":     info.Name(),
				"size":     info.Size(),
				"modified": info.ModTime(),
				"is_dir":   info.IsDir(),
			})
		}

		return data,nil
}

func isSafePath(input ...string) (string, bool) {
	joined := filepath.Join(input...)
	cleaned := filepath.Clean(joined)

	// Reject absolute paths and any `..` components
	// if filepath.IsAbs(cleaned) || strings.Contains(cleaned, "..")  {
	// 	return "", false
	// }
	if  strings.Contains(cleaned, "..")  {
		return "", false
	}

	return cleaned, true
}