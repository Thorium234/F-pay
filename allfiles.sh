#!/usr/bin/env bash
set -Eeuo pipefail

# F-Pay documentation installer.
# Run from the root of the F-Pay repository after extracting this package.
SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
SOURCE_DIR="${SCRIPT_DIR}/fpay-docs"
TARGET_DIR="${PWD}/docs"

if [[ ! -d "${SOURCE_DIR}" ]]; then
  echo "ERROR: Expected package directory not found: ${SOURCE_DIR}" >&2
  echo "Extract the ZIP into the F-Pay project root, then run: bash allfiles.sh" >&2
  exit 1
fi

if [[ ! -f "go.mod" && ! -d "backend" && ! -d "frontend" && ! -d ".git" ]]; then
  echo "WARNING: Current directory does not look like the F-Pay repository root." >&2
  echo "Current directory: ${PWD}" >&2
  read -r -p "Continue installing documentation here? [y/N] " answer
  [[ "${answer}" =~ ^[Yy]$ ]] || exit 1
fi

mkdir -p "${TARGET_DIR}"
created=0
skipped=0

while IFS= read -r -d '' source_file; do
  relative="${source_file#${SOURCE_DIR}/}"
  destination="${TARGET_DIR}/${relative}"
  mkdir -p "$(dirname -- "${destination}")"

  if [[ -e "${destination}" ]]; then
    echo "SKIP (already exists): docs/${relative}"
    ((skipped+=1))
    continue
  fi

  cp -- "${source_file}" "${destination}"
  echo "CREATED: docs/${relative}"
  ((created+=1))
done < <(find "${SOURCE_DIR}" -type f -name '*.md' -print0 | sort -z)

cat <<SUMMARY

F-Pay documentation installation complete.
Created: ${created}
Skipped existing files: ${skipped}
Destination: ${TARGET_DIR}

Existing documentation was NOT overwritten.
Review the TODOs and validate every business/provider assumption before implementation.
SUMMARY
