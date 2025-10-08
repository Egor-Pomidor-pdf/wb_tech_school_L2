package utils

import (
	"net/url"
	"path/filepath"
	"strings"
)

func UrlToPath(u url.URL) string { 
	path := u.Path
	 if !strings.Contains(path, ".") { path = filepath.Join(path, "index.html") } 
	 return path }