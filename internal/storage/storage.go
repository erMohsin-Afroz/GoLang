package storage

import "github.com/erMohsin-Afroz/GoLang/internal/types"

type Storage interface {
	CreateStudent(name string, age int, email string) (int64, error)
	GetStudentByID(id int64) (types.Student, error)
	GetStudents() ([]types.Student, error)
}
