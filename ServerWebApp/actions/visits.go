package actions

import (
	"context"
	"fmt"
	"strings"
	"time"
	_ "time/tzdata" // The gallery shows Tbilisi time on any host
	"unicode"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// GalleryTimezone is where the party is: the gallery shows and filters its local hours.
const GalleryTimezone = "Asia/Tbilisi"

// VisitsPerPage is how many visits one page of the gallery shows.
const VisitsPerPage = 12

// GalleryLocation is GalleryTimezone as a location.
var GalleryLocation = func() *time.Location {
	location, err := time.LoadLocation(GalleryTimezone)
	if err != nil {
		panic(err)
	}
	return location
}()

// VisitFilter narrows an event's visits. The zero value of each field leaves it out.
type VisitFilter struct {
	EventID int64
	// Until pins a list to the moment it was opened, so visits completed later don't push the pages along.
	Until time.Time
	// Hour is a local hour, 0 to 23.
	Hour *int
	// Words are words from the roast. A visit needs at least half of them, and the more it has the higher it goes.
	Words []string
	// GuestID keeps the visits the guest was recognized in, in either photo.
	GuestID *int64
	// Except leaves out the visit with this report number.
	Except int
}

// WithoutHour is the filter with every hour.
func (f VisitFilter) WithoutHour() VisitFilter {
	f.Hour = nil
	return f
}

// Visit is one completed booth visit as the gallery lists it.
type Visit struct {
	SessionID    uuid.UUID `json:"session_id"`
	ShareToken   string    `json:"share_token"`
	ReportNumber int       `json:"report_number"`
	Roast        *string   `json:"roast"`
	CapturedAt   time.Time `json:"captured_at"`
	// The guest's face in each photo, for a filter by guest: nil where they aren't in it, or its size isn't known.
	MarkBefore *db.JSON[FaceMark] `json:"mark_before"`
	MarkAfter  *db.JSON[FaceMark] `json:"mark_after"`
	// CandidOnly is set, for a filter by guest, when the guest is only in the candid photo.
	CandidOnly bool `json:"candid_only"`
}

// Mark is the guest's face in one of the visit's photos (1 or 2), or nil.
func (v Visit) Mark(position int) *FaceMark {
	mark := v.MarkBefore
	if position == 2 {
		mark = v.MarkAfter
	}
	if mark == nil {
		return nil
	}
	return &mark.V
}

// FaceMark is a face's box as fractions of its photo's width and height.
type FaceMark struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	W float64 `json:"w"`
	H float64 `json:"h"`
}

// LocalTime is when the visit was captured, in the party's time zone.
func (v Visit) LocalTime() time.Time {
	return v.CapturedAt.In(GalleryLocation)
}

// visitRows is the FROM and WHERE of every visit list, and its arguments.
func visitRows(ctx context.Context, f VisitFilter) (string, []any) {
	sql := `
		from photo_sessions s
		join photos a on a.photo_session_id = s.id and a.position = 1%s
		where s.event_id = ? and s.status = ? and s.report_number is not null
			and s.gallery_expires_at > ? and s.completed_at < ?`
	// Until is a whole second: the list holds everything completed within it.
	matched := ""
	var args []any
	if len(f.Words) > 0 {
		var score []string
		for _, word := range f.Words {
			score = append(score, `(case when s.roast ilike ? then 1 else 0 end)`)
			args = append(args, "%"+escapeLike(word)+"%")
		}
		matched = `
		cross join lateral (select ` + strings.Join(score, " + ") + ` as score) w`
	}
	sql = fmt.Sprintf(sql, matched)
	args = append(args, f.EventID, models.PhotoSessionCompleted, date.Now(ctx).UTC(), f.Until.Truncate(time.Second).Add(time.Second).UTC())
	if f.Hour != nil {
		sql += ` and extract(hour from (a.captured_at at time zone 'UTC') at time zone ?) = ?`
		args = append(args, GalleryTimezone, *f.Hour)
	}
	if len(f.Words) > 0 {
		sql += ` and w.score * 2 >= ?`
		args = append(args, len(f.Words))
	}
	if f.Except != 0 {
		sql += ` and s.report_number <> ?`
		args = append(args, f.Except)
	}
	if f.GuestID != nil {
		sql += ` and exists (
			select 1 from photo_faces f join photos p on p.id = f.photo_id
			where p.photo_session_id = s.id and f.guest_id = ?)`
		args = append(args, *f.GuestID)
	}

	return sql, args
}

// visitOrder is newest first, after the closest matches when searching words.
func visitOrder(f VisitFilter) string {
	if len(f.Words) > 0 {
		return `w.score desc, a.captured_at desc, s.report_number desc`
	}

	return `a.captured_at desc, s.report_number desc`
}

// mark is the guest's face in one photo of a visit, as a FaceMark, or null.
func mark(position int) string {
	return fmt.Sprintf(`(
		select json_build_object(
			'x', (f.box->>0)::float / p.width, 'y', (f.box->>1)::float / p.height,
			'w', ((f.box->>2)::float - (f.box->>0)::float) / p.width,
			'h', ((f.box->>3)::float - (f.box->>1)::float) / p.height)
		from photo_faces f join photos p on p.id = f.photo_id
		where p.photo_session_id = s.id and p.position = %d and f.guest_id = ? and p.width > 0 and p.height > 0
		limit 1)`, position)
}

// Visits returns a page of the filtered visits, newest first (page 1 is the first), and how many there are.
func Visits(ctx context.Context, f VisitFilter, page int) ([]Visit, int, error) {
	rows, args := visitRows(ctx, f)
	total, err := db.SelectOne[int](ctx, `select count(*) `+rows, args...)
	if err != nil {
		return nil, 0, err
	}

	columns := `s.id as session_id, s.share_token, s.report_number, s.roast, a.captured_at, null::json as mark_before, null::json as mark_after, false as candid_only`
	var markArgs []any
	if f.GuestID != nil {
		columns = `s.id as session_id, s.share_token, s.report_number, s.roast, a.captured_at,
			` + mark(1) + ` as mark_before, ` + mark(2) + ` as mark_after,
			not exists (
				select 1 from photo_faces f join photos p on p.id = f.photo_id
				where p.photo_session_id = s.id and p.position = 2 and f.guest_id = ?) as candid_only`
		markArgs = []any{*f.GuestID, *f.GuestID, *f.GuestID}
	}
	visits, err := db.Select[Visit](ctx, `select `+columns+rows+` order by `+visitOrder(f)+` limit ? offset ?`,
		append(append(markArgs, args...), VisitsPerPage, (max(page, 1)-1)*VisitsPerPage)...)
	if visits == nil {
		visits = []Visit{}
	}

	return visits, total, err
}

// VisitHours lists the local hours the filtered visits were captured in, in the order of the night.
func VisitHours(ctx context.Context, f VisitFilter) ([]int, error) {
	rows, args := visitRows(ctx, f.WithoutHour())
	hours, err := db.Select[int](ctx, `
		select hour from (
			select extract(hour from (a.captured_at at time zone 'UTC') at time zone ?)::int as hour,
				min(a.captured_at) as first
			`+rows+`
			group by 1
		) hours order by first`, append([]any{GalleryTimezone}, args...)...)
	if hours == nil {
		hours = []int{}
	}

	return hours, err
}

// Neighbors is where a visit sits in a list: its place (1 is the newest, 0 when it isn't in the list) and the
// report numbers of the visits before and after it.
type Neighbors struct {
	Place    int  `json:"place"`
	Previous *int `json:"previous"`
	Next     *int `json:"next"`
}

// VisitNeighbors finds a visit in the filtered list.
func VisitNeighbors(ctx context.Context, f VisitFilter, sessionID uuid.UUID) (Neighbors, error) {
	rows, args := visitRows(ctx, f)

	return db.SelectOne[Neighbors](ctx, `
		with list as (
			select s.id, s.report_number, row_number() over (order by `+visitOrder(f)+`) as n
			`+rows+`
		), here as (select n from list where id = ?)
		select coalesce((select n from here), 0) as place,
			(select report_number from list where n = (select n from here) - 1) as previous,
			(select report_number from list where n = (select n from here) + 1) as next`,
		append(args, sessionID)...)
}

// VisitByNumber finds a completed, unexpired visit of an event by its report number.
func VisitByNumber(ctx context.Context, eventID int64, number int) (models.PhotoSession, error) {
	return model.Query[models.PhotoSession]().
		WhereEq("event_id", eventID).
		WhereEq("report_number", number).
		WhereEq("status", models.PhotoSessionCompleted).
		Where("gallery_expires_at", ">", date.Now(ctx).UTC()).
		First(ctx)
}

// RoastWords splits what a guest typed into the words a roast is searched for: letters and digits, two or more.
func RoastWords(text string) []string {
	var words []string
	for _, word := range strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}) {
		if len([]rune(word)) >= 2 {
			words = append(words, word)
		}
	}

	return words
}

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}
