package riidoaiserver

import (
	"reflect"
	"testing"
	"time"
)

func TestStartupReplayKeepsEveryEventWithOneFinalImage(t *testing.T) {
	at := time.Now().UTC()
	first := sampleAssignmentOperationRecord(at)
	last := sampleTerminalAssignmentOperationRecord(at.Add(time.Second))
	last.Assignment.Prompt = "winner"
	last.Events[0].Seq = 1000
	records := []AssignmentOperationRecord{last, first}
	all := []map[string]map[string]string{sampleAssignmentOperationDynamoDBItem(t, last), sampleAssignmentOperationDynamoDBItem(t, first)}
	srv, gets, broken := replayImageServer(t, all, last)
	defer srv.Close()
	store := newAssignmentOperationStoreHarnessStore(t, dynamoDBAssignmentOperationStoreHarnessConfig{AccessKeyID: "AKID", TableName: "fixture"}, srv.URL)
	defer store.Close()
	loaded, err := loadAssignmentOperationsWithOpenRetry(t.Context(), store)
	if err != nil {
		t.Fatal(err)
	}
	got, err := stateFromAssignmentOperations(loaded)
	if err != nil {
		t.Fatal(err)
	}
	want, err := stateFromAssignmentOperations(records)
	if err != nil {
		t.Fatal(err)
	}
	if gets.Load() != 1 || !reflect.DeepEqual(got.assignments, want.assignments) || !reflect.DeepEqual(got.events, want.events) || got.nextEventSeq != want.nextEventSeq {
		t.Fatalf("lost journal history or loaded superseded image: reads %d", gets.Load())
	}
	broken.Store(true)
	if _, err = loadAssignmentOperationsWithOpenRetry(t.Context(), store); err == nil {
		t.Fatal("missing image accepted")
	}
}
