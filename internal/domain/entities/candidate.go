package entities

type Candidate struct {
	User
	Role Role
}

func (c *Candidate) IsCandidate() bool {
	return c.Role == RoleCandidate
}

func NewCandidate(user *User) (*Candidate, error) {
	if err := user.validate(); err != nil {
		return nil, err
	}
	return &Candidate{
		User: *user,
		Role: RoleCandidate,
	}, nil
}
