package api

import (
	"fmt"
	"net/http"
	"svix_scheduler/scheduler"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
)

type HTTPApi struct {
	server    *echo.Echo
	port      string
	scheduler *scheduler.Scheduler
}

func (api *HTTPApi) Start() error {
	// Configure routes
	api.server.POST("/tasks", func(c *echo.Context) error {
		createTaskRequest := new(CreateTaskRequest)

		if err := c.Bind(createTaskRequest); err != nil {
			return c.JSON(http.StatusBadRequest, Response{Error: err.Error()})
		}

		task := scheduler.Task{
			Type:          scheduler.TaskType(createTaskRequest.Type),
			URL:           createTaskRequest.URL,
			Body:          createTaskRequest.Body,
			Secret:        createTaskRequest.Secret,
			ExecutionTime: createTaskRequest.ExecutionTimeUnix,
		}

		id, err := api.scheduler.Schedule(task)

		if err != nil {
			return c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		}

		task.ID = id

		return c.JSON(http.StatusCreated, Response{Data: task})
	})

	api.server.GET("tasks", func(c *echo.Context) error {
		options := &scheduler.ListTasksOptions{}

		if c.QueryParam("status") != "" {
			options.Status = c.QueryParam("status")
		}

		if c.QueryParam("type") != "" {
			options.Type = scheduler.TaskType(c.QueryParam("type"))
		}

		fmt.Println(options)

		tasks, err := api.scheduler.ListTasks(options)

		if err != nil {
			return c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		}

		return c.JSON(http.StatusOK, Response{Data: tasks})
	})

	api.server.GET("/tasks/:id", func(c *echo.Context) error {
		id := c.Param("id")

		parsedUUID, err := uuid.Parse(id)
		if err != nil {
			fmt.Println(err)
			return c.JSON(http.StatusBadRequest, Response{Error: "invalid task id"})
		}

		task, err := api.scheduler.GetTask(parsedUUID)

		if err != nil {
			return c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		}

		return c.JSON(http.StatusOK, Response{Data: task})
	})

	api.server.DELETE("/tasks/:id", func(c *echo.Context) error {
		id := c.Param("id")

		parsedUUID, err := uuid.Parse(id)

		if err != nil {
			return c.JSON(http.StatusBadRequest, Response{Error: "invalid task id"})
		}

		if err := api.scheduler.DeleteTask(parsedUUID); err != nil {
			return c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		}

		return c.JSON(http.StatusOK, Response{Data: "task deleted"})
	})

	return api.server.Start("0.0.0.0:" + api.port)
}

func NewApiServer(port string, scheduler *scheduler.Scheduler) (*HTTPApi, error) {
	return &HTTPApi{
		server:    echo.New(),
		port:      port,
		scheduler: scheduler,
	}, nil
}
