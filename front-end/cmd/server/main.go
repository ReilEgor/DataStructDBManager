package main

import (
	"front-end/pkg/web"
	"html/template"
	"io/fs"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	server := gin.New()
	server.Use(gin.Logger())
	server.Use(gin.Recovery())
	tmpl := template.Must(template.New("").ParseFS(web.TemplateFS, "templates/*.html", "templates/partials/*.html"))
	server.SetHTMLTemplate(tmpl)
	staticFS, _ := fs.Sub(web.StaticFS, "static")
	server.StaticFS("/static", http.FS(staticFS))

	server.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", gin.H{
			"title": "Main website",
		})
	})
	server.Run(":8080")
}
