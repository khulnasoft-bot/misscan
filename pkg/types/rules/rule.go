package rules

import (
	"github.com/khulnasoft-lab/misscan/pkg/scan"
)

type RegisteredRule struct {
	scan.Rule
	Number int
}

func (r *RegisteredRule) GetRule() scan.Rule {
	return r.Rule
}

func (r *RegisteredRule) AddLink(link string) {
	r.Links = append([]string{link}, r.Links...)
}
