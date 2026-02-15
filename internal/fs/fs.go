package fs

import (
	"io/fs"
	"log"
	"path/filepath"
)

// Count the number of files in a given directory with the provided extension
func CountFiles(dir string, ext string) int {
	fileCount := 0
	err := filepath.WalkDir(dir, func(path string, dir fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if !dir.IsDir() && filepath.Ext(path) == ext {
			fileCount++
		}

		return nil
	})

	if err != nil {
		log.Fatal("[ERROR]: ", err)
	}

	return fileCount
}
