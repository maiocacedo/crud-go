package controller

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/maiocacedo/crud-go/src/configuration/rest_err/validation"
	"github.com/maiocacedo/crud-go/src/model/request"
)

func CreateUser(c *gin.Context) {
	log.Println("Init CreateUser controller")
	var userRequest request.UserRequest

	if err := c.ShouldBindJSON(&userRequest); err != nil {
		log.Printf("errors trying to marshal object, error=%s\n", err.Error())
		restErr := validation.ValidateUserError(err)

		c.JSON(restErr.Code, restErr)

		return
	}

	fmt.Printf("userRequest: %+v\n", userRequest)

}
