
# QUIZ NEXUS

> Knowledge in motion.

Интерактивная платформа для проведения живых
викторин, обучения и взаимодействия с аудиторией.

Quiz Nexus — самостоятельное развитие оригинального
проекта Quiz, построенное на современной архитектуре
TypeScript.

## Development status

Version: 2.0.0-alpha.1

Проект находится в активной разработке.

## Available features

- Nexus Command Center
- Aura Design System
- Aura, Ocean and AMOLED themes
- Quiz Studio
- Quiz editor
- JSON import and export
- Persistent quiz storage
- REST API
- Responsive application interface

## Roadmap

- [x] TypeScript Foundation
- [x] Application Bootstrap
- [x] Aura Design System
- [x] Initial Quiz Studio implementation
- [ ] Command Center Evolution
- [ ] Game Engine
- [ ] Real-time WebSocket Protocol
- [ ] Live Arena
- [ ] Mobile Player Experience
- [ ] Analytics Lab
- [ ] Cinematic Experience
- [ ] Production Release

## Technology stack

### Frontend

- React
- TypeScript
- Vite
- Motion
- Lucide
- Zustand
- Recharts

### Backend

- Node.js
- Fastify
- WebSocket
- Zod

### Architecture

- npm Workspaces
- Shared protocol
- Modular game engine
- Shared UI components
- Vitest

## Getting started

Requirements:

- Node.js 22+
- npm

Install dependencies:

```sh
npm ci
```

Start development:

```sh
npm run dev
```

Frontend: http://localhost:5173

Backend: http://localhost:8787

## Production build

```sh
npm run typecheck
npm run build
npm start
```

Application: http://localhost:8787

## Project structure

```text
apps/
  server/       Fastify backend
  web/          React application

packages/
  engine/       Game engine
  protocol/     Shared data contracts
  ui/           Aura Design System

docs/           Project documentation
tests/          Automated tests
data/           Local application storage
```

## Project origins

Quiz Nexus originated from Quiz Classic,
a Python-based interactive quiz platform.

The original project is preserved independently:

https://github.com/artykzxc/quiz

## Author

Artyk Asanov

GitHub: https://github.com/artykzxc

## License

UNLICENSED

Copyright retained by the author.

