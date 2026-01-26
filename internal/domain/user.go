package domain

import "golang.org/x/crypto/bcrypt"

type userKey string

const UserCtx userKey = "user"

type User struct {
	ID        int64    `json:"id"`
	Username  string   `json:"username"`
	Email     string   `json:"email"`
	Password  Password `json:"-"` // do not return in json response
	CreatedAt string   `json:"created_at"`
	IsActive  bool     `json:"is_active"`
	RoleId    int64    `json:"roleId"`
	Role      Role     `json:"role"`
}

type Password struct {
	Text *string
	Hash []byte
}

func (p *Password) Set(passwordText string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(passwordText), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	p.Text = &passwordText
	p.Hash = hash
	return nil
}

func (p *Password) Compare(passwordText string) error {
	return bcrypt.CompareHashAndPassword(p.Hash, []byte(passwordText))
}
