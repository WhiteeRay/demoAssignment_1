package main

import (
	"fmt"

	"github.com/WhiteeRay/demoAssignment_1/CourseRegistry"
)

func main() {
	registry := CourseRegistry.NewRegistry()

	for {
		fmt.Println("\n1. Add Student")
		fmt.Println("2. Enroll Course")
		fmt.Println("3. Remove Course")
		fmt.Println("4. List Students")
		fmt.Println("5. Course Statistics")
		fmt.Println("6. Exit")

		var choice int
		fmt.Print("Choose option: ")
		fmt.Scanln(&choice)

		switch choice {

		case 1:
			var id uint64
			var name string
			fmt.Print("Enter ID: ")
			fmt.Scanln(&id)
			fmt.Print("Enter Name: ")
			fmt.Scanln(&name)

			err := registry.AddStudent(CourseRegistry.Student{
				ID:   id,
				Name: name,
			})
			if err != nil {
				fmt.Println("Error:", err)
			}

		case 2:
			var id uint64
			var course string
			fmt.Print("Student ID: ")
			fmt.Scanln(&id)
			fmt.Print("Course name: ")
			fmt.Scanln(&course)

			if err := registry.EnrollCourse(id, course); err != nil {
				fmt.Println("Error:", err)
			}

		case 3:
			var id uint64
			var course string
			fmt.Print("Student ID: ")
			fmt.Scanln(&id)
			fmt.Print("Course name: ")
			fmt.Scanln(&course)

			if err := registry.RemoveCourse(id, course); err != nil {
				fmt.Println("Error:", err)
			}

		case 4:
			for _, s := range registry.ListStudents() {
				fmt.Printf(
					"ID: %d | Name: %s | Courses: %v\n",
					s.ID, s.Name, s.Courses,
				)
			}

		case 5:
			stats := registry.CoursesCount()
			for course, count := range stats {
				fmt.Printf("%s: %d students\n", course, count)
			}

		case 6:
			fmt.Println("Goodbye 👋")
			return

		default:
			fmt.Println("Invalid option")
		}
	}
}
