package model

// Emotion represents the 5 emotion types.
type Emotion string

const (
	EmotionRadiant Emotion = "radiant" // 눈부신
	EmotionCozy    Emotion = "cozy"    // 포근한
	EmotionCalm    Emotion = "calm"    // 잔잔한
	EmotionLonely  Emotion = "lonely"  // 쓸쓸한
	EmotionHeavy   Emotion = "heavy"   // 먹먹한
)

var validEmotions = map[Emotion]bool{
	EmotionRadiant: true,
	EmotionCozy:    true,
	EmotionCalm:    true,
	EmotionLonely:  true,
	EmotionHeavy:   true,
}

func (e Emotion) IsValid() bool {
	return validEmotions[e]
}

type EmotionColor struct {
	Emotion Emotion `json:"emotion"`
	Color   string  `json:"color"`
}

var EmotionColors = map[Emotion]string{
	EmotionRadiant: "#FF9F43",
	EmotionCozy:    "#FF6B6B",
	EmotionCalm:    "#54A0FF",
	EmotionLonely:  "#5F27CD",
	EmotionHeavy:   "#576574",
}
