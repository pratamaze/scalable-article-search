package main

import (
	"math/rand"
	"strings"
	"time"
)

type languageMode int

const (
	idOnly languageMode = iota
	enOnly
	mixed
)

type articleRow struct {
	AuthorID  int64
	Title     string
	Body      string
	CreatedAt time.Time
}

func generateTitle(r *rand.Rand, mode languageMode) string {
	wordCount := 3 + r.Intn(8)
	words := generateWords(r, mode, wordCount)
	words[0] = capitalize(words[0])

	return strings.Join(words, " ")
}

func generateBody(r *rand.Rand, mode languageMode) string {
	targetLength := 100 + r.Intn(2901)
	var body strings.Builder

	for body.Len() < targetLength {
		sentence := generateSentence(r, mode)
		separator := ""
		if body.Len() > 0 {
			separator = " "
		}
		if body.Len()+len(separator)+len(sentence) > targetLength {
			break
		}
		body.WriteString(separator)
		body.WriteString(sentence)
	}

	for body.Len() < 100 {
		body.WriteString(" ")
		body.WriteString(generateSentence(r, mode))
	}

	return body.String()
}

func generateArticle(r *rand.Rand, picker authorPicker, start, end time.Time) articleRow {
	mode := randomLanguageMode(r)

	createdAt := start
	if end.After(start) {
		createdAt = start.Add(time.Duration(r.Int63n(int64(end.Sub(start)) + 1)))
	}

	return articleRow{
		AuthorID:  picker.pickAuthorID(r),
		Title:     generateTitle(r, mode),
		Body:      generateBody(r, mode),
		CreatedAt: createdAt,
	}
}

func randomLanguageMode(r *rand.Rand) languageMode {
	switch value := r.Intn(10); {
	case value < 4:
		return idOnly
	case value < 8:
		return enOnly
	default:
		return mixed
	}
}

func generateSentence(r *rand.Rand, mode languageMode) string {
	words := generateWords(r, mode, 5+r.Intn(11))
	words[0] = capitalize(words[0])

	return strings.Join(words, " ") + "."
}

func generateWords(r *rand.Rand, mode languageMode, count int) []string {
	words := make([]string, count)
	mixedStartsIndonesian := r.Intn(2) == 0
	for index := range words {
		if mode == mixed {
			if (index%2 == 0) == mixedStartsIndonesian {
				words[index] = indonesianWords[r.Intn(len(indonesianWords))]
			} else {
				words[index] = englishWords[r.Intn(len(englishWords))]
			}
			continue
		}
		words[index] = selectWord(r, mode)
	}

	return words
}

func selectWord(r *rand.Rand, mode languageMode) string {
	switch mode {
	case idOnly:
		return indonesianWords[r.Intn(len(indonesianWords))]
	case enOnly:
		return englishWords[r.Intn(len(englishWords))]
	default:
		return indonesianWords[r.Intn(len(indonesianWords))]
	}
}

func capitalize(word string) string {
	return strings.ToUpper(word[:1]) + word[1:]
}
