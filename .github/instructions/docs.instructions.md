---
description: How to edit the generated documents
applyTo: README*.md,CONTRIBUTING*.md,.github/workflows/format.yml
---

# Generated docs

`README.md`, `README.ja.md`, and `CONTRIBUTING.md` are generated from `*.template.md` via `envsubst '$GO_VERSION'` in `.github/workflows/format.yml`. Edit the templates (and keep the English and Japanese READMEs in sync); edit the generated files only to match.
