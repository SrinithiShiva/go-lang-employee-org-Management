package main

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/EmployeeOrgManagement/internal/controller"
	"github.com/EmployeeOrgManagement/internal/repository"
	"github.com/EmployeeOrgManagement/internal/service"
	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
	"github.com/redis/go-redis/v9"
	"log"
	"os"
)

var RDB *redis.Client

func ageAdult(agePointer **int) {
	fmt.Println(**agePointer - 18)
}
func main() {
	age := 32
	agePointer := &age
	os.ReadFile("wefwef")
	os.WriteFile("wefwef", []byte{1, 0, 1}, 0644)
	fmt.Println("Age: ", *agePointer)
	ageAdult(&agePointer)
	db, err := sql.Open("mysql", "root:Test@123@tcp(127.0.0.1:3306)/EmpOrg")
	if err != nil {
		panic(err)
	}
	RDB = redis.NewClient(&redis.Options{
		Addr:     "127.0.0.1:6379",
		Password: "",
		DB:       0,
	})
	ctx := context.Background()
	_, errorr := RDB.Ping(ctx).Result()
	if errorr != nil {
		log.Fatal("Error")
	}
	r := gin.Default()
	orgRepo := repository.GetOrgRepo(db, RDB)
	orgService := service.GetOrgService(orgRepo)
	orgController := controller.GetOrgController(orgService)

	//CRUD of all
	r.POST("/Orgs", orgController.AddOrg)
	r.GET("/Orgs", orgController.GetOrg)
	r.GET("/Orgs/:id", orgController.GetOrgById)
	r.DELETE("/Orgs/Delete/:id", orgController.DeleteOrg)
	//r.PATCH()
	r.Run(":8080")

}
