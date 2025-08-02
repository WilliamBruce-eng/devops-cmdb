package jobrunner

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/robfig/cron"
)

type statusData struct {
	ID   cron.EntryID `json:"id"`
	Job  *Job         `json:"job"`
	Next time.Time    `json:"next"`
	Prev time.Time    `json:"prev"`
}

func JobStatus(c *gin.Context) {
	ents := Cron.Entries()
	sdl := make([]statusData, len(ents))
	for k, v := range ents {
		sdl[k].ID = v.ID
		sdl[k].Job = JobInfo(v.Job)
		sdl[k].Next = v.Next
		sdl[k].Prev = v.Prev
	}

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code: 20000,
		Data: struct {
			Items interface{} `json:"items"`
			Total int         `json:"total"`
		}{
			Items: sdl,
			Total: len(ents),
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}
