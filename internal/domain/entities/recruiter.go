package entities

type Recruiter struct {
	User
	Role Role
}

func (r *Recruiter) IsRecruiter() bool {
	return r.Role == RoleRecruiter
}

func NewRecruiter(user *User) (*Recruiter, error) {
	if err := user.validate(); err != nil {
		return nil, err
	}
	return &Recruiter{
		User: *user,
		Role: RoleRecruiter,
	}, nil
}
