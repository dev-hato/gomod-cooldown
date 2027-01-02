# Large-module test fixtures

The Prometheus, Helm and Caddy `go.mod` snapshots are exact upstream copies.
Tests normalize them in temporary directories and run the Go command against
a local fake proxy. Keep the checked-in files unchanged between updates.

## Replace a snapshot

1. Choose a full upstream commit SHA and copy the exact file bytes.
2. Record the revision, source URL, SHA-256 digest, license, notices and
   modification status in [third-party notices](../../../../THIRD_PARTY_NOTICES.md#large-module-test-fixtures).
   This is the provenance record for all three fixtures.
3. Update the digest, requirement count and pseudo-version count in
   [largeModuleFixtures](../../large_modules_test.go).
4. Run both checks from the repository root.

```sh
go test ./internal/cli -run '^TestLarge(ModuleFixtureIntegrity|RepositoryGoModsThroughRealGoCommand)$'
```
