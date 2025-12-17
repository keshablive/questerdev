# Tests Directory

This directory contains all tests for the Quester project.

## Structure

```
tests/
├── server/           # Go backend tests
│   ├── unit/         # Unit tests for services
│   └── integration/  # API integration tests
└── client/           # React Native tests
    ├── unit/         # Component unit tests
    └── e2e/          # End-to-end tests
```

## Running Tests

### Backend (Go)
```bash
cd server && go test ./...
```

### Frontend (React Native)
```bash
cd client && npm test
```
