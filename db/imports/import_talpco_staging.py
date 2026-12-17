#!/usr/bin/env python3
"""Import TALPCo TSV files into the isolated learning_content_staging table.

This script does NOT publish rows into lessons/exercises. The Learning Service
continues to read only approved records from the active learning tables.

Uses Python standard library plus the existing Docker Compose PostgreSQL
container (psql is provided by the postgres image). No pip packages required.
"""
from __future__ import annotations

import argparse
import csv
import json
import os
import subprocess
import sys
from pathlib import Path
from typing import Iterable

ROOT = Path(__file__).resolve().parents[2]
# The latest BE archive stores both TSV files directly in db/imports/.
# Also support the older reviewed_candidates/ location to avoid breaking
# users who already arranged the files manually.
def resolve_tsv(filename: str) -> Path:
    candidates = (
        ROOT / "db" / "imports" / filename,
        ROOT / "db" / "imports" / "reviewed_candidates" / filename,
    )
    for candidate in candidates:
        if candidate.is_file():
            return candidate
    # Return the primary location so the error message is actionable.
    return candidates[0]

DEFAULT_FULL = resolve_tsv("talpco-jpn-id-full-review.tsv")
DEFAULT_N5 = resolve_tsv("talpco-n5-review-batch-001.tsv")
ENV_FILE = ROOT / ".env"
COMPOSE_FILE = ROOT / "deploy" / "local" / "docker-compose.yml"

# This order must match the review-export TSV header.
TSV_COLUMNS = [
    "source_provider",
    "source_sentence_id",
    "sentence_ja",
    "tokens_ja_json",
    "translation_text",
    "tokens_id_json",
    "token_alignment_jpn_ind",
    "reading_kana_candidate",
    "romaji_candidate",
    "jlpt_level",
    "jlpt_level_status",
    "topic",
    "topic_status",
    "reference_audio_url",
    "source_audio_url",
    "audio_status",
    "audio_source",
    "audio_license_status",
    "source_author",
    "source_license",
    "source_url",
    "reading_source",
    "reading_author",
    "content_reviewed",
    "reading_reviewed",
    "translation_reviewed",
    "review_notes",
    "candidate_level_evidence",
    "candidate_topic_evidence",
]

RAW_TABLE_COLUMNS = ",\n".join(f"    {column} TEXT" for column in TSV_COLUMNS)
COPY_COLUMNS = ", ".join(TSV_COLUMNS)

CREATE_TEMP_SQL = f"""
CREATE TEMP TABLE talpco_import_raw (
{RAW_TABLE_COLUMNS}
) ON COMMIT DROP;
"""

UPSERT_SQL = r"""
INSERT INTO learning_content_staging (
    source_provider,
    source_sentence_id,
    sentence_ja,
    tokens_ja,
    translation_text,
    tokens_id,
    token_alignment_jpn_ind,
    reading_kana_candidate,
    romaji_candidate,
    candidate_jlpt_level,
    jlpt_level_status,
    candidate_level_evidence,
    candidate_topic,
    topic_status,
    candidate_topic_evidence,
    reference_audio_url,
    source_audio_url,
    audio_status,
    audio_source,
    audio_license_status,
    source_author,
    source_license,
    source_url,
    reading_source,
    reading_author,
    content_reviewed,
    reading_reviewed,
    translation_reviewed,
    review_notes
)
SELECT
    source_provider,
    source_sentence_id::BIGINT,
    sentence_ja,
    COALESCE(NULLIF(tokens_ja_json, '')::JSONB, '[]'::JSONB),
    translation_text,
    COALESCE(NULLIF(tokens_id_json, '')::JSONB, '[]'::JSONB),
    NULLIF(token_alignment_jpn_ind, ''),
    NULLIF(reading_kana_candidate, ''),
    NULLIF(romaji_candidate, ''),
    NULLIF(jlpt_level, ''),
    COALESCE(NULLIF(jlpt_level_status, ''), 'UNCLASSIFIED_NO_SOURCE_JLPT_LABEL'),
    NULLIF(candidate_level_evidence, ''),
    NULLIF(topic, ''),
    COALESCE(NULLIF(topic_status, ''), 'PENDING_HUMAN_REVIEW'),
    NULLIF(candidate_topic_evidence, ''),
    NULLIF(reference_audio_url, ''),
    NULLIF(source_audio_url, ''),
    NULLIF(audio_status, ''),
    NULLIF(audio_source, ''),
    NULLIF(audio_license_status, ''),
    source_author,
    source_license,
    source_url,
    NULLIF(reading_source, ''),
    NULLIF(reading_author, ''),
    COALESCE(NULLIF(content_reviewed, '')::BOOLEAN, FALSE),
    COALESCE(NULLIF(reading_reviewed, '')::BOOLEAN, FALSE),
    COALESCE(NULLIF(translation_reviewed, '')::BOOLEAN, FALSE),
    NULLIF(review_notes, '')
FROM talpco_import_raw
WHERE NULLIF(source_provider, '') IS NOT NULL
  AND NULLIF(source_sentence_id, '') IS NOT NULL
  AND NULLIF(sentence_ja, '') IS NOT NULL
  AND NULLIF(translation_text, '') IS NOT NULL
ON CONFLICT (source_provider, source_sentence_id)
DO UPDATE SET
    sentence_ja = CASE
        WHEN learning_content_staging.content_reviewed
            THEN learning_content_staging.sentence_ja
        ELSE EXCLUDED.sentence_ja
    END,
    tokens_ja = EXCLUDED.tokens_ja,
    translation_text = CASE
        WHEN learning_content_staging.translation_reviewed
            THEN learning_content_staging.translation_text
        ELSE EXCLUDED.translation_text
    END,
    tokens_id = EXCLUDED.tokens_id,
    token_alignment_jpn_ind = EXCLUDED.token_alignment_jpn_ind,
    reading_kana_candidate = CASE
        WHEN learning_content_staging.reading_reviewed
            THEN learning_content_staging.reading_kana_candidate
        ELSE COALESCE(
            EXCLUDED.reading_kana_candidate,
            learning_content_staging.reading_kana_candidate
        )
    END,
    romaji_candidate = CASE
        WHEN learning_content_staging.reading_reviewed
            THEN learning_content_staging.romaji_candidate
        ELSE COALESCE(
            EXCLUDED.romaji_candidate,
            learning_content_staging.romaji_candidate
        )
    END,
    candidate_jlpt_level = CASE
        WHEN learning_content_staging.content_reviewed
            THEN learning_content_staging.candidate_jlpt_level
        ELSE COALESCE(
            EXCLUDED.candidate_jlpt_level,
            learning_content_staging.candidate_jlpt_level
        )
    END,
    jlpt_level_status = CASE
        WHEN learning_content_staging.content_reviewed
            THEN learning_content_staging.jlpt_level_status
        WHEN EXCLUDED.candidate_jlpt_level IS NOT NULL
            THEN EXCLUDED.jlpt_level_status
        ELSE learning_content_staging.jlpt_level_status
    END,
    candidate_level_evidence = CASE
        WHEN learning_content_staging.content_reviewed
            THEN learning_content_staging.candidate_level_evidence
        ELSE COALESCE(
            EXCLUDED.candidate_level_evidence,
            learning_content_staging.candidate_level_evidence
        )
    END,
    candidate_topic = CASE
        WHEN learning_content_staging.content_reviewed
            THEN learning_content_staging.candidate_topic
        ELSE COALESCE(
            EXCLUDED.candidate_topic,
            learning_content_staging.candidate_topic
        )
    END,
    topic_status = CASE
        WHEN learning_content_staging.content_reviewed
            THEN learning_content_staging.topic_status
        WHEN EXCLUDED.candidate_topic IS NOT NULL
            THEN EXCLUDED.topic_status
        ELSE learning_content_staging.topic_status
    END,
    candidate_topic_evidence = CASE
        WHEN learning_content_staging.content_reviewed
            THEN learning_content_staging.candidate_topic_evidence
        ELSE COALESCE(
            EXCLUDED.candidate_topic_evidence,
            learning_content_staging.candidate_topic_evidence
        )
    END,
    reference_audio_url = EXCLUDED.reference_audio_url,
    source_audio_url = EXCLUDED.source_audio_url,
    audio_status = EXCLUDED.audio_status,
    audio_source = EXCLUDED.audio_source,
    audio_license_status = EXCLUDED.audio_license_status,
    source_author = EXCLUDED.source_author,
    source_license = EXCLUDED.source_license,
    source_url = EXCLUDED.source_url,
    reading_source = CASE
        WHEN learning_content_staging.reading_reviewed
            THEN learning_content_staging.reading_source
        ELSE COALESCE(EXCLUDED.reading_source, learning_content_staging.reading_source)
    END,
    reading_author = CASE
        WHEN learning_content_staging.reading_reviewed
            THEN learning_content_staging.reading_author
        ELSE COALESCE(EXCLUDED.reading_author, learning_content_staging.reading_author)
    END,
    review_notes = CASE
        WHEN learning_content_staging.review_notes IS NULL
          OR learning_content_staging.review_notes = ''
            THEN EXCLUDED.review_notes
        ELSE learning_content_staging.review_notes
    END,
    imported_at = NOW(),
    updated_at = NOW()
WHERE learning_content_staging.review_status <> 'approved';
"""


def read_env_file(path: Path) -> dict[str, str]:
    values: dict[str, str] = {}
    if not path.exists():
        return values

    for line in path.read_text(encoding="utf-8-sig").splitlines():
        line = line.strip()
        if not line or line.startswith("#") or "=" not in line:
            continue
        key, value = line.split("=", 1)
        value = value.strip()
        if len(value) >= 2 and value[0] == value[-1] and value[0] in "\"'":
            value = value[1:-1]
        values[key.strip()] = value
    return values


def validate_tsv(path: Path) -> int:
    if not path.exists():
        raise FileNotFoundError(f"TSV tidak ditemukan: {path}")

    seen: set[str] = set()
    count = 0
    with path.open("r", encoding="utf-8-sig", newline="") as handle:
        reader = csv.DictReader(handle, delimiter="\t")
        if reader.fieldnames is None:
            raise ValueError(f"Header TSV kosong: {path}")

        missing = [name for name in TSV_COLUMNS if name not in reader.fieldnames]
        if missing:
            raise ValueError(
                f"Kolom berikut tidak ada di {path.name}: {', '.join(missing)}"
            )

        for line_no, row in enumerate(reader, start=2):
            sentence_id = (row.get("source_sentence_id") or "").strip()
            if not sentence_id.isdigit():
                raise ValueError(
                    f"source_sentence_id tidak valid pada {path.name}:{line_no}"
                )
            if sentence_id in seen:
                raise ValueError(
                    f"Sentence ID duplikat {sentence_id} pada {path.name}"
                )
            seen.add(sentence_id)

            if not (row.get("sentence_ja") or "").strip():
                raise ValueError(f"sentence_ja kosong pada {path.name}:{line_no}")
            if not (row.get("translation_text") or "").strip():
                raise ValueError(f"translation_text kosong pada {path.name}:{line_no}")

            for json_column in ("tokens_ja_json", "tokens_id_json"):
                raw_json = (row.get(json_column) or "[]").strip() or "[]"
                try:
                    parsed_json = json.loads(raw_json)
                except json.JSONDecodeError as exc:
                    raise ValueError(
                        f"{json_column} bukan JSON valid pada {path.name}:{line_no}"
                    ) from exc
                if not isinstance(parsed_json, list):
                    raise ValueError(
                        f"{json_column} harus berupa array pada {path.name}:{line_no}"
                    )

            if (row.get("source_provider") or "").strip() != "TALPCo":
                raise ValueError(
                    f"source_provider bukan TALPCo pada {path.name}:{line_no}"
                )

            # Imports are candidates only. Approval must happen inside the
            # review workflow, never through a source TSV import.
            for flag in (
                "content_reviewed",
                "reading_reviewed",
                "translation_reviewed",
            ):
                value = (row.get(flag) or "false").strip().lower()
                if value not in {"false", "0", ""}:
                    raise ValueError(
                        f"{flag} harus false pada {path.name}:{line_no}; "
                        "importer tidak boleh mengaktifkan approval."
                    )

            level = (row.get("jlpt_level") or "").strip()
            if level and level not in {"N5", "N4", "N3", "N2", "N1"}:
                raise ValueError(
                    f"JLPT candidate tidak valid pada {path.name}:{line_no}: {level}"
                )
            count += 1

    if count == 0:
        raise ValueError(f"Tidak ada baris data di {path}")
    return count


def copy_block(path: Path) -> bytes:
    # Read source as UTF-8 with BOM support, then normalize to UTF-8 bytes.
    text = path.read_text(encoding="utf-8-sig")
    if not text.endswith("\n"):
        text += "\n"
    header = (
        f"COPY talpco_import_raw ({COPY_COLUMNS}) "
        "FROM STDIN WITH (FORMAT CSV, DELIMITER E'\\t', HEADER TRUE, ENCODING 'UTF8');\n"
    )
    return header.encode("utf-8") + text.encode("utf-8") + b"\\.\n" + UPSERT_SQL.encode("utf-8") + b"\nTRUNCATE talpco_import_raw;\n"


def main() -> int:
    parser = argparse.ArgumentParser(
        description="Import TALPCo review candidates into PostgreSQL staging only."
    )
    parser.add_argument(
        "--input",
        action="append",
        type=Path,
        help="TSV input; can be repeated. Default imports only the N5 review batch.",
    )
    parser.add_argument(
        "--dry-run",
        action="store_true",
        help="Validate TSV files and show row counts without connecting to Docker.",
    )
    parser.add_argument(
        "--service",
        default="postgres",
        help="PostgreSQL Compose service name (default: postgres).",
    )
    args = parser.parse_args()

    input_files = args.input or [DEFAULT_N5]
    resolved_inputs = [
        p.resolve() if p.is_absolute() else (ROOT / p).resolve()
        for p in input_files
    ]

    counts: list[tuple[Path, int]] = []
    for path in resolved_inputs:
        count = validate_tsv(path)
        counts.append((path, count))

    print("TALPCo staging import validation:")
    for path, count in counts:
        print(f"  - {path.name}: {count} rows")
    print(f"Total input rows (including overlap): {sum(c for _, c in counts)}")
    print("No rows will be published to lessons/exercises by this importer.")

    if args.dry_run:
        print("DRY RUN OK. No database connection was opened.")
        return 0

    env_values = read_env_file(ENV_FILE)
    postgres_user = os.environ.get("POSTGRES_USER", env_values.get("POSTGRES_USER", ""))
    postgres_db = os.environ.get("POSTGRES_DB", env_values.get("POSTGRES_DB", ""))
    if not postgres_user or not postgres_db:
        raise RuntimeError(
            "POSTGRES_USER dan POSTGRES_DB harus tersedia di environment atau .env."
        )

    cmd = [
        "docker", "compose",
        "--env-file", str(ENV_FILE),
        "-f", str(COMPOSE_FILE),
        "exec", "-T", args.service,
        "psql", "-X", "-v", "ON_ERROR_STOP=1",
        "-U", postgres_user,
        "-d", postgres_db,
    ]

    payload = bytearray()
    payload.extend(b"BEGIN;\n")
    payload.extend(CREATE_TEMP_SQL.encode("utf-8"))
    for path, _ in counts:
        payload.extend(copy_block(path))
    payload.extend(b"COMMIT;\n")

    print("Connecting to PostgreSQL through Docker Compose...")
    completed = subprocess.run(
        cmd,
        cwd=ROOT,
        input=bytes(payload),
        stdout=subprocess.PIPE,
        stderr=subprocess.STDOUT,
        check=False,
    )

    output = completed.stdout.decode("utf-8", errors="replace")
    if output:
        print(output, end="" if output.endswith("\n") else "\n")

    if completed.returncode != 0:
        print("Import gagal. Transaksi dibatalkan oleh PostgreSQL/psql.", file=sys.stderr)
        return completed.returncode

    print("Import staging selesai. Data tetap belum aktif untuk learner.")
    return 0


if __name__ == "__main__":
    try:
        raise SystemExit(main())
    except Exception as exc:
        print(f"ERROR: {exc}", file=sys.stderr)
        raise SystemExit(1)
