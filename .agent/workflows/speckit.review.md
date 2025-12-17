---
description: Review code against requirements baseline and track remediation
---

# Speckit Review Workflow

This workflow provides structured code review against project standards and tracks remediation of findings.

## Purpose

- Systematically review code changes
- Validate against specification and plan
- Check constitutional compliance
- Track and remediate findings
- Document review decisions

## When to Use

- Before merging pull requests
- After `/speckit.implement` completes
- During code audit sessions
- When reviewing external contributions

## Steps

1. **Prepare Review Context**
   - Load relevant specification (`specs/{feature}.md`)
   - Load implementation plan (`implementation_plan.md`)
   - Review task list (`task.md`)

2. **Review Checklist**

   **Functionality:**
   - [ ] Implementation matches specification
   - [ ] All acceptance criteria met
   - [ ] Edge cases handled
   - [ ] Error scenarios covered

   **Code Quality:**
   - [ ] Follows naming conventions (PascalCase/camelCase)
   - [ ] Functions under 50 lines
   - [ ] No duplicate code
   - [ ] Clear variable names

   **Security (Critical):**
   - [ ] TenantID filter on ALL queries
   - [ ] Input validation present
   - [ ] No sensitive data logged
   - [ ] Parameterized queries used
   - [ ] Proper authorization checks

   **Architecture:**
   - [ ] Module boundaries respected
   - [ ] No cross-module imports
   - [ ] Events published for side effects
   - [ ] Context propagation correct

   **Testing:**
   - [ ] Unit tests present (70%+ coverage)
   - [ ] Integration tests for APIs
   - [ ] Multi-tenancy isolation tested

   **Feedback Loop:**
   - [ ] Toast notifications for state changes
   - [ ] Events published to Redis Pub/Sub
   - [ ] WebSocket updates configured

3. **Document Findings**

   ```markdown
   # Code Review: {Feature/PR}

   ## Review Summary
   - Reviewer: [Name/AI Agent]
   - Date: YYYY-MM-DD
   - Files reviewed: X
   - Status: ✅ Approved / ⚠️ Changes Requested / ❌ Rejected

   ## Findings

   ### Critical (Must Fix)

   | ID | File | Line | Issue | Recommendation |
   |----|------|------|-------|----------------|
   | C1 | repo.go | 45 | Missing TenantID | Add tenant filter |

   ### Suggestions (Optional)

   | ID | File | Line | Suggestion |
   |----|------|------|------------|
   | S1 | service.go | 78 | Consider caching |

   ## Remediation Tracking

   - [ ] C1: Fixed in commit abc123
   - [ ] S1: Deferred to future sprint
   ```

4. **Track Remediation**
   - Assign findings to tasks
   - Verify fixes address root cause
   - Re-review after changes
   - Update tracking document

5. **Final Approval**
   - All critical findings resolved
   - Documentation updated if needed
   - Tests passing
   - Ready for merge

## Quick Review Commands

// turbo

```bash
# Check for TenantID compliance
grep -rn "\.First\|\.Find\|\.Where" server/internal/modules --include="*.go" | head -20

# Check for any types in TypeScript
grep -rn ": any" client/domain --include="*.ts" --include="*.tsx"

# Check import violations
grep -rn "internal/modules" server/internal/modules --include="*.go" | grep -v "^[^:]*:[^:]*:\s*package"
```

## Gate

✅ **All critical findings resolved**  
✅ **TenantID compliance verified**  
✅ **Tests passing**  
✅ **Feedback loop implemented**
