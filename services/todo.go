package services

import (
	"errors"
	"fiber_rest/dal"

	"fiber_rest/types"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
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

func GetTodo(c fiber.Ctx) error  {
	
	todoID := c.Params("todoID")

	d := types.TodoResponse{}

	err := dal.GetTodoByID(&d,todoID)

	if err.Error != nil{
		if errors.Is(err.Error , gorm.ErrRecordNotFound){
			return c.Status(404).JSON(fiber.Map{
				"message" : "Todo not found",
			})
		}
		return c.Status(500).JSON(fiber.Map{
			"message" : "Failed to get todo",
		})
	}

	return c.JSON(d)

}

func UpdateTodo(c fiber.Ctx) error {
	
	todoID := c.Params("todoID")

	t := types.TodoUpdateDTO{}

	if res := c.Bind().Body(&t); res != nil {
        return c.Status(400).JSON(fiber.Map{
            "message" : "Invalid data",
        })
    }

	res := dal.UpdateTodo(todoID,&t)

	if res.Error != nil {
        return c.Status(500).JSON(fiber.Map{
            "message" : "Failed to update todo",
        })
    }

	if res.RowsAffected == 0 {
        return c.Status(404).JSON(fiber.Map{
            "message" : "Todo not found",
        })
    }

	return c.JSON(fiber.Map{
		"message" : "Todo Updated Successfully",
	})
}

func DeleteTodo(c fiber.Ctx) error  {
	
	todoID := c.Params("todoID")

	res := dal.DeleteTodo(todoID)

	if res.Error != nil || res.RowsAffected == 0 {
		return c.Status(500).JSON(fiber.Map{
			"message" : "Failed to delete todo",
		})
	}


	return c.JSON(fiber.Map{
		"message" : "Todo Deleted Successfully",
	})
}