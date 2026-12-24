package i18n

// The keys of the controls that ask for the records as requests to an API. The
// screen that writes a recipe and the one that damages a file both carry them
// (requestparts), and the two fields about statuses stand on the screen that
// compares the answers too, so they have a file of their own.
const (
	RequestsFor Key = "requests.for"

	RequestsAddress       Key = "requests.address"
	RequestsAddressOf     Key = "requests.address.of"
	RequestsAddressInside Key = "requests.address.inside"
	RequestsAddressNeed   Key = "requests.address.need"
	RequestsAddressMore   Key = "requests.address.more"

	RequestsMethod         Key = "requests.method"
	RequestsAccept         Key = "requests.accept"
	RequestsReject         Key = "requests.reject"
	RequestsStatusesNote   Key = "requests.statuses.note"
	RequestsStatusesWrong  Key = "requests.statuses.wrong"
	RequestsStatusesEmpty  Key = "requests.statuses.empty"
	RequestsStatusesDo     Key = "requests.statuses.do"
	RequestsStatusesBoth   Key = "requests.statuses.both"
	RequestsStatusesBothDo Key = "requests.statuses.both.do"

	RequestsToken         Key = "requests.token"
	RequestsTokenNote     Key = "requests.token.note"
	RequestsOriginals     Key = "requests.originals"
	RequestsOriginalsNote Key = "requests.originals.note"
	RequestsNoDamage      Key = "requests.no-damage"

	RequestsNotSent   Key = "requests.not-sent"
	RequestsNotSentDo Key = "requests.not-sent.do"
	RequestsSecret    Key = "requests.secret"
	RequestsCopies    Key = "requests.copies"

	RequestsSend          Key = "requests.send"
	RequestsCountOne      Key = "requests.count.one"
	RequestsCountMany     Key = "requests.count.many"
	RequestsSendMade      Key = "requests.send.made"
	RequestsSendOriginals Key = "requests.send.originals"
	RequestsSendToken     Key = "requests.send.token"
	RequestsSendTokenHere Key = "requests.send.token.here"
	RequestsSendRun       Key = "requests.send.run"
	RequestsSendOpen      Key = "requests.send.open"
	RequestsSendCompare   Key = "requests.send.compare"
	RequestsSendChecks    Key = "requests.send.checks"
)

// requestKeys is every key of this file. Keys, beside the keys of the other
// screens, is what the test closes.
var requestKeys = []Key{
	RequestsFor,
	RequestsAddress, RequestsAddressOf, RequestsAddressInside, RequestsAddressNeed, RequestsAddressMore,
	RequestsMethod, RequestsAccept, RequestsReject, RequestsStatusesNote,
	RequestsStatusesWrong, RequestsStatusesEmpty, RequestsStatusesDo, RequestsStatusesBoth, RequestsStatusesBothDo,
	RequestsToken, RequestsTokenNote, RequestsOriginals, RequestsOriginalsNote, RequestsNoDamage,
	RequestsNotSent, RequestsNotSentDo, RequestsSecret, RequestsCopies,
	RequestsSend, RequestsCountOne, RequestsCountMany, RequestsSendMade, RequestsSendOriginals,
	RequestsSendToken, RequestsSendTokenHere, RequestsSendRun, RequestsSendOpen, RequestsSendCompare, RequestsSendChecks,
}
