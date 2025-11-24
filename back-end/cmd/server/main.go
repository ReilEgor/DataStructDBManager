package main

import (
	"back-end/internal/handlers"
	"encoding/json"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"back-end/internal/redBlack"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)

	r := gin.New()
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	tree := redBlack.NewRBTree()

	data, err := os.ReadFile("/app/data/tree.json")
	if err != nil {
		if !os.IsNotExist(err) {
			log.Printf("Ошибка чтения tree.json: %v", err)
		}
	} else {
		if len(data) > 0 {
			if err := json.Unmarshal(data, tree); err != nil {
				log.Printf("Ошибка загрузки дерева: %v. Начинаем с пустого.", err)
			}
		}
	}

	go func() {
		<-ch
		data, err := json.MarshalIndent(tree, "", "  ")
		if err != nil {
			log.Printf("Failed to marshal tree: %v", err)
			return
		}
		if err := os.WriteFile("/app/data/tree.json", data, 0644); err != nil {
			log.Printf("Failed to save tree: %v", err)
		}
		log.Printf("Tree JSON:\n%s", string(data))
		os.Exit(0)
	}()
	api := r.Group("/api")
	{
		nodes := api.Group("/nodes")
		{
			nodes.GET("/:id", handlers.FindNode(tree))
			nodes.GET("/root", handlers.FindRoot(tree))
			nodes.POST("/:id", handlers.AddNode(tree))
			nodes.POST("/edit/:id", handlers.EditNode(tree))
			nodes.DELETE("/:id", handlers.RemoveNode(tree))
			nodes.DELETE("/clear", handlers.Clear(tree))
			nodes.GET("/fillRandom", handlers.FillRandom(tree))
		}
	}

	log.Println("Server starting on :8080")
	r.Run(":8080")
}
