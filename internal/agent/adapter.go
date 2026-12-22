// Package agent defines how a client consumes a gateway catalog. Adapters do no I/O.
package agent

import "github.com/yyy144250/seikogw/internal/catalog"

type Spec struct {
	ID, Name, Protocol string
	Multiple           bool
}
type Binding struct {
	URL, Token string
	Models     []catalog.Model
}
type Adapter interface {
	Spec() Spec
	// Render must preserve unrelated entries and reject conflicting edits.
	// An empty next binding requests removal of the previous managed entries.
	Render(current []byte, previous, next Binding) ([]byte, error)
}
