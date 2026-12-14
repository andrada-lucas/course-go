# Go (Golang) Learning & Practice Portfolio

<p align="center">
  <img src="https://img.shields.io/badge/Language-Go-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go">
  <img src="https://img.shields.io/badge/Status-Completed%20%2F%20Active-success?style=for-the-badge" alt="Status">
  <img src="https://img.shields.io/badge/License-MIT-blue.svg?style=for-the-badge" alt="License">
</p>

## 🚀 About the Repository

Welcome to my **Go (Golang)** learning and practice repository! This project serves as a comprehensive portfolio showcasing my progress, foundational knowledge, and advanced understanding of Go programming concepts, data structures, concurrency patterns, and backend principles.

All exercises, solutions, and code snippets are structured modularly to demonstrate clean code practices, idiomatic Go design, and robust problem-solving skills.

---

## 🛠️ Tech Stack & Concepts

- **Language:** Go (Golang)
- **Core Concepts:** Variables & Types, Control Flow, Slices & Maps, Structs, Pointers, Methods & Interfaces, Concurrency (Goroutines & WaitGroups), JSON Encoding/Decoding, and Custom Sorting.
- **Tooling:** Go Modules, Go Workspace (`goworkspace`), Git & GitHub.

---

## 📂 Repository Structure & Modules

The repository is organized into progressive learning sections (`goworkspace/src/`):

| Module / Section | Topic / Description | Key Focus |
|------------------|---------------------|-----------|
| **`04-seccion`** | Basics & Types | Short declaration operator (`:=`), zero values, conversions, and custom types (`fmt` package). |
| **`06-seccion` & `07-seccion`** | Constants & Types | Boolean types, numeric types, string types, `iota`, and bit shifting. |
| **`08-seccion`** | Control Flow | Loops (`for`, `break`, `continue`), ASCII printing, and conditional `switch` statements. |
| **`09-seccion` & `11-seccion`** | Collections & Exercises | Comprehensive practice exercises on arrays, composite literals, and algorithms. |
| **`10-seccion`** | Slices & Maps | Array vs. Slices, `append`, slicing, multidimensional slices, `make`, maps (add, delete, range). |
| **`12-seccion`** | Structs | Struct definitions, embedded structs (composition), and anonymous structs. |
| **`13-seccion` & `15-seccion` & `17-seccion`** | Advanced Exercises | Multi-file practice exercises reinforcing core language fundamentals. |
| **`14-seccion`** | Functions & Interfaces | Syntax, variadic parameters, unfurling slices, defer, methods, anonymous functions, interfaces & polymorphism, closures, and recursion. |
| **`16-seccion`** | Pointers | Memory addresses, when to use pointers, and method sets. |
| **`18-seccion`** | Interfaces & Advanced Features | JSON Marshal/Unmarshal, Writer interface, custom sorting (`sort.Interface`), and error handling. |
| **`19-seccion` & `20-seccion`** | Concurrency | Goroutines, `sync.WaitGroup`, and concurrent programming patterns. |

---

## 💡 Key Concepts & Code Highlights

### 1. Slices and Maps (Data Structures)
Go provides powerful built-in data structures like slices and maps for dynamic data handling:
```go
// Creating and slicing a slice
xi := []int{1, 2, 3, 4, 5}
fmt.Println(xi[1:4]) // Output: [2 3 4]

// Working with maps
myMap := map[string]int{"Go": 2009, "Python": 1991}
myMap["Java"] = 1995
delete(myMap, "Python")
```

### 2. Interfaces and Polymorphism
Interfaces in Go provide method sets and implicit implementation, enabling polymorphism:
```go
type Speaker interface {
    Speak() string
}

type Dog struct{}
func (d Dog) Speak() string { return "Woof!" }

func MakeSound(s Speaker) {
    fmt.Println(s.Speak())
}
```

### 3. Concurrency with Goroutines and WaitGroups
Go makes concurrent execution straightforward using lightweight goroutines and synchronization primitives:
```go
var wg sync.WaitGroup
wg.Add(1)

go func() {
    defer wg.Done()
    fmt.Println("Running concurrently in a goroutine!")
}()

wg.Wait()
```

---

## 👤 Author

**Lucas Andrada**
- GitHub: [@andrada-lucas](https://github.com/andrada-lucas)
- Portfolio / Professional Profile

---
*Feel free to star ⭐ this repository if you find it useful or inspiring for learning Go!*
