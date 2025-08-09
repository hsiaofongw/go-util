package util

import "net/http"

func RedirectURLCheck(allowedOrigins []string, allowedHostPorts []string, extractor func(r *http.Request) *string) func(r *http.Request) *string {
	return func(r *http.Request) *string {
		// check if the request is from an allowed origin (if presented),
		// and the host port is allowed, extract the redirect url from the request (via extractor)

		// Check origin if allowedOrigins is provided
		origin := r.Header.Get("Origin")
		if origin == "" {
			origin = r.Header.Get("origin")
		}
		if len(allowedOrigins) > 0 && origin != "" {
			originAllowed := false
			for _, allowedOrigin := range allowedOrigins {
				if origin == allowedOrigin {
					originAllowed = true
					break
				}
			}
			if !originAllowed {
				return nil
			}
		}

		// Check host port if allowedHostPorts is provided
		if len(allowedHostPorts) > 0 {
			hostPort := r.Host
			hostPortAllowed := false
			for _, allowedHostPort := range allowedHostPorts {
				if hostPort == allowedHostPort {
					hostPortAllowed = true
					break
				}
			}
			if !hostPortAllowed {
				return nil
			}
		}

		// Extract redirect URL using the provided extractor function
		return extractor(r)
	}
}
