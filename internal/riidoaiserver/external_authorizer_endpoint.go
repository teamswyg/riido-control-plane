package riidoaiserver

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
)

func externalAuthorizerRequiresWorkspace(req AuthorizationRequest) bool {
	return req.Resource == AuthorizationResourceAIAgentClient
}

func normalizeExternalAuthorizerEndpoint(endpoint string) (string, error) {
	if endpoint == "" {
		return "", errors.New("riidoaiserver: external authorizer endpoint is required")
	}
	parsed, err := url.Parse(endpoint)
	if err != nil {
		return "", fmt.Errorf("parse external authorizer endpoint: %w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", errors.New("riidoaiserver: external authorizer endpoint must use http or https")
	}
	if parsed.Host == "" {
		return "", errors.New("riidoaiserver: external authorizer endpoint host is required")
	}
	if parsed.User != nil {
		return "", errors.New("riidoaiserver: external authorizer endpoint must not include userinfo")
	}
	if parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", errors.New("riidoaiserver: external authorizer endpoint must not include query or fragment")
	}
	if parsed.Scheme == "http" && !externalAuthorizerEndpointHostIsLoopback(parsed.Hostname()) {
		return "", errors.New("riidoaiserver: external authorizer endpoint must use https unless it binds to localhost or a loopback address")
	}
	return parsed.String(), nil
}

func externalAuthorizerEndpointHostIsLoopback(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	return ip != nil && ip.IsLoopback()
}
