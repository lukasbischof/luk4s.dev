package app

import (
	"database/sql"
	"fmt"
	"html/template"
	"log"
	"os"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/compress"
	"github.com/gofiber/fiber/v3/middleware/etag"
	"github.com/gofiber/fiber/v3/middleware/static"
	"github.com/gofiber/template/pug/v3"
	"github.com/rs/zerolog"
	sqldblogger "github.com/simukti/sqldb-logger"
	"github.com/simukti/sqldb-logger/logadapter/zerologadapter"
	_ "modernc.org/sqlite"
)

func Run() {
	app, db := boot()

	defer func(db *sql.DB) {
		_ = db.Close()
	}(db)

	MountRoot(app, db)
	MountAdmin(app, db)

	app.Use(func(c fiber.Ctx) error {
		return c.
			Status(fiber.StatusNotFound).
			SendString("Sorry can't find that!")
	})

	log.Fatal(app.Listen(":3000", fiber.ListenConfig{
		EnablePrefork: getEnv("PREFORK", "0") == "1",
	}))
}

func boot() (*fiber.App, *sql.DB) {
	engine := pug.New("./views", ".pug")
	engine.AddFunc("formatDateTime", func(t time.Time) template.HTML {
		return template.HTML(t.Format(time.DateTime))
	})
	engine.AddFunc("safeHTML", func(s string) template.HTML {
		return template.HTML(s)
	})

	app := fiber.New(fiber.Config{
		Views:        engine,
		AppName:      "luk4s.dev",
		ViewsLayout:  "layouts/application",
		ServerHeader: "wordprezz",
		TrustProxy:   true,
	})

	app.Use(compress.New(compress.Config{
		Level: compress.LevelBestSpeed,
	}))

	app.Use(etag.New())
	app.Use(func(c fiber.Ctx) error {
		c.Accepts("html", "text/html")
		return c.Next()
	})
	app.Use("/public", static.New("./public", static.Config{
		Compress: true,
		Browse:   os.Getenv("APP_ENV") == "development",
	}))

	db := connectDB()
	err := InitializeDatabase(db)
	if err != nil {
		log.Fatal(err)
	} else {
		fmt.Println("Database initialized")
	}

	return app, db
}

func connectDB() *sql.DB {
	dataSourceName := getEnv("APP_DB", "./luk4s.db")
	db, err := sql.Open("sqlite", dataSourceName)
	if err != nil {
		_ = fmt.Errorf("cannot open database")
		log.Fatal(err)
	}

	loggerAdapter := zerologadapter.New(zerolog.New(os.Stdout))
	db = sqldblogger.OpenDriver(dataSourceName, db.Driver(), loggerAdapter)
	if err = db.Ping(); err != nil {
		_ = fmt.Errorf("cannot reach database")
		log.Fatal(err)
	}

	// SQLite doesn't handle concurrent connections well; serialize all access
	db.SetMaxOpenConns(1)

	if _, err = db.Exec("PRAGMA journal_mode=WAL"); err != nil {
		log.Fatal("failed to enable WAL mode:", err)
	}
	if _, err = db.Exec("PRAGMA busy_timeout=5000"); err != nil {
		log.Fatal("failed to set busy timeout:", err)
	}

	return db
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if len(value) == 0 {
		return fallback
	}
	return value
}
