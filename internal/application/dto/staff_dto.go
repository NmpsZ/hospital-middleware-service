package dto

type CreateStaffRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Hospital string `json:"hospital"`
}

type LoginStaffRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Hospital string `json:"hospital"`
}

type StaffResponse struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	Hospital string `json:"hospital"`
}
