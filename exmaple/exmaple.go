package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/Lands-Horizon-Corp/go2ts/go2ts"
)

// Address represents a physical address
type Address struct {
	Street  string  `json:"street" validate:"required"`
	City    string  `json:"city" validate:"required"`
	Zip     *string `json:"zip,omitempty"`
	Country struct {
		Name string `json:"name"`
		Code string `json:"code"`
	} `json:"country"`
}

// User represents a user in the system
type User struct {
	ID        int                    `json:"id" validate:"required"`
	Name      string                 `json:"name" validate:"required,min=3"`
	Email     *string                `json:"email,omitempty" validate:"email"`
	Address   Address                `json:"address"`
	Tags      []string               `json:"tags,omitempty"`
	Metadata  map[string]interface{} `json:"metadata"`
	CreatedAt time.Time              `json:"created_at"`
	UpdatedAt *time.Time             `json:"updated_at,omitempty"`
	Settings  struct {
		Theme         string `json:"theme"`
		Language      string `json:"language"`
		Notifications struct {
			Email bool `json:"email"`
			Push  bool `json:"push"`
			SMS   bool `json:"sms"`
		} `json:"notifications"`
	} `json:"settings"`
}

// Embedded example
type BaseEntity struct {
	ID        int       `json:"id"`
	CreatedAt time.Time `json:"created_at"`
}

type Product struct {
	BaseEntity
	Name        string  `json:"name"`
	Price       float64 `json:"price"`
	Description *string `json:"description,omitempty"`
}

func main() {
	fmt.Println("=== Example 1: Single Struct ===")
	fmt.Println("// Using Convert() with single struct")
	fmt.Println()

	user := User{}
	ts := go2ts.Convert(user)
	fmt.Println(ts)

	fmt.Println("\n" + strings.Repeat("=", 80) + "\n")

	fmt.Println("=== Example 2: Slice of Structs ===")
	fmt.Println("// Using Convert() with slice of structs")
	fmt.Println()

	users := []User{User{}}
	ts2 := go2ts.Convert(users)
	fmt.Println(ts2)

	fmt.Println("\n" + strings.Repeat("=", 80) + "\n")

	fmt.Println("=== Example 3: Array of Structs ===")
	fmt.Println("// Using Convert() with array literal")
	fmt.Println()

	ts3 := go2ts.Convert([]interface{}{User{}, Address{}, Product{}})
	fmt.Println(ts3)

	fmt.Println("\n" + strings.Repeat("=", 80) + "\n")

	fmt.Println("=== Example 4: With Custom Config ===")
	fmt.Println("// Using ConvertWithConfig() with depth limit = 1")
	fmt.Println()

	config := go2ts.DefaultConfig()
	config.MaxDepth = 1
	ts4 := go2ts.ConvertWithConfig(User{}, config)
	fmt.Println(ts4)

	fmt.Println("\n" + strings.Repeat("=", 80) + "\n")

	fmt.Println("=== Example 5: Mixed Types ===")
	fmt.Println("// Using Convert() with pointer to struct")
	fmt.Println()

	userPtr := &User{}
	ts5 := go2ts.Convert(userPtr)
	fmt.Println(ts5)

	fmt.Println("\n" + strings.Repeat("=", 80) + "\n")

	fmt.Println("=== Example 6: Backward Compatibility ===")
	fmt.Println("// Using old functions (still work)")
	fmt.Println()

	// Old way still works
	ts6 := go2ts.ConvertToTypeScript(User{})
	fmt.Println(ts6)

	// Old array way still works
	structs := []interface{}{User{}, Address{}, Product{}}
	allTS := go2ts.ConvertToTypeScriptArray(structs)
	for i, ts := range allTS {
		fmt.Printf("// Struct %d:\n", i+1)
		fmt.Println(ts)
		if i < len(allTS)-1 {
			fmt.Println()
		}
	}
}
