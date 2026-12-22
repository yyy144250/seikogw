package config

import (
	"crypto/sha256"
	"fmt"
	"strconv"
)

// SourceRef identifies a credential slot without depending on its current secret.
// ProviderID and Model remain on Target to preserve existing route policies.
const PlanProvider int64 = -2

type SourceRef struct{ Kind, Account string }

func APISource(provider, key int64) SourceRef {
	if key == 0 {
		return SourceRef{Kind: "anonymous"}
	}
	return SourceRef{"api", strconv.FormatInt(provider, 10) + "/" + strconv.FormatInt(key, 10)}
}
func PlanSource(profile string) SourceRef {
	sum := sha256.Sum256([]byte(profile))
	return SourceRef{"subscription", fmt.Sprintf("%x", sum[:12])}
}
