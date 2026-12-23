# Frontend

React and TypeScript single-page app for LRC Translate, built with Vite.

```sh
npm ci
npm run dev
```

| Command | Purpose |
| --- | --- |
| `npm run dev` | Dev server on `http://localhost:5173`; proxies `/api` to `http://localhost:8500` |
| `npm run lint` | Oxlint |
| `npm run build` | Type check and production build |
| `npm run preview` | Serve the production build locally |

See the [setup guide](../README.md#local-development), [architecture](../docs/architecture.md#frontend), and [development guide](../docs/development.md).
