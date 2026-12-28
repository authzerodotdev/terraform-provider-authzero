package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
)

type Problem struct {
	Status int    `json:"status"`
	Code   string `json:"code"`
	Title  string `json:"title"`
	Detail string `json:"detail"`
}

func (p *Problem) Error() string {
	text := p.Detail
	if text == "" {
		text = p.Title
	}
	return fmt.Sprintf("AuthZero answered %d %s: %s", p.Status, p.Code, text)
}

func problem(status int, body []byte) *Problem {
	p := &Problem{}
	if json.Unmarshal(body, p) != nil || p.Code == "" {
		p = &Problem{Code: "unknown", Title: http.StatusText(status)}
	}
	p.Status = status
	return p
}

func HasCode(err error, codes ...string) bool {
	var p *Problem
	return errors.As(err, &p) && slices.Contains(codes, p.Code)
}
