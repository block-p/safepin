package db

import (
	"context"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var dbLog log.Logger = *log.New(os.Stdout, "DB : ", log.LstdFlags)

type DB struct {
	dbObject *gorm.DB
	ctx      context.Context
	types    []any
}

func (db *DB) GetDB() *gorm.DB {
	return db.dbObject

}

func NewDb(ctx context.Context, types []any) *DB {
	dsn := os.Getenv("dsn")
	if dsn == "" {
		dbLog.Fatal("dan is empty")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		dbLog.Fatal("database can not connected. ", err)
	}
	dbLog.Println("databse intilized.")

	return &DB{
		dbObject: db,
		ctx:      context.Background(),
		types:    types,
	}
}

func (db *DB) AddTable(Type struct{}) {
	db.types = append(db.types, Type)
	dbLog.Println("add new table to DB.")
}

func (db *DB) MigrateAll() {
	dbLog.Println("Migrating all tables.")
	for _, v := range db.types {

		if err := db.dbObject.AutoMigrate(v); err != nil {
			dbLog.Println("cant migrate table. task continued.")
		}
	}
	dbLog.Println("All tables migrated to db.")
}
