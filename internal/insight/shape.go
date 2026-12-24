package insight

import "github.com/yyy144250/seikogw/internal/requestshape"

// Preserve the existing event format for desktop history and the gateway.
type Shape = requestshape.Shape

func Measure(data []byte) *Shape { return requestshape.Measure(data) }
