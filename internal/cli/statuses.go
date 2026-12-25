package cli

import (
	"flag"
	"strconv"

	"github.com/donislawdev/qadatagenerator/internal/domain/response"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// statusFlags is --accept and --reject, which mean the same wherever they stand.
type statusFlags struct{ accept, reject *string }

func declareStatuses(set *flag.FlagSet) statusFlags {
	return statusFlags{accept: set.String("accept", response.UsualAcceptances, ""),
		reject: set.String("reject", response.UsualRefusals, "")}
}

// reading is what the two flags say, or what is wrong with them.
func (f statusFlags) reading() (response.Reading, problem, bool) {
	accept, refusal, refused := statusesOf("--accept", *f.accept)
	if refused {
		return response.Reading{}, refusal, true
	}
	reject, refusal, refused := statusesOf("--reject", *f.reject)
	if refused {
		return response.Reading{}, refusal, true
	}
	made := response.Reading{Accept: accept, Reject: reject}
	if both := made.Both(); both != 0 {
		return response.Reading{}, problem{
			what:    "--accept and --reject both hold " + strconv.Itoa(both),
			why:     problemStatusesBothWhy,
			allowed: problemStatusesBothAllowed,
			instead: "leave " + strconv.Itoa(both) + " out of one of them",
		}, true
	}
	return made, problem{}, false
}

func statusesOf(name, written string) (response.Statuses, problem, bool) {
	statuses, wrong, ok := response.StatusesOf(written)
	if ok {
		return statuses, problem{}, false
	}
	what := name + " holds " + fault.Quoted(wrong) + ", which is not an HTTP status"
	if wrong == "" {
		what = name + " holds an empty place where a status should be"
	}
	return response.Statuses{}, problem{
		what:    what,
		why:     problemStatusesWhy,
		allowed: problemStatusesAllowed,
		instead: name + " 400,422",
	}, true
}
