package riidoaiserver

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
)

// Model the same transaction path without network latency or production data.
type credentialBenchTransport struct{ full, small []byte }

func (t credentialBenchTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	body, err := io.ReadAll(req.Body)
	if err != nil {
		return nil, err
	}
	_ = req.Body.Close()
	data := t.full
	if bytes.Count(body, []byte("PART#")) == 1 {
		data = t.small
	}
	return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(bytes.NewReader(data)), Request: req}, nil
}

func BenchmarkDaemonDeviceAuthorization(b *testing.B) {
	now := fixedSnapshotTestNow()
	snap := snapshotTestRecord(now)
	snap.Devices = nil
	token := func(i int) string { return sha256Hex([]byte(fmt.Sprint(i))) }
	for i := range 420 {
		id := token(i)[:28]
		d := DeviceRecord{DeviceID: id, OwnerPrincipalID: "user", DisplayName: token(1000 + i)}
		for j := range 3 {
			d.Runtimes = append(d.Runtimes, RuntimeRecord{RuntimeID: id + fmt.Sprint(j), DeviceID: id, DaemonID: id, ProviderVersion: token(3000 + i*3 + j), LastDetectedAt: now})
		}
		snap.Devices = append(snap.Devices, d)
		snap.Daemons = append(snap.Daemons, DeviceDaemonRecord{DaemonID: id, DeviceID: id, StartedAt: now, DeviceDisplayName: token(7000 + i)[:16]})
		snap.Agents = append(snap.Agents, AgentClientRecord{AgentID: id, RuntimeID: id + "1", Instruction: token(5000 + i)})
		snap.DeviceCredentials = append(snap.DeviceCredentials, AIAgentClientDeviceCredentialSnapshot{DeviceID: id, OwnerPrincipalID: "user", SecretHashSHA256: token(i + 9000)})
	}
	items, _, _, err := encodeSplitDynamoDBAIAgentClientSnapshot(snap, nil)
	if err != nil {
		b.Fatal(err)
	}
	payload := func(names []string) []byte {
		parts := dynamoDBAIAgentClientSnapshotItemsByPart(items)
		result := []any{map[string]any{"Item": dynamoDBAIAgentClientSnapshotCurrentItem(items)}}
		for _, name := range names {
			result = append(result, map[string]any{"Item": parts[name]})
		}
		data, e := json.Marshal(map[string]any{"Responses": result})
		if e != nil {
			b.Fatal(e)
		}
		return data
	}
	tr := credentialBenchTransport{payload(deviceHeartbeatSnapshotParts), payload(deviceHeartbeatSnapshotParts[:1])}
	provider, err := NewStaticAWSCredentialsProvider("test", "test", "")
	if err != nil {
		b.Fatal(err)
	}
	store, err := NewDynamoDBAIAgentClientSnapshot(DynamoDBAIAgentClientSnapshotConfig{Region: "ap-northeast-2", TableName: "benchmark", CredentialsProvider: provider, HTTPClient: &http.Client{Transport: tr}})
	if err != nil {
		b.Fatal(err)
	}
	defer store.Close()
	s := &PersistentAIAgentClientStore{DevelopmentAIAgentClientStore: NewDevelopmentAIAgentClientStore(), snapshotStore: store}
	req := AuthorizationRequest{Resource: AuthorizationResourceAgent, Action: AuthorizationActionRead, DeviceID: snap.Devices[0].DeviceID}
	b.ReportAllocs()
	for b.Loop() {
		p, err := s.AuthorizeDeviceCredential(b.Context(), req.DeviceID, "9000", req)
		if err != nil || p.PrincipalID != "user" {
			b.Fatal(err)
		}
	}
	b.ReportMetric(float64(len(tr.full)), "full-B")
	b.ReportMetric(float64(len(tr.small)), "credential-B")
}
