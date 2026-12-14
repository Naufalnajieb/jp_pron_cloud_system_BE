from __future__ import annotations

import argparse
import csv
import re
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
SOURCE_DIR = ROOT / "db" / "imports" / "source" / "TALPCo"
DEFAULT_OUTPUT = ROOT / "db" / "imports" / "talpco-jpn-id-review-v2.tsv"

REPOSITORY_URL = "https://github.com/matbahasa/TALPCo"
SOURCE_URL = "https://github.com/matbahasa/TALPCo"

# Sitasi mengikuti bagian "How to cite" pada README resmi TALPCo.
SOURCE_AUTHOR = (
    "Nomoto, Hiroki; Kenji Okano; David Moeljadi; Hideo Sawada (2018). "
    "TUFS Asian Language Parallel Corpus (TALPCo). "
    "Proceedings of the 24th Annual Meeting of the Association "
    "for Natural Language Processing, 436-439."
)
SOURCE_LICENSE = "CC BY 4.0"

FIELDS = [
    "source_provider",
    "source_sentence_id",
    "sentence_ja",
    "translation_text",
    "reading_kana_candidate",
    "romaji_candidate",
    "jlpt_level",
    "topic",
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


def ensure_repository() -> None:
    """Mengunduh TALPCo jika file sumber belum tersedia."""
    japanese_file = SOURCE_DIR / "jpn" / "data_jpn.txt"
    indonesian_file = SOURCE_DIR / "ind" / "data_ind.txt"

    if japanese_file.exists() and indonesian_file.exists():
        return

    SOURCE_DIR.parent.mkdir(parents=True, exist_ok=True)

    if SOURCE_DIR.exists():
        raise RuntimeError(
            f"Folder {SOURCE_DIR} sudah ada, tetapi data TALPCo tidak lengkap. "
            "Periksa folder tersebut; script tidak akan menghapusnya otomatis."
        )

    print("Mengunduh repository TALPCo...")

    subprocess.run(
        [
            "git",
            "clone",
            "--depth",
            "1",
            REPOSITORY_URL,
            str(SOURCE_DIR),
        ],
        cwd=ROOT,
        check=True,
    )


def normalize_text(value: str) -> str:
    """Membersihkan BOM dan whitespace tanpa mengubah makna teks."""
    value = value.replace("\ufeff", "")
    return re.sub(r"\s+", " ", value).strip()


def normalize_japanese(value: str) -> str:
    """Menghilangkan spasi pemisah frasa dari teks Jepang TALPCo."""
    return re.sub(r"[\s\u3000]+", "", normalize_text(value))


def read_sentence_file(file_path: Path) -> dict[int, str]:
    """Membaca format TALPCo: Sentence_ID, TAB, Sentence."""
    if not file_path.exists():
        raise FileNotFoundError(f"File sumber tidak ditemukan: {file_path}")

    records: dict[int, str] = {}

    with file_path.open(
        "r",
        encoding="utf-8-sig",
        newline=None,
    ) as source:
        for line_number, line in enumerate(source, start=1):
            line = line.rstrip("\r\n")

            if not line.strip():
                continue

            sentence_id_text, separator, sentence = line.partition("\t")

            if not separator or not sentence_id_text.isdigit():
                raise ValueError(
                    f"Format TALPCo tidak valid pada "
                    f"{file_path.name}:{line_number}"
                )

            sentence_id = int(sentence_id_text)
            sentence = normalize_text(sentence)

            if not sentence:
                continue

            if sentence_id in records:
                raise ValueError(
                    f"Sentence_ID duplikat {sentence_id} "
                    f"pada {file_path.name}"
                )

            records[sentence_id] = sentence

    if not records:
        raise RuntimeError(
            f"Tidak ada data kalimat yang terbaca: {file_path}"
        )

    return records


def create_reading_converter():
    """Menyiapkan konverter kana kandidat."""
    try:
        import pykakasi
    except ImportError as exc:
        raise RuntimeError(
            "Pykakasi belum terpasang. "
            "Jalankan: python -m pip install pykakasi"
        ) from exc

    return pykakasi.kakasi()


def convert_reading_candidate(converter, sentence: str) -> str:
    """Menghasilkan kandidat hiragana yang tetap perlu diperiksa."""
    converted = converter.convert(sentence)

    kana = "".join(
        item.get("hira", "")
        for item in converted
    ).strip()

    return re.sub(r"\s+", "", kana)


def main() -> None:
    parser = argparse.ArgumentParser(
        description="Membuat kandidat kalimat Jepang-Indonesia dari TALPCo."
    )

    parser.add_argument(
        "--limit",
        type=int,
        default=100,
        help="Jumlah pasangan awal berdasarkan Sentence_ID; 0 berarti semua.",
    )

    parser.add_argument(
        "--output",
        type=Path,
        default=DEFAULT_OUTPUT,
        help="Lokasi output TSV.",
    )

    parser.add_argument(
        "--overwrite",
        action="store_true",
        help="Izinkan menimpa output yang sudah ada.",
    )

    args = parser.parse_args()

    if args.limit < 0:
        raise ValueError("--limit tidak boleh negatif.")

    output_file = args.output

    if not output_file.is_absolute():
        output_file = ROOT / output_file

    output_file = output_file.resolve()

    if output_file.exists() and not args.overwrite:
        raise FileExistsError(
            f"Output sudah ada: {output_file}. "
            "Pilih nama output lain agar hasil review tidak tertimpa."
        )

    ensure_repository()

    japanese_file = SOURCE_DIR / "jpn" / "data_jpn.txt"
    indonesian_file = SOURCE_DIR / "ind" / "data_ind.txt"

    print("Membaca kalimat Jepang...")
    japanese = read_sentence_file(japanese_file)

    print("Membaca terjemahan Indonesia...")
    indonesian = read_sentence_file(indonesian_file)

    # Hanya memasangkan kalimat dengan Sentence_ID yang sama.
    shared_ids = sorted(set(japanese) & set(indonesian))

    if not shared_ids:
        raise RuntimeError(
            "Tidak ditemukan Sentence_ID yang cocok "
            "antara bahasa Jepang dan Indonesia."
        )

    if args.limit > 0:
        shared_ids = shared_ids[:args.limit]

    converter = create_reading_converter()
    output_file.parent.mkdir(parents=True, exist_ok=True)

    written = 0

    with output_file.open(
        "w",
        encoding="utf-8-sig",
        newline="",
    ) as output:
        writer = csv.DictWriter(
            output,
            fieldnames=FIELDS,
            delimiter="\t",
            quoting=csv.QUOTE_MINIMAL,
        )

        writer.writeheader()

        for sentence_id in shared_ids:
            sentence_ja = normalize_japanese(japanese[sentence_id])
            translation = normalize_text(indonesian[sentence_id])

            if not sentence_ja or not translation:
                continue

            kana_candidate = convert_reading_candidate(
                converter,
                sentence_ja,
            )

            if not kana_candidate:
                raise RuntimeError(
                    f"Kandidat kana kosong untuk Sentence_ID {sentence_id}."
                )

            writer.writerow({
                "source_provider": "TALPCo",
                "source_sentence_id": sentence_id,
                "sentence_ja": sentence_ja,
                "translation_text": translation,
                "reading_kana_candidate": kana_candidate,

                # Romaji sengaja kosong agar hasil transliterasi yang keliru
                # tidak dianggap sebagai bacaan yang sudah benar.
                "romaji_candidate": "",

                "jlpt_level": "",
                "topic": "",
                "source_author": SOURCE_AUTHOR,
                "source_license": SOURCE_LICENSE,
                "source_url": SOURCE_URL,
                "reading_source": "pykakasi_candidate",
                "reading_author": (
                    "Automatic candidate; human verification required"
                ),
                "content_reviewed": "false",
                "reading_reviewed": "false",
                "translation_reviewed": "false",
                "review_notes": (
                    "Periksa arti dan tata bahasa; verifikasi bacaan kanji; "
                    "isi romaji setelah kana disetujui; "
                    "tentukan JLPT secara manual."
                ),
            })

            written += 1

    print()
    print("Kandidat TALPCo berhasil dibuat.")
    print(f"Kalimat Jepang tersedia : {len(japanese)}")
    print(f"Terjemahan tersedia     : {len(indonesian)}")
    print(f"Pasangan ID cocok       : {len(set(japanese) & set(indonesian))}")
    print(f"Kandidat ditulis        : {written}")
    print("Romaji                  : kosong sampai kana diverifikasi")
    print(f"Output                  : {output_file}")
    print("Status review           : seluruhnya false / belum disetujui")


if __name__ == "__main__":
    try:
        main()
    except Exception as error:
        print(f"ERROR: {error}", file=sys.stderr)
        sys.exit(1)