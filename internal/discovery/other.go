//go:build !darwin || !cgo

package discovery

func register(uint32, uint16, string) (func(), error) { return nil, unavailable }
func browse(uint32) ([]string, error)                 { return nil, unavailable }
