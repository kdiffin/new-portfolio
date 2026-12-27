# my personal website

Pure go stdlib. I share stuff about myself here.

[how templating works (inspired by lets go by A. Edwards)](./docs/how-templating-works.md)

# Dev 

## Run
0. Create Sqlite file:
   - `touch myapp.db`
1. Install dependencies:
   - `npm install`
2. Build CSS:
   - `npm run css:build`
3. Run make sure db code is up to date:
   - `sqlc generate`:
4. Start server:
   - `go run ./cmd/web`
5. Open:
   - `http://localhost:4000`

## Go Template architecture (Let’s Go style)

- `ui/html/base.tmpl` defines the shared page shell.
- `ui/html/partials/*.tmpl` define reusable snippets (`nav`, `footer`, etc.).
- `ui/html/pages/*.tmpl` define page-level `title` and `main` templates.
- The server executes `base` for each response.

## Notes

- Current content is placeholder data from an in-memory store.
- Next implementation step is file-backed content loading for your original writing. (`2026-12-27` Idk what i meant here lol. i think i meant i wanted hot reload here. That'd be pointless though as now it's reloaded via CI.)
