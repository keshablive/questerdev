---
description: Break down an implementation plan into numbered, testable tasks
---

# Speckit Tasks Workflow

This workflow breaks down an approved implementation plan into small, numbered, testable tasks.

## Prerequisites

- Approved implementation plan (`implementation_plan.md`)
- Understanding of the feature implementation order from DEVELOPMENT.md

## Steps

1. **Review Approved Plan**
   - Read through the approved implementation plan
   - Identify all components that need to be created/modified

2. **Apply Feature Implementation Order**
   Follow the standard order from DEVELOPMENT.md:

   **Backend (Go):**
   1. Model → `modules/{name}/models/{name}.go`
   2. Repository → `modules/{name}/repositories/{name}_repository.go`
   3. Service → `modules/{name}/services/{name}_service.go`
   4. Controller → `modules/{name}/controllers/{name}_controller.go`
   5. Routes → `modules/{name}/routes/routes.go`

   **Frontend (React Native):**
   6. Types → `domain/{name}/types/{name}.ts`
   7. Service → `domain/{name}/logic/{name}.service.ts`
   8. UI → `app/{name}.tsx`

3. **Create Task List**
   - Update `task.md` artifact with numbered tasks
   - Each task should be independently testable
   - Include specific files and functions

4. **Task List Format**

   ```markdown
   # {Feature Name} Tasks
   
   ## Backend Tasks
   
   - [ ] 1. Create `{Entity}` model with TenantID field
     - File: `modules/{module}/models/{entity}.go`
     - Include: fields, validation, GORM tags
   
   - [ ] 2. Create `{Entity}Repository` with CRUD operations
     - File: `modules/{module}/repositories/{entity}_repository.go`
     - All queries must filter by TenantID
   
   - [ ] 3. Create `{Entity}Service` with business logic
     - File: `modules/{module}/services/{entity}_service.go`
     - Include: validation, error handling, event publishing
   
   - [ ] 4. Create `{Entity}Controller` HTTP handlers
     - File: `modules/{module}/controllers/{entity}_controller.go`
     - Include: input validation, error responses
   
   - [ ] 5. Register routes
     - File: `modules/{module}/routes/routes.go`
   
   ## Frontend Tasks
   
   - [ ] 6. Define TypeScript types
     - File: `domain/{feature}/types/{entity}.ts`
   
   - [ ] 7. Create API service
     - File: `domain/{feature}/logic/{entity}.service.ts`
   
   - [ ] 8. Build UI component
     - File: `app/{route}.tsx`
   
   ## Testing Tasks
   
   - [ ] 9. Write unit tests for service
   - [ ] 10. Write integration tests for API
   - [ ] 11. Verify multi-tenancy isolation
   - [ ] 12. Test feedback loop (Toast notifications)
   ```

5. **Validate Task Granularity**
   - Each task should be completable in a single focused session
   - Tasks should have clear "done" criteria
   - Dependencies between tasks should be clear

6. **Update task.md and Proceed**
   - Write tasks to `task.md` artifact
   - Mark as `[ ]` uncompleted
   - Ready for `/speckit.implement`

## Gate

✅ **Each task must be independently testable**  
✅ **Tasks must follow the implementation order**  
✅ **All tasks must have TenantID considerations**
