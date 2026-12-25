# Web client

Next.js client for the [Personal AI Assistant](../README.md).

| Command | Purpose |
| --- | --- |
| `npm run dev` | Development server on port 3000 |
| `npm test` | Tests for the demo backend (`lib/demo.ts`) |
| `npm run lint` | ESLint |
| `npm run build` | Production build |
| `npm run build:pages` | Static, demo-only site for GitHub Pages, written to `out/` |

| Variable | Default | Purpose |
| --- | --- | --- |
| `NEXT_PUBLIC_API_URL` | `http://localhost:8080/api/v1` | Go backend |
| `NEXT_PUBLIC_DEMO_ONLY` | unset | `true` hides the sign-in link where there is no backend |
| `PAGES_BASE_PATH` | unset | Turns the build into a static export served under this path |

`/demo` opens the app with sample data and scripted AI answers, without the backend.
