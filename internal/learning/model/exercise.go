package model

// ContentSource menyimpan sumber, kontributor, dan lisensi konten.
type ContentSource struct {
    Provider string `json:"provider,omitempty"`
    SentenceID *int64 `json:"sentence_id,omitempty"`
    Author string `json:"author,omitempty"`
    License string `json:"license,omitempty"`
    URL string `json:"url,omitempty"`
    IsDirect bool `json:"is_direct,omitempty"`
}

// Exercise merepresentasikan materi latihan pelafalan bahasa Jepang.
type Exercise struct {
    ID string `json:"id"`
    LessonID string `json:"lesson_id"`
    SentenceJA string `json:"sentence_ja"`
    ReadingKana string `json:"reading_kana"`
    Romaji string `json:"romaji"`
    Translation string `json:"translation"`
    JLPTLevel string `json:"jlpt_level"`
    Topic string `json:"topic"`
    ReferenceKey string `json:"reference_audio_key,omitempty"`
    Source *ContentSource `json:"source,omitempty"`
    TranslationSource *ContentSource `json:"translation_source,omitempty"`
    ReadingSource string `json:"reading_source"`
    ReadingAuthor string `json:"reading_author,omitempty"`
    ReadingReviewed bool `json:"reading_reviewed"`
}

// ExerciseFilter menyimpan parameter filter materi latihan.
type ExerciseFilter struct {
    Level string
    Topic string
    Limit int
    Offset int
}