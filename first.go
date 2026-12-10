package main

import (
	"fmt"
	"math"
	"os"
	"log"
	"net/http"
)

func main() {
	// Print a welcome message
	fmt.Println("My first go shit!!!")

	// Variable declaration example
	var a int = 10
	var b float32 = 20.5
	const pi float64 = 3.14159

	// multiple variable declaration example
	var (
		c int     = 30
		d float64 = 40.5
	)

	// multiple variable declaration short syntax example
	x, y := 30, 60

	fmt.Println(a)
	fmt.Println(b)
	fmt.Println(pi)
	fmt.Println(c)
	fmt.Println(d)
	fmt.Println("I am", x, "years old and have", y, "dollars")

	// Arithmetic operations examples
	fmt.Println("x + y =", x+y)
	fmt.Println("x - y =", x-y)
	fmt.Println("x * y =", x*y)
	fmt.Println("x / y =", x/y)
	fmt.Println("x % y =", x%y)

	// Boolean example
	isbool := true

	fmt.Println("boolean (true) =", isbool)
	fmt.Println("boolean (false) =", !isbool)

	// Logical operations
	fmt.Println("x == y =", x == y)
	fmt.Println("x != y =", x != y)
	fmt.Println("x > y =", x > y)
	fmt.Println("x < y =", x < y)
	fmt.Println("x >= y =", x >= y)
	fmt.Println("x <= y =", x <= y)

	// Pointer example
	ptr := 10
	fmt.Println("Variable value =", ptr)
	fmt.Println("Variable pointer/address =", &ptr)

	// String example
	var str string = "Hello, Go!"
	fmt.Println("String value =", str)
	fmt.Println("String length =", len(str))

	// Print functions examples
	/*
		%d - integer/digits
		%f - float
		%.2f - float with 2 decimal places
		%.5f - float with 5 decimal places
		%s - string
		%b - binary representation of an integer
		%v - default format for any value
		%T - type of the value
		%p - pointer address
		%t - boolean (true/false)
		%c - character representation of an integer
		%% - literal percent sign
		%x - hexadecimal representation of an integer
		%e - scientific notation for float
	*/
	fmt.Printf("Variable a = %d\n", a)
	fmt.Printf("Variable b = %.2f\n", b)
	fmt.Printf("Constant pi = %.5f\n", pi)
	fmt.Printf("Variable c = %d\n", c)
	fmt.Printf("Variable d = %.2f\n", d)

	// Loops
	/*
		Declaration of iterator variable i (initialization)
		Limit of iterator variable i (condition to stop the loop)
		Increment/decrement of iterator variable i (post statement)
	*/
	for i := 1; i <= 10; i++ {
		fmt.Println(i)
	}

	// while loop example
	i := 1
	for i <= 10 {
		fmt.Println(i)
		i++
	}

	// nested loop example
	for i := 1; i <= 3; i++ {
		for j := 1; j <= 3; j++ {
			fmt.Println("i =", i, "j =", j)
		}
	}

	// Decision making example (if-else)
	if x > y {
		fmt.Println("x is greater than y")
	} else if x < y {
		fmt.Println("x is less than y")
	} else {
		fmt.Println("x is equal to y")
	}

	// Switch case example
	switch x {
	case 10:
		fmt.Println("x is 10")
	case 20:
		fmt.Println("x is 20")
	default:
		fmt.Println("x is neither 10 nor 20")
	}

	// Array (collection of variables of the same type) example
	// var arr [5]int = [5]int{1, 2, 3, 4, 5}
	arr := [5]int{1, 2, 3, 4, 5}

	fmt.Println("Array elements =", arr)
	fmt.Println("Array length =", len(arr))
	fmt.Println("Array element at index 0 =", arr[0])

	// array iteration example
	// with range
	for _, v := range arr {
		fmt.Println("Array element =", v)
	}

	// index-based iteration
	for i := 0; i < len(arr); i++ {
		fmt.Println("Array element at index", i, "=", arr[i])
	}

	// Slicing array example
	newArr := []int{2, 3, 4, 5, 6, 7}
	slice := newArr[1:4] // elements from index 1 to 3
	fmt.Println("Sliced array =", slice)
	// backward slicing example
	backwardSlice := newArr[:5] // elements from index 0 to 4
	fmt.Println("Backward sliced array =", backwardSlice)
	// forward slicing example
	forwardSlice := newArr[2:] // elements from index 2 to the end
	fmt.Println("Forward sliced array =", forwardSlice)
	// copying a slice example
	copiedSlice := make([]int, len(newArr))
	copy(copiedSlice, newArr)
	fmt.Println("Copied array =", copiedSlice)
	// appending to a slice example
	appendedSlice := append(newArr, 8, 9)
	fmt.Println("Appended array =", appendedSlice)

	// Map (key-value pair collection) example
	// myMap := make(map[string]int)
	// myMap["apple"] = 5
	// myMap["banana"] = 3
	// myMap["cherry"] = 7

	myMap := map[string]int{
		"apple":  5,
		"banana": 3,
		"cherry": 7,
	}
	fmt.Println("Map elements =", myMap)
	fmt.Println("Value for key 'apple' =", myMap["apple"])
	fmt.Println(len(myMap))
	// Iterating over a map example
	for key, value := range myMap {
		fmt.Println("Key =", key, "Value =", value)
	}

	// nested map example
	nestedMap := map[string]map[string]int{
		"fruits": {
			"apple":  5,
			"banana": 3,
		},
		"vegetables": {
			"carrot": 4,
			"pea":    6,
		},
	}
	fmt.Println("Nested map elements =", nestedMap)

	if val, ok := nestedMap["fruits"]; ok {
		fmt.Println("We have fruits with apple =", val["apple"])
	}

	// Function call example
	num1, num2 := 3, 4
	fmt.Println("Sum of 3 and 4 =", add(num1, num2))

	// Recursive function call example
	fmt.Println("Factorial of 5 =", factorial(5))

	// Control structures example
	// defer example
	defer FirstRun()
	SecondRun()

	// more example
	fmt.Println(div(3, 0))
	fmt.Println(div(13, 5))
	panicExample()

	// passing plenty of arguments example
	fmt.Println(sum(1, 2, 3, 4, 5))

	// Structure example
	p := Person{Name: "Alice", Age: 30}
	p2 := Person{"Mujeeb", 20}
	fmt.Println("Person struct =", p)
	fmt.Println("Person Name =", p.Name)
	fmt.Println("Person Age =", p.Age)

	fmt.Println(p.data())
	fmt.Println(p2.data())

	// Interface example
	rec := Rectangle{Width: 3, Height: 4}
	circ := Circle{Radius: 5}
	printArea(rec)
	printArea(circ)

	// File handling example
	file, err := os.Create("example.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	_, err = file.WriteString("Hello, Go!")

	stream, err := os.ReadFile("example.txt")

	if err != nil {
		log.Fatal(err)
	}

	readstring := string(stream)
	fmt.Println("File content =", readstring)

	// Web server example

	http.HandleFunc("/", handler)
	http.HandleFunc("/hello", handler2)
	http.ListenAndServe(":8080", nil)
	// http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
	// 	fmt.Fprintln(w, "Hello, Web!")
	// })
	// http.ListenAndServe(":8080", nil)
}






// Function example
func add(a, b int) int {
	return a + b
}

// Recursive function example
func factorial(n int) int {
	if n == 0 {
		return 1
	}
	return n * factorial(n-1)
}

func FirstRun()  { fmt.Println("I executed first") }
func SecondRun() { fmt.Println("I executed second") }

func div(a, b int) int {
	defer func() {
		fmt.Println(recover())
	}()
	return a / b
}

func panicExample() {
	defer func() {
		fmt.Println(recover())
	}()
	panic("This is a panic example")
}

// Function with variadic parameters example
func sum(nums ...int) int {
	total := 0
	for _, num := range nums {
		total += num
	}
	return total
}

// Structure example
type Person struct {
	Name string
	Age  int
}
func (p Person) data() string {
	return fmt.Sprintf("Name: %s, Age: %d", p.Name, p.Age)
}

// Interface example
type Rectangle struct {
	Width  float64
	Height float64
}

type Circle struct {
	Radius float64
}

type Shape interface {
	Area() float64
}

func (c Circle) Area() float64 {
	return math.Pi * math.Pow(c.Radius, 2)
}
func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func printArea(s Shape) {
	fmt.Println("Area =", s.Area())
}

// Web server example handlers
func handler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Welcome to the home page!")
}

func handler2(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello, Web!")
}