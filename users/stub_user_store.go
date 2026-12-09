package users

// StubUserStore keeps users in memory for local development and tests.
type StubUserStore struct {
	users map[string]User
}

func NewStubUserStore(users ...User) *StubUserStore {
	store := &StubUserStore{users: make(map[string]User, len(users))}
	for _, user := range users {
		store.users[user.ID] = user
	}
	return store
}

func (s *StubUserStore) GetUser(id string) (User, error) {
	user, ok := s.users[id]
	if !ok {
		return User{}, ErrorNotFound
	}
	return user, nil
}

var _ UserStore = (*StubUserStore)(nil)
