// Package discovery advertises opaque sharing IDs only. Pairing always needs
// the existing one-use invitation delivered over a trusted channel.
package discovery

import (
	"errors"
	"net"
	"net/netip"
	"regexp"
	"sort"
	"strings"
)

var unavailable = errors.New("发现服务不可用，请检查本地网络权限或直接使用邀请")
var valid = regexp.MustCompile("^[a-f0-9]{12}$")

func Publish(address, id string) (func(), error) {
	a, err := netip.ParseAddrPort(address)
	if err != nil || !a.Addr().IsPrivate() || a.Port() == 0 || !valid.MatchString(id) {
		return nil, unavailable
	}
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, unavailable
	}
	for _, i := range interfaces {
		addrs, _ := i.Addrs()
		for _, v := range addrs {
			if p, ok := v.(*net.IPNet); ok && p.IP.String() == a.Addr().String() {
				return register(uint32(i.Index), a.Port(), id)
			}
		}
	}
	return nil, unavailable
}
func Browse(exclude string) ([]string, error) {
	names, err := browse(0)
	return filter(names, exclude), err
}
func filter(names []string, exclude string) []string {
	out := []string{}
	seen := map[string]bool{}
	for _, name := range names {
		id, ok := strings.CutPrefix(name, "SeikoGW-")
		if ok && valid.MatchString(id) && id != exclude && !seen[id] {
			out = append(out, id)
			seen[id] = true
		}
	}
	sort.Strings(out)
	return out
}
