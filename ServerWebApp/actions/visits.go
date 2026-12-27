package actions

import (
	"context"
	"fmt"
	"regexp"
	"slices"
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
	// Words are words from the roast. A visit scores 3 for each it has whole and 1.6 for each it has the start of, and
	// needs a score of at least 46% of the best visit of the event, as in the handoff's prototype.
	Words []string
	// GuestID keeps the visits the guest was recognized in, in either photo.
	GuestID *int64
	// Except leaves out the visit with this report number.
	Except int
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
	matched := ""
	var args []any
	score, scoreArgs := wordScore(f.Words)
	if len(f.Words) > 0 {
		matched = `
		cross join lateral (select ` + score + ` as score) w`
		args = append(args, scoreArgs...)
	}
	sql = fmt.Sprintf(sql, matched)
	// Until is a whole millisecond: the list holds everything completed within it.
	listed := []any{f.EventID, models.PhotoSessionCompleted, date.Now(ctx).UTC(), f.Until.Truncate(time.Millisecond).Add(time.Millisecond).UTC()}
	args = append(args, listed...)
	if f.Hour != nil {
		sql += ` and extract(hour from (a.captured_at at time zone 'UTC') at time zone ?) = ?`
		args = append(args, GalleryTimezone, *f.Hour)
	}
	if len(f.Words) > 0 {
		sql += ` and w.score > 0 and w.score >= 0.46 * (
			select max(` + score + `) from photo_sessions s
			where s.event_id = ? and s.status = ? and s.report_number is not null
				and s.gallery_expires_at > ? and s.completed_at < ?)`
		args = append(append(args, scoreArgs...), listed...)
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

// VisitHours lists the local hours the event's visits were captured in, in the order of the night. A search keeps
// every hour of the night, as in the handoff's prototype: an hour without matches shows "No damage here."
func VisitHours(ctx context.Context, f VisitFilter) ([]int, error) {
	rows, args := visitRows(ctx, VisitFilter{EventID: f.EventID, Until: f.Until})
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

// Words too common to tell one roast from another, as the handoff's prototype leaves them out.
var stopWords = map[string]bool{}

func init() {
	for _, word := range strings.Fields(`an the was something about with my it me you your that they our or some one like
		just to how had this for from when all and her him she his more youd its them did got we were being`) {
		stopWords[word] = true
	}
}

var possessive = regexp.MustCompile(`['’]s\b`)

// RoastWords splits what a guest typed into the words a roast is searched for: letters and digits, two or more,
// without apostrophes and common words.
func RoastWords(text string) []string {
	text = strings.NewReplacer("'", "", "’", "").Replace(possessive.ReplaceAllString(strings.ToLower(text), ""))
	var words []string
	for _, word := range strings.FieldsFunc(text, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}) {
		if len([]rune(word)) >= 2 && !stopWords[word] {
			words = append(words, word)
		}
	}

	return words
}

// SearchedRoast is a roast as word search reads it, stored with the visit: the words RoastWords finds in it, so
// "didn't" finds "didn’t" and a slip of "what" can't match the common word "that".
func SearchedRoast(roast string) string {
	return strings.Join(RoastWords(roast), " ")
}

// FillSearchedRoasts stores SearchedRoast for visits that don't have it: visits from before it was stored, and
// visits an older server still running during a deploy completed. Word search finds a visit only once it has it.
func FillSearchedRoasts(ctx context.Context) error {
	for {
		sessions, err := model.Query[models.PhotoSession]().
			WhereNotNull("roast").WhereNull("searched_roast").OrderBy("id").Limit(500).Get(ctx)
		if err != nil || len(sessions) == 0 {
			return err
		}
		for _, session := range sessions {
			searched := SearchedRoast(*session.Roast)
			if _, err := model.Query[models.PhotoSession]().WhereEq("id", session.ID).WhereNull("searched_roast").
				Update(ctx, db.Values{"searched_roast": searched, "updated_at": db.Raw("updated_at")}); err != nil {
				return err
			}
		}
	}
}

// maxSearchWords keeps a long search from scoring every roast of the event dozens of times.
const maxSearchWords = 8

// SearchWords are the words a guest's search looks for: RoastWords, each once, and no more than maxSearchWords.
func SearchWords(text string) []string {
	var words []string
	for _, word := range RoastWords(text) {
		if !slices.Contains(words, word) {
			words = append(words, word)
		}
	}

	return words[:min(len(words), maxSearchWords)]
}

const searchedRoast = "s.searched_roast"

// wordScore is a visit's score for the words, as SQL over the session s, and its arguments.
func wordScore(words []string) (string, []any) {
	var score []string
	var args []any
	for _, word := range words {
		slip := ""
		args = append(args, `\m`+word+`\M`, wordPattern(word))
		if pattern := spellingPattern(word); pattern != "" {
			slip = ` when ` + searchedRoast + ` ~* ? then 1.4`
			args = append(args, pattern)
		}
		score = append(score, `(case when `+searchedRoast+` ~* ? then 3 when `+searchedRoast+` ~* ? then 1.6`+
			slip+` else 0 end)`)
	}

	return strings.Join(score, " + "), args
}

// wordPattern matches a roast word the way the prototype does: a short word whole, a longer one at the start of a word
// ("meet" finds "meeting"), and a word with up to two letters more than a roast word of five or more ("meetings"
// finds "meeting"). Words hold only letters and digits, so they need no escaping.
func wordPattern(word string) string {
	letters := []rune(word)
	alternatives := []string{word}
	if len(letters) < 4 {
		alternatives[0] = word + `\M`
	}
	for cut := 1; cut <= 2 && len(letters)-cut >= 5; cut++ {
		alternatives = append(alternatives, string(letters[:len(letters)-cut])+`\M`)
	}

	return `\m(` + strings.Join(alternatives, "|") + `)`
}

// maxSlipWord is the longest typed word that is matched with a slip; longer words still match whole or by their start.
const maxSlipWord = 20

// spellingPattern matches a roast word one slip away from a typed word, the way the prototype accepts ordinary
// spelling slips: one letter changed, added or left out, or two neighbouring letters swapped ("meetign", "meetng" and
// "meating" find "meeting"). Both words need four letters or more, so short words still only match whole. A word too
// short or too long for slips gets no pattern.
func spellingPattern(word string) string {
	letters := []rune(word)
	// A long word's slips would make a pattern of hundreds of alternatives for every roast searched.
	if len(letters) < 4 || len(letters) > maxSlipWord {
		return ""
	}
	const any = `[[:alnum:]]`
	var alternatives []string
	for i := range letters {
		before, after := string(letters[:i]), string(letters[i+1:])
		alternatives = append(alternatives, before+any+after) // changed
		if len(letters) >= 5 {
			alternatives = append(alternatives, before+after) // left out
		}
		alternatives = append(alternatives, before+any+string(letters[i:])) // added
		if i+1 < len(letters) {
			swapped := append([]rune(before), letters[i+1], letters[i])
			alternatives = append(alternatives, string(swapped)+string(letters[i+2:])) // swapped
		}
	}
	alternatives = append(alternatives, word+any) // added at the end

	return `\m(` + strings.Join(alternatives, "|") + `)\M`
}
