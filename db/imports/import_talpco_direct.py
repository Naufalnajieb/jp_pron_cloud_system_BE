
#!/usr/bin/env python3
"""Import pasangan kalimat TALPCo ke PostgreSQL lokal KOTO."""

from __future__ import annotations

import argparse
import csv
import io
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]

TALPCO_DIR = ROOT / "db/imports/source/TALPCo"
JAPANESE_FILE = TALPCO_DIR / "jpn/data_jpn.txt"
INDONESIAN_FILE = TALPCO_DIR / "ind/data_ind.txt"

COMPOSE_FILE = ROOT / "deploy/local/docker-compose.yml"
ENV_FILE = ROOT / ".env"

DATABASE_NAME = "jp_pron_local"
LESSON_ID = "00000000-0000-4000-8000-000000000002"
LESSON_TITLE = "TALPCo Japanese-Indonesian Corpus"

SOURCE_PROVIDER = "TALPCo"
SOURCE_AUTHOR = (
    "Nomoto, Hiroki; Okano, Kenji; "
    "Moeljadi, David; Sawada, Hideo (2018)"
)
SOURCE_LICENSE = "CC BY 4.0"
SOURCE_URL = "https://github.com/matbahasa/TALPCo"

PREFLIGHT_SQL = """
SELECT
    current_database(),
    (
        NOT EXISTS (
            SELECT 1
            FROM information_schema.columns
            WHERE table_schema = 'public'
              AND table_name = 'lessons'
              AND column_name IN ('jlpt_level', 'topic')
        )
        AND EXISTS (
            SELECT 1
            FROM information_schema.columns
            WHERE table_schema = 'public'
              AND table_name = 'lessons'
              AND column_name = 'description'
        )
        AND EXISTS (
            SELECT 1
            FROM information_schema.columns
            WHERE table_schema = 'public'
              AND table_name = 'exercises'
              AND column_name = 'content_reviewed'
        )
        AND EXISTS (
            SELECT 1
            FROM pg_indexes
            WHERE schemaname = 'public'
            AND tablename = 'exercises'
            AND indexname = 'idx_exercises_source_unique'
            AND indexdef LIKE 'CREATE UNIQUE INDEX%'
            AND indexdef LIKE '%(source_provider, source_sentence_id)%'
            AND indexdef LIKE '%source_provider IS NOT NULL%'
            AND indexdef LIKE '%source_sentence_id IS NOT NULL%'
        )
        AND (
            SELECT COUNT(*) = 2
            FROM information_schema.columns
            WHERE table_schema = 'public'
              AND table_name = 'exercises'
              AND column_name IN ('reading_kana', 'romaji')
              AND is_nullable = 'YES'
        )
        AND EXISTS (
            SELECT 1
            FROM pg_constraint c
            JOIN pg_class t ON t.oid = c.conrelid
            JOIN pg_namespace n ON n.oid = t.relnamespace
            WHERE n.nspname = 'public'
              AND t.relname = 'exercise_translations'
              AND c.contype = 'u'
              AND pg_get_constraintdef(c.oid) =
                  'UNIQUE (exercise_id, language_code)'
        )
        AND EXISTS (
            SELECT 1
            FROM information_schema.columns
            WHERE table_schema = 'public'
              AND table_name = 'exercise_translations'
              AND column_name = 'is_reviewed'
        )
    ) AS schema_ready;
"""


def read_sentences(path: Path, language: str) -> dict[int, str]:
    if not path.is_file():
        raise FileNotFoundError(f"File {language} tidak ditemukan: {path}")

    sentences: dict[int, str] = {}

    with path.open(encoding="utf-8-sig", newline="") as handle:
        for line_number, raw_line in enumerate(handle, start=1):
            line = raw_line.rstrip("\r\n")

            if not line:
                continue

            sentence_id_raw, separator, sentence = line.partition("\t")

            if not separator:
                raise ValueError(
                    f"Format tidak valid: {path.name}:{line_number}"
                )

            try:
                sentence_id = int(sentence_id_raw.strip())
            except ValueError as exc:
                raise ValueError(
                    f"Sentence_ID tidak valid: {path.name}:{line_number}"
                ) from exc

            sentence = sentence.strip()

            if not sentence:
                raise ValueError(
                    f"Kalimat {language} kosong: Sentence_ID {sentence_id}"
                )

            if sentence_id in sentences:
                raise ValueError(
                    f"Sentence_ID duplikat: {sentence_id}"
                )

            sentences[sentence_id] = sentence

    if not sentences:
        raise ValueError(f"Data {language} kosong.")

    return sentences


def load_pairs() -> list[tuple[int, str, str]]:
    japanese = read_sentences(JAPANESE_FILE, "Jepang")
    indonesian = read_sentences(INDONESIAN_FILE, "Indonesia")

    missing_indonesian = sorted(set(japanese) - set(indonesian))
    missing_japanese = sorted(set(indonesian) - set(japanese))

    if missing_indonesian or missing_japanese:
        raise ValueError(
            "Sentence_ID tidak cocok. "
            f"Tanpa Indonesia: {missing_indonesian[:10]}; "
            f"Tanpa Jepang: {missing_japanese[:10]}"
        )

    return [
        (sentence_id, japanese[sentence_id], indonesian[sentence_id])
        for sentence_id in sorted(japanese)
    ]


def build_copy_data(
    pairs: list[tuple[int, str, str]],
) -> str:
    output = io.StringIO(newline="")

    writer = csv.writer(
        output,
        delimiter="\t",
        quotechar='"',
        quoting=csv.QUOTE_MINIMAL,
        lineterminator="\n",
    )

    for sentence_id, sentence_ja, translation_id in pairs:
        writer.writerow((sentence_id, sentence_ja, translation_id))

    return output.getvalue()


def build_import_sql(
    pairs: list[tuple[int, str, str]],
) -> str:
    copy_data = build_copy_data(pairs)

    return f"""
BEGIN;

CREATE TEMP TABLE talpco_direct_import (
    source_sentence_id BIGINT PRIMARY KEY,
    sentence_ja TEXT NOT NULL,
    translation_id TEXT NOT NULL
) ON COMMIT DROP;

\\copy talpco_direct_import (source_sentence_id, sentence_ja, translation_id) FROM STDIN WITH (FORMAT CSV, DELIMITER E'\\t', ENCODING 'UTF8')
{copy_data}\\.

INSERT INTO lessons (
    id,
    title,
    description,
    is_active
)
VALUES (
    '{LESSON_ID}',
    '{LESSON_TITLE}',
    'Kalimat Jepang dan terjemahan Indonesia dari TALPCo.',
    TRUE
)
ON CONFLICT (id) DO UPDATE SET
    title = EXCLUDED.title,
    description = EXCLUDED.description,
    is_active = TRUE,
    updated_at = NOW();

INSERT INTO exercises (
    lesson_id,
    sentence_ja,
    reading_kana,
    romaji,
    is_active,
    source_provider,
    source_sentence_id,
    source_author,
    source_license,
    source_url,
    reading_source,
    reading_reviewed,
    content_reviewed
)
SELECT
    '{LESSON_ID}'::UUID,
    source.sentence_ja,
    NULL,
    NULL,
    TRUE,
    '{SOURCE_PROVIDER}',
    source.source_sentence_id,
    '{SOURCE_AUTHOR}',
    '{SOURCE_LICENSE}',
    '{SOURCE_URL}',
    'not_provided_by_source',
    FALSE,
    TRUE
FROM talpco_direct_import AS source
ON CONFLICT (source_provider, source_sentence_id)
WHERE source_provider IS NOT NULL
  AND source_sentence_id IS NOT NULL
DO UPDATE SET
    lesson_id = EXCLUDED.lesson_id,
    sentence_ja = EXCLUDED.sentence_ja,
    is_active = TRUE,
    source_author = EXCLUDED.source_author,
    source_license = EXCLUDED.source_license,
    source_url = EXCLUDED.source_url,
    content_reviewed = TRUE;

INSERT INTO exercise_translations (
    exercise_id,
    language_code,
    translation_text,
    source_provider,
    source_sentence_id,
    source_author,
    source_license,
    source_url,
    is_direct,
    is_reviewed
)
SELECT
    exercise.id,
    'id',
    source.translation_id,
    '{SOURCE_PROVIDER}',
    source.source_sentence_id,
    '{SOURCE_AUTHOR}',
    '{SOURCE_LICENSE}',
    '{SOURCE_URL}',
    TRUE,
    TRUE
FROM talpco_direct_import AS source
JOIN exercises AS exercise
  ON exercise.source_provider = '{SOURCE_PROVIDER}'
 AND exercise.source_sentence_id = source.source_sentence_id
ON CONFLICT (exercise_id, language_code)
DO UPDATE SET
    translation_text = EXCLUDED.translation_text,
    source_provider = EXCLUDED.source_provider,
    source_sentence_id = EXCLUDED.source_sentence_id,
    source_author = EXCLUDED.source_author,
    source_license = EXCLUDED.source_license,
    source_url = EXCLUDED.source_url,
    is_direct = TRUE,
    is_reviewed = TRUE;

COMMIT;
"""


def compose_command() -> list[str]:
    return [
        "docker",
        "compose",
        "--env-file",
        str(ENV_FILE),
        "-f",
        str(COMPOSE_FILE),
        "exec",
        "-T",
        "postgres",
    ]


def run_preflight() -> None:
    if not COMPOSE_FILE.is_file():
        raise FileNotFoundError("Docker Compose lokal tidak ditemukan.")

    if not ENV_FILE.is_file():
        raise FileNotFoundError("File .env lokal tidak ditemukan.")

    command = compose_command() + [
        "sh",
        "-lc",
        (
            'exec psql --no-psqlrc --set ON_ERROR_STOP=1 '
            '--username "$POSTGRES_USER" '
            '--dbname "$POSTGRES_DB" '
            '-X -A -t -F "|" -c "$1"'
        ),
        "psql-preflight",
        PREFLIGHT_SQL,
    ]

    result = subprocess.run(
        command,
        cwd=ROOT,
        capture_output=True,
        text=True,
        encoding="utf-8",
        check=True,
    )

    values = result.stdout.strip().split("|", maxsplit=1)

    if len(values) != 2:
        raise RuntimeError("Hasil pemeriksaan database tidak valid.")

    database_name, schema_ready = values

    if database_name != DATABASE_NAME:
        raise RuntimeError(
            f"Database {database_name} ditolak. "
            f"Importer hanya boleh menulis ke {DATABASE_NAME}."
        )

    if schema_ready.lower() != "t":
        raise RuntimeError(
            "Schema belum siap. Jalankan migration lokal terlebih dahulu."
        )

    print(f"Database target: {database_name}")
    print("Schema check: OK")


def apply_import(sql_script: str) -> None:
    run_preflight()

    command = compose_command() + [
        "sh",
        "-lc",
        (
            'exec psql --no-psqlrc --set ON_ERROR_STOP=1 '
            '--username "$POSTGRES_USER" '
            '--dbname "$POSTGRES_DB"'
        ),
    ]

    result = subprocess.run(
        command,
        cwd=ROOT,
        input=sql_script,
        capture_output=True,
        text=True,
        encoding="utf-8",
        check=True,
    )

    if result.stdout.strip():
        print(result.stdout.strip())

    if result.stderr.strip():
        print(result.stderr.strip(), file=sys.stderr)


def main() -> int:
    parser = argparse.ArgumentParser(
        description="Import TALPCo ke database lokal KOTO."
    )
    parser.add_argument(
        "--apply",
        action="store_true",
        help="Import ke database lokal jp_pron_local.",
    )
    args = parser.parse_args()

    try:
        pairs = load_pairs()

        print("TALPCo pairing validation")
        print(f"Japanese sentences : {len(pairs)}")
        print(f"Indonesian sentences: {len(pairs)}")
        print(f"Matched Sentence_ID : {len(pairs)}")
        print("Missing pairs       : 0")
        print("Duplicate IDs       : 0")
        print(f"License             : {SOURCE_LICENSE}")

        if not args.apply:
            print("DRY RUN OK. Database tidak diubah.")
            print("Gunakan --apply untuk import lokal.")
            return 0

        apply_import(build_import_sql(pairs))

        print(f"IMPORT OK: {len(pairs)} pasangan TALPCo.")
        return 0

    except (
        OSError,
        ValueError,
        RuntimeError,
        subprocess.CalledProcessError,
    ) as exc:
        print(f"ERROR: {exc}", file=sys.stderr)

        if isinstance(exc, subprocess.CalledProcessError) and exc.stderr:
            print(exc.stderr, file=sys.stderr)

        return 1


if __name__ == "__main__":
    raise SystemExit(main())
