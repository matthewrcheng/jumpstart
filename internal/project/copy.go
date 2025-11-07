package project

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func copyTemplate(lang, targetDir string) error {
	templateDir := filepath.Join("internal", "templates", strings.ToLower(lang))

	if _, err := os.Stat(templateDir); os.IsNotExist(err) {
		return fmt.Errorf("template for language '%s' does not exist", lang)
	}

	return filepath.Walk(templateDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		relPath, err := filepath.Rel(templateDir, path)
		if err != nil {
			return err
		}

		targetPath := filepath.Join(targetDir, relPath)

		if info.IsDir() {
			return os.MkdirAll(targetPath, info.Mode())
		}

		srcFile, err := os.Open(path)
		if err != nil {
			return err
		}
		defer srcFile.Close()

		dstFile, err := os.Create(targetPath)
		if err != nil {
			return err
		}
		defer dstFile.Close()

		_, err = io.Copy(dstFile, srcFile)
		return err
	})
}
