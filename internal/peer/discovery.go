package peer

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
)

func serviceID(cert []byte) string {
	sum := sha256.Sum256(cert)
	return fmt.Sprintf("%x", sum[:6])
}
func (h *Host) ServiceID() string { return serviceID(h.cert) }

// This short label disambiguates devices. Only PairFrom validates the invitation.
func MatchesService(raw, id string) bool {
	if len(raw) > 8192 {
		return false
	}
	b, e := base64.RawURLEncoding.DecodeString(strings.TrimSpace(raw))
	var i invitation
	return e == nil && json.Unmarshal(b, &i) == nil && len(i.Certificate) > 0 && serviceID(i.Certificate) == id
}
