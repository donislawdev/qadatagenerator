package mutators

import (
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/mutator"
)

// The catalog entries about names, and what each one draws from.
const (
	nameApostropheID  catalog.ID = "REV.name.apostrophe"
	nameDiacriticsID  catalog.ID = "REV.name.diacritics"
	nameNullSurnameID catalog.ID = "REV.name.null_surname"
	nameCJKID         catalog.ID = "REV.name.cjk"
)

// realName puts a real name a person carries in place of a name of the same
// part: a given name for a given name, a surname for a surname, a whole name for
// a whole name.
//
// The entries about names differ in which names they draw and in nothing else,
// so an entry is a value of this type rather than a type of its own. A fifth is
// a value below and its lists in names_corpus.go.
type realName struct {
	id    catalog.ID
	names nameLists
	// purpose keeps the draws of two entries on one value apart.
	purpose string
}

// ID is the catalog identifier.
func (r realName) ID() catalog.ID { return r.id }

// Damage puts one of the names in place of the value.
func (r realName) Damage(target mutator.Target) mutator.Outcome {
	return replacedByName(target, r.names.For(target.Field.NamePart), r.purpose)
}

// nameApostrophe puts a real surname with an apostrophe in place of a surname,
// and a whole name with one in place of a whole name.
//
// # What the application is expected to do
//
// Take the surname and keep it as it was sent. The defect is a defence against
// injection that refuses the apostrophe, or one that escapes it on the way in
// and stores O\'Brien. The catalog marks the expectation hard, because the name
// is real and nothing about it is unusual to the people who carry it.
//
// # Why only a column of surnames
//
// The entry is about a surname, and the engine lets it land only where a
// column is known to hold surnames, alone or in a whole name, from a
// generator in a recipe or from a header in somebody else's file. Why a real
// name rather than an apostrophe put into the value is written beside the
// names.
var nameApostrophe = realName{
	id:      nameApostropheID,
	names:   nameLists{surnames: apostropheSurnames, whole: apostropheFullNames},
	purpose: ":name-apostrophe",
}

// nameDiacritics puts a real name with a letter that carries a mark in place of
// a name of the same part: a given name for a given name, a surname for a
// surname, a whole name for a whole name.
//
// # What the application is expected to do
//
// Take the name and keep it as it was sent. The defect is a validator that
// allows only the letters of the English alphabet, or a database or a file
// written in a character set that has no Ł, which gives back Lukasz or a
// question mark. The catalog marks the expectation hard.
//
// # Why the same part of a name
//
// A surname in a column of given names is a value the column was not meant to
// hold, and a test reading the report would have to ask itself whether the
// application was right to refuse it for that. Keeping the part keeps the one
// question this entry asks.
var nameDiacritics = realName{
	id:      nameDiacriticsID,
	names:   nameLists{diacriticGivenNames, diacriticSurnames, diacriticFullNames},
	purpose: ":name-diacritics",
}

// nameNullSurname puts the surname Null in place of a surname, and a whole name
// ending in Null in place of a whole name.
//
// # What the application is expected to do
//
// Take Null as a surname, keep it, and show it back as Null. The defect is a
// layer that reads the text Null as the absence of a value: the record is lost,
// the form says the field is required, or the surname comes back empty. The
// catalog marks the expectation hard, because people are called Null.
//
// # Why written Null and nothing else
//
// The entry names that surname. NULL in capitals is the same trap for the same
// layers, and it is left to the catalog to add as an entry of its own rather
// than drawn here under a name that does not say so.
var nameNullSurname = realName{
	id:      nameNullSurnameID,
	names:   nameLists{surnames: nullSurname, whole: nullFullNames},
	purpose: ":name-null-surname",
}

// nameCJK puts a real name written in Chinese, Japanese or Korean characters in
// place of a name of the same part.
//
// # What the application is expected to do
//
// Take the name and keep it as it was sent. Two defects meet here. A minimum
// length of three refuses a name that is complete in two characters, and a
// column in a character set of one byte a letter, or one whose limit counts
// bytes, refuses or cuts it, because each of these characters takes three bytes
// in UTF-8. The catalog marks the expectation hard.
//
// # Why the same part of a name
//
// For the reason written beside the entry about diacritics: a given name stays
// a given name, so the report asks one question.
var nameCJK = realName{
	id:      nameCJKID,
	names:   nameLists{cjkGivenNames, cjkSurnames, cjkFullNames},
	purpose: ":name-cjk",
}
