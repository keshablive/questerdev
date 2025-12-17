---
description: Cross-check files for inconsistencies and constitutional compliance
---

# Speckit Analyze Workflow

This workflow analyzes code and documentation for inconsistencies and validates adherence to constitutional principles.

## Purpose

- Detect violations of project rules
- Find inconsistencies between code and documentation
- Verify multi-tenancy compliance
- Check architectural boundary violations
- Identify security issues

## When to Use

- Before code review / PR submission
- After major implementation work
- During periodic code audits
- When onboarding to understand codebase

## Steps

1. **Define Analysis Scope**
   - Identify files/modules to analyze
   - Focus on recently changed code
   - Or analyze specific module thoroughly

2. **Constitutional Compliance Checks**

   **Critical Rules (NEVER VIOLATE):**

   ```go
   // Check: All queries filter by TenantID
   // ❌ VIOLATION
   db.Where("id = ?", id).First(&model)
   
   // ✅ COMPLIANT
   db.Where("tenant_id = ? AND id = ?", tenantID, id).First(&model)
   ```

   ```typescript
   // Check: No 'any' types
   // ❌ VIOLATION
   function process(data: any) { }
   
   // ✅ COMPLIANT
   function process(data: ProcessInput): ProcessOutput { }
   ```

   ```go
   // Check: Context as first parameter
   // ❌ VIOLATION
   func (s *Service) Create(input Input) (*Entity, error)
   
   // ✅ COMPLIANT
   func (s *Service) Create(ctx context.Context, input Input) (*Entity, error)
   ```

3. **Run Analysis Commands**

   // turbo
   **Go Analysis:**

   ```bash
   cd server && go vet ./...
   cd server && go fmt ./...
   ```

   // turbo
   **TypeScript Analysis:**

   ```bash
   cd client && npm run lint
   ```

   // turbo
   **TenantID Check:**

   ```bash
   grep -r "\.Where\|\.Find\|\.First\|\.Delete" server/internal/modules --include="*.go" | grep -v "tenant_id"
   ```

4. **Architectural Boundary Checks**

   **Module Isolation:**
   - Modules should NOT import other modules directly
   - Use `grep_search` to find cross-module imports:

   ```
   # Find violations like: import "quester/internal/modules/quest" in iam module
   ```

   **Database Joins:**
   - NO cross-module SQL joins allowed
   - Each module owns its data

5. **Security Analysis**

   **Sensitive Data Logging:**

   ```bash
   grep -r "password\|token\|secret\|apiKey" server/ --include="*.go" | grep -i "log\|print"
   ```

   **Input Validation:**
   - Check all controllers validate input
   - Verify sanitization before database operations

6. **Generate Analysis Report**

   ```markdown
   # Analysis Report: {Module/Feature}

   ## Summary
   - Files analyzed: X
   - Violations found: Y
   - Warnings: Z

   ## Critical Violations

   ### 1. Missing TenantID Filter
   - File: `modules/quest/repositories/quest_repository.go:45`
   - Issue: Query without tenant_id filter
   - Fix: Add `Where("tenant_id = ?", tenantID)`

   ## Warnings

   ### 1. Missing Error Context
   - File: `modules/iam/services/user_service.go:78`
   - Issue: Error returned without wrapping
   - Fix: Use `fmt.Errorf("failed to create user: %w", err)`

   ## Recommendations
   - Add unit test for XYZ
   - Consider caching for frequently accessed data
   ```

7. **Address Findings**
   - Fix critical violations immediately
   - Create tasks for non-critical issues
   - Update documentation if needed

## Automated Checks

Add these to pre-commit hooks:

```yaml
# .pre-commit-config.yaml
- repo: local
  hooks:
    - id: tenant-id-check
      name: Check TenantID filtering
      entry: bash -c 'grep -r "\.First\|\.Find" --include="*.go" | grep -v tenant_id && exit 1 || exit 0'
      language: system
```

## Gate

✅ **No critical violations in code**  
✅ **All queries scoped by TenantID**  
✅ **No cross-module imports**  
✅ **No sensitive data in logs**
