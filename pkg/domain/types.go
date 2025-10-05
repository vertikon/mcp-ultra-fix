package domain

type Sentiment struct {
	Score      float64 `json:"score"`
	Label      string  `json:"label"`
	Confidence float64 `json:"confidence"`
}

type Aspect struct {
	Term     string  `json:"term"`
	Polarity string  `json:"polarity"`
	Score    float64 `json:"score"`
	Span     [2]int  `json:"span"`
}

type Emotion struct {
	Label string  `json:"label"`
	Score float64 `json:"score"`
}
