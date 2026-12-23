package catalog

import "testing"

func TestMetadata(t *testing.T) {
	m := Decode([]byte(`{"context_length":"32768","max_output_tokens":2048,"capabilities":{"vision":true},"supports_tools":true,"pricing":{"currency":"USD","input_per_million":2,"output_per_million":3}}`))
	if m.Window != 32768 || m.MaxOutput != 2048 || len(m.Capabilities) != 2 || m.Price == nil || m.Price.Cache != 2 {
		t.Fatal(m)
	}
	m = Decode([]byte(`{"context_window":-3,"pricing":{"input":2,"output":3}}`))
	if m.Price != nil || m.Window != 0 {
		t.Fatal(m)
	}
}
