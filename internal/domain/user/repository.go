package user

type Repository interface {
	Create(u *User) error
	Update(u *User) error
	Delete(id int64) error
	GetByID(id int64) (*User, error)
	List() ([]User, error)
}
