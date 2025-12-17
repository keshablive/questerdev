---
description: Review specification for ambiguities and ask clarifying questions
---

# Speckit Clarify Workflow

This workflow triggers a "quizzing mode" to review specifications for ambiguities and refine them through targeted questions.

## Purpose

- Identify gaps in specifications
- Clarify edge cases and error scenarios
- Refine acceptance criteria
- Ensure multi-tenancy considerations are addressed
- Validate alignment with existing architecture

## When to Use

- After `/speckit.specify` creates initial specification
- Before proceeding to `/speckit.plan`
- When specification seems incomplete
- When requirements are ambiguous

## Steps

1. **Load Current Specification**
   - Read the spec from `specs/{feature-name}.md`
   - Review all sections thoroughly

2. **Identify Ambiguities**

   Check for completeness in these areas:

   **User Stories:**
   - Are all user types identified?
   - Are edge cases covered?
   - Are error scenarios defined?

   **Data Requirements:**
   - Are all entities clearly defined?
   - Are relationships specified?
   - Is multi-tenancy (TenantID) considered?

   **API Contracts:**
   - Are request/response formats defined?
   - Are error codes specified?
   - Is pagination considered for lists?

   **Integration Points:**
   - Which of the 9 modules are affected?
   - Are events needed for the feedback loop?
   - Are there cross-module dependencies?

3. **Generate Clarifying Questions**

   Format questions clearly and specifically:

   ```markdown
   ## Clarification Needed

   1. **User Roles**: Which user roles should have access to this feature?
      - Options: Admin, Moderator, Instructor, Player, Partner

   2. **Edge Case**: What should happen if [specific scenario]?
      - Option A: [behavior]
      - Option B: [behavior]

   3. **Multi-Tenancy**: Should this data be:
      - [ ] Tenant-scoped (visible only within tenant)
      - [ ] Global (shared across tenants)

   4. **Feedback Loop**: Which events should trigger Toast notifications?
      - [ ] Create action
      - [ ] Update action
      - [ ] Delete action
   ```

4. **Request User Input**
   - Use `notify_user` to present questions
   - Set `BlockedOnUser: true`
   - Wait for answers before updating spec

5. **Update Specification**
   - Incorporate answers into the spec
   - Re-run clarification if new ambiguities arise
   - Mark spec as "Clarified" when complete

## Quester-Specific Questions

Always verify:

- [ ] TenantID scoping strategy defined
- [ ] Affected modules from the 9 domains identified
- [ ] Feedback loop (Toast) triggers specified
- [ ] Event bus events defined (if cross-module)
- [ ] Permission requirements specified

## Gate

✅ **Specification must be clarified before planning**  
✅ **All TenantID scoping must be explicit**  
✅ **Feedback loop triggers must be defined**
