package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Struktur Klub Bola
type Klub struct {
	ID      uint   `gorm:"primaryKey" json:"id"`
	Nama    string `json:"nama"`
	Stadion string `json:"stadion"`
	Kota    string `json:"kota"`
	Pelatih string `json:"pelatih"`
}

// Nama tabel custom
func (Klub) TableName() string {
	return "klubs"
}

var db *gorm.DB

func main() {
	// Koneksi DB
	dsn := "host=host.docker.internal user=postgres password=123456 dbname=club-db port=5433 sslmode=disable TimeZone=Asia/Shanghai"
	var err error
	db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("Gagal konek ke PostgreSQL: " + err.Error())
	}

	// Ping
	sqlDB, _ := db.DB()
	if err := sqlDB.Ping(); err != nil {
		panic("PostgreSQL tidak merespons: " + err.Error())
	}

	// AutoMigrate
	if err := db.AutoMigrate(&Klub{}); err != nil {
		panic("Gagal migrasi tabel Klub")
	}

	// Setup Router
	router := gin.Default()

	// Routing API Klub Bola
	router.GET("/klub", getAllKlub)
	router.GET("/klub/:id", getKlubByID)
	router.POST("/klub", createKlub)
	router.PUT("/klub/:id", updateKlub)
	router.DELETE("/klub/:id", deleteKlub)

	// Jalankan server
	router.Run(":8080")
}

// Handler GET semua klub
func getAllKlub(c *gin.Context) {
	var klubs []Klub
	db.Find(&klubs)
	c.JSON(http.StatusOK, klubs)
}

// Handler GET klub berdasarkan ID
func getKlubByID(c *gin.Context) {
	id := c.Param("id")
	var klub Klub
	if err := db.First(&klub, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Klub tidak ditemukan"})
		return
	}
	c.JSON(http.StatusOK, klub)
}

// Handler POST klub baru
func createKlub(c *gin.Context) {
	var klub Klub
	if err := c.ShouldBindJSON(&klub); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	db.Create(&klub)
	c.JSON(http.StatusCreated, klub)
}

// Handler PUT update klub
func updateKlub(c *gin.Context) {
	id := c.Param("id")
	var klub Klub

	if err := db.First(&klub, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Klub tidak ditemukan"})
		return
	}

	var input Klub
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	klub.Nama = input.Nama
	klub.Stadion = input.Stadion
	klub.Kota = input.Kota
	klub.Pelatih = input.Pelatih
	db.Save(&klub)

	c.JSON(http.StatusOK, klub)
}

// Handler DELETE klub
func deleteKlub(c *gin.Context) {
	id := c.Param("id")
	var klub Klub

	if err := db.First(&klub, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Klub tidak ditemukan"})
		return
	}

	db.Delete(&klub)
	c.JSON(http.StatusOK, gin.H{"message": "Klub berhasil dihapus"})
}
