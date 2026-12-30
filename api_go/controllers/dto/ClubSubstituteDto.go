package dto

// SubstitutePartDto is one archive part released to a substitute.
type SubstitutePartDto struct {
	ID         string `json:"id"         validate:"required"`
	Name       string `json:"name"       validate:"required"`
	ScoreTitle string `json:"scoreTitle" validate:"required"`
}

// SubstituteRequestDto is the manager-facing view; it never contains the link.
type SubstituteRequestDto struct {
	ID          string              `json:"id"          validate:"required"`
	Name        string              `json:"name"        validate:"required"`
	Instrument  string              `json:"instrument"  validate:"required"`
	Email       *string             `json:"email"`
	Message     *string             `json:"message"`
	Status      string              `json:"status"      validate:"required" enums:"OPEN,YES,NO,REVOKED"`
	Comment     *string             `json:"comment"`
	RespondedAt *string             `json:"respondedAt"`
	CreatedAt   string              `json:"createdAt"   validate:"required"`
	Parts       []SubstitutePartDto `json:"parts"       validate:"required"`
}

type SubstituteRequestPostDto struct {
	Name       string   `json:"name"       validate:"required"`
	Instrument string   `json:"instrument" validate:"required"`
	Email      string   `json:"email"`
	Message    string   `json:"message"`
	PartIDs    []string `json:"partIds"`
}

// SubstituteLinkDto carries the link in clear text. It is only returned right
// after creating a request or a new link; the server keeps just the hash.
type SubstituteLinkDto struct {
	RequestID string `json:"requestId" validate:"required"`
	Token     string `json:"token"     validate:"required"`
	URL       string `json:"url"       validate:"required"`
}

// SubstituteMailDto hands the token back, since the server cannot restore it.
type SubstituteMailDto struct {
	Token string `json:"token" validate:"required"`
}

// SubstitutePublicDto is everything the holder of the link may see.
type SubstitutePublicDto struct {
	ClubName   string  `json:"clubName"   validate:"required"`
	Summary    string  `json:"summary"    validate:"required"`
	StartDate  string  `json:"startDate"  validate:"required"`
	EndDate    *string `json:"endDate"`
	Location   *string `json:"location"`
	Instrument string  `json:"instrument" validate:"required"`
	Message    *string `json:"message"`
	Cancelled  bool    `json:"cancelled"  validate:"required"`
	CanAnswer  bool    `json:"canAnswer"  validate:"required"`
	Status     string  `json:"status"     validate:"required" enums:"OPEN,YES,NO"`
	Comment    *string `json:"comment"`
	// PartCount is known before accepting, the parts themselves only afterwards.
	PartCount int                 `json:"partCount" validate:"required"`
	Parts     []SubstitutePartDto `json:"parts"     validate:"required"`
}

type SubstituteAnswerDto struct {
	Status  string `json:"status"  validate:"required" enums:"YES,NO"`
	Comment string `json:"comment"`
}
