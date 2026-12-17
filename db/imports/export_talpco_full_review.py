#!/usr/bin/env python3
"""Export the complete Japanese-Indonesian TALPCo subset for human review.

This is a review export, NOT a database seed. TALPCo does not contain JLPT
level labels, verified kana readings, romaji, or KOTO editorial approval.
No row is approved for publication by this script.
"""
from __future__ import annotations

import argparse
import csv
import json
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
SOURCE_DIR = ROOT / "db" / "imports" / "source" / "TALPCo"
DEFAULT_OUTPUT = (
    ROOT / "db" / "imports" / "reviewed_candidates" /
    "talpco-jpn-id-full-review.tsv"
)
SOURCE_URL = "https://github.com/matbahasa/TALPCo"
SOURCE_AUTHOR = (
    "Nomoto, Hiroki, Kenji Okano, David Moeljadi and Hideo Sawada. 2018. "
    "TUFS Asian Language Parallel Corpus (TALPCo). Proceedings of the "
    "Twenty-Fourth Annual Meeting of the Association for Natural Language "
    "Processing, 436-439."
)
SOURCE_LICENSE = "CC BY 4.0"
AUDIO_SOURCE = "TUFS Open Language Resources"

FIELDS = [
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
]


def read_id_tab_file(path: Path) -> dict[int, str]:
    if not path.exists():
        raise FileNotFoundError(f"File sumber tidak ditemukan: {path}")
    result: dict[int, str] = {}
    with path.open("r", encoding="utf-8-sig", newline=None) as handle:
        for line_no, raw in enumerate(handle, 1):
            line = raw.rstrip("\r\n")
            if not line.strip():
                continue
            sentence_id, sep, value = line.partition("\t")
            if not sep or not sentence_id.isdigit():
                raise ValueError(f"Format ID/TAB salah: {path.name}:{line_no}")
            key = int(sentence_id)
            if key in result:
                raise ValueError(f"Sentence_ID duplikat {key}: {path.name}")
            result[key] = value.strip()
    return result


def read_token_file(path: Path) -> dict[int, list[str]]:
    """Read TALPCo token stream: ID, tokens, <EOS>, repeated."""
    if not path.exists():
        raise FileNotFoundError(f"File token tidak ditemukan: {path}")
    result: dict[int, list[str]] = {}
    current_id: int | None = None
    current_tokens: list[str] = []

    def flush() -> None:
        nonlocal current_id, current_tokens
        if current_id is not None:
            if current_id in result:
                raise ValueError(f"Sentence_ID token duplikat {current_id}")
            result[current_id] = current_tokens[:]
        current_id = None
        current_tokens = []

    with path.open("r", encoding="utf-8-sig", newline=None) as handle:
        for line_no, raw in enumerate(handle, 1):
            token = raw.rstrip("\r\n")
            if token == "<EOS>":
                flush()
                continue
            if current_id is None:
                if not token.strip().isdigit():
                    raise ValueError(f"ID token salah: {path.name}:{line_no}")
                current_id = int(token.strip())
            else:
                current_tokens.append(token)
    flush()
    return result


def read_audio_unavailable_ids(readme: Path) -> set[int]:
    """IDs that TALPCo README explicitly says do not have Japanese audio."""
    text = readme.read_text(encoding="utf-8-sig")
    match = re.search(
        r"Japanese:\s*All sentences except sentences\s+(.*?)(?:\n|$)",
        text,
        flags=re.IGNORECASE,
    )
    if not match:
        raise ValueError(
            "Daftar pengecualian audio Jepang tidak ditemukan di readme TALPCo."
        )
    return {int(value) for value in re.findall(r"\d+", match.group(1))}


def json_cell(values: list[str]) -> str:
    return json.dumps(values, ensure_ascii=False, separators=(",", ":"))


def main() -> int:
    parser = argparse.ArgumentParser(
        description="Ekspor seluruh pasangan TALPCo Jepang-Indonesia untuk review."
    )
    parser.add_argument("--output", type=Path, default=DEFAULT_OUTPUT)
    parser.add_argument("--overwrite", action="store_true")
    args = parser.parse_args()

    output = args.output if args.output.is_absolute() else ROOT / args.output
    output = output.resolve()
    if output.exists() and not args.overwrite:
        raise FileExistsError(
            f"Output sudah ada: {output}. Gunakan --overwrite atau nama file lain."
        )

    jp = read_id_tab_file(SOURCE_DIR / "jpn" / "data_jpn.txt")
    idn = read_id_tab_file(SOURCE_DIR / "ind" / "data_ind.txt")
    audio = read_id_tab_file(SOURCE_DIR / "jpn" / "data_jpn-sound.txt")
    jp_tokens = read_token_file(SOURCE_DIR / "jpn" / "data_jpn-token.txt")
    id_tokens = read_token_file(SOURCE_DIR / "ind" / "data_ind-token.txt")
    alignment = read_id_tab_file(SOURCE_DIR / "ind" / "data_ind.jpn-ind")
    audio_unavailable = read_audio_unavailable_ids(SOURCE_DIR / "readme.md")

    shared_ids = sorted(set(jp) & set(idn))
    if not shared_ids:
        raise RuntimeError("Tidak ada Sentence_ID Jepang-Indonesia yang cocok.")

    output.parent.mkdir(parents=True, exist_ok=True)
    written = 0
    missing_jp_tokens = 0
    missing_id_tokens = 0
    missing_alignment = 0

    with output.open("w", encoding="utf-8-sig", newline="") as handle:
        writer = csv.DictWriter(
            handle,
            fieldnames=FIELDS,
            delimiter="\t",
            quoting=csv.QUOTE_MINIMAL,
        )
        writer.writeheader()

        for sentence_id in shared_ids:
            sentence_ja = re.sub(r"[\s\u3000]+", "", jp[sentence_id]).strip()
            translation = re.sub(r"\s+", " ", idn[sentence_id]).strip()
            tokens_ja = jp_tokens.get(sentence_id, [])
            tokens_ind = id_tokens.get(sentence_id, [])
            alignment_value = alignment.get(sentence_id, "")
            source_audio_url = audio.get(sentence_id, "")
            no_audio = sentence_id in audio_unavailable

            missing_jp_tokens += not bool(tokens_ja)
            missing_id_tokens += not bool(tokens_ind)
            missing_alignment += not bool(alignment_value)

            writer.writerow({
                "source_provider": "TALPCo",
                "source_sentence_id": sentence_id,
                "sentence_ja": sentence_ja,
                "tokens_ja_json": json_cell(tokens_ja),
                "translation_text": translation,
                "tokens_id_json": json_cell(tokens_ind),
                "token_alignment_jpn_ind": alignment_value,
                # Reading and romaji stay blank until checked by a Japanese reviewer.
                "reading_kana_candidate": "",
                "romaji_candidate": "",
                # TALPCo is a parallel corpus, not a JLPT-tagged teaching set.
                "jlpt_level": "",
                "jlpt_level_status": "UNCLASSIFIED_NO_SOURCE_JLPT_LABEL",
                "topic": "",
                "topic_status": "PENDING_HUMAN_REVIEW",
                "reference_audio_url": "" if no_audio else source_audio_url,
                "source_audio_url": source_audio_url,
                "audio_status": (
                    "NO_AUDIO_PER_TALPCO_README"
                    if no_audio
                    else "URL_LISTED_NOT_LIVE_CHECKED"
                ),
                "audio_source": AUDIO_SOURCE,
                "audio_license_status": "VERIFY_TUFS_TERMS_BEFORE_REDISTRIBUTION",
                "source_author": SOURCE_AUTHOR,
                "source_license": SOURCE_LICENSE,
                "source_url": SOURCE_URL,
                "reading_source": "NOT_GENERATED",
                "reading_author": "",
                "content_reviewed": "false",
                "reading_reviewed": "false",
                "translation_reviewed": "false",
                "review_notes": (
                    "TALPCo tidak memberi level JLPT. Klasifikasikan dengan "
                    "evidence kosakata/tata bahasa dan review manusia; jangan "
                    "menganggap level sebagai label resmi. Verifikasi arti, "
                    "kana, romaji, topik, dan audio sebelum aktivasi. "
                    "Audio berasal dari TUFS Open Language Resources; cek "
                    "ketentuan audio terpisah dari lisensi korpus."
                ),
            })
            written += 1

    print("TALPCo review export selesai")
    print(f"Japanese raw sentences : {len(jp)}")
    print(f"Indonesian translations: {len(idn)}")
    print(f"Shared Sentence_IDs    : {len(shared_ids)}")
    print(f"Rows exported          : {written}")
    print(f"Japanese token misses  : {missing_jp_tokens}")
    print(f"Indonesian token misses: {missing_id_tokens}")
    print(f"Alignment missing      : {missing_alignment}")
    print(f"No-audio IDs (README)  : {len(audio_unavailable)}")
    print(f"Output                 : {output}")
    print("JLPT/readings/approval : intentionally blank / unapproved")
    return 0


if __name__ == "__main__":
    try:
        raise SystemExit(main())
    except Exception as exc:
        print(f"ERROR: {exc}", file=sys.stderr)
        raise SystemExit(1)
