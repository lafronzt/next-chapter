package app

import (
	"fmt"
	"math"
	"strings"
	"time"
)

type Book struct {
	ID            int64   `json:"id"`
	Title         string  `json:"title"`
	Author        string  `json:"author"`
	Identity      string  `json:"identity"`
	ISBN          string  `json:"isbn"`
	GoodreadsID   string  `json:"goodreads_id"`
	Pages         *int    `json:"pages"`
	StartedAt     *string `json:"started_at,omitempty"`     // Start of the current or most recent attempt.
	StartedManual bool    `json:"started_manual,omitempty"` // Includes an explicitly cleared start.
	// ProgressPage is the page reached while reading; nil when not tracked.
	ProgressPage *int `json:"progress_page,omitempty"`
	// ProgressSeconds is elapsed audiobook position, not listening time.
	// At most one progress field is set.
	ProgressSeconds *int `json:"progress_seconds,omitempty"`
	AudioSeconds    *int `json:"audio_seconds,omitempty"` // Total duration of this audiobook edition.
	// ProgressPercent is the progress in percent for a book tracked that way.
	ProgressPercent *int     `json:"progress_percent,omitempty"`
	Tags            string   `json:"tags"`
	Interest        int      `json:"interest"`
	Status          string   `json:"reading_status"`
	Position        int      `json:"position"`
	Pinned          bool     `json:"pinned"`
	NeedsPlacement  bool     `json:"needs_placement"`
	MovedByHand     bool     `json:"moved_by_hand,omitempty"` // the reader moved it in the queue
	Series          string   `json:"series"`
	SeriesNumber    *float64 `json:"series_number"`
	PublishedYear   *int     `json:"published_year"`
	AvgRating       *float64 `json:"avg_rating"`
	AddedAt         string   `json:"added_at"`
	Source          string   `json:"source"`
	// Description is plain text from the reader or a book database, at most
	// maxDescription characters; DescriptionSource names the database, or is
	// empty. It is untrusted data wherever it is shown or sent.
	Description       string `json:"description"`
	DescriptionSource string `json:"description_source"`
	// Reason is the reader's private "why I want to read this", at most
	// maxReason characters. It is never imported, looked up, or sent anywhere.
	Reason string `json:"reason,omitempty"`
	// Owned is the reader's own flag that they have a copy. It is independent
	// of loans, format, and reading status; imports never set or clear it.
	Owned bool   `json:"owned,omitempty"`
	Loans []Loan `json:"loans"`
	// Estimate is the saved estimated rating, filled only where ranking or a
	// list needs it. It is a cache and not part of the export.
	Estimate *float64 `json:"-"`
}

type Loan struct {
	BookID     int64  `json:"book_id"`
	Source     string `json:"source"`
	Format     string `json:"format"`
	Status     string `json:"status"`
	DueDate    string `json:"due_date"`
	ObservedAt string `json:"observed_at"`
	// ExpectedReady is the reader's own estimate of when a hold will be ready.
	ExpectedReady string `json:"expected_ready,omitempty"`
}

type Event struct {
	ID          int64  `json:"id"`
	BookID      int64  `json:"book_id"`
	Source      string `json:"source"`
	Format      string `json:"format"`
	Status      string `json:"status"`
	Activity    string `json:"activity"`
	At          string `json:"at"`
	DueDate     string `json:"due_date"`
	Fingerprint string `json:"fingerprint"`
	Title       string `json:"title,omitempty"`
	Author      string `json:"author,omitempty"`
	// Correction is the reader's edit or void of this event, when there is
	// one. UI loaders fill it; exports carry corrections separately.
	Correction *eventCorrection `json:"-"`
}

type Record struct {
	Book
	Event *Event `json:"event"`
	// Rating is the reader's own Goodreads rating, 0.25 to 5 in quarter
	// stars, or 0 when unrated. Parsers also copy it, rounded to a whole star,
	// into Interest, which only a new book takes.
	Rating float64 `json:"rating,omitempty"`
	// RatingIgnored marks a rating that was present but not 0-5.
	RatingIgnored bool `json:"-"`
	// LookedUp marks a record whose details came from a book lookup, so an
	// import fills the empty series, tags, and description of a matching book.
	LookedUp bool `json:"-"`
	// OriginalTitle is the title as the file had it when it carried a series,
	// as in "Title (Series, #2)", so a book imported that way earlier still matches.
	OriginalTitle string `json:"-"`
	// Found is what that lookup returned (nil when nothing was found), and
	// LookupMode how an import resolves it against values already there. The
	// mode is set from the plan when it is applied.
	Found      *BookDetails `json:"-"`
	LookupMode string       `json:"-"`
	// FinishedAt is the Goodreads Date Read (YYYY-MM-DD), and ReviewChars and
	// Review the reader's review. They become reading history for books on
	// the read shelf.
	FinishedAt  string `json:"finished_at,omitempty"`
	ReviewChars int    `json:"review_chars,omitempty"`
	Review      string `json:"review,omitempty"`
	// DateIgnored marks an unreadable feed date that was skipped.
	DateIgnored bool `json:"-"`
	// shelfPosition is the book's place on its Goodreads exclusive shelf
	// (0 when unknown) and addedOn its Date Added; they put a Goodreads CSV
	// in the reader's shelf order.
	shelfPosition int
	addedOn       string
}

type Preferences struct {
	LibraryWeight float64 `json:"library_weight"`
	Length        string  `json:"length"`
	Mood          string  `json:"mood"`
	// KeepReviews stores Goodreads review text locally. Off by default: only
	// review lengths are kept.
	KeepReviews bool `json:"keep_reviews"`
	// UseEstimates lets saved estimated ratings nudge suggestions. Off by
	// default; ranking reads the saved estimate and never calls a provider.
	UseEstimates bool `json:"use_estimates,omitempty"`
	// BookLookup lets the reader ask global book databases for details. Off by
	// default; nothing is looked up unless the reader asks for one book or one
	// import, and then only title, author, and ISBN are sent.
	BookLookup bool `json:"book_lookup,omitempty"`
	Hardcover  bool `json:"hardcover,omitempty"`
	// HardcoverPrivacy is the privacy setting (1 public, 2 followers, 3
	// private) of library rows this app creates on Hardcover. 0 means the
	// default, private.
	HardcoverPrivacy int `json:"hardcover_privacy,omitempty"`
	// HardcoverCovers shows a linked book's Hardcover cover by loading it from
	// Hardcover's image host in the reader's browser. HardcoverRating shows
	// the Hardcover community average. Both are off by default and neither is
	// used for ranking.
	HardcoverCovers bool `json:"hardcover_covers,omitempty"`
	// HardcoverSyncPull and HardcoverSyncPush are the sync center's switches:
	// the check for changes needs pull, and offers to send need push. Off by default.
	// HardcoverProgressSync is the default for linked books without an override.
	HardcoverProgressSync bool `json:"hardcover_progress_sync,omitempty"`
	HardcoverSyncPull     bool `json:"hardcover_sync_pull,omitempty"`
	HardcoverSyncPush     bool `json:"hardcover_sync_push,omitempty"`
	HardcoverRating       bool `json:"hardcover_rating,omitempty"`
	// ReadingGoal is the number of books to finish this year; 0 means no goal.
	ReadingGoal int `json:"reading_goal,omitempty"`
	// ProgressHistory keeps a dated checkpoint with each progress update. Off
	// by default: then only the latest value is saved.
	ProgressHistory bool `json:"progress_history,omitempty"`
}

var defaultPreferences = Preferences{LibraryWeight: 1, Length: "any"}

// statusLabels is the one display vocabulary for reading status. Stored values
// stay as they are; abandoned and archived both read "Set aside".
var statusLabels = map[string]string{"to-read": "Queue", "reading": "Reading", "read": "Read", "abandoned": "Set aside", "archived": "Set aside", "unreviewed": "To review"}

func statusLabel(s string) string {
	if l, ok := statusLabels[s]; ok {
		return l
	}
	return s
}

var readingStates = []string{"to-read", "reading", "read", "abandoned", "archived", "unreviewed"}
var libraryStates = []string{"hold", "ready", "borrowed", "returned", "cancelled", "available"}

type Suggestion struct {
	ID      int64    `json:"id"`
	Title   string   `json:"title"`
	Author  string   `json:"author"`
	Old     int      `json:"old"`
	New     int      `json:"new"`
	Pinned  bool     `json:"pinned"`
	Score   float64  `json:"score"`
	Reasons []string `json:"reasons"`
	// Source is "rules" or "ai" in a plan with an AI suggestion, and empty
	// in a rules-only plan. AIReason is the model's reason for this book, and
	// Repaired marks a book moved from the model's order to keep pins and
	// series order.
	Source   string `json:"source,omitempty"`
	AIReason string `json:"ai_reason,omitempty"`
	Repaired bool   `json:"repaired,omitempty"`
}

type Plan struct {
	Rows        []Suggestion `json:"rows,omitempty"`
	Records     []Record     `json:"records,omitempty"`
	CandidateID int64        `json:"candidate_id,omitempty"`
	Source      string       `json:"source,omitempty"`
	// Upgrades previews how many unreviewed books an import moves, by status.
	Upgrades map[string]int `json:"upgrades,omitempty"`
	// Advances previews books already in the library that move forward to
	// Reading or Read because Goodreads says so, by new status.
	Advances map[string]int `json:"advances,omitempty"`
	// Added previews how many new books an import adds, and Moves names the
	// queued books it moves to Reading or Read. Plans stored before these
	// existed decode with both empty.
	Added int        `json:"added,omitempty"`
	Moves []bookMove `json:"moves,omitempty"`
	// Skipped previews how many import rows match deleted books.
	Skipped int `json:"skipped,omitempty"`
	// Rated counts new books that will start with their Goodreads rating as
	// interest, RatingsKept matched books whose local interest wins, and
	// RatingsIgnored ratings that were not a number from 0 to 5.
	Rated          int `json:"rated,omitempty"`
	RatingsKept    int `json:"ratings_kept,omitempty"`
	RatingsIgnored int `json:"ratings_ignored,omitempty"`
	// Logged previews how many finished readings an import adds to history.
	Logged int `json:"logged,omitempty"`
	// LookupAttempted and LookupFound count the books an import preview has
	// looked up, and those with details.
	LookupAttempted int `json:"lookup_attempted,omitempty"`
	LookupFound     int `json:"lookup_found,omitempty"`
	// LookupMode is the reader's choice for values a book already has: keep,
	// theirs, or merge. Empty means keep.
	LookupMode string `json:"lookup_mode,omitempty"`
	// Lookup is a looked-up book awaiting the reader's choice of fields.
	Lookup *lookupPlan `json:"lookup,omitempty"`
	// BookIDs and Status describe a bulk triage of unreviewed books.
	BookIDs []int64 `json:"book_ids,omitempty"`
	Status  string  `json:"status,omitempty"`
	// Restore is a validated JSON export and what restoring it would do.
	Restore *restorePlan `json:"restore,omitempty"`
	// Correction is a previewed edit, void, or restore of a library event, and
	// Alias a previewed removal of a remembered merge or deletion.
	Correction *correctionPlan `json:"correction,omitempty"`
	Alias      *aliasPlan      `json:"alias,omitempty"`
	// HardcoverLinks is a previewed set of Hardcover link changes (kind
	// "hc-link"); they are previewed and applied on the Hardcover pages.
	HardcoverLinks *hcLinkPlan `json:"hardcover_links,omitempty"`
	// HardcoverPull is a run of the reader's Hardcover library (kind "hc-pull").
	HardcoverPull *hcPullPlan `json:"hardcover_pull,omitempty"`
	// HardcoverPush is a previewed send of shelf status and ratings (kind "hc-push").
	HardcoverPush *hcPushPlan `json:"hardcover_push,omitempty"`
	// HardcoverProgress and HardcoverRead are previewed pulls of progress and
	// sends of a reading's date (kinds "hc-progress" and "hc-read").
	HardcoverProgress *hcProgressPlan `json:"hardcover_progress,omitempty"`
	HardcoverReview   *hcReviewPlan   `json:"hardcover_review,omitempty"`
	HardcoverNote     *hcNotePlan     `json:"hardcover_note,omitempty"`
	HardcoverJournal  *hcJournalPlan  `json:"hardcover_journal,omitempty"`
	HardcoverRead     *hcReadPlan     `json:"hardcover_read,omitempty"`
	// HardcoverSeries is a previewed addition of unowned series volumes (kind "hc-series").
	HardcoverSeries *hcSeriesPlan `json:"hardcover_series,omitempty"`
	// HardcoverCheck and HardcoverForget are the sync center's check result and
	// a previewed "forget Hardcover ids" (kinds "hc-check" and "hc-forget").
	HardcoverCheck  *hcCheck      `json:"hardcover_check,omitempty"`
	HardcoverForget *hcForgetPlan `json:"hardcover_forget,omitempty"`
	// Intent is the reader's optional note for an AI suggestion; it lives
	// only as long as the plan. AIRows is the AI-suggested order, applied
	// instead of Rows when the reader chooses it; AINotice explains why an AI
	// suggestion could not be used.
	Intent         string       `json:"intent,omitempty"`
	AIRows         []Suggestion `json:"ai_rows,omitempty"`
	AIModel        string       `json:"ai_model,omitempty"`
	AIInputTokens  int          `json:"ai_input_tokens,omitempty"`
	AIOutputTokens int          `json:"ai_output_tokens,omitempty"`
	AINotice       string       `json:"ai_notice,omitempty"`
}

func score(b Book, p Preferences, today time.Time) (float64, []string) {
	total := float64(b.Interest * 10)
	reasons := []string{fmt.Sprintf("Want-to-read %d/5", b.Interest)}
	best := 0
	today = time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)
	for _, l := range b.Loans {
		bonus := map[string]int{"borrowed": 15, "ready": 25, "available": 5}[l.Status]
		if l.Status == "borrowed" || l.Status == "ready" {
			if l.Status == "borrowed" {
				reasons = append(reasons, "Already borrowed")
			} else {
				reasons = append(reasons, "Ready for pickup")
			}
			if due, err := time.Parse(time.DateOnly, l.DueDate); err == nil {
				days := int(due.Sub(today).Hours() / 24)
				if days <= 7 {
					bonus += 20
					if days < 0 {
						reasons = append(reasons, "Deadline has passed")
					} else {
						reasons = append(reasons, "Deadline within 7 days")
					}
				}
			}
		}
		if l.Status == "hold" {
			// A hold the reader expects soon lifts a book a little, less than
			// a copy that is ready. Without an expected date it counts for nothing.
			if days, ok := daysUntil(l.ExpectedReady, today); ok && days <= holdSoonDays {
				bonus = 10
				reasons = append(reasons, holdText(days))
			}
		}
		if bonus > best {
			best = bonus
		}
	}
	total += float64(best) * p.LibraryWeight
	if moodMatch(b, p) {
		total += 15
		reasons = append(reasons, "Matches your "+strings.TrimSpace(p.Mood)+" mood")
	}
	if p.UseEstimates && b.Estimate != nil {
		// ±5 points per star from the middle of the scale, at most ±10.
		total += math.Round((*b.Estimate-3)*50) / 10
		reasons = append(reasons, fmt.Sprintf("Estimated %.1f★ for you", *b.Estimate))
	}
	if lengthFit(b, p) {
		total += 10
		reasons = append(reasons, "Matches your preferred length")
	}
	return total, reasons
}

// moodMatch reports whether one of the book's tags is the preferred mood.
func moodMatch(b Book, p Preferences) bool {
	mood := strings.TrimSpace(p.Mood)
	if mood == "" {
		return false
	}
	for _, tag := range strings.Split(b.Tags, ",") {
		if strings.EqualFold(mood, strings.TrimSpace(tag)) {
			return true
		}
	}
	return false
}

// lengthFit reports whether the book's page count suits the preferred length.
func lengthFit(b Book, p Preferences) bool {
	return b.Pages != nil && ((p.Length == "short" && *b.Pages <= 250) || (p.Length == "long" && *b.Pages >= 400))
}

func in(value string, values []string) bool {
	for _, v := range values {
		if v == value {
			return true
		}
	}
	return false
}
func queueOnly(all []Book) []Book {
	result := []Book{}
	for _, b := range all {
		if b.Status == "to-read" {
			result = append(result, b)
		}
	}
	return result
}

// DisplayTags hides a shelf tag only when the status badge already says it.
// The stored tags (and all ranking/filter inputs) are left unchanged.
func (b Book) DisplayTags() string {
	statusTags := map[string]string{"currently-reading": "reading", "currently reading": "reading", "reading": "reading", "to-read": "to-read", "want-to-read": "to-read", "want to read": "to-read", "read": "read", "finished": "read", "dnf": "abandoned", "did-not-finish": "abandoned", "abandoned": "abandoned", "archived": "archived"}
	var tags []string
	for _, tag := range strings.Split(b.Tags, ",") {
		tag = strings.TrimSpace(tag)
		if tag == "" {
			continue
		}
		if status, known := statusTags[strings.ToLower(tag)]; known && status == b.Status {
			continue
		}
		tags = append(tags, tag)
	}
	return strings.Join(tags, ", ")
}
