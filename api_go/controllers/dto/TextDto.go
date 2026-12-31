package dto

// TextDto is the printed text on a photo, from top to bottom.
type TextDto struct {
	Lines []TextLineDto `json:"lines"`
}

// TextLineDto is a line of text. Places and sizes are parts of the image's width and height.
type TextLineDto struct {
	Text       string  `json:"text"`
	Confidence float64 `json:"confidence"`
	X          float64 `json:"x"`
	Y          float64 `json:"y"`
	Width      float64 `json:"width"`
	Height     float64 `json:"height"`
}
