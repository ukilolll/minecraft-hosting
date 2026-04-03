package manage

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"

	// db "github.com/ukilolll/hoster/database"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/ukilolll/hoster/pkg"

)



func ListFolader() gin.HandlerFunc {
	return pkg.NewHandler(func(ctx *gin.Context) error {
		path := ctx.Query("p")
		//ctx.Get in gin must same type when ctx.Set evenif GetString
		containerId := ctx.GetString("conId")
		rootPath := filepath.Join(pkg.Env.DIRPATH, fmt.Sprintf("volume-%v/", containerId),path)
		data , err := listFolader(rootPath)
		if err != nil {
			return err
		}
		ctx.JSON(200, data)
		return nil
	})
}

func ReadFile() gin.HandlerFunc {
	return pkg.NewHandler(func(ctx *gin.Context) error {
		path := ctx.Query("p")
		containerId := ctx.GetString("conId")
		if path == "" {
			return pkg.HttpError{Code: 400, Msg: "where is your path bro"}
		}

		rootPath := filepath.Join(pkg.Env.DIRPATH, fmt.Sprintf("volume-%v/", containerId), path)

		file, err := os.Open(rootPath)
		if err != nil {
			return pkg.HttpError{Code: 404, Msg: "file not found"}
		}
		defer file.Close()

		stat, err := file.Stat()
		if err != nil {
			return err
		}

		if stat.IsDir() {
			return err
		}

		http.ServeContent(ctx.Writer, ctx.Request, stat.Name(), stat.ModTime(), file)
		return nil
	})
}

func Writefile() gin.HandlerFunc {
	return pkg.NewHandler(func(ctx *gin.Context) error {
		path := ctx.Query("p")
		containerId := ctx.GetString("conId")
		if path == "" {
			return pkg.HttpError{Code: 400, Msg: "where is your path bro"}
		}
		rootPath := filepath.Join(pkg.Env.DIRPATH, fmt.Sprintf("volume-%v/", containerId), path)

		file, err := os.OpenFile(rootPath, os.O_RDWR|os.O_TRUNC, 0644)
		if err != nil {
			return err
		}

		stat, err := file.Stat()
		if err != nil {
			return err
		}
		if stat.IsDir() {
			return pkg.HttpError{Code: 400, Msg: "this is not file"}
		}

		_, err = io.Copy(file, ctx.Request.Body)
		if err != nil {
			return err
		}

		return pkg.Success
	})
}

func DownloadFile() gin.HandlerFunc {
	return pkg.NewHandler(func(ctx *gin.Context) error {
		containerId := ctx.GetString("conId")
		var body pathBody
		err := ctx.BindJSON(&body)
		if err != nil {
			return pkg.InvalidBody
		}
	
		filePath,ok := isSafePath(pkg.Env.DIRPATH, fmt.Sprintf("volume-%v/", containerId), body.DirPath, body.FileName)
		if !ok{
			return pkg.InvalidBody
		}

		ctx.File(filePath)
		return nil
	})
}

func UploadFile() gin.HandlerFunc {
	return pkg.NewHandler(func(ctx *gin.Context) error {
		containerId := ctx.GetString("conId")
		form, err := ctx.MultipartForm()
		if err != nil {
			return pkg.HttpError{Code: 400, Msg: "bad multipart form"}
		}

		dirPaths := form.Value["dir_path"]
		filePaths := form.File["files"]

		if len(dirPaths) == 0 || len(filePaths) == 0 {
			return pkg.HttpError{Code: 400, Msg: "missing dir_path or files"}
		}

		dirPath,ok := isSafePath(pkg.Env.DIRPATH, fmt.Sprintf("volume-%v/", containerId), dirPaths[0])
		if !ok {
			return  pkg.HttpError{Code: 400, Msg: "invalid folder path"}
		}


		for _, file := range filePaths {
			path := dirPath + "/" + file.Filename
			if err := ctx.SaveUploadedFile(file, path); err != nil {
				return err
			}

		}

		data, err := listFolader(dirPath)
		if err != nil {
			return err
		}

		ctx.JSON(200, data)
		return nil
	})
}

func MakeDir() gin.HandlerFunc {
	return pkg.NewHandler(func(ctx *gin.Context) error {
		containerId := ctx.GetString("conId")
		var body pathBody
		err := ctx.BindJSON(&body)
		if err != nil {
			return pkg.InvalidBody
		}

		_,ok:= isSafePath(body.DirPath,body.FileName)
		if !ok{
			return pkg.InvalidBody
		}
		dirPath := filepath.Join(pkg.Env.DIRPATH, fmt.Sprintf("volume-%v/", containerId), body.DirPath)
		filePath := filepath.Join(dirPath, body.FileName)

		// check is 400 or 500
		err = os.Mkdir(filePath, 0700)
		if err != nil {
			return err
		}

		data, err := listFolader(dirPath)
		if err != nil {
			return err
		}

		ctx.JSON(200, data)
		return nil
	})
}

func DeleteAll() gin.HandlerFunc {
	return pkg.NewHandler(func(ctx *gin.Context) error {
		containerId := ctx.GetString("conId")
		var body pathBody
		err := ctx.BindJSON(&body)
		if err != nil {
			return pkg.InvalidBody
		}

		_,ok:= isSafePath(body.DirPath,body.FileName)
		if!ok{
			return pkg.InvalidBody
		}
		dirPath := filepath.Join(pkg.Env.DIRPATH, fmt.Sprintf("volume-%v/", containerId), body.DirPath)
		filePath := filepath.Join(dirPath, body.FileName)

		err = os.RemoveAll(filePath)
		if err != nil {
			return pkg.HttpError{Code: 400, Msg: "don't found this path"}
		}

		data, err := listFolader(dirPath)
		if err != nil {
			return err
		}

		ctx.JSON(200, data)
		return nil
	})

}

func Zip() gin.HandlerFunc {
	return pkg.NewHandler(func(ctx *gin.Context) error {
		containerId := ctx.GetString("conId")
		var body pathBody
		err := ctx.BindJSON(&body)
		if err != nil {
			return pkg.InvalidBody
		}

		
		_,ok:= isSafePath(body.DirPath,body.FileName)
		if !ok{
			return pkg.InvalidBody
		}
		dirPath := filepath.Join(pkg.Env.DIRPATH, fmt.Sprintf("volume-%v/", containerId), body.DirPath)
		uid, _ := uuid.NewUUID()
		tarName := filepath.Join(dirPath, uid.String()+".tar.gz")

		//tar -czvf  <where path\file.tar.gz> -C  <folder_parent_path>  <target_path>
		cmd := exec.Command("tar", "-czvf", tarName, "-C", dirPath, body.FileName)
		output, err := cmd.CombinedOutput()
		log.Println(cmd.String())
		log.Println(string(output)) // see stdout + stderr
		if err != nil {
			return pkg.HttpError{Code: 400, Msg: err.Error()}
		}

		data, err := listFolader(dirPath)
		if err != nil {
			return err
		}

		ctx.JSON(200, data)
		return nil
	})
}

func UnZip() gin.HandlerFunc {
	return pkg.NewHandler(func(ctx *gin.Context) error {
		containerId := ctx.GetString("conId")
		var body pathBody
		err := ctx.BindJSON(&body)
		if err != nil {
			return pkg.InvalidBody
		}

		_,ok:= isSafePath(body.DirPath,body.FileName)
		if !ok{
			return pkg.InvalidBody
		}
		dirPath := filepath.Join(pkg.Env.DIRPATH, fmt.Sprintf("volume-%v/", containerId), body.DirPath)
		filePath := filepath.Join(dirPath, body.FileName)

		cmd := exec.Command("tar", "-xzvf", filePath, "-C", dirPath)
		output, err := cmd.CombinedOutput()
		log.Println(cmd.String())
		log.Println(string(output)) // see stdout + stderr
		if err != nil {
			return pkg.HttpError{Code: 400, Msg: err.Error()}
		}

		data, err := listFolader(dirPath)
		if err != nil {
			return err
		}

		ctx.JSON(200, data)
		return nil
	})
}