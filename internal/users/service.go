package internal

type UserService struct {
	repo UserRepository
}

func NewUserService(repo UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) CreateUser(name, email string) error {
	user := User{Name: name, Email: email}
	return s.repo.CreateUser(user)
}
func (s *UserService) UpdateUser(id int, name, email string) error {
	user := User{Name: name, Email: email}
	return s.repo.UpdateUser(id, user)
}
func (s *UserService) DeleteUser(id int) error {
	return s.repo.DeleteUser(id)
}
func (s *UserService) GetUser(id int) (*User, error) {
	return s.repo.GetUser(id)
}
func (s *UserService) GetAllUsers(page, pageSize int) ([]*User, error) {
	return s.repo.GetAllUsers(page, pageSize)
}
