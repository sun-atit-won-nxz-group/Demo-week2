package repository

type UserRepository interface {
	GetUser(id int) string
}

type userRepository struct{}

func NewUserRepository() *userRepository {
	return &userRepository{}
}

func (r *userRepository) GetUser(id int) string {
	return "John"
}
