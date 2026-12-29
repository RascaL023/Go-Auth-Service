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
- [ ] GetAll, search, filter, pagination
- [x] Create.
- [x] Replace.
- [x] Patch.
- [x] DeleteByID.

#### HTTP Handler
- [x] GetByID.
- [ ] GetByIDs.
- [ ] GetAll, search, filter, pagination.
- [x] Create.
- [x] Replace.
- [x] Patch.
- [x] DeleteByID.

---

## Extra Task
This task is optionally, but recomended to be cleared,
due to performance and cleaner code.

- [ ] Restructure test files.
    Current test files not fully isolated.
    For example, service layer use memory authority repo,
    the code of service itself might not tested because
    some error covered/produced from repository layer.
