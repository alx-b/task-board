package main

import (
	"github.com/alx-b/task-board/database"
	"github.com/alx-b/task-board/gui"
	"github.com/alx-b/task-board/logic"
)

func main() {
	db := database.NewDB(false)
	defer db.Close()

	board := logic.NewBoard(db)

	app := gui.NewApp(board)
	app.Run()

}
