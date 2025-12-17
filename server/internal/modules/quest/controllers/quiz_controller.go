package controllers

import (
	"quester/internal/modules/quest/services"
	"quester/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// QuizController handles quiz-related HTTP requests
type QuizController struct {
	quizService *services.QuizService
}

// NewQuizController creates a new quiz controller
func NewQuizController(quizService *services.QuizService) *QuizController {
	return &QuizController{
		quizService: quizService,
	}
}

// SubmitQuiz handles POST /quests/:questId/steps/:stepId/quiz
func (c *QuizController) SubmitQuiz(ctx *fiber.Ctx) error {
	tenantID, err := uuid.Parse(ctx.Locals("tenantID").(string))
	if err != nil {
		return response.BadRequest(ctx, "invalid tenant ID")
	}

	userID, err := uuid.Parse(ctx.Locals("userID").(string))
	if err != nil {
		return response.BadRequest(ctx, "invalid user ID")
	}

	questID, err := uuid.Parse(ctx.Params("questId"))
	if err != nil {
		return response.BadRequest(ctx, "Invalid quest ID")
	}

	stepID, err := uuid.Parse(ctx.Params("stepId"))
	if err != nil {
		return response.BadRequest(ctx, "Invalid step ID")
	}

	var input services.SubmitQuizInput
	if err := ctx.BodyParser(&input); err != nil {
		return response.BadRequest(ctx, "Invalid request body")
	}

	if len(input.Answers) == 0 {
		return response.BadRequest(ctx, "At least one answer is required")
	}

	result, err := c.quizService.SubmitQuiz(ctx.Context(), tenantID, userID, questID, stepID, &input)
	if err != nil {
		return response.Error(ctx, err)
	}

	return response.Success(ctx, result)
}

// GetQuizQuestions handles GET /quests/:questId/steps/:stepId/quiz
func (c *QuizController) GetQuizQuestions(ctx *fiber.Ctx) error {
	tenantID, err := uuid.Parse(ctx.Locals("tenantID").(string))
	if err != nil {
		return response.BadRequest(ctx, "invalid tenant ID")
	}

	questID, err := uuid.Parse(ctx.Params("questId"))
	if err != nil {
		return response.BadRequest(ctx, "Invalid quest ID")
	}

	stepID, err := uuid.Parse(ctx.Params("stepId"))
	if err != nil {
		return response.BadRequest(ctx, "Invalid step ID")
	}

	questions, err := c.quizService.GetQuizQuestions(ctx.Context(), tenantID, questID, stepID)
	if err != nil {
		return response.Error(ctx, err)
	}

	return response.Success(ctx, fiber.Map{
		"questions": questions,
	})
}
