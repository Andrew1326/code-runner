package router

import (
  "github.com/gin-gonic/gin"
  "github.com/joho/godotenv"
  "fmt"
  "os"
)

type Route struct {
  Pattern string
  Handler func(c *gin.Context)
  Method string
}

// function is used for routes creation
func Init() {
// load env
err := godotenv.Load()

	if err != nil {
		fmt.Println("Warning: No .env file found. Using system environment variables.")
	}

// get port from env
port := ":" + os.Getenv("PORT")

  router := gin.Default()

// route list
  routes := []Route{
    { Pattern: "/", Method: "POST", Handler: SubmitCode },
    { Pattern: "/execute", Method: "POST", Handler: ExecuteCode },
  }

// loop though route schema and attach to router
  for _, v := range routes {
    switch v.Method {
      case "POST":
        router.POST(v.Pattern, v.Handler)
    }
  }

// run router
router.Run(port)
}