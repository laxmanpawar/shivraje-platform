package app

import (
	"github.com/gin-gonic/gin"
	"github.com/shivraje/platform/api/internal/store"
	"gorm.io/gorm"
)

type API struct {
	Store *store.Store
}

func New(st *store.Store) *API {
	return &API{Store: st}
}

func (a *API) db(c *gin.Context) *gorm.DB {
	return a.Store.DB.WithContext(c.Request.Context())
}
