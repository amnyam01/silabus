# AGENTS.md

Project: full-stack app. Backend: Go. Frontend: Next.js (App Router) + TypeScript + Tailwind.
Priority: **readable, boring, simple code** over clever code. A junior developer must understand any file in one read.

## General rules (all languages)

- Make the smallest change that solves the task. Do not refactor unrelated code.
- Before writing code, read nearby files and copy the existing style, naming and structure.
- Do not add new dependencies without asking. Prefer the standard library.
- One function = one job. If a function needs a comment to explain "what", split it or rename it.
- Names must be descriptive: `getUserByEmail`, not `getU`. No abbreviations except common ones (`id`, `url`, `ctx`, `err`).
- Comments explain **why**, never **what**. No commented-out code. No TODOs without a reason.
- No magic numbers or strings: use named constants.
- Early returns instead of deep nesting (max 2-3 levels).
- No duplicated logic: if the same code appears 3 times, extract it.
- Never hardcode secrets, URLs, ports or credentials. Use environment variables.
- After changes, always run the checks listed below and fix all errors before finishing.
- In the final answer: briefly list what changed and why, and anything you were unsure about.

## Go (backend)

### Structure
```
cmd/<app>/main.go        # entrypoint only: wiring, no business logic
internal/
  config/                # env loading
  handler/               # HTTP/GraphQL layer: parse request, call service, write response
  service/               # business logic
  repository/            # database access only (SQL)
  model/                 # domain types
  middleware/
pkg/                     # only code that is safe to import from outside
migrations/
```
- Dependencies flow one way: `handler -> service -> repository`. Never skip a layer.
- Handlers contain no business logic. Repositories contain no business rules.

### Style
- Follow Effective Go and Uber Go Style Guide. Code must pass `gofmt` and `go vet`.
- Small packages with clear names. No `utils`, `common`, `helpers` packages.
- Accept interfaces, return structs. Define interfaces where they are **used**, keep them small (1-3 methods).
- Pass `context.Context` as the first argument to anything doing I/O. Never store it in a struct.
- Constructors: `NewXxx(deps...)`. Use dependency injection via constructors, no global state, no `init()` magic.
- Avoid `panic` outside `main`. Avoid naked `interface{}`/`any` when a real type works.
- Use `errors.Is` / `errors.As`. Define sentinel errors for expected cases (`ErrNotFound`).

### Errors
- Always handle errors. Never `_ = err`.
- Wrap with context: `fmt.Errorf("get user %d: %w", id, err)`. Lowercase messages, no trailing punctuation.
- Log an error **once**, at the top layer (handler/middleware). Lower layers only return errors.
- Do not leak internal errors (SQL, stack) to API clients. Return a safe message and a proper status code.

### Database
- Use parameterized queries only. Never build SQL with string concatenation.
- Schema changes only through migrations, never by hand.
- Use transactions for multi-step writes. Always close rows and handle `rows.Err()`.

### Concurrency
- Do not start goroutines without a clear owner and a way to stop them (`context`, `errgroup`, `WaitGroup`).
- Prefer simple sequential code. Add concurrency only when needed and explain why in a comment.

### Testing
- Table-driven tests, `t.Run` for subtests, test names describe behavior (`TestCreateUser_DuplicateEmail`).
- Test services with fake repositories (interfaces). Do not mock what you do not own.
- Every bug fix gets a regression test.

### Required checks (run before finishing)
```
gofmt -l .
go vet ./...
go build ./...
go test ./...
golangci-lint run   # if configured
```

## Next.js (frontend)

### Structure
```
app/                     # routes, layouts, loading.tsx, error.tsx
components/
  ui/                    # small reusable components (Button, Input, Modal)
  <feature>/             # feature-specific components
lib/                     # api client, helpers, constants
hooks/                   # custom hooks
types/                   # shared TypeScript types
```
- Use the App Router. Server Components by default. Add `"use client"` only when you need state, effects or browser APIs, and keep client components as small and as low in the tree as possible.
- Fetch data on the server when possible. Do not call `useEffect` + `fetch` for initial data.

### TypeScript
- `strict` mode. No `any` (use `unknown` and narrow). No `@ts-ignore` without a written reason.
- Type props explicitly. Prefer `type` for props, `interface` for extendable objects.
- Validate external data (API responses, forms, env) with Zod at the boundary.

### Components
- One component per file, named export in PascalCase, file name matches component name.
- A component should fit on one screen (~100 lines). If larger, split into smaller components or move logic into a hook.
- Separate logic from markup: data and handlers in hooks, JSX stays simple.
- No inline business logic in JSX. No deeply nested ternaries: use early returns or small helper components.
- Always handle three states: loading, error, empty.
- Lists need stable `key` (never array index for dynamic lists).
- Accessibility: semantic HTML, `alt` on images, labels on inputs, buttons are `<button>`.

### Styling
- Tailwind utility classes. Extract repeated class groups into a component, not into long copy-pasted strings.
- Use `cn()` / `clsx` for conditional classes. Support light and dark theme via design tokens/CSS variables.
- No inline `style` unless the value is dynamic.

### State and data
- Prefer server state and URL state over global client state.
- Use `useState` for local state; add a store (Zustand) only if truly shared across distant components.
- All API calls go through one typed client in `lib/api`. Components never build URLs or parse raw responses.
- Use `next/image`, `next/link`, `next/font`. Do not use `<img>` or `<a>` for internal navigation.

### Required checks (run before finishing)
```
npm run lint
npx tsc --noEmit
npm run build
npm test            # if tests exist
```

## Security

- Validate and sanitize all input on the backend, even if the frontend validates too.
- Check authorization on every protected endpoint, not just authentication.
- Never expose server-only env vars to the client (only `NEXT_PUBLIC_*` is public).
- Do not log passwords, tokens or personal data.

## Git

- Small, focused commits. Message format: `type: short description` (`feat`, `fix`, `refactor`, `docs`, `test`, `chore`).
- Do not commit `.env`, build output or generated files unless the project already does.

## When unsure

Ask a short clarifying question or state your assumption explicitly. Do not guess silently and do not invent APIs, library functions or file paths: check that they exist first.
