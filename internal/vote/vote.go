package vote

import (
	"encoding/json"
	"log"
	"strings"
	"time"

	"codeberg.org/snonux/gorum/internal/config"
)

const Expiry = 20 * time.Second

type Vote struct {
	FromID    string
	IDs       []string
	ExpiresAt time.Time `json:"-"`
}

func New(conf config.Config, message string) Vote {
	var (
		fromID string
		ids    []string
	)

	for _, id := range strings.Split(strings.TrimSpace(message), " ") {
		if !conf.IsNode(id) {
			log.Println("vote: is not a node, excluding from the vote", id)
			continue
		}
		if fromID == "" {
			fromID = id
			continue
		}
		ids = append(ids, id)
	}

	return Vote{
		FromID: fromID,
		IDs:    ids,
	}
}

func NewFromJSON(bytes []byte) (v Vote, err error) {
	if err = json.Unmarshal(bytes, &v); err != nil {
		return
	}
	v.ExpiresAt = time.Now().Add(Expiry)
	return
}

func (v Vote) ToJSON() ([]byte, error) {
	return json.Marshal(v)
}

func (v Vote) Expired() bool {
	now := time.Now()
	return now.After(v.ExpiresAt) || now.Equal(v.ExpiresAt)
}

func (v Vote) equals(v2 Vote) bool {
	if v.FromID != v2.FromID {
		return false
	}

	if len(v.IDs) != len(v2.IDs) {
		return false
	}

	for i, id := range v.IDs {
		if id != v2.IDs[i] {
			return false
		}
	}

	// Not comparing ExpiresAt

	return true
}
