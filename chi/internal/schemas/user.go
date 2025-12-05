package schemas

type UserCreate struct {
	Email    string `json:"email" validate:"required,email"`
	FullName string `json:"full_name,omitempty"`
}

type UserRead struct {
	ID       uint   `json:"id"`
	Email    string `json:"email"`
	FullName string `json:"full_name,omitempty"`
}
