package requests

import (
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/domain/request"
)

// k6File is a script of k6 with every request in it.
const k6File = "requests.k6.js"

type k6 struct {
	kit
	page *file
}

func openK6(of kit) (writer, error) {
	page, err := create(of.files, k6File)
	if err != nil {
		return nil, err
	}
	made := &k6{kit: of, page: page}
	return made, page.put(made.filled(k6Top))
}

// filled puts what this run decides in a part of the script.
func (k *k6) filled(part string) string {
	addresses := make([][2]string, 0, len(k.To))
	for _, address := range k.To {
		addresses = append(addresses, [2]string{address.Entity, address.URL})
	}
	about, asked, authorization := "", "", ""
	if k.Bearer {
		about = "// The token is read from the environment variable " + TokenVariable + ".\n"
		asked = strings.ReplaceAll(k6Token, "@TOKEN@", TokenVariable)
		authorization = ", Authorization: 'Bearer ' + __ENV." + TokenVariable
	}
	return strings.NewReplacer("@MADEBY@", madeBy, "@RUN@", k.command(), "@RESULTS@", Results, "@ABOUT@", about,
		"@ADDRESSES@", marshal(addresses), "@ACCEPT@", spans(k.Statuses.Accept), "@REJECT@", spans(k.Statuses.Reject),
		"@ASKED@", asked, "@HEADER@", resultsHeader, "@METHOD@", k.Method, "@AUTHORIZATION@", authorization).
		Replace(part)
}

func (k *k6) add(made request.Request) error {
	records := make([][3]any, 0, len(made.Records))
	for _, rows := range made.Records {
		records = append(records, [3]any{rows.Entity, rows.From, rows.To})
	}
	return k.page.put("  [", marshal(records), ", ", marshal(made.Type), ", ", marshal(wanted(made)), ", ",
		marshal(string(made.Body)), "],\n")
}

func (k *k6) end() error {
	if err := k.page.put(k.filled(k6Rest)); err != nil {
		return err
	}
	return k.page.close()
}

const k6Top = `// @MADEBY@
// Send the requests in the folder this file is in, with
//   @RUN@
// The answers go to @RESULTS@. k6 adds to that file when it is there already, so
// delete it before the next run. Compare it with the manifest.
@ABOUT@
import http from 'k6/http'
import { check } from 'k6'
import exec from 'k6/execution'

const addresses = new Map(@ADDRESSES@)
const statuses = { accepted: @ACCEPT@, rejected: @REJECT@ }

// Every request is the records it carries, what its body is called, what should
// come back, and the body.
const requests = [
`

// k6Token stops the script before the first request when it has no token to send.
// k6 would write the word undefined in its place.
const k6Token = `  if (!__ENV.@TOKEN@) {
    exec.test.abort('the environment variable @TOKEN@ is empty, and it holds the token to send')
  }
`

// k6Rest is the script after its list of requests.
//
// The table of answers goes through the log, because a script of k6 cannot write
// to a file while it runs. Nothing else is written to the log for that reason.
const k6Rest = `]

export const options = {
  scenarios: {
    requests: { executor: 'shared-iterations', vus: 1, iterations: requests.length, maxDuration: '24h' },
  },
  thresholds: { checks: ['rate==1'] },
  maxRedirects: 0,
  discardResponseBodies: true,
}

const within = (code, spans) => spans.some(([from, to]) => code >= from && code <= to)
const cell = (text) => (/[",\r\n]/.test(text) ? '"' + text.replace(/"/g, '""') + '"' : text)
let last = ''

export function setup() {
@ASKED@  console.log('@HEADER@')
}

export default function () {
  const at = exec.scenario.iterationInTest
  const [records, type, want, body] = requests[at]
  const entity = records[0][0]
  // k6 sends an empty text in chunks. An application that reads only the length
  // would take what is left of them for the next request.
  const answer = http.request('@METHOD@', addresses.get(entity), body === '' ? null : body, {
    headers: { 'Content-Type': type@AUTHORIZATION@ },
    tags: { name: entity },
  })
  for (const [name, from, to] of records) {
    let row = from
    while (row <= to) {
      console.log([cell(name), row, answer.status, at + 1, want === 'original' ? want : ''].join(','))
      row++
    }
  }
  const accepted = within(answer.status, statuses.accepted)
  const rejected = within(answer.status, statuses.rejected)
  if (want === 'accepted') check(answer, { 'a good record is accepted': () => accepted })
  if (want === 'rejected') check(answer, { 'a damaged record is rejected': () => rejected })
  if (want === 'either') check(answer, { 'a record is accepted or rejected': () => accepted || rejected })
  // A damaged record that was accepted is in the application already, and the
  // check before this one has failed for that.
  if (want === 'original' && last !== 'accepted') {
    check(answer, { 'the same record without the damage is accepted': () => accepted })
  }
  last = accepted ? 'accepted' : 'other'
}
`
