package main

import "fmt"

type logger interface {
	Log(message string)
}

type consoleLogger struct {
	message string
}
type prefixedLogger struct {
	message string
}

func (m consoleLogger) Log(message string) {
	fmt.Println(m.message)
}

func (m prefixedLogger) Log(message string) {
	fmt.Println("[INFO]" + m.message)

}

func log(r logger, message string) {

}

func main() {
	m1 := consoleLogger{message: "starting application"}
	m2 := prefixedLogger{message: "usr logged in"}

	fmt.Println(m1)
	fmt.Println(m2)

}
