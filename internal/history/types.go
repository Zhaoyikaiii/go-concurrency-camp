// Package history stores answer revisions and grading results in the local SQLite database.
package history

import "time"

type Case struct{ Name, State string }

type Result struct {
	State, Digest, Output string
	Race                  bool
	Cases                 []Case
	At                    time.Time
}

type Revision struct {
	ID             int
	LessonID, Kind string
	At             time.Time
	Source         []byte
	Result         *Result
}
