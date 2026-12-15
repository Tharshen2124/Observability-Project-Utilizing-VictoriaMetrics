package users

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

func (s *StubUserStore) CreateUser(user User) error {
	if _, exists := s.users[user.ID]; exists {
		return ErrIDTaken
	}
	for _, existing := range s.users {
		if existing.Email == user.Email {
			return ErrEmailTaken
		}
	}
	s.users[user.ID] = user
	return nil
}

func (s *StubUserStore) UpdateUser(user User) error {
	s.users[user.ID] = user
	return nil
}

func (s *StubUserStore) DeleteUser(id string) error {
	if _, ok := s.users[id]; !ok {
		return ErrorNotFound
	}
	delete(s.users, id)
	return nil
}

var _ UserStore = (*StubUserStore)(nil)
