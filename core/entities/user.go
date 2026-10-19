package entities

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/cxrtisxl/gonstruct/auth/authenticator"
	"github.com/cxrtisxl/gonstruct/httptools"
	"github.com/jackc/pgx/v5"

	"github.com/cxrtisxl/souls/core/services"
	"github.com/cxrtisxl/souls/core/tools"
)

type User struct {
	ID        string    `json:"id"`
	Email     *string   `json:"email"`
	Handle    string    `json:"handle"`
	CreatedAt time.Time `json:"created_at"`
}

type UserProfile struct {
	ID        string     `json:"id"`
	Handle    string     `json:"handle"`
	CreatedAt *time.Time `json:"created_at,omitempty"`
}

func UserProfileBy(id string, handle string) (UserProfile, error) {
	u, err := UserBy(id, handle)
	if err != nil {
		return UserProfile{}, err
	}
	return UserProfile{
		ID:        u.ID,
		Handle:    u.Handle,
		CreatedAt: &u.CreatedAt,
	}, nil
}

func UserBy(id string, handle string) (User, error) {
	var row pgx.Row

	if id != "" {
		row = services.DB.QueryRow(
			context.Background(),
			`select id, email, handle, created_at from users where id = $1`,
			id,
		)
	} else {
		if handle == "" {
			return User{}, errors.New("now user identification data provided")
		}
		row = services.DB.QueryRow(
			context.Background(),
			`select id, email, handle, created_at from users where handle = $1`,
			handle,
		)
	}

	u := User{}
	err := row.Scan(&u.ID, &u.Email, &u.Handle, &u.CreatedAt)
	return u, err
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

func TryNewUser(email string) (User, error) {
	u := User{
		ID:    tools.GenID(),
		Email: &email,
	}
	row := services.DB.QueryRow(
		context.Background(),
		`insert into users (id, email) values ($1, $2)
		on conflict (email) do update set email = excluded.email
		returning id, created;`,
		u.ID, email,
	)
	err := row.Scan(&u.ID, &u.CreatedAt)
	return u, err
}
