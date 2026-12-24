// Package benchmarks contains reviewed tasks. No commands are loaded from a checkout.
package benchmarks

import "embed"

//go:embed */task.json */suite.json */example.json */acceptance.go.txt */*.patch */source.sha256
var Files embed.FS
