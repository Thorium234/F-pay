package common

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Actor struct {
	UserID    uuid.UUID
	CompanyID *uuid.UUID
	Role      string
	Email     string
}

const actorKey = "actor"

func SetActor(c *gin.Context, a Actor) { c.Set(actorKey, a) }

func GetActor(c *gin.Context) (Actor, error) {
	v, ok := c.Get(actorKey)
	if !ok {
		return Actor{}, errors.New("missing actor")
	}
	a, ok := v.(Actor)
	if !ok {
		return Actor{}, errors.New("invalid actor")
	}
	return a, nil
}

func MustActor(c *gin.Context) Actor {
	a, _ := GetActor(c)
	return a
}
