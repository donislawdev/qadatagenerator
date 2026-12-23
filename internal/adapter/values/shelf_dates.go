package values

// The kinds that are a date, a time of day, or the two together. A date of
// birth stands with the people instead, because the numbers of a person are
// drawn to agree with it, and an expiry date with the cards.
const (
	Date     = "date"
	Time     = "time"
	DateTime = "datetime"
)

// dates are the kinds on the shelf TopicDates (date.go).
//
// A date is by its locale because a format can write the name of a month, and
// a time is not, because no format of it writes a word that differs.
var dates = map[string]generator{
	Date: {produce: onlyDates.draw, byLocale: true, fieldType: TypeDate,
		settings: []setting{dateFormat, firstDate, lastDate, whichDates},
		together: onlyDates.joined(SettingDateFormat, SettingFirstDate, SettingLastDate)},
	Time: {produce: onlyTimes.draw, fieldType: TypeTime,
		settings: []setting{timeFormat, firstTime, lastTime},
		together: onlyTimes.joined(SettingFirstTime, SettingLastTime)},
	DateTime: {produce: datesAndTime.draw, byLocale: true, fieldType: TypeDateTime,
		settings: []setting{dateTimeFormat, firstDate, lastDate, whichDates, firstTime, lastTime, utcOffset},
		together: datesAndTime.joined(SettingDateTimeFormat, SettingFirstDate, SettingLastDate,
			SettingFirstTime, SettingLastTime, SettingUTCOffset)},
}
