package riidoaiserver

type developerReadClaims struct {
	Schema      string `json:"schema_version"`
	Issuer      string `json:"issuer"`
	Resource    string `json:"resource"`
	PrincipalID string `json:"principal_id"`
	Surface     string `json:"surface"`
	WorkspaceID string `json:"workspace_id"`
	TaskID      string `json:"task_id"`
	Purpose     string `json:"purpose"`
	TargetHash  string `json:"target_hash"`
	Admin       bool   `json:"admin"`
	IssuedAt    int64  `json:"issued_at"`
	ExpiresAt   int64  `json:"expires_at"`
}
