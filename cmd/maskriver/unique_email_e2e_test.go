package main

import (
	"crypto/sha256"
	"database/sql"
	"os"
	"strings"
	"testing"
)

func TestCLIUniqueEmailOptIn(t *testing.T) {
	f := newE2EFixture(t,
		`CREATE TABLE people (id INTEGER PRIMARY KEY, email TEXT NOT NULL UNIQUE, note TEXT NOT NULL)`,
		`INSERT INTO people VALUES (1, 'e2e-alpha@example.invalid', 'keep'), (2, 'e2e-beta@example.invalid', 'keep')`,
	)
	scope := "people.email"
	raw, err := os.ReadFile(f.source)
	if err != nil {
		t.Fatal(err)
	}
	sourceDigest := sha256.Sum256(raw)
	before := f.targetDigest(t)
	opt := "--sqlite-unique-email"
	f.run(t, 1, f.previewArgs(scope)...)
	f.run(t, 0, append(f.previewArgs(scope), opt)...)
	f.run(t, 1, append(f.applyArgs(scope), opt)...)
	f.run(t, 0, f.approveArgs(scope)...)
	f.run(t, 1, f.applyArgs(scope)...)
	f.run(t, 2, append(f.applyArgs(scope), opt, "--streaming")...)
	f.run(t, 2, append(f.applyArgs(scope), opt, "--resume")...)
	f.run(t, 1, append(f.applyArgs(scope), opt, "--batch-size", "1")...)
	if f.targetDigest(t) != before {
		t.Fatal("preview or refused apply changed target")
	}
	got := f.run(t, 0, append(f.applyArgs(scope), opt)...)
	if !strings.Contains(got, "complete=true committed_batches=1 committed_rows=2") {
		t.Fatalf("unexpected apply summary: %q", got)
	}
	f.run(t, 0, append(f.validateArgs(scope), "--format", "json")...)
	raw, err = os.ReadFile(f.source)
	if err != nil || sha256.Sum256(raw) != sourceDigest {
		t.Fatal("source changed")
	}
	database, err := sql.Open("sqlite", "file:"+f.target+"?mode=rw")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = database.Close() }()
	var distinct, changed, preserved int
	if err := database.QueryRow(`SELECT COUNT(DISTINCT email), SUM(email NOT IN ('e2e-alpha@example.invalid','e2e-beta@example.invalid')), SUM(note='keep') FROM people`).Scan(&distinct, &changed, &preserved); err != nil {
		t.Fatal(err)
	}
	if distinct != 2 || changed != 2 || preserved != 2 {
		t.Fatal("unexpected masked data")
	}
	if _, err := database.Exec(`INSERT INTO people SELECT 3, email, note FROM people WHERE id=1`); err == nil {
		t.Fatal("UNIQUE constraint no longer enforced")
	}
	if _, err := database.Exec(`UPDATE people SET note='tampered' WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	f.run(t, 1, append(f.validateArgs(scope), "--format", "json")...)
}
