package main

func main() {
	message := "hi"
	go sendMessage(message)
}

func sendMessage(msg string) {
	println(msg)
}
