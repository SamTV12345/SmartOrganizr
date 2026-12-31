package dto

type Author struct {
	ID               string `json:"id"               validate:"required"`
	ExtraInformation string `json:"extraInformation" validate:"required"`
	Name             string `json:"name"             validate:"required"`
	WikidataID       string `json:"wikidataId,omitempty"`
	BirthYear        *int16 `json:"birthYear,omitempty"`
	DeathYear        *int16 `json:"deathYear,omitempty"`
}

type AuthorPatchDto struct {
	ExtraInformation string `json:"extraInformation" validate:"required"`
	Name             string `json:"name"             validate:"required"`
	WikidataID       string `json:"wikidataId,omitempty"`
	BirthYear        *int16 `json:"birthYear,omitempty"`
	DeathYear        *int16 `json:"deathYear,omitempty"`
}
