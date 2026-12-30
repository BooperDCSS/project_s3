package main

import (
	"os"
	"strings"
)

func (cfg apiConfig) ensureAssetsDir() error {
	if _, err := os.Stat(cfg.assetsRoot); os.IsNotExist(err) {
		return os.Mkdir(cfg.assetsRoot, 0755)
	}
	return nil
}

func getMediaExt (mediaType string) string {
	stringParts := strings.Split(mediaType, "/")
	if len(stringParts) != 2 {
		return ".bin"
	}

	return stringParts[1]
}
