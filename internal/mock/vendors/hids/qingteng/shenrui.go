package qingteng

import (
	_ "embed"
	"encoding/json"
	"net/http"
)

//go:embed fixtures/v5.json
var shenruiFixtures []byte

func serveShenruiDocumented(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodPost {
		return false
	}
	var fixtures map[string]struct {
		Envelope string `json:"envelope"`
		Row      record `json:"row"`
	}
	if json.Unmarshal(shenruiFixtures, &fixtures) != nil {
		send(w, 500, record{})
		return true
	}
	fixture, ok := fixtures[r.URL.Path]
	if !ok {
		return false
	}
	body, err := bodyObject(r)
	if err != nil {
		send(w, 400, record{})
		return true
	}
	rows := []any{fixture.Row}
	if number(body["page"], 0) > 0 {
		rows = []any{}
	}
	send(w, 200, record{fixture.Envelope: rows})
	return true
}
