// Package benchmarks contains reviewed tasks. No commands are loaded from a checkout.
package benchmarks

import "embed"

//go:embed */task.json */suite.json */acceptance.go.txt */*.patch
var Files embed.FS
