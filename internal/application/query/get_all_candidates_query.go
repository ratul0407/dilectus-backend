package query

import "github.com/ratul0407/dilectus-go/internal/application/common"

type GetAllCandidatesQuery struct {
	Limit  int32
	Offset int32
}

type GetAllCandidatesQueryResult struct {
	Result []*common.CandidateResult
}
