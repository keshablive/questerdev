package routes

import (
	"quester/internal/modules/social/controllers"
	"quester/internal/shared/middleware"

	"github.com/gofiber/fiber/v2"
)

// Register registers all social module routes
func Register(
	app *fiber.App,
	authMiddleware fiber.Handler,
	postController *controllers.PostController,
	commentController *controllers.CommentController,
	likeController *controllers.LikeController,
	followController *controllers.FollowController,
) {
	social := app.Group("/api/v1/social")

	// ========================================
	// Posts
	// ========================================
	posts := social.Group("/posts", authMiddleware)
	posts.Get("/", postController.GetFeed)
	posts.Post("/", postController.Create)
	posts.Get("/:id", postController.GetByID)
	posts.Put("/:id", postController.Update)
	posts.Delete("/:id", postController.Delete)

	// Comments on posts
	posts.Get("/:postId/comments", commentController.ListByPost)
	posts.Post("/:postId/comments", commentController.Create)

	// Likes on posts
	posts.Post("/:postId/like", likeController.TogglePostLike)

	// ========================================
	// Comments
	// ========================================
	comments := social.Group("/comments", authMiddleware)
	comments.Put("/:id", commentController.Update)
	comments.Delete("/:id", commentController.Delete)
	comments.Post("/:commentId/like", likeController.ToggleCommentLike)

	// ========================================
	// Users (posts by user, follow)
	// ========================================
	users := social.Group("/users", authMiddleware)
	users.Get("/:userId/posts", postController.GetByUser)
	users.Post("/:userId/follow", followController.Follow)
	users.Delete("/:userId/follow", followController.Unfollow)
	users.Get("/:userId/followers", followController.GetFollowers)
	users.Get("/:userId/following", followController.GetFollowing)
	users.Get("/:userId/follow-counts", followController.GetCounts)

	// ========================================
	// Admin (requires admin role)
	// ========================================
	admin := social.Group("/admin", authMiddleware, middleware.RequireAdmin())
	admin.Put("/posts/:id/hide", postController.Hide)
	admin.Put("/comments/:id/hide", commentController.Hide)
}
