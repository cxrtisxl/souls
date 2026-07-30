package entities

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/cxrtisxl/gonstruct/auth/authenticator"
	"github.com/cxrtisxl/gonstruct/httptools"

	"github.com/cxrtisxl/souls/core/services"
	"github.com/cxrtisxl/souls/core/tools"
)

type User struct {
	ID      string    `json:"id"`
	Email   string    `json:"email"`
	Created time.Time `json:"created"`
}

func UserFromOAuth(user *authenticator.User) (string, *httptools.StatusError) {
	if user.Email == "" {
		ub, _ := json.Marshal(user)
		return "", &httptools.StatusError{
			Code: http.StatusUnauthorized,
			Msg:  "email was not provided",
			Err:  errors.New("email was not provided for user: " + string(ub)),
		}
	}
	u, err := TryNewUser(user.Email)
	if err != nil {
		// Errors during auth related to PG or to user ban
		ub, _ := json.Marshal(user)
		return "", &httptools.StatusError{
			Code: http.StatusUnauthorized,
			Msg:  "unauthorized",
			Err:  errors.New(err.Error() + " | User data: " + string(ub)),
		}
	}
	return u.ID, nil
}

func UserById(id string) (User, error) {
	u := User{
		ID: id,
	}
	row := services.DB.QueryRow(
		context.Background(),
		`select email, created from users where id = $1`,
		u.ID,
	)
	err := row.Scan(&u.Email, &u.Created)
	return u, err
}

func TryNewUser(email string) (User, error) {
	u := User{
		ID:    tools.GenID(),
		Email: email,
	}
	row := services.DB.QueryRow(
		context.Background(),
		`insert into users (id, email) values ($1, $2)
		on conflict (email) do update set email = excluded.email
		returning id, created;`,
		u.ID, email,
	)
	err := row.Scan(&u.ID, &u.Created)
	return u, err
}
