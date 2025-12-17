---
description: Establish and document foundational principles and standards for the project
---

# Speckit Constitution Workflow

This workflow establishes the foundational principles, coding standards, and governance rules for the project.

## Purpose

The constitution serves as the "source of truth" for:

- Code quality standards
- Testing requirements
- User experience consistency
- Performance requirements
- Security mandates
- Architectural rules

## When to Use

- Starting a new project
- Onboarding new team members or AI agents
- Reviewing/updating project standards
- Ensuring AI agents follow project rules

## Steps

1. **Review Existing Documentation**
   - Check for existing constitution files (CONSTITUTION.md, rules.md)
   - Review ARCHITECTURE.md and DEVELOPMENT.md
   - Identify any gaps or outdated standards

2. **Core Areas to Document**

   **Code Quality:**
   - Linting rules (gofmt, ESLint)
   - Naming conventions
   - File organization
   - Import ordering
   - Comment standards

   **Security Mandates:**
   - Multi-tenancy requirements (TenantID)
   - Input validation rules
   - Authentication/authorization patterns
   - Secret management
   - Logging restrictions (no PII)

   **Testing Standards:**
   - Coverage requirements (70%+)
   - Test file locations
   - Testing patterns (unit, integration, e2e)

   **Performance:**
   - Response time targets (<200ms p95)
   - Caching strategies
   - Query optimization rules

   **Architecture:**
   - Module boundaries
   - Inter-module communication rules
   - Data layer patterns

3. **Constitution Template for Quester**

   The Quester project already has comprehensive documentation:
   - `CONSTITUTION.md` - Core principles and features
   - `ARCHITECTURE.md` - System design
   - `DEVELOPMENT.md` - Coding standards
   - `.agent/rules/rules.md` - AI agent rules

4. **Validate Against Current State**
   - Cross-reference code with stated principles
   - Identify any violations or inconsistencies
   - Update documentation or code as needed

5. **AI Agent Integration**
   - Ensure `.agent/rules/rules.md` reflects current standards
   - Verify all critical rules are clearly stated:
     - Multi-tenancy MANDATORY
     - No `any` types
     - Context propagation
     - Feedback loop requirement

## Quester's Constitutional Hierarchy

```
CONSTITUTION.md (Features & Principles)
    ↓
ARCHITECTURE.md (System Design)
    ↓
DEVELOPMENT.md (Coding Standards)
    ↓
.agent/rules/rules.md (AI Agent Rules)
```

## Gate

✅ **All AI agents must follow constitutional rules**  
✅ **Constitutional changes require team review**  
✅ **Code must be validated against constitution before merge**
