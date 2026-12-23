package model

// ContentSource menyimpan atribusi dan lisensi sumber konten.
type ContentSource struct {
	Provider string `json:"provider,omitempty"`
	SentenceID *int64 `json:"sentence_id,omitempty"`
	Author string `json:"author,omitempty"`
	License string `json:"license,omitempty"`
	URL string `json:"url,omitempty"`
	IsDirect bool   `json:"is_direct,omitempty"`
}

// Exercise merepresentasikan pasangan kalimat Jepang dan terjemahan Indonesia.
type Exercise struct {
	ID string`json:"id"`
	LessonID string`json:"lesson_id"`
	SentenceJA string`json:"sentence_ja"`
	ReadingKana string`json:"reading_kana"`
	Romaji string`json:"romaji"`
	Translation string`json:"translation"`
	ReferenceKey string`json:"reference_audio_key,omitempty"`
	Source *ContentSource `json:"source,omitempty"`
	TranslationSource *ContentSource `json:"translation_source,omitempty"`
	ReadingSource string`json:"reading_source,omitempty"`
	ReadingAuthor string`json:"reading_author,omitempty"`
	ReadingReviewed bool `json:"reading_reviewed"`
}

// ExerciseFilter menyimpan pencarian dan pagination.
type ExerciseFilter struct {
	Search string
	UserID string
	Limit  int
	Offset int
}