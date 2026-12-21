package riidoaiserver

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"net/http"

	"strings"
	"time"
)

const (
	ExternalAuthorizerRequestSchemaVersion  = "riido-external-authorizer-request.v1"
	ExternalAuthorizerResponseSchemaVersion = "riido-external-authorizer-response.v1"
	ExternalAuthorizerAPIKeyHeader          = "X-Riido-Control-Plane-Authorizer-Key"
	DefaultExternalHTTPAuthorizerTimeout    = 5 * time.Second
)

type ExternalHTTPAuthorizerConfig struct {
	Endpoint   string
	Audience   string
	APIKey     string
	Timeout    time.Duration
	HTTPClient *http.Client
}

type ExternalHTTPAuthorizer struct {
	endpoint    string
	audience    string
	apiKey      string
	timeout     time.Duration
	httpClient  *http.Client
	observation externalAuthorizerObservation
}

type externalAuthorizerRequest struct {
	SchemaVersion string                       `json:"schema_version"`
	BearerToken   string                       `json:"bearer_token"`
	Audience      string                       `json:"audience,omitempty"`
	Request       externalAuthorizationRequest `json:"request"`
}

type externalAuthorizationRequest struct {
	DashboardIDs []string              `json:"dashboard_task_ids,omitempty"`
	Resource     AuthorizationResource `json:"resource"`
	Action       AuthorizationAction   `json:"action"`
	WorkspaceID  string                `json:"workspace_id,omitempty"`
	AgentID      string                `json:"agent_id,omitempty"`
	TaskID       string                `json:"task_id,omitempty"`
}

type externalAuthorizerResponse struct {
	DashboardTasks *[]AIAgentTaskContextComponent `json:"dashboard_tasks,omitempty"`
	SchemaVersion  string                         `json:"schema_version"`
	Allowed        bool                           `json:"allowed"`
	PrincipalID    string                         `json:"principal_id,omitempty"`
	Roles          []AgentCatalogRole             `json:"roles,omitempty"`
}

func NewExternalHTTPAuthorizer(config ExternalHTTPAuthorizerConfig) (*ExternalHTTPAuthorizer, error) {
	endpoint, err := normalizeExternalAuthorizerEndpoint(strings.TrimSpace(config.Endpoint))
	if err != nil {
		return nil, err
	}
	timeout := config.Timeout
	if timeout == 0 {
		timeout = DefaultExternalHTTPAuthorizerTimeout
	}
	if timeout < 0 {
		return nil, errors.New("riidoaiserver: external authorizer timeout must be positive")
	}
	apiKey := strings.TrimSpace(config.APIKey)
	if strings.ContainsAny(apiKey, "\r\n") {
		return nil, errors.New("riidoaiserver: external authorizer api key must not contain newlines")
	}
	return &ExternalHTTPAuthorizer{
		endpoint:   endpoint,
		audience:   strings.TrimSpace(config.Audience),
		apiKey:     apiKey,
		timeout:    timeout,
		httpClient: externalAuthorizerHTTPClient(config.HTTPClient, timeout),
	}, nil
}

func (a *ExternalHTTPAuthorizer) Authorize(ctx context.Context, bearerToken string, req AuthorizationRequest) (result AuthorizationResult, err error) {
	if err := ctx.Err(); err != nil {
		return AuthorizationResult{}, err
	}
	if a == nil {
		return AuthorizationResult{}, ErrAuthorizationUnauthenticated
	}
	bearerToken = strings.TrimSpace(bearerToken)
	if bearerToken == "" {
		return AuthorizationResult{}, ErrAuthorizationUnauthenticated
	}
	if externalAuthorizerRequiresWorkspace(req) && strings.TrimSpace(req.WorkspaceID) == "" {
		return AuthorizationResult{}, ErrAuthorizationForbidden
	}
	ctx, networkObservation, finishObservation := a.observation.start(ctx, req, a.timeout)
	defer func() { finishObservation(err) }()
	var ids []string
	if req.dashboard != nil {
		ids = req.dashboard.ids
	}
	payload, err := json.Marshal(externalAuthorizerRequest{
		SchemaVersion: ExternalAuthorizerRequestSchemaVersion,
		BearerToken:   bearerToken,
		Audience:      a.audience,
		Request: externalAuthorizationRequest{
			DashboardIDs: ids,
			Resource:     req.Resource,
			Action:       req.Action,
			WorkspaceID:  strings.TrimSpace(req.WorkspaceID),
			AgentID:      strings.TrimSpace(req.AgentID),
			TaskID:       strings.TrimSpace(req.TaskID),
		},
	})
	if err != nil {
		return AuthorizationResult{}, externalAuthorizerFailed("internal", "none", 0, fmt.Errorf("riidoaiserver: encode external authorizer request: %w", err))
	}
	requestCtx, cancel := context.WithTimeout(ctx, a.timeout)
	defer cancel()
	httpReq, err := http.NewRequestWithContext(requestCtx, http.MethodPost, a.endpoint, bytes.NewReader(payload))
	if err != nil {
		return AuthorizationResult{}, externalAuthorizerFailed("internal", "none", 0, fmt.Errorf("riidoaiserver: create external authorizer request: %w", err))
	}
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("Content-Type", "application/json")
	if a.apiKey != "" {
		httpReq.Header.Set(ExternalAuthorizerAPIKeyHeader, a.apiKey)
	}
	InjectTraceContext(requestCtx, httpReq.Header)

	resp, err := a.httpClient.Do(httpReq)
	if err != nil {
		return AuthorizationResult{}, externalAuthorizerFailed("transport", "none", 0, fmt.Errorf("riidoaiserver: external authorizer request failed: %w", err))
	}
	defer resp.Body.Close()
	networkObservation.mark("response_body", "")
	switch resp.StatusCode {
	case http.StatusUnauthorized:
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1024))
		return AuthorizationResult{}, ErrAuthorizationUnauthenticated
	case http.StatusForbidden:
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1024))
		return AuthorizationResult{}, ErrAuthorizationForbidden
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1024))
		return AuthorizationResult{}, externalAuthorizerFailed("upstream_http", "none", resp.StatusCode, fmt.Errorf("riidoaiserver: external authorizer returned HTTP %d", resp.StatusCode))
	}

	var out externalAuthorizerResponse
	dec := json.NewDecoder(io.LimitReader(resp.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&out); err != nil {
		return AuthorizationResult{}, externalAuthorizerFailed("invalid_response", "decode", resp.StatusCode, fmt.Errorf("riidoaiserver: decode external authorizer response: %w", err))
	}
	var extra struct{}
	if err := dec.Decode(&extra); err != io.EOF {
		return AuthorizationResult{}, externalAuthorizerFailed("invalid_response", "decode", resp.StatusCode, errors.New("riidoaiserver: decode external authorizer response: trailing data"))
	}
	if out.SchemaVersion != ExternalAuthorizerResponseSchemaVersion {
		return AuthorizationResult{}, externalAuthorizerFailed("invalid_response", "schema", resp.StatusCode, fmt.Errorf("riidoaiserver: unsupported external authorizer schema_version %q", out.SchemaVersion))
	}
	if !out.Allowed {
		return AuthorizationResult{}, ErrAuthorizationForbidden
	}
	out.PrincipalID = strings.TrimSpace(out.PrincipalID)
	if out.PrincipalID == "" {
		return AuthorizationResult{}, externalAuthorizerFailed("invalid_response", "contract", resp.StatusCode, errors.New("riidoaiserver: external authorizer principal_id is required when allowed"))
	}
	roles, err := normalizeAgentCatalogRoles(out.Roles)
	if err != nil {
		return AuthorizationResult{}, externalAuthorizerFailed("invalid_response", "contract", resp.StatusCode, fmt.Errorf("riidoaiserver: external authorizer roles: %w", err))
	}
	if req.dashboard != nil {
		req.dashboard.tasks = out.DashboardTasks
	}
	return AuthorizationResult{PrincipalID: out.PrincipalID, WorkspaceID: strings.TrimSpace(req.WorkspaceID), Roles: roles}, nil
}
