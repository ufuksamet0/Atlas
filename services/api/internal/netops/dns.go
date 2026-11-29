package netops

import (
	"context"
	"net"
	"strings"
	"time"
)

func newTimeout(d time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), d)
}

// Domain verification: real DNS TXT lookup attempted; where DNS is unavailable
// (local demo), explicit owner approval is recorded as the method. Never claimed
// without evidence — method is stored per domain.

func LookupTXT(domain string) []string {
	r := &net.Resolver{PreferGo: true}
	ctx, cancel := newTimeout(4 * time.Second)
	defer cancel()
	txt, err := r.LookupTXT(ctx, "_atlas."+domain)
	if err != nil {
		return nil
	}
	return txt
}

func MatchesToken(txt []string, token string) bool {
	for _, t := range txt {
		if strings.TrimSpace(t) == "atlas-verify="+token {
			return true
		}
	}
	return false
}
