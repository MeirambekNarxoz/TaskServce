package dto

type UserDTO struct {
	ID    uint   `json:"id"`
	Email string `json:"email"`
}

type FileDTO struct {
	ID       uint   `json:"id"`
	FileName string `json:"fileName"`
	FileURL  string `json:"fileUrl"`
	FileType string `json:"fileType"`
}

type CreateTaskDTO struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	LocalDate   string   `json:"localDate"`
	Status      int      `json:"status"`
	UserID      uint     `json:"userId"`
	Files       []string `json:"files"`
}

type TaskDTO struct {
	ID          uint      `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	LocalDate   string    `json:"localDate"`
	Status      int       `json:"status"`
	UserID      uint      `json:"userId"`
	User        *UserDTO  `json:"user,omitempty"`
	Files       []FileDTO `json:"files"`
}
