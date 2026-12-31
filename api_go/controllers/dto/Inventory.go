package dto

type InventoryIdentifyRequest struct {
	// OcrText is the client-side tesseract output for the photographed page.
	OcrText string `json:"ocrText"`
	// ImageBase64 (optional, no data: prefix) enables the AI vision fallback.
	ImageBase64 string `json:"imageBase64,omitempty"`
	MimeType    string `json:"mimeType,omitempty"`
}

type InventorySweepCreateRequest struct {
	FolderID string `json:"folderId" validate:"required"`
}

type InventorySweepCreatedResponse struct {
	SweepID string `json:"sweepId"`
}

type InventorySightingRequest struct {
	NoteID     string `json:"noteId" validate:"required"`
	MatchedVia string `json:"matchedVia" validate:"required"` // OCR | AI | MANUAL
	Confidence *int   `json:"confidence,omitempty"`
	Incomplete bool   `json:"incomplete"`
}

type InventoryApplyMovesRequest struct {
	NoteIDs []string `json:"noteIds" validate:"required"`
}

type MappeTagResponse struct {
	TagID string `json:"tagId"`
	URL   string `json:"url"`
}

type IdentifyCandidate struct {
	NoteID        string `json:"noteId"`
	Name          string `json:"name"`
	InventoryNo   *int   `json:"inventoryNo,omitempty"`
	NumberOfPages *int   `json:"numberOfPages,omitempty"`
	FolderID      string `json:"folderId,omitempty"`
	Confidence    int    `json:"confidence"`
	MatchedVia    string `json:"matchedVia"` // OCR or AI
}

type InventoryLookup struct {
	NoteID         string  `json:"noteId"`
	Name           string  `json:"name"`
	InventoryNo    *int    `json:"inventoryNo,omitempty"`
	FolderID       string  `json:"folderId,omitempty"`
	FolderName     string  `json:"folderName,omitempty"`
	LastSeenAt     *string `json:"lastSeenAt,omitempty"`
	LastSeenFolder string  `json:"lastSeenFolder,omitempty"`
}

type ResolvedTag struct {
	FolderID   string `json:"folderId"`
	FolderName string `json:"folderName"`
}

type SightingResult struct {
	AlreadySighted bool   `json:"alreadySighted"`
	InventoryNo    int    `json:"inventoryNo"`
	NoteName       string `json:"noteName"`
}

type ReportEntry struct {
	NoteID         string `json:"noteId"`
	Name           string `json:"name"`
	InventoryNo    *int   `json:"inventoryNo,omitempty"`
	Incomplete     bool   `json:"incomplete"`
	PreviousFolder string `json:"previousFolderName,omitempty"`
	LastSeenAt     string `json:"lastSeenAt,omitempty"`
	LastSeenFolder string `json:"lastSeenFolderName,omitempty"`
}

type SweepReport struct {
	Present    []ReportEntry `json:"present"`
	NewHere    []ReportEntry `json:"newHere"`
	Missing    []ReportEntry `json:"missing"`
	Incomplete []ReportEntry `json:"incomplete"`
}

type SweepHistoryEntry struct {
	SweepID       string `json:"sweepId"`
	FolderID      string `json:"folderId"`
	FolderName    string `json:"folderName"`
	CompletedAt   string `json:"completedAt"`
	SightingCount int    `json:"sightingCount"`
}

type SweepSighting struct {
	NoteID      string `json:"noteId"`
	Name        string `json:"name"`
	MatchedVia  string `json:"matchedVia"`
	InventoryNo *int   `json:"inventoryNo,omitempty"`
	Incomplete  bool   `json:"incomplete"`
}

type SweepDetail struct {
	SweepID     string          `json:"sweepId"`
	FolderID    string          `json:"folderId"`
	FolderName  string          `json:"folderName"`
	CompletedAt string          `json:"completedAt,omitempty"`
	Sightings   []SweepSighting `json:"sightings"`
}

type AttentionEntry struct {
	NoteID         string `json:"noteId"`
	Name           string `json:"name"`
	InventoryNo    *int   `json:"inventoryNo,omitempty"`
	FolderID       string `json:"folderId"`
	FolderName     string `json:"folderName"`
	LastSeenAt     string `json:"lastSeenAt,omitempty"`
	LastSeenFolder string `json:"lastSeenFolderName,omitempty"`
}

type InventoryAttention struct {
	Missing    []AttentionEntry `json:"missing"`
	Incomplete []AttentionEntry `json:"incomplete"`
}

// MusicIdentification is what is printed on a photo of sheet music.
type MusicIdentification struct {
	Title      string  `json:"title"`
	Composer   string  `json:"composer"`
	Arranger   string  `json:"arranger,omitempty"`
	Confidence float64 `json:"confidence"`
	Notes      string  `json:"notes,omitempty"`
}
