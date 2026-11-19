package models

import "time"

type Master struct {
	ID   int
	Name string
}

type Car struct {
	ID        int
	Num       string
	Color     string
	Mark      string
	IsForeign bool
}

type Service struct {
	ID          int
	Name        string
	CostOur     int
	CostForeign int
}

type Work struct {
	ID        int
	DateWork  time.Time
	MasterID  int
	CarID     int
	ServiceID int
}

type WorkView struct {
	Work
	MasterName  string
	CarNum      string
	CarMark     string
	IsForeign   bool
	ServiceName string
	Price       int
}

const (
	RoleAdmin    = "admin"
	RoleOperator = "operator"
)

type User struct {
	ID       int
	Login    string
	Role     string
	FullName string
}

func (u *User) IsAdmin() bool { return u != nil && u.Role == RoleAdmin }
