package query

import (
	"github.com/google/uuid"
	"github.com/ratul0407/dilectus-go/internal/application/common"
)

type GetCandidateByIdQuery struct {
	Id uuid.UUID
}

type GetCandidateByIdQueryResult struct {
	Result *common.CandidateResult
}
