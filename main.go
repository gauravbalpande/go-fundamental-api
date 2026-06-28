package main

func main() {
	app := App{}
	app.initialize(DB_USER, DB_PASSWORD, DB_NAME)
	app.start("localhost:10000")
}
