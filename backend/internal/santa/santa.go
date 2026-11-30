// Package santa contains the Secret Santa domain model and business rules.
package santa

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

// Limits applied to user supplied fields.
const (
	MaxTitleLen       = 80
	MaxDescriptionLen = 1000
	MinMembersToDraw  = 3
)

// Domain errors. Handlers map these to HTTP status codes.
var (
	ErrNotFound      = errors.New("project not found")
	ErrForbidden     = errors.New("only the organizer can do that")
	ErrInvalid       = errors.New("invalid input")
	ErrAlreadyDrawn  = errors.New("names have already been drawn")
	ErrNotEnough     = errors.New("at least 3 members are needed to draw names")
	ErrOwnerCanLeave = errors.New("the organizer cannot leave the group")
	ErrNotMember     = errors.New("not a member of this group")
	ErrNotDrawn      = errors.New("names have not been drawn yet")
	ErrInvalidDraw   = errors.New("invalid draw")
)

// User is an authenticated person.
type User struct {
	ID      string `json:"id"`
	Email   string `json:"email"`
	Name    string `json:"name"`
	Picture string `json:"picture,omitempty"`
}

// Project is a Secret Santa group.
type Project struct {
	ID          string            `json:"id"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	EventDate   string            `json:"eventDate,omitempty"` // YYYY-MM-DD, optional
	OwnerID     string            `json:"ownerId"`
	Members     []User            `json:"members"`
	Assignments map[string]string `json:"assignments,omitempty"` // giver ID -> receiver ID
	CreatedAt   time.Time         `json:"createdAt"`
	DrawnAt     *time.Time        `json:"drawnAt,omitempty"`
}

// Clone returns a deep copy of the project.
func (p *Project) Clone() *Project {
	c := *p
	c.Members = append([]User(nil), p.Members...)
	if p.Assignments != nil {
		c.Assignments = make(map[string]string, len(p.Assignments))
		for k, v := range p.Assignments {
			c.Assignments[k] = v
		}
	}
	if p.DrawnAt != nil {
		t := *p.DrawnAt
		c.DrawnAt = &t
	}
	return &c
}

// IsMember reports whether the user belongs to the project.
func (p *Project) IsMember(userID string) bool {
	return p.member(userID) >= 0
}

// Member returns the member with the given ID.
func (p *Project) Member(userID string) (User, bool) {
	if i := p.member(userID); i >= 0 {
		return p.Members[i], true
	}
	return User{}, false
}

func (p *Project) member(userID string) int {
	for i, m := range p.Members {
		if m.ID == userID {
			return i
		}
	}
	return -1
}

// Drawn reports whether names have been drawn.
func (p *Project) Drawn() bool { return p.DrawnAt != nil }

// Store persists projects.
type Store interface {
	Create(ctx context.Context, p *Project) error
	Get(ctx context.Context, id string) (*Project, error)
	// Update atomically applies fn to the stored project. If fn returns an
	// error nothing is persisted.
	Update(ctx context.Context, id string, fn func(*Project) error) (*Project, error)
	Delete(ctx context.Context, id string) error
	ListByMember(ctx context.Context, userID string) ([]*Project, error)
}

// Shuffler permutes n elements using swap, like math/rand.Shuffle.
type Shuffler func(n int, swap func(i, j int))

// Service implements the Secret Santa use cases.
type Service struct {
	store   Store
	newID   func() string
	now     func() time.Time
	shuffle Shuffler
}

// NewService wires a Service with its collaborators.
func NewService(store Store, newID func() string, now func() time.Time, shuffle Shuffler) *Service {
	return &Service{store: store, newID: newID, now: now, shuffle: shuffle}
}

func clean(s string) string { return strings.TrimSpace(s) }

// Details are the organizer-editable fields of a project.
type Details struct {
	Title       string
	Description string
	// EventDate is the day of the exchange as YYYY-MM-DD, or empty.
	EventDate string
}

// DateLayout is the format of Details.EventDate.
const DateLayout = "2006-01-02"

// normalize trims and validates the details.
func (d Details) normalize() (Details, error) {
	d.Title, d.Description, d.EventDate = clean(d.Title), clean(d.Description), clean(d.EventDate)
	if d.Title == "" || utf8.RuneCountInString(d.Title) > MaxTitleLen || utf8.RuneCountInString(d.Description) > MaxDescriptionLen {
		return d, ErrInvalid
	}
	if d.EventDate != "" {
		t, err := time.Parse(DateLayout, d.EventDate)
		if err != nil || t.Year() < 2000 || t.Year() > 2100 {
			return d, ErrInvalid
		}
	}
	return d, nil
}

// Create starts a new project owned by owner, who is also its first member.
func (s *Service) Create(ctx context.Context, owner User, details Details) (*Project, error) {
	d, err := details.normalize()
	if err != nil {
		return nil, err
	}
	p := &Project{
		ID:          s.newID(),
		Title:       d.Title,
		Description: d.Description,
		EventDate:   d.EventDate,
		OwnerID:     owner.ID,
		Members:     []User{owner},
		CreatedAt:   s.now().UTC(),
	}
	if err := s.store.Create(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

// UpdateDetails lets the organizer change the title, description and date,
// before or after the draw.
func (s *Service) UpdateDetails(ctx context.Context, id, actorID string, details Details) (*Project, error) {
	d, err := details.normalize()
	if err != nil {
		return nil, err
	}
	return s.store.Update(ctx, id, func(p *Project) error {
		if p.OwnerID != actorID {
			return ErrForbidden
		}
		p.Title, p.Description, p.EventDate = d.Title, d.Description, d.EventDate
		return nil
	})
}

// Get returns a project.
func (s *Service) Get(ctx context.Context, id string) (*Project, error) {
	return s.store.Get(ctx, id)
}

// ListFor returns all projects the user belongs to.
func (s *Service) ListFor(ctx context.Context, userID string) ([]*Project, error) {
	return s.store.ListByMember(ctx, userID)
}

// Join adds the user to the project. Joining twice refreshes the profile.
func (s *Service) Join(ctx context.Context, id string, u User) (*Project, error) {
	return s.store.Update(ctx, id, func(p *Project) error {
		if i := p.member(u.ID); i >= 0 {
			p.Members[i] = u
			return nil
		}
		if p.Drawn() {
			return ErrAlreadyDrawn
		}
		p.Members = append(p.Members, u)
		return nil
	})
}

// Leave removes the user from the project.
func (s *Service) Leave(ctx context.Context, id, userID string) (*Project, error) {
	return s.store.Update(ctx, id, func(p *Project) error {
		if p.OwnerID == userID {
			return ErrOwnerCanLeave
		}
		return removeMember(p, userID)
	})
}

// RemoveMember lets the organizer remove someone before the draw.
func (s *Service) RemoveMember(ctx context.Context, id, actorID, memberID string) (*Project, error) {
	return s.store.Update(ctx, id, func(p *Project) error {
		if p.OwnerID != actorID {
			return ErrForbidden
		}
		if memberID == p.OwnerID {
			return ErrOwnerCanLeave
		}
		return removeMember(p, memberID)
	})
}

func removeMember(p *Project, userID string) error {
	i := p.member(userID)
	if i < 0 {
		return ErrNotMember
	}
	if p.Drawn() {
		return ErrAlreadyDrawn
	}
	p.Members = append(p.Members[:i], p.Members[i+1:]...)
	return nil
}

// Draw assigns every member someone else to gift. See assign for details.
func (s *Service) Draw(ctx context.Context, id, actorID string) (*Project, error) {
	return s.store.Update(ctx, id, func(p *Project) error {
		if p.OwnerID != actorID {
			return ErrForbidden
		}
		if p.Drawn() {
			return ErrAlreadyDrawn
		}
		return s.assign(p, nil)
	})
}

// Redraw replaces an existing draw with a new one. The new assignment is
// always different from the previous one so the organizer visibly gets a
// fresh result.
func (s *Service) Redraw(ctx context.Context, id, actorID string) (*Project, error) {
	return s.store.Update(ctx, id, func(p *Project) error {
		if p.OwnerID != actorID {
			return ErrForbidden
		}
		if !p.Drawn() {
			return ErrNotDrawn
		}
		return s.assign(p, p.Assignments)
	})
}

// maxRedrawAttempts bounds rejection sampling when avoiding the previous draw.
const maxRedrawAttempts = 64

// assign shuffles the members and links each one to the next, closing the
// loop. Because the shuffle is uniform, every single-cycle arrangement is
// equally likely, nobody draws themselves and nobody can deduce their
// giver from their receiver. When previous is non-nil, arrangements equal to
// it are rejected and re-sampled.
func (s *Service) assign(p *Project, previous map[string]string) error {
	n := len(p.Members)
	if n < MinMembersToDraw {
		return ErrNotEnough
	}
	order := make([]string, n)
	for i, m := range p.Members {
		order[i] = m.ID
	}
	var next map[string]string
	for attempt := 0; ; attempt++ {
		s.shuffle(n, func(i, j int) { order[i], order[j] = order[j], order[i] })
		next = cycle(order)
		if previous == nil || !sameAssignments(next, previous) {
			break
		}
		if attempt == maxRedrawAttempts {
			// A broken shuffler kept repeating itself: walking the same
			// cycle backwards is always different for 3+ people.
			for i, j := 0, n-1; i < j; i, j = i+1, j-1 {
				order[i], order[j] = order[j], order[i]
			}
			next = cycle(order)
			break
		}
	}
	if err := ValidateAssignments(p.Members, next); err != nil {
		return err
	}
	now := s.now().UTC()
	p.Assignments = next
	p.DrawnAt = &now
	return nil
}

func cycle(order []string) map[string]string {
	m := make(map[string]string, len(order))
	for i, giver := range order {
		m[giver] = order[(i+1)%len(order)]
	}
	return m
}

func sameAssignments(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

// ValidateAssignments checks that every member gives exactly one gift to
// another member and receives exactly one gift.
func ValidateAssignments(members []User, assignments map[string]string) error {
	if len(assignments) != len(members) {
		return fmt.Errorf("%w: %d assignments for %d members", ErrInvalidDraw, len(assignments), len(members))
	}
	isMember := make(map[string]bool, len(members))
	for _, m := range members {
		isMember[m.ID] = true
	}
	received := make(map[string]bool, len(members))
	for giver, receiver := range assignments {
		switch {
		case !isMember[giver] || !isMember[receiver]:
			return fmt.Errorf("%w: unknown member in %s -> %s", ErrInvalidDraw, giver, receiver)
		case giver == receiver:
			return fmt.Errorf("%w: %s draws themselves", ErrInvalidDraw, giver)
		case received[receiver]:
			return fmt.Errorf("%w: %s receives twice", ErrInvalidDraw, receiver)
		}
		received[receiver] = true
	}
	return nil
}

// Match is one line of the draw: Giver gives a gift to Receiver.
type Match struct {
	Giver    User
	Receiver User
}

// Matches returns the whole draw, sorted by giver name. Only the organizer
// may see it (e.g. to sort out problems on the day of the exchange).
func (s *Service) Matches(ctx context.Context, id, actorID string) ([]Match, error) {
	p, err := s.store.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if p.OwnerID != actorID {
		return nil, ErrForbidden
	}
	if !p.Drawn() {
		return nil, ErrNotDrawn
	}
	matches := make([]Match, 0, len(p.Members))
	for _, giver := range p.Members {
		receiver, ok := p.Member(p.Assignments[giver.ID])
		if !ok {
			return nil, fmt.Errorf("%w: %s has no receiver", ErrInvalidDraw, giver.ID)
		}
		matches = append(matches, Match{Giver: giver, Receiver: receiver})
	}
	sort.SliceStable(matches, func(i, j int) bool {
		a, b := matches[i].Giver, matches[j].Giver
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		return a.ID < b.ID
	})
	return matches, nil
}

// Delete removes a project; only its organizer may do so.
func (s *Service) Delete(ctx context.Context, id, actorID string) error {
	p, err := s.store.Get(ctx, id)
	if err != nil {
		return err
	}
	if p.OwnerID != actorID {
		return ErrForbidden
	}
	return s.store.Delete(ctx, id)
}
