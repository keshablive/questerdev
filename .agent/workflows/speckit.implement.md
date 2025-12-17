---
description: Implement tasks from the task list incrementally
---

# Speckit Implement Workflow

This workflow executes tasks from the task list incrementally, with verification at each step.

## Prerequisites

- Approved specification (`specs/{feature-name}.md`)
- Approved implementation plan (`implementation_plan.md`)
- Task list in `task.md`

## Steps

1. **Select Next Task**
   - Read `task.md` to find next uncompleted task
   - Mark task as `[/]` (in progress)
   - Update `task_boundary` with current task

2. **Implement Following Critical Rules**

   **Multi-Tenancy (MANDATORY):**

   ```go
   // ✅ CORRECT - Always filter by TenantID
   db.Where("tenant_id = ? AND id = ?", tenantID, id).First(&model)
   ```

   **Error Handling (Go):**

   ```go
   if err := s.repo.Create(ctx, entity); err != nil {
       return nil, fmt.Errorf("failed to create: %w", err)
   }
   ```

   **Type Safety (TypeScript):**

   ```typescript
   // ✅ CORRECT - Explicit types, no 'any'
   async function getUser(id: string): Promise<User> {
       return apiClient.get<User>(`/api/v1/users/${id}`);
   }
   ```

   **Context Propagation:**

   ```go
   // ✅ CORRECT - context.Context as first parameter
   func (s *Service) Create(ctx context.Context, input CreateInput) (*Entity, error)
   ```

3. **Code Quality Checks**
   // turbo
   - Run `go fmt` on Go files
   - Run `go vet` on Go files
   - Check for lint errors
   - Verify no sensitive data logged

4. **Verify Task Completion**
   - Write tests for the implemented code
   - Run tests to verify functionality
   - Check TenantID isolation
   - Verify feedback loop if state changes

5. **Update Progress**
   - Mark task as `[x]` completed in `task.md`
   - Update `task_boundary` summary
   - Repeat from step 1 for next task

6. **Handle Issues**
   - If implementation reveals plan gaps, return to PLANNING mode
   - If blocked, use `notify_user` to ask for clarification
   - Document any deviations from the plan

## Pre-Commit Checklist

Before completing implementation:

- [ ] `tenant_id` filter on ALL database queries
- [ ] Toast notification on state changes
- [ ] Input validation (client + server)
- [ ] Error handling (no panics in Go)
- [ ] No `any` types in TypeScript
- [ ] Context propagation in Go functions
- [ ] No secrets in code
- [ ] Tests pass

## Final Verification

After all tasks complete:

1. Create `walkthrough.md` documenting:
   - Changes made
   - What was tested
   - Validation results
   - Screenshots/recordings if applicable

2. Request final review via `notify_user`

## Gate

✅ **All queries filter by TenantID**  
✅ **Feedback loop implemented for state changes**  
✅ **Tests pass with 70%+ coverage**  
✅ **Walkthrough created with proof of work**
