# KOTO — Japanese Pronunciation Cloud System

KOTO adalah aplikasi web untuk membantu pembelajar bahasa Jepang di
Indonesia melatih pelafalan melalui kalimat yang disediakan sistem,
menerima evaluasi otomatis, dan memantau perkembangan latihan.

Nama project:

**Sistem Analisis dan Koreksi Pelafalan Bahasa Jepang Berbasis Cloud
Menggunakan AWS**

## 1. Product scope

KOTO menggunakan pendekatan guided speaking practice.

Alur utama pengguna:

1. Pengguna membuka dashboard.
2. Pengguna memilih kalimat dari koleksi materi tanpa klasifikasi level JLPT.
3. Pengguna membaca atau mendengarkan kalimat referensi.
4. Pengguna merekam pelafalan melalui mikrofon browser.
5. Backend menerima rekaman dan membuat assessment.
6. Speech Worker memproses rekaman menggunakan Pronunciada.
7. Hasil evaluasi ditampilkan pada sesi speaking.
8. Progress Service menyediakan riwayat dan ringkasan latihan.

Target pengguna adalah pembelajar bahasa Jepang di Indonesia.

Tidak ada admin portal dalam ruang lingkup MVP. KOTO bukan aplikasi
penerjemah percakapan bebas dan bukan sistem sertifikasi kemampuan
berbicara bahasa Jepang.

## 2. Current technology stack

| Bagian | Teknologi | Tanggung jawab |
|---|---|---|
| Frontend | React, TypeScript, Vite | UI dan interaksi pengguna |
| Core API | Go | REST API dan aturan bisnis |
| Database | PostgreSQL 17 | Data materi, sesi, assessment, dan progres |
| Audio worker | Go | Pemrosesan assessment secara asynchronous |
| Pronunciation engine | Pronunciada, Python | Evaluasi pelafalan bahasa Jepang |
| Container | Docker, Docker Compose | Packaging dan lifecycle service |
| Reverse proxy production | Caddy | Routing API dan HTTPS |
| Audio storage | Local / Amazon S3 | Penyimpanan audio |
| Authentication | Amazon Cognito | Identitas dan verifikasi access token |

Catatan teknologi:

- Source backend terbaru menggunakan Go, bukan FastAPI.
- Pronunciada menjadi pronunciation assessment engine yang digunakan
  oleh Speech Worker.
- Catatan lama mengenai Azure Speech Assessment dan Amazon Transcribe
  merupakan alternatif/rencana sebelumnya, bukan dependency aktif
  pada implementasi ini.
- Frontend dikembangkan di repository terpisah:
  `jp_pron_cloud_system_FE`.

## 3. Backend services

| Service | Port | Tanggung jawab |
|---|---:|---|
| Learning Content | 8081 | Daftar, detail, dan materi acak |
| Practice Session | 8082 | Lifecycle sesi latihan |
| Speech Assessment | 8083 | Upload audio dan status assessment |
| Progress | 8084 | Ringkasan dan riwayat latihan |
| Speech Worker | - | Memproses assessment antrean |
| Pronunciada | 8765 | Penilaian pelafalan |
| PostgreSQL | 5433 host lokal | Database development |

Setiap Go service memiliki pemisahan domain berdasarkan handler,
service, repository, model, dan routes. Folder `cmd` berisi entry point
untuk masing-masing service.

## 4. TALPCo learning materials

Materi kalimat Jepang dan terjemahan Indonesia diimpor langsung dari
TALPCo menggunakan `Sentence_ID` sebagai kunci pasangan. Dataset yang
terdapat pada repository ini berisi 1.372 pasangan dan tidak diberi label
JLPT atau topik. Hiragana dan romaji dibuat secara otomatis saat import
menggunakan Pykakasi; hasil bacaan disimpan sebagai belum ditinjau karena
bacaan kanji dapat bergantung pada konteks.

Untuk menyiapkan dependency dan menjalankan validasi/import lokal:

```powershell
python -m pip install -r .\db\imports\requirements.txt
python .\db\imports\import_talpco_direct.py
python .\db\imports\import_talpco_direct.py --apply
```

Importer hanya menulis ke database lokal `jp_pron_local` dan menolak
target database lain. Jalankan migration terbaru terlebih dahulu.
Atribusi sumber: TALPCo, Nomoto, Okano, Moeljadi, dan Sawada (2018),
CC BY 4.0, https://github.com/matbahasa/TALPCo.

## 5. Main request flow

```text
React Frontend
    |
    +---- GET exercises ----------------> Learning Service
    |
    +---- POST session -----------------> Practice Service
    |
    +---- Record audio -----------------> Browser MediaRecorder
    |
    +---- POST audio -------------------> Speech Assessment
                                              |
                                              v
                                        Audio Storage
                                              |
                                              v
                                         PostgreSQL
                                              |
                                              v
                                      Speech Worker
                                              |
                                              v
                                         Pronunciada
                                              |
                                              v
                                       Assessment Result
                                              |
                         +--------------------+
                         |
                         v
                   Progress Service
                         |
                         v
                    React UI