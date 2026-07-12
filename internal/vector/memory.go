// Package vector provides an in-memory vector store for RAG labs.
package vector

import (
	"context"
	"fmt"
	"sort"

	"github.com/practice/ai-study-material/internal/gemini"
)

// Document is a chunk with optional metadata.
type Document struct {
	ID       string
	Text     string
	Metadata map[string]string
	Vector   []float32
}

// Store is a simple in-memory vector database.
type Store struct {
	docs []Document
}

// NewStore creates an empty store.
func NewStore() *Store {
	return &Store{}
}

// Upsert adds or replaces documents (vectors must be precomputed or use UpsertWithEmbed).
func (s *Store) Upsert(docs ...Document) {
	for _, d := range docs {
		replaced := false
		for i, existing := range s.docs {
			if existing.ID == d.ID {
				s.docs[i] = d
				replaced = true
				break
			}
		}
		if !replaced {
			s.docs = append(s.docs, d)
		}
	}
}

// UpsertWithEmbed embeds texts and stores documents.
func (s *Store) UpsertWithEmbed(ctx context.Context, client *gemini.Client, docs []Document) error {
	texts := make([]string, len(docs))
	for i, d := range docs {
		texts[i] = d.Text
	}
	vecs, err := client.EmbedBatch(ctx, texts)
	if err != nil {
		return err
	}
	for i := range docs {
		docs[i].Vector = vecs[i]
	}
	s.Upsert(docs...)
	return nil
}

// Result is a search hit.
type Result struct {
	Document Document
	Score    float64
}

// Search returns top-k documents by cosine similarity.
func (s *Store) Search(queryVec []float32, topK int, filter func(Document) bool) []Result {
	var hits []Result
	for _, d := range s.docs {
		if filter != nil && !filter(d) {
			continue
		}
		score := gemini.CosineSimilarity(queryVec, d.Vector)
		hits = append(hits, Result{Document: d, Score: score})
	}
	sort.Slice(hits, func(i, j int) bool { return hits[i].Score > hits[j].Score })
	if topK > 0 && len(hits) > topK {
		hits = hits[:topK]
	}
	return hits
}

// SearchText embeds query and searches.
func (s *Store) SearchText(ctx context.Context, client *gemini.Client, query string, topK int, filter func(Document) bool) ([]Result, error) {
	vec, err := client.Embed(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("embed query: %w", err)
	}
	return s.Search(vec, topK, filter), nil
}

// Len returns document count.
func (s *Store) Len() int { return len(s.docs) }
