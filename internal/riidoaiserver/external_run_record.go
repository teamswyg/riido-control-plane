package riidoaiserver

import (
	"errors"
	"time"
)

const externalRunPath = "/v1/cli/run-record"

var errRunVersion = errors.New("brief version changed")

type runEntry struct {
	Kind     string `json:"kind"`
	SourceID string `json:"source_id"`
	Text     string `json:"text"`
}
type runInput struct {
	RunID     string     `json:"run_id"`
	Title     string     `json:"title,omitempty"`
	IfVersion *int       `json:"if_version,omitempty"`
	Entries   []runEntry `json:"entries,omitempty"`
}
type runRequest struct {
	SessionWriteTarget
	Input runInput `json:"input"`
}
type runStep struct {
	ID      string    `json:"id"`
	RunID   string    `json:"run_id"`
	Title   string    `json:"title"`
	State   string    `json:"state"`
	Updated time.Time `json:"updated_at"`
}
type sourcedEntry struct {
	runEntry
	Stamp string `json:"source_version"`
}
type runRecord struct {
	Revision string         `json:"revision,omitempty"`
	Version  int            `json:"version"`
	Entries  []sourcedEntry `json:"entries"`
	Steps    []runStep      `json:"steps"`
}
type runView struct {
	RunID    string         `json:"run_id"`
	Version  int            `json:"version"`
	Entries  []sourcedEntry `json:"entries"`
	Stale    []string       `json:"stale_sources"`
	Steps    []runStep      `json:"steps"`
	ObjectID string         `json:"object_id,omitempty"`
}
