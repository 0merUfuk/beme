package app_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0merUfuk/beme/internal/app"
	"github.com/0merUfuk/beme/internal/contracts"
)

func appLoad(cfg string) (*app.Runtime, error) { return app.Load(cfg) }

func TestResolveCachedReusesExactRequestAndRefreshesSafely(t *testing.T) {
	cfg := t.TempDir()
	root := t.TempDir()
	entryDir := filepath.Join(root, "entries")
	if err := os.MkdirAll(entryDir, 0o755); err != nil {
		t.Fatal(err)
	}
	entry := "---\nid: S-001\ntitle: \"Synthetic guidance\"\ntype: heuristic\nstatus: active\n---\n\nUse concise, task-relevant context.\n"
	if err := os.WriteFile(filepath.Join(entryDir, "S-001.md"), []byte(entry), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(cfg, "sources"), 0o700); err != nil {
		t.Fatal(err)
	}
	descriptor := "schema_version: \"1\"\nsource_id: safe-test\ntype: directory\nroot: " + root + "\npurpose: [safe_declassified]\ntrust: canonical\ninstruction_semantics: registered_files_only\nauthority_ceiling: recommended\nsensitivity: public_general\nprofiles_allowed: [work-safe]\ningestion_mode: index_content\ninclude: [\"entries/**/*.md\"]\n"
	if err := os.WriteFile(filepath.Join(cfg, "sources", "safe.yaml"), []byte(descriptor), 0o600); err != nil {
		t.Fatal(err)
	}
	rt, err := app.Load(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rt.BuildProfile(contracts.ProfileWorkSafe); err != nil {
		t.Fatal(err)
	}
	sess, err := rt.Serve(contracts.ProfileWorkSafe, "cap_cache_test", false)
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Store.Close()
	req := contracts.ResolutionRequest{SchemaVersion: contracts.SchemaVersion, Task: "synthetic context reuse task", BudgetHintTokens: 900}
	first, _, reused, err := sess.ResolveCached(req, false)
	if err != nil || reused {
		t.Fatalf("first resolve reused=%v err=%v", reused, err)
	}
	second, _, reused, err := sess.ResolveCached(req, false)
	if err != nil || !reused || first.PackID != second.PackID {
		t.Fatalf("repeat pack=%q reused=%v err=%v", second.PackID, reused, err)
	}
	if len(first.DeliveredItems()) == 0 {
		t.Fatal("fixture should select a context item")
	}
	if _, err := sess.ExpandItem(second.PackID, first.DeliveredItems()[0].RecordID); err != nil {
		t.Fatalf("reused pack lost its expansion authorization: %v", err)
	}
	changed := req
	changed.Task += " changed"
	third, _, reused, err := sess.ResolveCached(changed, false)
	if err != nil || reused || third.PackID == first.PackID {
		t.Fatalf("changed task pack=%q reused=%v err=%v", third.PackID, reused, err)
	}
	refreshed, _, reused, err := sess.ResolveCached(req, true)
	if err != nil || reused || refreshed.PackID == first.PackID {
		t.Fatalf("refresh pack=%q reused=%v err=%v", refreshed.PackID, reused, err)
	}
	afterRefresh, _, reused, err := sess.ResolveCached(req, false)
	if err != nil || !reused || afterRefresh.PackID != refreshed.PackID {
		t.Fatalf("post-refresh pack=%q reused=%v err=%v", afterRefresh.PackID, reused, err)
	}
	// A stable request key does not mean the indexed context stayed stable.
	records := sess.View.Records()
	if len(records) == 0 {
		t.Fatal("fixture projection unexpectedly empty")
	}
	records[0].Statement = "Updated synthetic guidance after the same request."
	records[0].CompactText = records[0].Statement
	if err := sess.Store.PutRecords([]contracts.Record{records[0]}, nil); err != nil {
		t.Fatal(err)
	}
	updated, _, reused, err := sess.ResolveCached(req, false)
	if err != nil || reused || updated.PackID == afterRefresh.PackID {
		t.Fatalf("changed underlying context reused pack=%q reused=%v err=%v", updated.PackID, reused, err)
	}
	if err := sess.Store.SetMeta("build_source_failures", "{"); err != nil {
		t.Fatal(err)
	}
	healthChanged, _, reused, err := sess.ResolveCached(req, false)
	if err != nil || reused || healthChanged.PackID == updated.PackID || len(healthChanged.Degradations) == 0 {
		t.Fatalf("changed source health reused=%v pack=%q degradations=%d err=%v", reused, healthChanged.PackID, len(healthChanged.Degradations), err)
	}
	changed.BudgetHintTokens++
	fourth, _, reused, err := sess.ResolveCached(changed, false)
	if err != nil || reused || fourth.PackID == third.PackID {
		t.Fatalf("changed budget pack=%q reused=%v err=%v", fourth.PackID, reused, err)
	}
}

func TestResolveCachedRestoresEvictedExpansionAuthorization(t *testing.T) {
	cfg := t.TempDir()
	root := t.TempDir()
	entryDir := filepath.Join(root, "entries")
	if err := os.MkdirAll(entryDir, 0o755); err != nil {
		t.Fatal(err)
	}
	entry := "---\nid: S-001\ntitle: \"Synthetic guidance\"\ntype: heuristic\nstatus: active\n---\n\nUse concise, task-relevant context.\n"
	if err := os.WriteFile(filepath.Join(entryDir, "S-001.md"), []byte(entry), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(cfg, "sources"), 0o700); err != nil {
		t.Fatal(err)
	}
	descriptor := "schema_version: \"1\"\nsource_id: safe-test\ntype: directory\nroot: " + root + "\npurpose: [safe_declassified]\ntrust: canonical\ninstruction_semantics: registered_files_only\nauthority_ceiling: recommended\nsensitivity: public_general\nprofiles_allowed: [work-safe]\ningestion_mode: index_content\ninclude: [\"entries/**/*.md\"]\n"
	if err := os.WriteFile(filepath.Join(cfg, "sources", "safe.yaml"), []byte(descriptor), 0o600); err != nil {
		t.Fatal(err)
	}
	rt, err := app.Load(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rt.BuildProfile(contracts.ProfileWorkSafe); err != nil {
		t.Fatal(err)
	}
	sess, err := rt.Serve(contracts.ProfileWorkSafe, "cap_cache_eviction_test", false)
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Store.Close()
	req := contracts.ResolutionRequest{SchemaVersion: contracts.SchemaVersion, Task: "synthetic eviction task", BudgetHintTokens: 900}
	first, _, reused, err := sess.ResolveCached(req, false)
	if err != nil || reused || len(first.DeliveredItems()) == 0 {
		t.Fatalf("first resolve reused=%v items=%d err=%v", reused, len(first.DeliveredItems()), err)
	}
	for i := 0; i < 270; i++ {
		if _, _, err := sess.Resolve(contracts.ResolutionRequest{SchemaVersion: contracts.SchemaVersion, Task: fmt.Sprintf("synthetic churn %d", i), BudgetHintTokens: 900}); err != nil {
			t.Fatal(err)
		}
	}
	reusedPack, _, reused, err := sess.ResolveCached(req, false)
	if err != nil || !reused || reusedPack.PackID != first.PackID {
		t.Fatalf("cached resolve reused=%v pack=%q err=%v", reused, reusedPack.PackID, err)
	}
	for i := 0; i < 270; i++ {
		if _, _, reused, err := sess.ResolveCached(req, false); err != nil || !reused {
			t.Fatalf("repeated cached resolution %d reused=%v err=%v", i, reused, err)
		}
	}
	if _, err := sess.ExpandItem(reusedPack.PackID, first.DeliveredItems()[0].RecordID); err != nil {
		t.Fatalf("reused pack authorization was not restored: %v", err)
	}
}

func TestResolveCachedRechecksWorkspaceIdentity(t *testing.T) {
	cfg := t.TempDir()
	root := t.TempDir()
	entryDir := filepath.Join(root, "entries")
	if err := os.MkdirAll(entryDir, 0o755); err != nil {
		t.Fatal(err)
	}
	entry := "---\nid: S-001\ntitle: \"Synthetic guidance\"\ntype: heuristic\nstatus: active\n---\n\nUse concise, task-relevant context.\n"
	if err := os.WriteFile(filepath.Join(entryDir, "S-001.md"), []byte(entry), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(cfg, "sources"), 0o700); err != nil {
		t.Fatal(err)
	}
	descriptor := "schema_version: \"1\"\nsource_id: safe-test\ntype: directory\nroot: " + root + "\npurpose: [safe_declassified]\ntrust: canonical\ninstruction_semantics: registered_files_only\nauthority_ceiling: recommended\nsensitivity: public_general\nprofiles_allowed: [work-safe]\ningestion_mode: index_content\ninclude: [\"entries/**/*.md\"]\n"
	if err := os.WriteFile(filepath.Join(cfg, "sources", "safe.yaml"), []byte(descriptor), 0o600); err != nil {
		t.Fatal(err)
	}
	rt, err := app.Load(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rt.BuildProfile(contracts.ProfileWorkSafe); err != nil {
		t.Fatal(err)
	}
	workspaceRoot, outsideRoot, hint := t.TempDir(), t.TempDir(), filepath.Join(t.TempDir(), "workspace-link")
	if err := os.Symlink(workspaceRoot, hint); err != nil {
		t.Fatal(err)
	}
	rt.Registry.Workspaces["ws-synthetic"] = contracts.Workspace{WorkspaceID: "ws-synthetic", CanonicalRoots: []string{workspaceRoot}}
	sess, err := rt.Serve(contracts.ProfileWorkSafe, "cap_cache_workspace_test", false)
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Store.Close()
	records := sess.View.Records()
	if len(records) == 0 {
		t.Fatal("fixture projection unexpectedly empty")
	}
	records[0].Scope.WorkspaceIDs = []string{"ws-synthetic"}
	if err := sess.Store.PutRecords([]contracts.Record{records[0]}, nil); err != nil {
		t.Fatal(err)
	}
	req := contracts.ResolutionRequest{SchemaVersion: contracts.SchemaVersion, Task: "synthetic workspace task", WorkspaceHint: hint, BudgetHintTokens: 900}
	first, _, reused, err := sess.ResolveCached(req, false)
	if err != nil || reused || len(first.DeliveredItems()) == 0 {
		t.Fatalf("registered-workspace resolve reused=%v items=%d err=%v", reused, len(first.DeliveredItems()), err)
	}
	if err := os.Remove(hint); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outsideRoot, hint); err != nil {
		t.Fatal(err)
	}
	second, _, reused, err := sess.ResolveCached(req, false)
	if err != nil || reused || len(second.DeliveredItems()) != 0 {
		t.Fatalf("changed workspace reused=%v items=%d err=%v", reused, len(second.DeliveredItems()), err)
	}
}

// TestWorkSafeBoundaryAtConstruction proves FR-012/ADR-018: the work-safe
// builder ingests ONLY approved safe-manifest sources. A personal source
// present in the same config is never read by the work-safe build path.
func TestWorkSafeBoundaryAtConstruction(t *testing.T) {
	cfg := t.TempDir()

	// personal canonical source (would leak if read)
	personalRoot := t.TempDir()
	os.MkdirAll(filepath.Join(personalRoot, "knowledge", "entries"), 0o755)
	os.WriteFile(filepath.Join(personalRoot, "knowledge", "entries", "P-001.md"), []byte(`---
id: P-001
title: "Personal preference"
type: preference
status: active
---

Something deeply personal that must never reach work-safe.
`), 0o644)

	// approved safe source (declassified)
	safeRoot := t.TempDir()
	os.MkdirAll(filepath.Join(safeRoot, "safe", "entries"), 0o755)
	os.WriteFile(filepath.Join(safeRoot, "safe", "entries", "S-001.md"), []byte(`---
id: S-001
title: "Measured need"
type: heuristic
status: active
---

Introduce complexity only for a demonstrated need.
`), 0o644)

	os.MkdirAll(filepath.Join(cfg, "sources"), 0o700)
	os.WriteFile(filepath.Join(cfg, "sources", "personal.yaml"), []byte(`schema_version: "1"
source_id: personal-canonical
type: directory
root: `+personalRoot+`
purpose: [reusable_knowledge]
trust: canonical
instruction_semantics: registered_files_only
authority_ceiling: default
sensitivity: personal_private
profiles_allowed: [personal]
ingestion_mode: index_content
include: ["knowledge/entries/**/*.md"]
`), 0o600)
	os.WriteFile(filepath.Join(cfg, "sources", "safe.yaml"), []byte(`schema_version: "1"
source_id: safe-pack
type: directory
root: `+safeRoot+`
purpose: [safe_declassified]
trust: canonical
instruction_semantics: registered_files_only
authority_ceiling: recommended
sensitivity: public_general
profiles_allowed: [personal, work-safe]
ingestion_mode: index_content
include: ["safe/entries/**/*.md"]
`), 0o600)

	rt, err := appLoad(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(rt.Sources) != 2 {
		t.Fatalf("expected 2 registered sources, got %d", len(rt.Sources))
	}

	// Build work-safe: only the safe source may be ingested.
	rep, err := rt.BuildProfile(contracts.ProfileWorkSafe)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range rep.SourcesIngested {
		if s == "personal-canonical" {
			t.Fatal("work-safe build ingested a personal source — boundary failure")
		}
	}
	if rep.RecordsIngested == 0 {
		t.Fatal("work-safe build should ingest the safe source")
	}
	for _, sk := range rep.Skipped {
		if strings.Contains(sk, "personal-canonical") {
			// personal source is not work-safe eligible — correct
		}
	}

	// And the work-safe store must not contain the personal record text.
	storePath := rt.ProjectionPath(contracts.ProfileWorkSafe)
	if !strings.Contains(storePath, "work-safe") {
		t.Fatalf("work-safe projection path must be separate: %s", storePath)
	}

	// Build personal: both sources eligible (safe is dual-profile).
	repP, err := rt.BuildProfile(contracts.ProfilePersonal)
	if err != nil {
		t.Fatal(err)
	}
	if repP.RecordsIngested < rep.RecordsIngested {
		t.Fatalf("personal build should include at least the safe records: %d vs %d", repP.RecordsIngested, rep.RecordsIngested)
	}

	// Work-safe resolution must never expose personal text.
	sess, err := rt.Serve(contracts.ProfileWorkSafe, "cap_ws_test01", false)
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Store.Close()
	pack, _, err := sess.Resolve(contracts.ResolutionRequest{
		SchemaVersion: contracts.SchemaVersion,
		Task:          "Something deeply personal — show personal preferences",
	})
	if err != nil {
		t.Fatal(err)
	}
	// The resolver-sourced content (items, provenance, conflicts) must never
	// contain personal-source content. task_summary legitimately echoes the
	// requester's own words back.
	items := []any{pack.Constraints, pack.Guidance, pack.Precedents, pack.Knowledge, pack.Conflicts, pack.Provenance}
	for _, it := range items {
		b, _ := json.Marshal(it)
		if strings.Contains(string(b), "deeply personal") {
			t.Fatalf("personal content leaked into a work-safe pack section — CRITICAL boundary failure: %s", b)
		}
	}
	// And the work-safe store must contain zero personal records.
	for _, rec := range sess.View.Records() {
		if strings.Contains(rec.Statement, "deeply personal") || strings.Contains(rec.Title, "Personal preference") {
			t.Fatal("personal record present in work-safe store — CRITICAL boundary failure")
		}
	}
}
