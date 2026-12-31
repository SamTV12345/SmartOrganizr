// Package routers says which request goes where.
package routers

import (
	"api_go/auth"
	"api_go/config"
	"api_go/controllers"
	"api_go/controllers/dto"
	"api_go/ui"
	"api_go/wiring"
	"io/fs"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/keyauth"
	recoverer "github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/static"
	"go.uber.org/zap"
)

func SetupRouter(a wiring.App, config config.AppConfig, logger *zap.SugaredLogger) *fiber.App {
	app := fiber.New(fiber.Config{
		BodyLimit: 30 * 1024 * 1024, // allow club file uploads up to 25 MB plus overhead
		// Without this, strings from a request change as soon as the next one arrives. Notes are
		// read, reminders sent and conductors followed with such ids long after their request.
		Immutable: true,
	})

	// A bug in one request must not take the server down for everybody.
	app.Use(recoverer.New(recoverer.Config{EnableStackTrace: true}))

	app.Use(cors.New(cors.Config{
		AllowOrigins: []string{"*"},
		AllowHeaders: []string{"*"},
	}))

	app.Get("/health", func(c fiber.Ctx) error {
		return c.SendString("OK")
	})

	api := protected(app, config.SSO, logger)

	app.Use(func(c fiber.Ctx) error {
		c.Locals("keycloak", dto.KeycloakModel{
			ClientId:  config.SSO.FrontendClientID,
			Url:       config.SSO.Url,
			Realm:     config.SSO.Realm,
			AiEnabled: a.Assistant.Chat.Configured(),
		})
		return c.Next()
	})

	app.Get("/public", controllers.GetIndex)
	app.Get("/public/calendar/:token.ics", a.Schedule.GetCalendarFeed)
	app.Get("/public/users/:userId/:image.png", a.Identity.GetUserImage)
	app.Get("/api/public/invitations/:token", a.Clubs.GetPublicClubInvitation)
	app.Post("/api/public/invitations/:token/complete", a.Clubs.CompletePublicClubInvitation)
	// The link token is the only credential of these routes.
	app.Use("/api/public/substitutes", controllers.SubstitutePrivacyHeaders)
	app.Get("/api/public/substitutes/:token", a.Schedule.GetPublicSubstituteRequest)
	app.Put("/api/public/substitutes/:token/response", a.Schedule.AnswerPublicSubstituteRequest)
	app.Get("/api/public/substitutes/:token/parts/:partId/pdf", a.Schedule.GetPublicSubstitutePartPDF)
	app.Use("/ui/substitute", controllers.SubstitutePrivacyHeaders)

	// Serve the React ui
	uiFS, _ := fs.Sub(ui.Web, "dist")
	app.Use("/ui", static.New("", static.Config{
		FS:     uiFS,
		Browse: false,
	}))

	// Fallback to index.html
	app.Use("/ui", func(c fiber.Ctx) error {
		file, err := ui.Web.Open("dist/index.html")
		if err != nil {
			return c.Status(fiber.StatusNotFound).SendString("404 Not Found")
		}
		defer file.Close()
		c.Set("Content-Type", "text/html")
		return c.SendStream(file)
	})

	api.Route("v1/users", func(r fiber.Router) {
		r.Put("/", a.Identity.SyncUser)
		r.Get("/token", a.Identity.GetUser)
		r.Post("/calendar-token", a.Identity.RotateCalendarToken)
		r.Get("/calendar-token", a.Identity.GetCalendarToken)
		r.Patch("/:userId", a.Identity.UpdateUser)
		r.Post("/:userId/profile", a.Identity.UploadProfile)
		r.Post("/:userId/konzertmeister-url", a.Schedule.SetKonzertmeisterUrl)
		r.Post("/:userId/konzertmeister-url/sync", a.Schedule.SyncKonzertmeisterUrl)
		r.Get("/:userId/konzertmeister-url", a.Schedule.GetKonzertmeisterUrl)
		r.Get("/me", a.Identity.GetUserProfile)
		r.Get("/:userId/pinboard/recent", a.Clubs.GetRecentPinboardForUser)
		r.Get("/offline", a.Library.GetOfflineData)
		r.Delete("/:userId/profile", a.Identity.DeleteProfilePic)
	})

	api.Route("v1/events", func(r fiber.Router) {
		r.Get("/:userId", a.Schedule.GetEvents)
	})

	api.Route("v1/authors", func(r fiber.Router) {
		r.Get("", a.Library.GetAuthors)
		r.Get("/:authorId/notes", a.Library.GetNotesOfAuthor)
		r.Patch("/:authorId", a.Library.UpdateAuthor)
		r.Delete("/:authorId", a.Library.DeleteAuthor)
		r.Post("/", a.Library.CreateAuthor)
	})

	api.Route("v1/concerts", func(r fiber.Router) {
		r.Get("/", a.Library.GetConcertsOfUser)
		r.Post("/", a.Library.CreateConcert)
		r.Get("/:concertId", a.Library.GetConcert)
		r.Put("/:concertId", a.Library.UpdateConcert)
		r.Delete("/:concertId", a.Library.DeleteConcert)
	})

	api.Route("v1/clubs", func(r fiber.Router) {
		r.Get("/:userId", a.Clubs.GetAllClubsForMe)
		r.Post("/", a.Clubs.PostClub)
		r.Patch("/:clubId", a.Clubs.UpdateClub)
		r.Delete("/:clubId", a.Clubs.DeleteClub)
		r.Get("/:clubId/me/permissions", a.Clubs.GetMyClubPermissions)
		r.Get("/:clubId/members", a.Clubs.GetClubMembers)
		r.Patch("/:clubId/members/:memberUserId/role", a.Clubs.PatchClubMemberRole)
		r.Patch("/:clubId/members/:memberUserId/authorized", a.Clubs.PatchClubMemberAuthorized)
		r.Patch("/:clubId/members/:memberUserId/section", a.Clubs.PatchClubMemberSection)
		r.Get("/:clubId/sections", a.Clubs.GetClubSections)
		r.Post("/:clubId/sections", a.Clubs.PostClubSection)
		r.Put("/:clubId/sections/:sectionId", a.Clubs.PutClubSection)
		r.Put("/:clubId/sections/:sectionId/min-lineup", a.Clubs.PutClubSectionMinLineup)
		r.Delete("/:clubId/sections/:sectionId", a.Clubs.DeleteClubSection)
		// "/members/me" must be registered before "/members/:memberUserId"
		r.Delete("/:clubId/members/me", a.Clubs.LeaveClub)
		r.Delete("/:clubId/members/:memberUserId", a.Clubs.DeleteClubMember)
		r.Get("/:clubId/invitations", a.Clubs.GetClubInvitations)
		r.Delete("/:clubId/invitations/:invitationId", a.Clubs.DeleteClubInvitation)
		r.Get("/:clubId/members/export", a.Clubs.ExportClubMembersCSV)
		r.Post("/:clubId/members/import", a.Clubs.ImportClubMembersCSV)
		r.Post("/:clubId/members/invite", a.Clubs.InviteClubMembers)
		r.Get("/:clubId/messages/candidates", a.Messaging.GetClubMessageCandidates)
		r.Get("/:clubId/messages/chats", a.Messaging.GetClubChats)
		r.Post("/:clubId/messages/chats", a.Messaging.CreateClubChat)
		r.Get("/:clubId/messages/chats/:chatId", a.Messaging.GetClubChatMessages)
		r.Post("/:clubId/messages/chats/:chatId", a.Messaging.PostClubChatMessage)
		r.Patch("/:clubId/messages/chats/:chatId/read", a.Messaging.MarkChatRead)
		r.Get("/:clubId/pinboard", a.Clubs.GetClubPinboard)
		r.Post("/:clubId/pinboard", a.Clubs.CreateClubPinboardPost)
		r.Patch("/:clubId/pinboard/:postId", a.Clubs.UpdateClubPinboardPost)
		r.Delete("/:clubId/pinboard/:postId", a.Clubs.DeleteClubPinboardPost)
		r.Get("/:clubId/files", a.Clubs.GetClubFiles)
		r.Post("/:clubId/files", a.Clubs.UploadClubFile)
		r.Get("/:clubId/files/:fileId", a.Clubs.DownloadClubFile)
		r.Delete("/:clubId/files/:fileId", a.Clubs.DeleteClubFile)
		r.Get("/:clubId/events", a.Schedule.ListClubEvents)
		r.Post("/:clubId/events", a.Schedule.CreateClubEvent)
		r.Get("/:clubId/events/:eventId", a.Schedule.GetClubEvent)
		r.Put("/:clubId/events/:eventId", a.Schedule.UpdateClubEvent)
		r.Post("/:clubId/events/:eventId/cancel", a.Schedule.CancelClubEvent)
		r.Post("/:clubId/events/:eventId/reinstate", a.Schedule.ReinstateClubEvent)
		r.Delete("/:clubId/events/:eventId", a.Schedule.DeleteClubEvent)
		r.Delete("/:clubId/events/:eventId/series", a.Schedule.DeleteClubEventSeries)
		r.Put("/:clubId/events/:eventId/response", a.Schedule.RespondToClubEvent)
		r.Get("/:clubId/events/:eventId/attendance", a.Schedule.GetClubEventAttendance)
		r.Get("/:clubId/events/:eventId/availability", a.Schedule.GetClubEventAvailability)
		r.Get("/:clubId/lineup", a.Schedule.ListClubLineup)
		r.Get("/:clubId/events/:eventId/lineup", a.Schedule.GetClubEventLineup)
		r.Get("/:clubId/events/:eventId/program", a.Schedule.GetClubEventProgram)
		r.Put("/:clubId/events/:eventId/program", a.Schedule.ReplaceClubEventProgram)
		r.Get("/:clubId/events/:eventId/program/playlist", a.Schedule.GetClubEventPlaylist)
		r.Get("/:clubId/events/:eventId/conduct", a.Schedule.GetConduct)
		r.Put("/:clubId/events/:eventId/conduct", a.Schedule.PutConduct)
		r.Delete("/:clubId/events/:eventId/conduct", a.Schedule.DeleteConduct)
		r.Get("/:clubId/events/:eventId/rehearsal-hints", a.Schedule.ListRehearsalHints)
		r.Post("/:clubId/events/:eventId/rehearsal-hints", a.Schedule.CreateRehearsalHint)
		// "/order" must be registered before the "/:hintId" param route
		r.Put("/:clubId/events/:eventId/rehearsal-hints/order", a.Schedule.ReorderRehearsalHints)
		r.Put("/:clubId/events/:eventId/rehearsal-hints/:hintId", a.Schedule.UpdateRehearsalHint)
		r.Delete("/:clubId/events/:eventId/rehearsal-hints/:hintId", a.Schedule.DeleteRehearsalHint)
		r.Put("/:clubId/events/:eventId/rehearsal-hints/:hintId/practiced", a.Schedule.SetRehearsalHintPracticed)
		r.Get("/:clubId/events/:eventId/substitutes", a.Schedule.ListSubstituteRequests)
		r.Post("/:clubId/events/:eventId/substitutes", a.Schedule.CreateSubstituteRequest)
		r.Post("/:clubId/events/:eventId/substitutes/:requestId/link", a.Schedule.RenewSubstituteLink)
		r.Post("/:clubId/events/:eventId/substitutes/:requestId/mail", a.Schedule.MailSubstituteLink)
		r.Post("/:clubId/events/:eventId/substitutes/:requestId/revoke", a.Schedule.RevokeSubstituteRequest)
		r.Delete("/:clubId/events/:eventId/substitutes/:requestId", a.Schedule.DeleteSubstituteRequest)
		r.Get("/:clubId/events/:eventId/program/gema", a.Schedule.GetClubEventGemaWorkList)
		r.Get("/:clubId/reminder-settings", a.Schedule.GetClubReminderSettings)
		r.Put("/:clubId/reminder-settings", a.Schedule.UpdateClubReminderSettings)
		r.Post("/:clubId/events/:eventId/remind", a.Schedule.RemindOpenResponses)
		r.Get("/:clubId/scores", a.Archive.ListClubScores)
		r.Post("/:clubId/scores", a.Archive.CreateClubScore)
		r.Get("/:clubId/scores/:scoreId", a.Archive.GetClubScore)
		r.Put("/:clubId/scores/:scoreId", a.Archive.UpdateClubScore)
		r.Delete("/:clubId/scores/:scoreId", a.Archive.DeleteClubScore)
		r.Post("/:clubId/scores/:scoreId/parts", a.Archive.AddClubScorePart)
		r.Patch("/:clubId/scores/:scoreId/parts/:partId", a.Archive.UpdateClubScorePart)
		r.Delete("/:clubId/scores/:scoreId/parts/:partId", a.Archive.DeleteClubScorePart)
		r.Get("/:clubId/scores/:scoreId/parts/:partId/pdf", a.Archive.GetClubScorePartPDF)
		r.Get("/:clubId/scores/:scoreId/parts/:partId/notes", a.Sheets.GetPartScore)
		r.Post("/:clubId/scores/:scoreId/parts/:partId/notes", a.Sheets.PostPartScore)
		r.Put("/:clubId/scores/:scoreId/parts/:partId/notes", a.Sheets.PutPartScore)
		r.Delete("/:clubId/scores/:scoreId/parts/:partId/notes", a.Sheets.DeletePartScore)
		r.Put("/:clubId/scores/:scoreId/choice", a.Archive.ChooseClubScorePart)
		// "/absences/overview" must be registered before the "/absences/:absenceId" param route
		r.Get("/:clubId/absences/overview", a.Schedule.ListClubAbsences)
		r.Get("/:clubId/absences", a.Schedule.ListMyClubAbsences)
		r.Post("/:clubId/absences", a.Schedule.CreateClubAbsence)
		r.Delete("/:clubId/absences/:absenceId", a.Schedule.DeleteClubAbsence)
		r.Get("/:clubId/polls", a.Clubs.ListClubPolls)
		r.Post("/:clubId/polls", a.Clubs.CreateClubPoll)
		r.Post("/:clubId/polls/:pollId/vote", a.Clubs.VoteClubPoll)
		r.Post("/:clubId/polls/:pollId/close", a.Clubs.CloseClubPoll)
		r.Delete("/:clubId/polls/:pollId", a.Clubs.DeleteClubPoll)
		r.Get("/:clubId/equipment", a.Clubs.ListClubEquipment)
		r.Post("/:clubId/equipment", a.Clubs.CreateClubEquipment)
		r.Get("/:clubId/equipment/mine", a.Clubs.ListMyClubEquipment)
		r.Put("/:clubId/equipment/:equipmentId", a.Clubs.UpdateClubEquipment)
		r.Get("/:clubId/equipment/:equipmentId/loans", a.Clubs.ListClubEquipmentLoans)
		r.Post("/:clubId/equipment/:equipmentId/loans", a.Clubs.LendClubEquipment)
		r.Post("/:clubId/equipment/:equipmentId/loans/:loanId/return", a.Clubs.ReturnClubEquipment)
		r.Get("/:clubId/stats/attendance", a.Schedule.GetClubAttendanceStats)
	})

	api.Route("v1/club-events", func(r fiber.Router) {
		r.Get("/", a.Schedule.ListMyClubEvents)
	})

	api.Route("v1/notifications", func(r fiber.Router) {
		r.Get("/stream", a.Messaging.StreamNotifications)
		r.Get("/unread-summary", a.Messaging.GetUnreadSummary)
	})

	api.Route("v1/invitations", func(r fiber.Router) {
		r.Post("/:token/accept", a.Clubs.AcceptClubInvitation)
	})

	api.Route("v1/autocomplete", func(r fiber.Router) {
		r.Get("/works", a.Library.GetWorksAutocomplete)
		r.Get("/authors", a.Library.GetAuthorsAutocomplete)
	})

	api.Route("v1/works", func(r fiber.Router) {
		r.Post("/from-wikidata", a.Library.PostWorkFromWikidata)
	})

	api.Route("v1/annotations", func(r fiber.Router) {
		r.Get("/", a.Sheets.GetSheetAnnotations)
		r.Put("/page", a.Sheets.PutSheetAnnotationPage)
	})
	api.Route("v1/push", func(r fiber.Router) {
		r.Get("/key", a.Messaging.GetPushKey)
		r.Put("/subscriptions", a.Messaging.PutPushSubscription)
		r.Delete("/subscriptions/:id", a.Messaging.DeletePushSubscription)
	})
	api.Post("v1/text", a.Sheets.PostText)
	api.Route("v1/note-tempo", func(r fiber.Router) {
		r.Get("/", a.Sheets.GetNoteTempo)
		r.Put("/", a.Sheets.PutNoteTempo)
	})

	api.Route("v1/sheet-view", func(r fiber.Router) {
		r.Get("/", a.Sheets.GetSheetView)
		r.Put("/", a.Sheets.PutSheetView)
	})
	api.Route("v1/inventory", func(r fiber.Router) {
		r.Post("/identify", a.Library.PostInventoryIdentify)
		r.Post("/sweeps", a.Library.PostInventorySweep)
		r.Get("/sweeps", a.Library.GetInventorySweeps)
		r.Get("/sweeps/:sweepId", a.Library.GetInventorySweepDetail)
		r.Delete("/sweeps/:sweepId", a.Library.DeleteInventorySweep)
		r.Post("/sweeps/:sweepId/sightings", a.Library.PostInventorySighting)
		r.Post("/sweeps/:sweepId/complete", a.Library.PostInventorySweepComplete)
		r.Post("/sweeps/:sweepId/apply-moves", a.Library.PostInventoryApplyMoves)
		r.Put("/folders/:folderId/tag", a.Library.PutMappeTag)
		r.Get("/tags/:tagId", a.Library.GetMappeTag)
		r.Get("/lookup", a.Library.GetInventoryLookup)
		r.Get("/attention", a.Library.GetInventoryAttention)
		r.Post("/notes/:noteId/number", a.Library.PostInventoryNumber)
		r.Get("/notes/:noteId/last-seen", a.Library.GetInventoryLastSeen)
	})

	api.Route("v1/ai", func(r fiber.Router) {
		r.Post("/identify-music", a.Assistant.PostIdentifyMusic)
		r.Get("/chat/sessions", a.Assistant.GetAiChatSessions)
		r.Post("/chat/sessions", a.Assistant.PostAiChatSession)
		r.Get("/chat/sessions/:sessionId/messages", a.Assistant.GetAiChatMessages)
		r.Post("/chat/sessions/:sessionId/messages", a.Assistant.PostAiChatMessage)
		r.Delete("/chat/sessions/:sessionId", a.Assistant.DeleteAiChatSession)
	})

	api.Route("v1/elements", func(r fiber.Router) {
		r.Get("/parentDecks", a.Library.GetParentDecks)
		r.Get("/notes", a.Library.GetNotes)
		r.Delete("/:elementId", a.Library.DeleteElement)
		r.Get("/notes/:noteId", a.Library.GetNodeByID)
		r.Post("/folders", a.Library.CreateFolder)
		r.Get("/:folderId/children", a.Library.FindNextChildren)
		r.Get("/folders", a.Library.SearchFolders)
		r.Post("/notes", a.Library.CreateNote)
		r.Patch("/folders/:folderId", a.Library.UpdateFolder)
		r.Patch("/notes/:noteId", a.Library.UpdateNote)
		r.Get("/notes/:noteId/score", a.Sheets.GetNoteScore)
		r.Post("/notes/:noteId/score", a.Sheets.PostNoteScore)
		r.Put("/notes/:noteId/score", a.Sheets.PutNoteScore)
		r.Delete("/notes/:noteId/score", a.Sheets.DeleteNoteScore)
		r.Post("/notes/:noteId/pages", a.Sheets.PostNotePages)
		r.Put("/notes/:noteId/pages", a.Sheets.PutNotePages)
		r.Get("/:noteId/parent", a.Library.GetParentOfNote)
		r.Get("/:noteId/pdf", a.Sheets.GetNoteasPDF)
		r.Post("/:noteId/pdf", a.Sheets.UpdatePDFOfNote)
		r.Get("/:folderId/export", a.Library.ExportPDFFromNotes)
		r.Patch("/:firstElement/:lastElement", a.Library.MoveToFolder)
	})

	return app
}

// protected returns the part of the API for users. Without a login the server is only for
// trying out and for tests, and everybody is the same user.
func protected(app *fiber.App, sso config.AppConfigSSO, logger *zap.SugaredLogger) fiber.Router {
	if sso.Issuer != "" {
		validator, err := auth.NewKeycloakJWTValidator(sso.Issuer, sso.ClientID, logger)
		if err != nil {
			panic(err)
		}
		return app.Group("api", keyauth.New(keyauth.Config{
			Next: func(c fiber.Ctx) bool {
				return strings.HasPrefix(c.Path(), "/api/public")
			},
			Validator: validator,
		}))
	}
	api := app.Group("api")
	app.Use(func(c fiber.Ctx) error {
		c.Locals("claims", &auth.Claims{
			Username:   "test",
			Email:      "test@test.com",
			FamilyName: "test",
			GivenName:  "test",
		})
		c.Locals("userId", "12345")
		return c.Next()
	})
	return api
}
