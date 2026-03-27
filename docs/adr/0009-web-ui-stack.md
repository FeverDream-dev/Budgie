# ADR-0009: Web UI Technology Stack

## Status

Accepted

## Context

Budgie needs a web UI served from the agent on port 1234. The UI must show cluster state, manage workloads, and handle administrative tasks.

## Decision

Use TypeScript + React 18 + Vite + TailwindCSS for the web UI.

## Rationale

1. **React**: Most widely used UI framework, large ecosystem, good developer experience
2. **TypeScript**: Type safety catches bugs early, good IDE support
3. **Vite**: Fast build times, native ESM, good development experience
4. **TailwindCSS**: Utility-first CSS, rapid prototyping, consistent design without writing custom CSS

## Architecture

```
web/
├── src/
│   ├── main.tsx              # Entry point
│   ├── App.tsx               # Root component with routing
│   ├── api/                  # API client layer
│   │   └── client.ts         # Fetch wrapper + SSE
│   ├── components/           # Reusable UI components
│   │   ├── Layout.tsx
│   │   ├── StatusBadge.tsx
│   │   └── ...
│   ├── pages/                # Page components
│   │   ├── Dashboard.tsx
│   │   ├── Nodes.tsx
│   │   ├── Workloads.tsx
│   │   └── ...
│   ├── hooks/                # Custom React hooks
│   │   ├── useCluster.ts
│   │   ├── useEvents.ts
│   │   └── ...
│   └── types/                # TypeScript type definitions
│       └── api.ts
├── public/
├── index.html
├── package.json
├── tsconfig.json
├── vite.config.ts
└── tailwind.config.js
```

## Key decisions

- **No heavy state management**: React Context + hooks is sufficient for our use case
- **No component library**: TailwindCSS provides enough building blocks; custom components keep the bundle small
- **API communication**: Native fetch with a thin wrapper; SSE for real-time events
- **No server-side rendering**: UI is served as static assets by the Go server; no SSR needed
- **No routing library**: Use a lightweight router (React Router) for SPA navigation

## Consequences

### Positive
- Fast development and iteration
- Large talent pool for contributors
- Good tooling (IDE support, linting, testing)
- Small final bundle (~100KB gzipped)

### Negative
- JavaScript dependency (but only for the UI, not the core daemon)
- Build step required (but Vite is fast)
- React ecosystem churn (but we use stable APIs only)

### Alternatives considered
- **Svelte**: Smaller bundle, simpler, but smaller ecosystem
- **Vue.js**: Good alternative, but React has wider adoption
- **HTMX + server-side rendering**: Simpler but less interactive
- **Go templates**: No client-side interactivity, poor UX for dynamic data
- **Solid.js**: Promising but too new, smaller ecosystem

## Future work

- Evaluate PWA support for offline access
- Consider Web Components for framework-agnostic UI library
- Add theme support (light/dark)
