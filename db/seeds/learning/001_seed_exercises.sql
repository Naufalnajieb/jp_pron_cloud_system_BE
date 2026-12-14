INSERT INTO lessons (
    id,
    title,
    jlpt_level,
    topic,
    description
)
VALUES (
    '00000000-0000-4000-8000-000000000001',
    'Japanese Basic Sentences',
    'N5',
    'daily-conversation',
    'Kalimat dasar bahasa Jepang untuk pemula'
)
ON CONFLICT (id) DO NOTHING;

INSERT INTO exercises (
    id,
    lesson_id,
    sentence_ja,
    reading_kana,
    romaji,
    reading_source,
    reading_reviewed,
    content_reviewed
)
VALUES
(
    '10000000-0000-4000-8000-000000000001',
    '00000000-0000-4000-8000-000000000001',
    '私は学生です。',
    'わたしはがくせいです。',
    'Watashi wa gakusei desu.',
    'project_seed',
    TRUE,
    TRUE
),
(
    '10000000-0000-4000-8000-000000000002',
    '00000000-0000-4000-8000-000000000001',
    'おはようございます。',
    'おはようございます。',
    'Ohayou gozaimasu.',
    'project_seed',
    TRUE,
    TRUE
),
(
    '10000000-0000-4000-8000-000000000003',
    '00000000-0000-4000-8000-000000000001',
    'ありがとうございます。',
    'ありがとうございます。',
    'Arigatou gozaimasu.',
    'project_seed',
    TRUE,
    TRUE
),
(
    '10000000-0000-4000-8000-000000000004',
    '00000000-0000-4000-8000-000000000001',
    '今日はいい天気ですね。',
    'きょうはいいてんきですね。',
    'Kyou wa ii tenki desu ne.',
    'project_seed',
    TRUE,
    TRUE
),
(
    '10000000-0000-4000-8000-000000000005',
    '00000000-0000-4000-8000-000000000001',
    '日本語を勉強しています。',
    'にほんごをべんきょうしています。',
    'Nihongo o benkyou shiteimasu.',
    'project_seed',
    TRUE,
    TRUE
)
ON CONFLICT (id) DO NOTHING;

INSERT INTO exercise_translations (
    exercise_id,
    language_code,
    translation_text,
    is_direct,
    is_reviewed
)
VALUES
(
    '10000000-0000-4000-8000-000000000001',
    'id',
    'Saya adalah pelajar.',
    TRUE,
    TRUE
),
(
    '10000000-0000-4000-8000-000000000002',
    'id',
    'Selamat pagi.',
    TRUE,
    TRUE
),
(
    '10000000-0000-4000-8000-000000000003',
    'id',
    'Terima kasih banyak.',
    TRUE,
    TRUE
),
(
    '10000000-0000-4000-8000-000000000004',
    'id',
    'Hari ini cuacanya bagus, ya.',
    TRUE,
    TRUE
),
(
    '10000000-0000-4000-8000-000000000005',
    'id',
    'Saya sedang belajar bahasa Jepang.',
    TRUE,
    TRUE
)
ON CONFLICT (exercise_id, language_code) DO NOTHING;