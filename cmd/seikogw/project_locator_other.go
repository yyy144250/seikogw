//go:build !darwin

package main

import "os"

// Path fallback on platforms without a verified persistent file identity.
// A moved folder must be linked again.
func projectLocator(path string, _ os.FileInfo) string { return "path:" + path }
