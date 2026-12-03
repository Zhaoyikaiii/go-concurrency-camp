package tutor

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"

	"concurrency.camp/internal/camp"
	"concurrency.camp/internal/i18n"
)

type TestSnapshot struct {
	State    string     `json:"state"`
	Output   string     `json:"output,omitempty"`
	TestedAt *time.Time `json:"tested_at,omitempty"`
}

type Snapshot struct {
	LessonID     string        `json:"lesson_id"`
	Title        string        `json:"title"`
	Language     string        `json:"language"`
	Brief        string        `json:"brief"`
	Answer       string        `json:"answer"`
	AnswerSHA256 string        `json:"answer_sha256"`
	Tests        string        `json:"tests"`
	HintLevel    int           `json:"hint_level"`
	SeenHints    []string      `json:"seen_hints,omitempty"`
	Standard     TestSnapshot  `json:"standard"`
	Race         *TestSnapshot `json:"race,omitempty"`
}

func ReadSnapshot(ctx context.Context, root string, lesson camp.Lesson, hintLevel int) (Snapshot, error) {
	materials, err := readReferences(lesson)
	if err != nil {
		return Snapshot{}, err
	}
	answer, err := camp.ReadAnswer(ctx, root, lesson)
	if err != nil {
		return Snapshot{}, err
	}
	digest := sha256.Sum256(answer)
	hintLevel = min(max(0, hintLevel), len(lesson.Hints))
	snapshot := Snapshot{
		LessonID: lesson.ID, Title: lesson.Title, Language: i18n.Current(),
		Brief:  clipped(briefWithoutHints(string(materials.brief)), 12000),
		Answer: clipped(string(answer), 12000), AnswerSHA256: hex.EncodeToString(digest[:]),
		Tests: clipped(string(materials.tests), 12000), HintLevel: hintLevel, SeenHints: lesson.Hints[:hintLevel],
		Standard: testSnapshot(camp.ReadResultForAnswer(ctx, root, lesson, false, answer)),
	}
	if lesson.SupportsRace() {
		race := testSnapshot(camp.ReadResultForAnswer(ctx, root, lesson, true, answer))
		snapshot.Race = &race
	}
	return snapshot, nil
}

func testSnapshot(result camp.Result) TestSnapshot {
	snapshot := TestSnapshot{State: result.State, Output: outputExcerpt(result.Output)}
	if !result.At.IsZero() {
		snapshot.TestedAt = &result.At
	}
	return snapshot
}

func briefWithoutHints(brief string) string {
	var text strings.Builder
	var inHints bool
	for line := range strings.SplitAfterSeq(brief, "\n") {
		heading := strings.TrimSpace(line)
		if strings.HasPrefix(heading, "## ") {
			inHints = heading == "## Hints" || heading == "## 分步提示"
		}
		if !inHints {
			text.WriteString(line)
		}
	}
	return strings.TrimSpace(text.String())
}

func (t Client) GuideSnapshot(ctx context.Context, snapshot Snapshot, learnerQuestion, question string, history []Message) (string, error) {
	return t.guide(ctx, history, struct {
		Snapshot
		LearnerQuestion string `json:"learner_question,omitempty"`
		Question        string `json:"question"`
	}{snapshot, learnerQuestion, question})
}
