package services

import (
	"errors"

	"example.com/student-api/models"
	"example.com/student-api/repositories"
)

type StudentService struct {
	Repo *repositories.StudentRepository
}

func validateStudent(s models.Student) error {
	if s.Id == "" {
		return errors.New("id must not be empty")
	}
	if s.Name == "" {
		return errors.New("name must not be empty")
	}
	if s.GPA < 0 || s.GPA > 4 {
		return errors.New("gpa must be between 0.00 and 4.00")
	}
	return nil
}

func (s *StudentService) GetStudents() ([]models.Student, error) {
	return s.Repo.GetAll()
}

func (s *StudentService) GetStudentByID(id string) (*models.Student, error) {
	student, err := s.Repo.GetByID(id)
	if err != nil {
		return nil, errors.New("student not found")
	}
	return student, nil
}

func (s *StudentService) CreateStudent(student models.Student) error {
	if err := validateStudent(student); err != nil {
		return err
	}
	return s.Repo.Create(student)
}

func (s *StudentService) UpdateStudent(id string, student models.Student) (*models.Student, error) {

	existing, err := s.Repo.GetByID(id)
	if err != nil {
		return nil, errors.New("student not found")
	}

	student.Id = id

	if err := validateStudent(student); err != nil {
		return nil, err
	}

	existing.Name = student.Name
	existing.Major = student.Major
	existing.GPA = student.GPA

	if err := s.Repo.Update(*existing); err != nil {
		return nil, err
	}

	return existing, nil
}

func (s *StudentService) DeleteStudent(id string) error {
	_, err := s.Repo.GetByID(id)
	if err != nil {
		return errors.New("student not found")
	}
	return s.Repo.Delete(id)
}
