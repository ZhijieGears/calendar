package ops

import "github.com/ZhijieGears/calendar/gen"

// ogen v1.27.0 generates no constants for an x-extensible-enum.
const (
	ProblemEmpty      gen.ValueProblem = "empty"
	ProblemDate       gen.ValueProblem = "date"
	ProblemRange      gen.ValueProblem = "range"
	ProblemMonth      gen.ValueProblem = "month"
	ProblemDay        gen.ValueProblem = "day"
	ProblemRule       gen.ValueProblem = "rule"
	ProblemZone       gen.ValueProblem = "time_zone"
	ProblemSyntax     gen.ValueProblem = "syntax"
	ProblemValue      gen.ValueProblem = "value"
	ProblemPhrase     gen.ValueProblem = "expression"
	ProblemDateTime   gen.ValueProblem = "date_time"
	ProblemEra        gen.ValueProblem = "era"
	ProblemIncomplete gen.ValueProblem = "incomplete"
)

var Problems = []gen.ValueProblem{ProblemEmpty, ProblemDate, ProblemRange, ProblemMonth, ProblemDay, ProblemRule, ProblemZone, ProblemSyntax, ProblemValue, ProblemPhrase, ProblemDateTime, ProblemEra, ProblemIncomplete, ProblemPattern, ProblemConflict}
