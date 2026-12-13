# SiteMonitor — frontend

React 19 + TypeScript + Vite. Charts use Recharts, icons use lucide-react.

## Setup

```bash
npm install
cp .env.example .env.local   # set VITE_API_URL if the API is not on localhost:8080
npm run dev
```

## Scripts

| Command | What it does |
| --- | --- |
| `npm run dev` | Dev server with hot reload |
| `npm run build` | Type-check and build to `dist/` |
| `npm run preview` | Serve the built `dist/` locally |
| `npm run lint` | ESLint |
| `npm test` | Unit tests (Vitest) |

## Configuration

- `VITE_API_URL` — base URL of the SiteMonitor API, read at build time.
  Defaults to `http://localhost:8080`.

## How it works

- **Auth.** The JWT from `/login` is kept in `localStorage`. An expired token
  (by its `exp`) or any `401` from the API signs the user out and opens
  `/login?expired=1`.
- **Data.** Pages refresh every minute while the tab is visible and right
  after the user returns to the tab. The History page filters, paginates and
  exports on the server (`/check-results/search`, `/check-results/export`).
  Dashboard, My Websites, Incidents and the sidebar counter use server
  summaries (`/stats/sites`, `/stats/overview`, `/incidents`).
- **Statuses.** A check is successful for HTTP 2xx/3xx without an error;
  successful responses slower than 1000 ms are shown as *Degraded*.
  An incident is a run of consecutive failed checks of one website; the
  server finds them. Status helpers live in `src/utils/monitoring.ts`.
- **Theme.** Light/dark, stored per device.
