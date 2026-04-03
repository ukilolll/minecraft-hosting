package main

import (
	"fmt"
	"log"
	"net/http"

	"github/ukilolll/minecraft/controller/auth"
	board "github/ukilolll/minecraft/controller/container/controlBorad"
	"github/ukilolll/minecraft/controller/container/manage"
	"github/ukilolll/minecraft/controller/container/monitor"
	"github/ukilolll/minecraft/controller/payment"
	"github/ukilolll/minecraft/database"
	"github/ukilolll/minecraft/pkg"

	"github.com/gin-gonic/gin"
)

const(
	development = true
)

func main() {
	database.InitDB()

	var addr string
	if development{
		addr = fmt.Sprintf(":%v",pkg.Env.PORT)
	}else{
		addr = fmt.Sprintf("0.0.0.0:%v",pkg.Env.PORT)
	}

	r := gin.Default()
	r.Use(gin.Logger())
	r.Use(func(ctx *gin.Context) {
		ctx.Writer.Header().Set("Access-Control-Allow-Origin", pkg.Env.ORIGIN)
		ctx.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		ctx.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE")
		ctx.Writer.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Accept, Origin, X-Requested-With")
		//for CORS preflight request
		// client send options before post put etc
		//handle with status 200
		if ctx.Request.Method == "OPTIONS" {
			ctx.AbortWithStatus(200)
			return
		}
		ctx.Next()
	})
	
	go board.RunBoard()

	r.GET("/services",manage.GetService())
	r.GET("/hostEnpoint",manage.GetEnpoint())

	rauth := r.Group("/auth");{
	rauth.POST("/google/login", auth.GoogleLogin())
	rauth.GET("/google/callback", auth.GoogleCallback())

	rauth.POST("/discord/login", auth.DiscordLogin())
	rauth.GET("/discord/callback", auth.DiscordCallback())

	rauth.POST("/line/login", auth.LineLogin())
	rauth.GET("/line/callback", auth.LineCallback())

	rauth.POST("/check", auth.LoginMiddlewere(), auth.CheckLogin())
	}

	rmange := r.Group("/container",auth.LoginMiddlewere());{
		rmange.GET("/list",manage.GetContainers())
		rmange.POST("/host",manage.HostServer())
		rmange.DELETE("/:id/delete",monitor.CheckConainerAuth(),manage.DeleteServer())
	}

	// todo make request for hoster
	rhoster := r.Group("/controlboard");{
		rhoster.GET("/GetUserAndContainerId",board.GetUserAndContainerId())
		rhoster.GET("/board",board.ReadBorad())
		rhoster.GET("/client",board.ReadClient())
		rhoster.POST("/client",board.WriteClient())
		rhoster.DELETE("/client",board.DeleteClient())
	}

	rpay := r.Group("/payment",auth.LoginMiddlewere());{
		rpay.POST("/deposit",payment.DepositCoin())
		rpay.GET("/uesrCoin",payment.GetCoin())
	}

	server := &http.Server{
		Addr: addr,
		Handler: r,
		// WriteTimeout: 5*time.Second,
		// ReadTimeout: 5*time.Second,
	}

	log.Println("server run at port",pkg.Env.PORT)
	err := server.ListenAndServe()
	if err != nil {
		log.Panic(err)
	}

}