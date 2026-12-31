package content

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	db "new-portfolio/internal/db/sqlc"
	"new-portfolio/internal/models"
)

var errNotFound = errors.New("entry not found")

type Store struct {
	bySection map[string][]*models.Entry
	queries   *db.Queries // or whatever your queries type is

	books []models.BookReview
}

func NewStore(queries *db.Queries) *Store {
	uds := newBookReview("Understanding Distributed Systems", "understanding-distributed-systems", "Roberto Vitillo", "2026-12-26", 4)
	uds.CoverImage = "/static/img/understanding-distributed-systems-cover.png"
	uds.CoverCaption = "Understanding Distributed Systems (2nd Edition), Roberto Vitillo, March 2022"

	aposd := newBookReview("A Philosophy of Software Design", "a-philosophy-of-software-design", "John Ousterhout", "2026-03-01", 5)
	aposd.CoverImage = "/static/img/aposd.jpg"
	aposd.CoverCaption = "A Philosophy of Software Design (2nd Edition), John Ousterhout, July 2021"
	books := []models.BookReview{
		uds,
		aposd,
	}
	sortBooks(books)

	seed := map[string][]*models.Entry{
		"writing": {
			// newEntry("writing", "2-types-of-work", "Software work is split into 2 parts", "cant be bothered to write a summary for seo", time.Date(2026, time.March, 28, 0, 0, 0, 0, time.UTC), []string{"intro", "site"}),
		},

		"projects": {
			// newEntryWithQueries("projects", "portfolio-v1", "Portfolio v1", "Project entry placeholder.", now.AddDate(0, -1, 0), []string{"project", "web"}),
		},
		"micro": {
			// newEntry("micro", "m-002", "I don't like it when people use the phrase 'I don't get how someone can do x'", "just say you dont like it", time.Date(2026, time.March, 30, 0, 0, 0, 0, time.UTC), []string{"micro"}),

			newEntry("micro", "m-003", "RLHF makes AI annoying", "dude when I ask how to manage my busy schedule there's no reason you should tie that to how that 'will make me a great AI engineer' sob emoji", time.Date(2026, time.March, 31, 0, 0, 0, 0, time.UTC), []string{"micro"}),
			newEntry("micro", "m-004", "i like using the word orthogonal", "things in software shouldn't know about eachothers internals (hot take i know!!1)", time.Date(2026, time.April, 13, 0, 0, 0, 0, time.UTC), []string{"micro"}),
			// newEntry("micro", "m-006", "Shipping fast and thinking slow", "Everything being measured via velocity and output has ruined our learning (kinda).", time.Date(2026, time.April, 26, 0, 0, 0, 0, time.UTC), []string{"micro"}),
			newEntry("micro", "m-007", "I love closing PR's with the phrase 'LGTM'", "", time.Date(2026, time.December, 27, 0, 0, 0, 0, time.UTC), []string{"micro"}),
		},
		"books": {},
	}

	//  pass queries to newEntry

	for i := range books {
		entry := books[i].Entry
		seed["books"] = append(seed["books"], &entry)
	}

	for section := range seed {
		sortEntries(seed[section])
	}

	return &Store{bySection: seed, books: books, queries: queries}
}

func (s *Store) GetEntry(section, slug string) *models.Entry {
	entry, err := s.Find(section, slug)
	if err != nil {
		return nil
	}

	entry.Comments = s.commentsForEntry(section, slug)
	return entry
}

func (s *Store) commentsForEntry(section, slug string) []db.GetCommentsBySlugRow {
	if s.queries == nil {
		return nil
	}

	ctx := context.Background()
	pathSlug := fmt.Sprintf("/%s/%s", section, slug)

	rows, err := s.queries.GetCommentsBySlug(ctx, pathSlug)
	if err == nil && len(rows) > 0 {
		return rows
	}
	for i := range rows {
		fmt.Print(rows[i].ID)
		fmt.Print(rows[i].Name)
		fmt.Print(rows[i].Content)
		fmt.Print(rows[i].Slug)
		fmt.Print(rows[i].CreatedAt)
		fmt.Print(rows[i].ParentID)
	}

	fallbackRows, fallbackErr := s.queries.GetCommentsBySlug(ctx, slug)
	if fallbackErr == nil {
		return fallbackRows
	}

	return nil
}

func (s *Store) AddComment(section, slug, name, content string, parentID *int64) error {
	if s.queries == nil {
		return errors.New("comments datastore unavailable")
	}

	name = strings.TrimSpace(name)
	if name == "" {
		name = "Anonymous"
	}
	content = strings.TrimSpace(content)
	if content == "" {
		return errors.New("comment content is required")
	}

	targetSlug := fmt.Sprintf("/%s/%s", section, slug)
	params := db.CreateCommentParams{
		Name:    name,
		Content: content,
		Slug:    targetSlug,
	}
	if parentID != nil {
		params.ParentID = sql.NullInt64{Int64: *parentID, Valid: true}
	}

	return s.queries.CreateComment(context.Background(), params)
}

func (s *Store) CommentExists(section, slug string, id int64) bool {
	if s.queries == nil {
		return false
	}

	comments := s.commentsForEntry(section, slug)
	for _, c := range comments {
		if c.ID == id {
			return true
		}
	}

	return false
}

func (s *Store) RecordView(path string) (models.PageStats, error) {
	if s.queries == nil {
		return models.PageStats{}, errors.New("stats datastore unavailable")
	}

	row, err := s.queries.RecordPageView(context.Background(), path)
	if err != nil {
		return models.PageStats{}, err
	}

	return models.PageStats{
		Views:    row.Views,
		Likes:    row.Likes,
		Dislikes: row.Dislikes,
	}, nil
}

func (s *Store) UpdateReaction(path, prev, kind string) (int64, int64, error) {
	if s.queries == nil {
		return 0, 0, errors.New("stats datastore unavailable")
	}

	var likeDelta, dislikeDelta int64
	switch prev {
	case "like":
		likeDelta--
	case "dislike":
		dislikeDelta--
	}
	switch kind {
	case "like":
		likeDelta++
	case "dislike":
		dislikeDelta++
	}

	row, err := s.queries.UpdatePageReaction(context.Background(), db.UpdatePageReactionParams{
		Path:         path,
		LikeDelta:    likeDelta,
		DislikeDelta: dislikeDelta,
	})
	if err != nil {
		return 0, 0, err
	}

	return row.Likes, row.Dislikes, nil
}

func (s *Store) Sections() []models.SectionLink {
	return []models.SectionLink{
		{Label: "Writing", Href: "/writing"},
		{Label: "Books", Href: "/books"},
		// {Label: "Projects", Href: "/projects"},
		{Label: "Micro", Href: "/micro"},
		{Label: "About", Href: "/about"},
	}
}
