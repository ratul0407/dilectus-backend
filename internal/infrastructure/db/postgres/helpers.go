package postgres

import (
	"github.com/ratul0407/dilectus-go/internal/domain/entities"
	db "github.com/ratul0407/dilectus-go/internal/infrastructure/db/sqlc"
)

func toDbUserRole(role entities.Role) db.UserRole {
	switch role {
	case entities.RoleCandidate:
		return db.UserRoleCandidate
	default:
		panic("unsupported role")
	}
}

func toDomainUserRole(role db.UserRole) entities.Role{
	switch role {
		case db.UserRoleCandidate:
			return entities.RoleCandidate
		default:
			panic("unsupported role")
	}
}
