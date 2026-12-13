package main

import (
	"fmt"
	"math/rand"
)

type authorPicker struct {
	set AuthorSet
}

func newAuthorPicker(set AuthorSet) (authorPicker, error) {
	if len(set.OtherIDs) == 0 {
		return authorPicker{}, fmt.Errorf("other author IDs are required")
	}

	return authorPicker{set: set}, nil
}

func (p authorPicker) pickAuthorID(r *rand.Rand) int64 {
	if r.Intn(10) < 3 {
		return p.set.SyndicationID
	}

	return p.set.OtherIDs[r.Intn(len(p.set.OtherIDs))]
}
