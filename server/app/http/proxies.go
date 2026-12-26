package http

import (
	"net/netip"
	"slices"
	"strings"
)

// parseProxies reads a comma-separated list of IPs and CIDR ranges.
func parseProxies(list string) ([]netip.Prefix, error) {
	var proxies []netip.Prefix
	for item := range strings.SplitSeq(list, ",") {
		if item = strings.TrimSpace(item); item == "" {
			continue
		}
		if !strings.Contains(item, "/") {
			address, err := netip.ParseAddr(item)
			if err != nil {
				return nil, err
			}
			proxies = append(proxies, netip.PrefixFrom(address, address.BitLen()))
			continue
		}
		prefix, err := netip.ParsePrefix(item)
		if err != nil {
			return nil, err
		}
		proxies = append(proxies, prefix)
	}

	return proxies, nil
}

func isProxy(proxies []netip.Prefix, address netip.Addr) bool {
	for _, proxy := range proxies {
		if proxy.Contains(address.Unmap()) {
			return true
		}
	}

	return false
}

// clientAddress returns the right-most forwarded address that is not one of our
// proxies: anything further left was written by the client.
func clientAddress(proxies []netip.Prefix, headers []string) string {
	client := ""
	for _, item := range slices.Backward(strings.Split(strings.Join(headers, ","), ",")) {
		address, err := netip.ParseAddr(strings.TrimSpace(item))
		if err != nil {
			return ""
		}
		client = address.Unmap().String()
		if !isProxy(proxies, address) {
			break
		}
	}

	return client
}
