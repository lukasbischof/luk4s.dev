package app

import (
	"crypto/subtle"
	"database/sql"
	"fmt"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/basicauth"
	"github.com/lukasbischof/luk4s.dev/app/forum"
	"os"
	"strconv"
)

func MountAdmin(app *fiber.App, db *sql.DB) {
	admin := app.Group("/admin", func(c fiber.Ctx) error {
		c.Accepts("html", "text/html")
		c.Set("X-Content-Type-Options", "nosniff")
		return c.Next()
	})

	admin.Use(basicauth.New(basicauth.Config{
		Authorizer: func(user, password string, _ fiber.Ctx) bool {
			userOk := subtle.ConstantTimeCompare([]byte(user), []byte("admin"))
			passwordOk := subtle.ConstantTimeCompare([]byte(password), []byte(os.Getenv("ADMIN_PASSWORD")))
			return userOk&passwordOk == 1
		},
	}))

	admin.Get("/", func(c fiber.Ctx) error {
		return c.Redirect().To("/admin/forum")
	})

	admin.Get("/forum", func(c fiber.Ctx) error {
		forumEntries, err := GetForumEntries(db)
		if err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
		}

		forumReplies, err := GetAllForumReplies(db)
		if err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
		}

		return c.Render("admin/forum/index", fiber.Map{
			"forumEntries": forumEntries,
			"forumReplies": forumReplies,
		})
	})

	admin.Post("/forum/:id/delete", func(c fiber.Ctx) error {
		id, err := strconv.Atoi(c.Params("id"))
		if err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return err
		}

		if err = DeleteForumEntry(db, id); err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return err
		}

		return c.Redirect().To("/admin/forum")
	})

	admin.Post("/forum/:id/reply", func(c fiber.Ctx) error {
		id, err := strconv.Atoi(c.Params("id"))
		if err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return err
		}

		var reply forum.Reply
		if err := c.Bind().Body(&reply); err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return err
		}

		reply.ForumEntryId = id
		reply.Process()

		if err := reply.Validate(); err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return err
		}

		if err := SaveForumReply(db, &reply); err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return err
		}

		return c.Redirect().To("/admin/forum")
	})
}
