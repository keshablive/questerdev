---
description: Create a structured specification for a new feature or change
---

# Speckit Specify Workflow

This workflow creates a structured specification document that defines **what** needs to be built and **why**.

## Prerequisites

- Clear understanding of the feature/change request
- Access to relevant documentation (CONSTITUTION.md, ARCHITECTURE.md, DEVELOPMENT.md)

## Steps

1. **Analyze the Request**
   - Understand the user's requirements thoroughly
   - Identify which of the 9 domain modules are affected (iam, quest, gamification, lms, social, streaming, marketplace, messaging, notification)
   - Reference CONSTITUTION.md for feature context

2. **Research Existing Code**
   - Use `grep_search` and `find_by_name` to understand existing patterns
   - Review related models, services, and controllers
   - Check for similar implementations in other modules

3. **Create Specification Document**
   - Create `specs/{feature-name}.md` in the project root
   - Document user journeys and expected outcomes
   - Define acceptance criteria
   - Identify edge cases and error scenarios
   - Note any multi-tenancy considerations (TenantID scoping)

4. **Specification Template**

   ```markdown
   # Feature: {Feature Name}
   
   ## Overview
   Brief description of what this feature does and why it's needed.
   
   ## User Stories
   - As a [user type], I want [action], so that [benefit]
   
   ## Acceptance Criteria
   - [ ] Criterion 1
   - [ ] Criterion 2
   
   ## Affected Modules
   - `modules/{module}` - Description of changes
   
   ## Data Requirements
   - New entities, fields, relationships
   
   ## API Endpoints
   - `POST /api/v1/...` - Description
   
   ## Multi-Tenancy Considerations
   - How TenantID scoping applies
   
   ## Edge Cases
   - Edge case 1
   - Edge case 2
   
   ## Open Questions
   - Questions requiring clarification
   ```

5. **Request Review**
   - Use `notify_user` to request specification approval
   - Do NOT proceed to planning without approval

## Gate

✅ **No code changes without approved specification**
