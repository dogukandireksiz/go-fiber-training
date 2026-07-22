package services

import (
	"fiber_rest/dal"
	

	"github.com/gofiber/fiber/v3"
	"fiber_rest/types"
)

func CreateTodo(c fiber.Ctx) error  {
		
		t := new(types.TodoCreateDTO)
		
		if err := c.Bind().Body(t) ; err != nil{
			return err
		}

		newTodo := dal.Todo{
			Title: t.Title,
		}

		res := dal.CreateTodo(&newTodo) 

		if res.Error != nil{
			return res.Error
		}

		return c.JSON(fiber.Map{
			"message":"Todo Created Successfully",
		})

	}

func GetTodos(c fiber.Ctx) error  {
	todos := []types.TodoResponse{}
	
	err := dal.GetTodos(&todos)
	if err.Error != nil{
		return err.Error
	}
	return c.JSON(todos)
}