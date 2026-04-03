
package manage


type authorizeBody struct{
	ContianerId uint `json:"container_id" binding:"required"`
}

type hostBody struct{
	ServiceId uint `json:"service_id" binding:"required"`
}

type pathBody struct{
	DirPath string `json:"dir_path"`
	FileName string  `json:"file_name"`
}

type dirBody struct{
	DirPath string `json:"dir_path"`
}