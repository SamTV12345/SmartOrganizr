package service

import (
	"api_go/controllers/dto"
	"api_go/db"
	"context"
	"database/sql"
	"sync"
	"time"
)

// ConductKeep is how long a conductor counts without a sign of life. The play mode sends
// one every few minutes, so a closed tablet does not lead anybody for hours.
const ConductKeep = 15 * time.Minute

// ConductService lets somebody lead through the program of an event: whatever piece they
// open, the others' play mode opens as well. This only matters while everybody plays, so
// it lives in memory.
type ConductService struct {
	queries *db.Queries
	events  *ClubEventService
	now     func() time.Time

	mu       sync.Mutex
	conducts map[string]conduct // by event
}

type conduct struct {
	userID  string
	name    string
	entryID string
	seen    time.Time
}

func NewConductService(queries *db.Queries, events *ClubEventService) *ConductService {
	return &ConductService{queries: queries, events: events, now: time.Now, conducts: map[string]conduct{}}
}

// SetClock replaces the clock in tests.
func (s *ConductService) SetClock(now func() time.Time) { s.now = now }

// event checks access and tells whether the user may conduct.
func (s *ConductService) event(clubID, userID, eventID string) (db.ClubEvent, bool, error) {
	auth, err := s.events.authority(clubID, userID)
	if err != nil {
		return db.ClubEvent{}, false, err
	}
	event, err := s.queries.GetClubEventByID(context.Background(), db.GetClubEventByIDParams{ID: eventID, ClubID: clubID})
	if err != nil {
		return db.ClubEvent{}, false, err
	}
	may := auth.mayManage(event.SectionFk)
	if event.SectionFk.Valid && event.SectionFk.String != auth.sectionID && !may {
		return db.ClubEvent{}, false, sql.ErrNoRows // other sections do not see the event
	}
	return event, may, nil
}

// Get tells who conducts and where they are.
func (s *ConductService) Get(clubID, userID, eventID string) (dto.ConductDto, error) {
	_, may, err := s.event(clubID, userID, eventID)
	if err != nil {
		return dto.ConductDto{}, err
	}
	out := dto.ConductDto{MayConduct: may}
	s.mu.Lock()
	defer s.mu.Unlock()
	if current, ok := s.current(eventID); ok {
		out.Active, out.Mine = true, current.userID == userID
		out.Name, out.EntryID = current.name, current.entryID
	}
	return out, nil
}

// current needs the lock. It forgets whoever has not been heard of for too long.
func (s *ConductService) current(eventID string) (conduct, bool) {
	current, ok := s.conducts[eventID]
	if ok && s.now().Sub(current.seen) > ConductKeep {
		delete(s.conducts, eventID)
		return conduct{}, false
	}
	return current, ok
}

// Lead opens a piece for everybody. The last one to start conducts.
func (s *ConductService) Lead(clubID, userID, eventID, entryID string) error {
	event, may, err := s.event(clubID, userID, eventID)
	if err != nil {
		return err
	}
	if !may {
		return ErrManageForbidden
	}
	if err := s.inProgram(eventID, entryID); err != nil {
		return err
	}

	name := s.nameOf(clubID, userID)
	s.mu.Lock()
	before, running := s.current(eventID)
	s.conducts[eventID] = conduct{userID: userID, name: name, entryID: entryID, seen: s.now()}
	s.mu.Unlock()
	started := !running || before.userID != userID

	if started || before.entryID != entryID {
		s.tell(clubID, event, userID, started)
	}
	return nil
}

func (s *ConductService) inProgram(eventID, entryID string) error {
	program, err := s.queries.ListEventProgram(context.Background(), eventID)
	if err != nil {
		return err
	}
	for _, entry := range program {
		if entry.ID == entryID {
			return nil
		}
	}
	return sql.ErrNoRows
}

// Stop ends the user's own conducting; somebody else's goes on.
func (s *ConductService) Stop(clubID, userID, eventID string) error {
	event, _, err := s.event(clubID, userID, eventID)
	if err != nil {
		return err
	}
	s.mu.Lock()
	current, ok := s.current(eventID)
	mine := ok && current.userID == userID
	if mine {
		delete(s.conducts, eventID)
	}
	s.mu.Unlock()
	if mine {
		s.tell(clubID, event, userID, false)
	}
	return nil
}

// tell makes open pages load the new state. Only the start is announced with the name of
// the event, so that people who have another page open can join.
func (s *ConductService) tell(clubID string, event db.ClubEvent, userID string, started bool) {
	message := NotificationEvent{Type: NotifClubEventConducted, ClubID: clubID, EventID: event.ID, Actor: userID}
	if started {
		message.Preview = event.Summary
	}
	s.events.notifyMembers(event.SectionFk, message)
}

func (s *ConductService) nameOf(clubID, userID string) string {
	members, err := s.events.members.GetAllMembersForClub(clubID)
	if err != nil {
		return ""
	}
	for _, m := range *members {
		if m.User.UserId == userID {
			return buildDisplayName(m.User.Firstname, m.User.Lastname, m.User.Username, userID)
		}
	}
	return ""
}
