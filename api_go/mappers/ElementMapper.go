package mappers

import (
	"api_go/db"
	"api_go/models"
	"strings"
)

func ConvertFromEntity(entity db.IElement, user models.User, author *models.Author) models.Element {
	switch strings.ToUpper(entity.GetType()) {
	case "NOTE":
		if author == nil {
			author = &models.Author{} // not every work has a known composer
		}
		return ConvertNoteFromEntity(entity.(db.Note), user, *author, nil)
	case "FOLDER":
		return ConvertFolderFromEntity(entity.(db.Folder), user)
	}
	return nil
}
