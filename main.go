package main

import (
	_ "fmt"
	"strconv"

	_ "strconv"

	"github.com/gofiber/fiber/v2"
)

func main() {

	// Create a new Fiber instance
	app := fiber.New()

	// route แบบพื้นฐาน
	// Define a route for the root path
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Hello, World!")
	})
	app.Get("/about", func(c *fiber.Ctx) error {
		return c.SendString("About Page2")
	})
	app.Get("/contact", func(c *fiber.Ctx) error {
		return c.SendString("Contact Page8888")
	})
	// route แบบมีพารามิเตอร์
	app.Get("/user/:id", func(c *fiber.Ctx) error {
		// Get the user ID from the URL parameter
		id := c.Params("id")
		// Return a greeting message with the user ID
		return c.SendString("Hello, user with ID: " + id + "!")
	})

	//route แบบหลายพารามิเตอร์
	app.Get("/post/:category/:id?", func(c *fiber.Ctx) error {
		// Get the category and ID from the URL parameters
		category := c.Params("category")
		id := c.Params("id")
		// Return a message with the category and ID
		return c.SendString("Post in category: " + category + " with ID: " + id)
	})

	// route แบบ query parameters
	app.Get("/search", func(c *fiber.Ctx) error {
		// Get the query parameter "q"
		query := c.Query("q")
		// Return a message with the search query
		return c.SendString("Search results for: " + query)
	})

	// route แบบ query parameters หลายตัว
	// exmaple:	http://localhost:3000/search/multiple?q=golang&page=2
	app.Get("/search/multiple", func(c *fiber.Ctx) error {
		// Get the query parameters "type" and "sort"
		query := c.Query("q")
		page := c.Query("page")
		// Return a message with the filter type and sort order
		return c.SendString("Search results for: " + query + ", Page: " + page)
	})

	// route แบบ wildcard
	app.Get("/wildcard/*", func(c *fiber.Ctx) error {
		// Get the wildcard parameter (the part after /wildcard/)
		wildcardPath := c.Params("*")
		// Return a message with the file path
		return c.SendString("Wildcard path: " + wildcardPath)

	})

	// กำหนด route แบบ บังคับให้เป็นตัวเลขเท่านั้น
	// app.Get("/customer/:num<int>", func(c *fiber.Ctx) error {
	// app.Get("/customer/:num<min(5)>", func(c *fiber.Ctx) error {
	app.Get("/customer/:num<min(100);maxLen(5)>", func(c *fiber.Ctx) error {
		// Get the number parameter from the URL
		num := c.Params("num")
		// Return a message with the number
		return c.SendString("You entered the number: " + num)
	})
	// route แบบใช้ regular expression
	// example: http://localhost:3000/regex/JohnDoe
	// app.Get("/regex/:name<^[a-zA-Z]+$>", func(c *fiber.Ctx) error {
	app.Get(`/product/:id<regex(\d{5})>`, func(c *fiber.Ctx) error { //ต้องเป็นตัวเลข 5 หลักเท่านั้น
		// Get the name parameter from the URL
		id := c.Params("id")
		// Return a message with the name
		return c.SendString("Hello, " + id)
	})

	// route แบบใช้ regular expression หลายตัว
	// example: http://localhost:3000/item/2023-08-15
	app.Get(`/item/:id<regex(\d{4}-\d{2}-\d{2})>`, func(c *fiber.Ctx) error {
		// Get the name and id parameters from the URL

		id := c.Params("id")
		// Return a message with the name and id
		return c.SendString("Hello,  with ID: " + id)
	})

	// route แบบ HTTP method ต่างๆ
	// GET POST PUT DELETE จาก Request Method

	// กำหนด struct Person สำหรับการรับข้อมูลจาก json body

	type Person struct {
		ID    int    `json:"id"`
		Name  string `json:"name"`
		Email string `json:"email"`
	}

	// ตัวแปร slice สำหรับเก็บข้อมูลคน
	var people []Person = []Person{
		{ID: 1, Name: "John Doe1", Email: "john.doe@example.com"},
	}

	// Get all people
	app.Get("/person", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "List of people",
			"data":    people,
			"count":   len(people),
		})
	})
	// Create a new person
	// ตัวอย่างการส่งข้อมูลแบบ JSON body ผ่าน POST method
	// ส่งข้อมูล  JSON body แบบนี้ ของ request body
	// {
	// 	"id": 2,
	// 	"name": "Jane Doe",
	// 	"email": "jane.doe@example.com"
	// }
	app.Post("/person", func(c *fiber.Ctx) error {
		// Create a new Person instance
		person := new(Person)

		// Check if the request body is empty or null
		body := string(c.Body())
		if body == "" || body == "null" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": "Request body cannot be null or empty",
				"error":   "JSON body is required",
			})
		}

		// Parse the JSON body into the Person struct
		if err := c.BodyParser(person); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": "Invalid request body",
				"error":   err.Error(),
			})
		}

		// Check if all fields are empty (e.g., sending {})
		if person.Name == "" && person.Email == "" && person.ID == 0 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": "Request body cannot be empty object",
				"error":   "Please provide valid person data",
			})
		}

		people = append(people, *person)
		return c.Status(fiber.StatusCreated).JSON(fiber.Map{
			"message": "Person created successfully",
			"data":    person,
			"count":   len(people),
		})
	})

	// Get a person by ID
	app.Get("/person/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")

		//แปลง id เป็น int เพื่อเปรียบเทียบกับ person.ID ที่เป็น int
		idInt, err := strconv.Atoi(id)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": "Invalid ID format",
				"error":   err.Error(),
			})
		}
		// ค้นหา person ตาม ID
		for _, person := range people {
			if person.ID == idInt {
				return c.JSON(fiber.Map{
					"message": "Person found",
					"data":    person,
				})
			}
		}
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"message": "Person not found",
		})
	})

	// Update a person by ID
	// ตัวอย่างการส่งข้อมูลแบบ JSON body ผ่าน PUT method
	// ส่งข้อมูล  JSON body แบบนี้ ของ request body
	// {
	// 	"name": "Jane Doe Updated",
	// 	"email": "jane.doe.updated@example.com"
	// }
	// ในการอัพเดตข้อมูล เราจะไม่อัพเดต ID เพราะ ID เป็นตัวระบุที่ไม่ควรเปลี่ยนแปลง
	// URl สำหรับการอัพเดตข้อมูล เช่น http://localhost:3000/person/1
	app.Put("/person/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		idInt, err := strconv.Atoi(id)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": "Invalid ID format",
				"error":   err.Error(),
			})
		}
		person := new(Person)
		if err := c.BodyParser(person); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": "Invalid request body",
				"error":   err.Error(),
			})
		}
		for i, p := range people {
			if p.ID == idInt {
				people[i].Name = person.Name
				people[i].Email = person.Email
				return c.JSON(fiber.Map{
					"message": "Person updated successfully",
					"data":    people[i],
					"count":   len(people),
				})
			}
		}
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"message": "Person not found",
		})
	})

	// Delete a person by ID
	// ตัวอย่างการลบข้อมูลผ่าน DELETE method
	// URL สำหรับการลบข้อมูล เช่น http://localhost:3000/person/1
	app.Delete("/person/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		idInt, err := strconv.Atoi(id)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": "Invalid ID format",
				"error":   err.Error(),
			})
		}
		for i, p := range people {
			if p.ID == idInt {
				people = append(people[:i], people[i+1:]...)
				return c.JSON(fiber.Map{
					"message": "Person deleted successfully",
					"count":   len(people),
				})
			}
		}
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"message": "Person not found",
		})
	})

	// Start the server on port 3000
	app.Listen(":3000")

}
