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

// resolvedDNSZoneOptions represents the request parameters for the Resolve DNS Zone ID API endpoint.
//
// Bunny.net API docs: https://docs.bunny.net/reference/dnszonepublic_update
type resolvedDNSZoneOptions struct {
	Domain string `url:"domain"`
}

// Resolve retrieves the ID of a DNS Zone.
// Must match the zone's domain as it was added, ignoring case;
// subdomains are not resolved to their parent zone.
//
// Bunny.net API docs: https://bunny.net/docs/api-reference/core/dns-zone/resolve-dns-zone-id-by-domain
func (s *DNSZoneService) Resolve(ctx context.Context, domain string) (*ResolvedDNSZone, error) {
	if domain == "" {
		return nil, errors.New("domain must not be empty")
	}

	return resourceGet[ResolvedDNSZone](ctx, s.client, "/dnszone/resolve", &resolvedDNSZoneOptions{Domain: domain})
}
