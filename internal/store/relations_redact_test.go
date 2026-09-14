package store

import (
	"strings"
	"testing"
)

func TestJudgeRelationRedactsCredentials(t *testing.T) {
	s := setupRelationsStore(t)
	if err := s.EnrollProject("testproject"); err != nil {
		t.Fatalf("EnrollProject: %v", err)
	}

	_, syncA := addTestObs(t, s, "Relation redaction source", "decision", "testproject", "project")
	_, syncB := addTestObs(t, s, "Relation redaction target", "decision", "testproject", "project")

	relSyncID := newSyncID("rel")
	if _, err := s.SaveRelation(SaveRelationParams{
		SyncID:   relSyncID,
		SourceID: syncA,
		TargetID: syncB,
	}); err != nil {
		t.Fatalf("SaveRelation: %v", err)
	}

	ghToken := "ghp_abcdefghijklmnopqrstuvwxyz0123456789"
	skToken := "sk-proj-abcdefghijklmnopqrstuvwxyz0123456789"
	reason := "we use sk-learn and saw " + ghToken + " <private>secret note</private>"
	evidence := "rotate " + skToken + " immediately"

	judged, err := s.JudgeRelation(JudgeRelationParams{
		JudgmentID:    relSyncID,
		Relation:      "related",
		Reason:        &reason,
		Evidence:      &evidence,
		MarkedByActor: "agent:test",
		MarkedByKind:  "agent",
	})
	if err != nil {
		t.Fatalf("JudgeRelation: %v", err)
	}

	check := func(label, gotReason, gotEvidence string) {
		t.Helper()
		for _, leaked := range []string{ghToken, skToken, "secret note"} {
			if strings.Contains(gotReason, leaked) {
				t.Fatalf("%s reason leaked %q: %q", label, leaked, gotReason)
			}
			if strings.Contains(gotEvidence, leaked) {
				t.Fatalf("%s evidence leaked %q: %q", label, leaked, gotEvidence)
			}
		}
		if !strings.Contains(gotReason, "[REDACTED:github-token]") {
			t.Fatalf("%s reason missing github-token marker: %q", label, gotReason)
		}
		if !strings.Contains(gotReason, "sk-learn") {
			t.Fatalf("%s reason mangled ordinary prose: %q", label, gotReason)
		}
		if !strings.Contains(gotEvidence, "[REDACTED:sk-key]") {
			t.Fatalf("%s evidence missing sk-key marker: %q", label, gotEvidence)
		}
	}

	check("returned", derefString(judged.Reason), derefString(judged.Evidence))

	var dbReason, dbEvidence string
	if err := s.db.QueryRow(
		`SELECT ifnull(reason,''), ifnull(evidence,'') FROM memory_relations WHERE sync_id = ?`,
		relSyncID,
	).Scan(&dbReason, &dbEvidence); err != nil {
		t.Fatalf("query memory_relations: %v", err)
	}
	check("db", dbReason, dbEvidence)

	var payload string
	if err := s.db.QueryRow(
		`SELECT payload FROM sync_mutations WHERE entity = ? AND entity_key = ? ORDER BY seq DESC LIMIT 1`,
		SyncEntityRelation, relSyncID,
	).Scan(&payload); err != nil {
		t.Fatalf("query sync_mutations: %v", err)
	}
	for _, leaked := range []string{ghToken, skToken, "secret note"} {
		if strings.Contains(payload, leaked) {
			t.Fatalf("sync mutation payload leaked %q: %s", leaked, payload)
		}
	}
	if !strings.Contains(payload, "[REDACTED:github-token]") || !strings.Contains(payload, "[REDACTED:sk-key]") {
		t.Fatalf("sync mutation payload missing redaction markers: %s", payload)
	}
}
