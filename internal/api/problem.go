package api

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
)

type Problem struct {
	Status int    `json:"status"`
	Code   string `json:"code"`
	Title  string `json:"title"`
	Detail string `json:"detail"`

	Problems []ToolProblem `json:"problems"`
}

func Joined(all []ToolProblem) string {
	out := make([]string, len(all))
	for i, one := range all {
		out[i] = one.At + ": " + one.Message
	}
	return strings.Join(out, "; ")
}

func (p *Problem) Error() string {
	return fmt.Sprintf("AuthZero answered %d %s: %s", p.Status, p.Code, cmp.Or(p.Detail, Joined(p.Problems), p.Title))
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
