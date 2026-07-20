package entities

type Account struct {
	User
}

func AccountById(id string) Account {
	a := Account{
		User: User{
			ID: id,
		},
	}
	return a
}
