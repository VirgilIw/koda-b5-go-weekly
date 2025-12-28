package number3

import "errors"

type User struct {
	Id   int
	Name string
}

type UserManager struct {
	Users map[int]*User
}

func NewAddUser() *UserManager {
	return &UserManager{
		Users: make(map[int]*User),
	}
}

func (um *UserManager) AddUser(id int, name string) error {
	_, exists := um.Users[id]
	if exists {
		return errors.New("Id sudah ada")
	}
	//
	um.Users[id] = &User{
		Id:   id,
		Name: name,
	}
	return nil
}

func (um *UserManager) GetUser(id int) (*User, error) {
	user, ok := um.Users[id]
	if !ok {
		return nil, errors.New("user tidak ditemukan")
	}
	return user, nil
}
