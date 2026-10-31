package main

import (
	"fmt"
	"log"

	"backend/internal/config"
	"backend/internal/database"
	"backend/internal/model"
)

func main() {
	cfg := config.Load()
	db := database.Connect(cfg)

	var users []model.User
	if err := db.Order("id").Find(&users).Error; err != nil {
		log.Fatal(err)
	}
	fmt.Println("=== User ===")
	for _, u := range users {
		fmt.Printf("id=%d email=%s role=%s active=%v must_change=%v created=%s updated=%s\n",
			u.ID, u.Email, u.Role, u.IsActive, u.MustChangePassword, u.CreatedAt, u.UpdatedAt)
	}

	var admins []model.Admin
	if err := db.Order("id").Find(&admins).Error; err != nil {
		log.Fatal(err)
	}
	fmt.Println("=== Admin ===")
	for _, a := range admins {
		fmt.Printf("id=%d user_id=%d name=%s created=%s\n", a.ID, a.UserID, a.Name, a.CreatedAt)
	}

	var teachers []model.Teacher
	if err := db.Order("id").Find(&teachers).Error; err != nil {
		log.Fatal(err)
	}
	fmt.Println("=== Teacher ===")
	for _, t := range teachers {
		fmt.Printf("id=%d user_id=%d name=%s created=%s\n", t.ID, t.UserID, t.Name, t.CreatedAt)
	}

	var students []model.Student
	if err := db.Order("id").Find(&students).Error; err != nil {
		log.Fatal(err)
	}
	fmt.Println("=== Student ===")
	for _, s := range students {
		fmt.Printf("id=%d user_id=%d name=%s created=%s\n", s.ID, s.UserID, s.Name, s.CreatedAt)
	}

	var classes []model.Class
	if err := db.Order("id").Find(&classes).Error; err != nil {
		log.Fatal(err)
	}
	fmt.Println("=== Class ===")
	for _, c := range classes {
		fmt.Printf("id=%d name=%s created=%s updated=%s\n", c.ID, c.Name, c.CreatedAt, c.UpdatedAt)
	}

	var subjects []model.Subject
	if err := db.Order("id").Find(&subjects).Error; err != nil {
		log.Fatal(err)
	}
	fmt.Println("=== Subject ===")
	for _, s := range subjects {
		fmt.Printf("id=%d name=%s created=%s updated=%s\n", s.ID, s.Name, s.CreatedAt, s.UpdatedAt)
	}

	var classStudents []model.ClassStudent
	if err := db.Order("id").Find(&classStudents).Error; err != nil {
		log.Fatal(err)
	}
	fmt.Println("=== ClassStudent ===")
	for _, cs := range classStudents {
		fmt.Printf("id=%d class_id=%d student_id=%d created=%s\n", cs.ID, cs.ClassID, cs.StudentID, cs.CreatedAt)
	}

	var teacherSubjects []model.TeacherSubject
	if err := db.Order("id").Find(&teacherSubjects).Error; err != nil {
		log.Fatal(err)
	}
	fmt.Println("=== TeacherSubject ===")
	for _, ts := range teacherSubjects {
		fmt.Printf("id=%d teacher_id=%d subject_id=%d created=%s\n", ts.ID, ts.TeacherID, ts.SubjectID, ts.CreatedAt)
	}

	var classSubjects []model.ClassSubject
	if err := db.Order("id").Find(&classSubjects).Error; err != nil {
		log.Fatal(err)
	}
	fmt.Println("=== ClassSubject ===")
	for _, cs := range classSubjects {
		fmt.Printf("id=%d class_id=%d subject_id=%d teacher_id=%d created=%s\n", cs.ID, cs.ClassID, cs.SubjectID, cs.TeacherID, cs.CreatedAt)
	}

	tables := []string{"Assignment", "Question", "Submission", "Answer", "SimilarityResult", "AnalysisSummary", "AIReferenceAnswer", "ActivityEvent", "AuditLog"}
	for _, table := range tables {
		var count int64
		if err := db.Table(table).Count(&count).Error; err != nil {
			fmt.Printf("=== %s count error: %v\n", table, err)
			continue
		}
		fmt.Printf("=== %s count=%d\n", table, count)
	}
}
