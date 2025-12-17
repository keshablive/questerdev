# Architectural Decisions Log

> Record of significant architectural and design decisions.  
> Format: ADR (Architecture Decision Record)

---

## ADR-001: Modular Monolith Architecture

**Date**: 2025-12-11  
**Status**: Accepted

### Context

Need to balance development speed with future scalability for a multi-tenant platform.

### Decision

Use Modular Monolith pattern with 9 domain modules that can be extracted to microservices later.

### Consequences

- ✅ Faster development than microservices
- ✅ Clear boundaries for future extraction
- ✅ Single deployment unit
- ⚠️ Must enforce module isolation discipline

---

## ADR-002: TenantID on All Entities

**Date**: 2025-12-11  
**Status**: Accepted

### Context

Multi-tenant platform requires strict data isolation.

### Decision

Every database entity includes `TenantID` field. All queries MUST filter by TenantID.

### Consequences

- ✅ Strong data isolation
- ✅ Simple to audit
- ⚠️ Every query requires TenantID parameter
- ⚠️ Cannot have truly global entities

---

## ADR-003: Zustand for Frontend State

**Date**: 2025-12-11  
**Status**: Accepted

### Context

Need lightweight state management for React Native.

### Decision

Use Zustand v5 with persist middleware for auth state.

### Consequences

- ✅ Minimal boilerplate
- ✅ Easy integration with AsyncStorage
- ✅ Good TypeScript support

---

## ADR-004: Memory Folder for AI Agents

**Date**: 2025-12-11  
**Status**: Accepted

### Context

Multiple AI agents work on this project and need shared context.

### Decision

Create `memory/` folder at project root with architecture snapshots, changelog, and agent context.

### Consequences

- ✅ Consistent context across sessions
- ✅ Reduces repeated analysis
- ⚠️ Must keep updated
