package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/lib/pq"
)

type Product struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Price         int      `json:"price"`
	OldPrice      *int     `json:"oldPrice"`
	Image         string   `json:"image"`
	Categories    []string `json:"categories"`
	Year          *int     `json:"year"`
	Material      *string  `json:"material"`
	BladeLengthCM *int     `json:"bladeLengthCm"`
	BladeWidthMM  *int     `json:"bladeWidthMm"`
	Description   *string  `json:"description"`
}

var db *sql.DB

func main() {
	// 🔹 Загружаем .env (если есть)
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found (ok for production)")
	}

	// 🔹 Получаем DATABASE_URL
	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		log.Fatal("❌ DATABASE_URL not set")
	}

	// 🔹 Подключение к БД
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}

	err = db.Ping()
	if err != nil {
		log.Fatal("❌ DB connection failed:", err)
	}

	log.Println("✅ Connected to database")

	// 🔹 Gin
	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins: []string{"*"}, // потом заменишь на фронт
		AllowMethods: []string{"GET", "POST", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Origin", "Content-Type"},
	}))

	// 🔹 Routes
	r.GET("/api/products", getProducts)
	r.POST("/api/products", addProduct)
	r.DELETE("/api/products/:id", deleteProduct)

	// 🔹 PORT (важно для Railway)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Println("🚀 Server running on port", port)
	r.Run(":" + port)
}

// ====================== GET ======================
func getProducts(c *gin.Context) {
	query := `SELECT id, name, price, old_price, image, categories, year, material,
  blade_length_cm, blade_width_mm, description 
  FROM products`

	var where []string
	var args []interface{}
	argIndex := 1

	if search := c.Query("search"); search != "" {
		where = append(where, "name ILIKE $"+strconv.Itoa(argIndex))
		args = append(args, "%"+search+"%")
		argIndex++
	}
	if minP := c.Query("min_price"); minP != "" {
		if p, _ := strconv.Atoi(minP); p > 0 {
			where = append(where, "price >= $"+strconv.Itoa(argIndex))
			args = append(args, p)
			argIndex++
		}
	}
	if maxP := c.Query("max_price"); maxP != "" {
		if p, _ := strconv.Atoi(maxP); p > 0 {
			where = append(where, "price <= $"+strconv.Itoa(argIndex))
			args = append(args, p)
			argIndex++
		}
	}

	if len(where) > 0 {
		query += " WHERE " + joinWhere(where)
	}

	rows, err := db.Query(query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var products []Product

	for rows.Next() {
		var p Product
		var oldPrice, year, bladeLen, bladeWid sql.NullInt64
		var material, desc sql.NullString
		var categories pq.StringArray

		err := rows.Scan(
			&p.ID, &p.Name, &p.Price, &oldPrice, &p.Image, &categories,
			&year, &material, &bladeLen, &bladeWid, &desc,
		)
		if err != nil {
			continue
		}

		p.Categories = categories

		if oldPrice.Valid {
			op := int(oldPrice.Int64)
			p.OldPrice = &op
		}
		if year.Valid {
			y := int(year.Int64)
			p.Year = &y
		}
		if material.Valid {
			p.Material = &material.String
		}
		if bladeLen.Valid {
			bl := int(bladeLen.Int64)
			p.BladeLengthCM = &bl
		}
		if bladeWid.Valid {
			bw := int(bladeWid.Int64)
			p.BladeWidthMM = &bw
		}
		if desc.Valid {
			p.Description = &desc.String
		}

		products = append(products, p)
	}

	c.JSON(http.StatusOK, products)
}

// ====================== POST ======================
func addProduct(c *gin.Context) {
	var p Product

	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	query := `
 INSERT INTO products 
 (id, name, price, old_price, image, categories, year, material, bl


ade_length_cm, blade_width_mm, description)
 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
 `

	_, err := db.Exec(query,
		p.ID, p.Name, p.Price, p.OldPrice, p.Image, pq.Array(p.Categories),
		p.Year, p.Material, p.BladeLengthCM, p.BladeWidthMM, p.Description,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Product added"})
}

// ====================== DELETE ======================
func deleteProduct(c *gin.Context) {
	id := c.Param("id")

	_, err := db.Exec("DELETE FROM products WHERE id=$1", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Deleted"})
}

// ====================== HELPERS ======================
func joinWhere(conditions []string) string {
	s := ""
	for i, cond := range conditions {
		if i > 0 {
			s += " AND "
		}
		s += cond
	}
	return s
}
