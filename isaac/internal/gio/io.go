// gio - Game I/O. Moving all console input and output to be handled
// by my own module will PROBABLY make it easier to convert to a
// client/server model later. I hope.

package gio

import (
	"fmt"
    "os"
    "os/exec"
    "runtime"
	"bufio"
    "time"
)

const WAIT_TIME = time.Second / 10

func Print(s string) {
    fmt.Print(s)
    time.Sleep(WAIT_TIME)
}

func Println(s string) {
    fmt.Println(s)
    time.Sleep(WAIT_TIME)
}

func PromptForIntResp(prompt string) (response int) {
	fmt.Printf("%v: ", prompt)
	fmt.Scan(&response)
	fmt.Println()
	return response
}

var clear map[string]func() //create a map for storing clear funcs

func init() {
    clear = make(map[string]func()) //Initialize it
    clear["linux"] = func() { 
        cmd := exec.Command("clear") //Linux example, its tested
        cmd.Stdout = os.Stdout
        cmd.Run()
    }
    clear["windows"] = func() {
        cmd := exec.Command("cmd", "/c", "cls") //Windows example, its tested 
        cmd.Stdout = os.Stdout
        cmd.Run()
    }
}

func WaitForUser() {
	fmt.Print("Press Enter to continue...")

	// Create a buffered reader to read from standard input
	reader := bufio.NewReader(os.Stdin)

	// Read until newline (Enter key)
	_, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("\nError reading input:", err)
	}
	fmt.Println("\n--------------------------------------------------\n")
}

func WaitForUserAndClear() {
	WaitForUser()
	ClearConsole()
}

func ClearConsole() {
    value, ok := clear[runtime.GOOS] //runtime.GOOS -> linux, windows, darwin etc.
    if ok { //if we defined a clear func for that platform:
        value()  //we execute it
    } else { //unsupported platform
        panic("Your platform is unsupported! I can't clear terminal screen :(")
    }
}