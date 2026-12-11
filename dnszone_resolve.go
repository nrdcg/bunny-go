package bunny

import (
	"context"
	"errors"
)

// ResolvedDNSZone represents the response of the Resolve DNS Zone ID API endpoint.
//
// Bunny.net API docs: https://bunny.net/docs/api-reference/core/dns-zone/resolve-dns-zone-id-by-domain
type ResolvedDNSZone struct {
	ID     *int64  `json:"Id,omitempty"`
	Domain *string `json:"Domain,omitempty"`
}

type dnsZoneResolveParams struct {
	Domain string `url:"domain"`
}

// Resolve retrieves the ID of the DNS Zone whose domain is an exact,
// case-insensitive, match for domain.
// Subdomains are not resolved to their parent zone.
//
// Unlike List, Resolve can be used with a scoped API key that is only granted
// access to the zone being resolved.
//
// Bunny.net API docs: https://bunny.net/docs/api-reference/core/dns-zone/resolve-dns-zone-id-by-domain
func (s *DNSZoneService) Resolve(ctx context.Context, domain string) (*ResolvedDNSZone, error) {
	if domain == "" {
		return nil, errors.New("domain must not be empty")
	}

	return resourceGet[ResolvedDNSZone](ctx, s.client, "/dnszone/resolve", &dnsZoneResolveParams{Domain: domain})
}
