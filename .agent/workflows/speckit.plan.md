---
description: Create a technical implementation plan from an approved specification
---

# Speckit Plan Workflow

This workflow translates an approved specification into a detailed technical implementation plan.

## Prerequisites

- Approved specification document (`specs/{feature-name}.md`)
- Understanding of project architecture (ARCHITECTURE.md)
- Familiarity with coding standards (DEVELOPMENT.md)

## Steps

1. **Review Approved Specification**
   - Read the approved spec thoroughly
   - Clarify any remaining questions with user if needed

2. **Analyze Technical Requirements**
   - Identify affected modules and their boundaries
   - Determine data model changes
   - Plan API endpoint structure
   - Consider inter-module communication (sync vs async via Redis Pub/Sub)

3. **Create Implementation Plan**
   - Create `implementation_plan.md` in the artifacts directory
   - Follow the standard format with components, files, and verification plan
   - Group changes by module (iam, quest, gamification, etc.)

4. **Implementation Plan Template**

   ```markdown
   # {Feature Name} Implementation Plan
   
   ## Overview
   Brief technical summary of the implementation approach.
   
   ## Proposed Changes
   
   ### Backend ({Module Name})
   
   #### [NEW] {filename}.go
   - Description of new file purpose
   
   #### [MODIFY] {filename}.go
   - Description of changes
   
   ### Frontend ({Feature Name})
   
   #### [NEW] {filename}.tsx
   - Description of new component
   
   ## Database Changes
   - New tables/columns
   - Migration considerations
   
   ## API Contract
   - Request/response formats
   - Error codes
   
   ## Event Flow (if applicable)
   - Events published to Redis Pub/Sub
   - Event handlers in other modules
   
   ## Verification Plan
   
   ### Automated Tests
   - Unit tests for services
   - Integration tests for API endpoints
   
   ### Manual Verification
   - Steps to verify functionality
   - Multi-tenancy isolation checks
   ```

5. **Validate Against Rules**
   - Ensure TenantID filtering on all queries
   - Verify module isolation (no cross-module imports)
   - Check that feedback loop (Toast) is planned for state changes
   - Confirm no `any` types in TypeScript, explicit types in Go

6. **Request Plan Approval**
   - Use `notify_user` with `PathsToReview` pointing to the plan
   - Set `BlockedOnUser: true`
   - Do NOT proceed to implementation without approval

## Gate

✅ **Implementation plan must map to existing modules**  
✅ **Plan must include TenantID scoping strategy**  
✅ **No implementation without approved plan**
