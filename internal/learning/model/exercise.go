package model

type Exercise struct {
    ID string `json:"id"`
    LessonID string `json:"lesson_id"`
    SentenceJA string `json:"sentence_ja"`
    ReadingKana string `json:"reading_kana"`
    Romaji string `json:"romaji"`
    Translation string `json:"translation"`
    JLPTLevel string `json:"jlpt_level"`
    Topic string `json:"topic"`
    ReferenceKey  string `json:"reference_audio_key,omitempty"`
}

type ExerciseFilter struct {
    Level string
    Topic string
    Limit int
    Offset int
}