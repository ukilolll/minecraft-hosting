package main

import (
	"fmt"
	"log"
	"net"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ukilolll/hoster/auth"
	"github.com/ukilolll/hoster/controllers/manage"
	"github.com/ukilolll/hoster/controllers/monitor"
	db "github.com/ukilolll/hoster/database"
	"github.com/ukilolll/hoster/pkg"
	"github.com/ukilolll/hoster/proto"
	"google.golang.org/grpc"
)



func CheckDataServer() { 
	var hosters []db.Hosters
	 err := db.DB.Raw("SELECT * FROM hosters").Scan(&hosters).Error 
	 if err != nil { 
		log.Panic("can't query hoster data") 
	} 
	
	 for _, h := range hosters { 
		if( fmt.Sprintf("%v",h.MaxCPU) == pkg.Env.MAX_CPU &&
		 fmt.Sprintf("%v",h.MaxMemory) == pkg.Env.MAX_MEMORY &&
		fmt.Sprintf("%v",h.MaxServer) == pkg.Env.MAX_SERVER &&
		fmt.Sprintf("%v",h.GrpcSecret) == pkg.Env.GRPC_SECRET ){ 

		log.Println("server data correct") 
		return 
		} 
	} 
	log.Panic("data in env and data in database server dont match") 
}

func startGRPC() {
	lis, err := net.Listen("tcp", fmt.Sprintf(":%v",pkg.Env.GRPC_PORT))
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	proto.RegisterManageServer(s, manage.ManageController{})
	proto.RegisterMonitorServer(s,monitor.MonitorController{})

	log.Println("gRPC server listening on ",fmt.Sprintf("%v",pkg.Env.GRPC_PORT))
	if err := s.Serve(lis); err != nil {
		log.Fatal(err)
	}
}

func startHttp(){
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

	rmange := r.Group("/container",auth.LoginMiddlewere());{
		rmange.POST("/:id/start",monitor.CheckConainerAuth(),monitor.StartServer())
		rmange.POST("/:id/stop",monitor.CheckConainerAuth(),monitor.StopServer())
		
		rmange.GET("/monitor/:id",monitor.CheckConainerAuth(),monitor.ContainorMonitor())

	rfolder := rmange.Group("/:id/folder",monitor.CheckConainerAuth());{
		rfolder.GET("/",manage.ListFolader())
		rfolder.POST("/",manage.MakeDir())
		rfolder.DELETE("/",manage.DeleteAll())
		}

	rfile := rmange.Group("/:id/file",monitor.CheckConainerAuth());{
		rfile.GET("/read",manage.ReadFile())
		rfile.POST("/write",manage.Writefile())

		rfile.POST("/download",manage.DownloadFile())
		rfile.POST("/upload",manage.UploadFile())

		rfile.POST("/zip",manage.Zip())
		rfile.POST("/unzip",manage.UnZip())
	}
	}
	
	server := &http.Server{
		Addr: fmt.Sprintf(":%v",pkg.Env.HTTP_PORT),
		Handler: r,
		// WriteTimeout: 5*time.Second,
		// ReadTimeout: 5*time.Second,
	}

	log.Println("http server  run at port",pkg.Env.HTTP_PORT)
	err := server.ListenAndServe()
	if err != nil {
		log.Panic(err)
	}
}

func main() {
	db.InitDB()
	CheckDataServer()
	monitor.InitUserAndContainerId()
	pkg.PortHandler()

	go startGRPC() 
	startHttp()

}