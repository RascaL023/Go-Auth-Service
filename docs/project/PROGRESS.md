# PROJECT PROGRESS
This document is showing current project status and it's plan.

---

## Current Main Objectives
- [p] Implemented authority domain.
- [ ] Implemented role domain.
- [ ] Implemented user_auth domain.

> [!NOTE]
> Cleared only if all layer has been completed. Included it's variant, 
> such as memory repository, sqlite repository, etc.

---

## Current Task
Specific task for each domain.

### BLOCKER
Need to added first.
- [x] Config and it's loader.

### Authority domain
Status: 🟡 1/3 drivers — entity, Memory repository, service and 4/6 HTTP routes are complete.

#### Repository ✅Memory only — 6/6 methods with tests. Postgres/Sqlite and DDL/migrations are not started.

| Method | Memory | Postgres | Sqlite |
|--------|--------|----------|--------|
| FindByID | ✅ | ❌ | ❌ |
| FindByIDs | ✅ | ❌ | ❌ |
| ExistByName | ✅ | ❌ | ❌ |
| Create | ✅ | ❌ | ❌ |
| Update | ✅ | ❌ | ❌ |
| DeleteByID | ✅ | ❌ | ❌ |

#### Service
- [x] GetByID.
- [x] GetByIDs (Questioned pattern)
- [x] Create.
- [x] ReplaceAll.
- [x] ApplyPatch.
- [x] DeleteByID.

#### HTTP Handler
- [x] GetByID.
- [ ] GetByIDs.
- [x] Create.
- [x] Replace.
- [x] Patch.
- [ ] DeleteByID.

---

## Extra Task
This task is optionally, but recomended to be cleared,
due to performance and cleaner code.

- [x] Consider returning copy for small data.
    It's mainly http request - response, normally the object lifetime 
    is short. So why returning reference for that(used heap)? 
    It's add job for GC later.
- [x] Consider make handler for all error.
    Research about error that might causing panic.
    Location: handler.go:Pagination
