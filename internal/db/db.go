package db

import (
	"fmt"
	"log"
	"time"

	mysqlDriver "github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"retailer/config"
)

var connection *gorm.DB

// Connect initializes the database connection using MySQL driver.
func Connect() *gorm.DB {
	if connection != nil {
		return connection
	}
	cfg := config.Get()

	driverCfg := &mysqlDriver.Config{
		User:                 cfg.DBUser,
		Passwd:               cfg.DBPassword,
		Net:                  "tcp",
		Addr:                 fmt.Sprintf("%s:%s", cfg.DBHost, cfg.DBPort),
		DBName:               cfg.DBName,
		AllowNativePasswords: true,
		Params:               map[string]string{"charset": "utf8mb4"},
		ParseTime:            true,
		Loc:                  time.Local,
	}
	dsn := driverCfg.FormatDSN()

	gormCfg := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	}
	conn, err := gorm.Open(mysql.Open(dsn), gormCfg)
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}
	// Set connection pool
	sqlDB, err := conn.DB()
	if err != nil {
		log.Fatalf("failed to get sql db: %v", err)
	}
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(25)
	sqlDB.SetConnMaxLifetime(5 * time.Minute)

	connection = conn
	return connection
}

// Get returns existing DB connection, connecting if necessary.
func Get() *gorm.DB {
	if connection == nil {
		return Connect()
	}
	return connection
}
