package handlers

import (
	"back-end/internal/redBlack"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func FindNode(tree *redBlack.RBTree) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid node ID"})
			return
		}

		node := tree.FindNode(id)
		if node == nil || node == tree.NilNode {
			c.JSON(http.StatusNotFound, gin.H{"error": "Node not found"})
			return
		}
		total, red, black := tree.GetTreeStats()
		c.JSON(http.StatusOK, gin.H{
			"message": "Found",
			"node":    tree.ToJsonNode(node),
			"stats": gin.H{
				"total_nodes": total,
				"red_nodes":   red,
				"black_nodes": black,
			},
		})
	}
}

func AddNode(tree *redBlack.RBTree) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid node ID"})
			return
		}

		var req struct {
			Data string `json:"data"`
		}
		if err := c.BindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
			return
		}
		node := tree.FindNode(id)
		if node != tree.NilNode {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Node with this ID already exists"})
			return
		}
		tree.Insert(id, req.Data)
		total, red, black := tree.GetTreeStats()
		node = tree.FindNode(id)
		c.JSON(http.StatusOK, gin.H{
			"message": "Added",
			"node":    tree.ToJsonNode(node),
			"stats": gin.H{
				"total_nodes": total,
				"red_nodes":   red,
				"black_nodes": black,
			},
		})
	}
}

func RemoveNode(tree *redBlack.RBTree) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid node ID"})
			return
		}

		n := tree.FindNode(id)
		if n == tree.NilNode {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid node ID"})
			return
		}

		tree.RemoveNode(n)
		total, red, black := tree.GetTreeStats()
		c.JSON(http.StatusOK, gin.H{
			"message": "Removed",
			"stats": gin.H{
				"total_nodes": total,
				"red_nodes":   red,
				"black_nodes": black,
			},
		})
	}
}

func EditNode(tree *redBlack.RBTree) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid node ID"})
			return
		}

		var req struct {
			Data string `json:"data"`
		}
		if err := c.BindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
			return
		}

		node := tree.FindNode(id)
		if node == tree.NilNode {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Node with this ID does not exist"})
			return
		}
		tree.Insert(id, req.Data)

		node = tree.FindNode(id)
		c.JSON(http.StatusOK, gin.H{
			"message": "Added",
			"node":    tree.ToJsonNode(node),
		})
	}
}

func FindRoot(tree *redBlack.RBTree) gin.HandlerFunc {
	return func(c *gin.Context) {
		node := tree.Root
		if node == nil || node == tree.NilNode {
			c.JSON(http.StatusNotFound, gin.H{"error": "Root node not found"})
			return
		}
		total, red, black := tree.GetTreeStats()
		c.JSON(http.StatusOK, gin.H{
			"message": "Found Root",
			"node":    tree.ToJsonNode(node),
			"stats": gin.H{
				"total_nodes": total,
				"red_nodes":   red,
				"black_nodes": black,
			},
		})
	}
}

func FillRandom(tree *redBlack.RBTree) gin.HandlerFunc {
	return func(c *gin.Context) {
		tree.FillRandom(1000)
		node := tree.Root
		if node == nil || node == tree.NilNode {
			c.JSON(http.StatusNotFound, gin.H{"error": "Root node not found"})
			return
		}
		total, red, black := tree.GetTreeStats()
		c.JSON(http.StatusOK, gin.H{
			"message": "Generated Random Tree",
			"node":    tree.ToJsonNode(node),
			"stats": gin.H{
				"total_nodes": total,
				"red_nodes":   red,
				"black_nodes": black,
			},
		})
	}
}
func Clear(tree *redBlack.RBTree) gin.HandlerFunc {
	return func(c *gin.Context) {
		*tree = *redBlack.NewRBTree()

		c.JSON(http.StatusOK, gin.H{
			"message": "Tree cleared",
			"stats": gin.H{
				"total_nodes": 0,
				"red_nodes":   0,
				"black_nodes": 0,
			},
		})
	}
}
