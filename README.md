# DevOps Final Project — Todo App

Simple Todo REST API with Postgres, Docker Compose, GitHub Actions CI, and Kubernetes manifests.

## Services
- Backend API (Go)
- PostgreSQL DB
- Worker (background cleaner)

## Quick Start (Docker Compose)
```bash
git clone <repo>
cd devOps_final
docker-compose up --build -d
curl http://localhost:8080/health
curl -X POST http://localhost:8080/todos -H "Content-Type: application/json" -d '{"title":"Test task"}'
curl http://localhost:8080/todos
```

## Kubernetes (NodePort + port-forward)
```bash
kubectl apply -f k8s/
kubectl wait --for=condition=ready pod -l app=backend --timeout=60s

# if 8080 busy locally, use 8081
kubectl port-forward service/backend-svc 8081:8080 &
curl http://localhost:8081/health
pkill -f "kubectl port-forward"
```

## REST API
- `GET /health` — healthcheck
- `GET /todos` — list todos
- `POST /todos` — create todo `{ "title": "Task" }`
- `PATCH /todos/{id}/done` — mark done

## Env Vars
- `DATABASE_URL` (defaults to Postgres from compose)
- `PORT` (default 8080)
- `RUN_WORKER` (true to run worker)
- `WORKER_INTERVAL_SEC` (default 30)
- `WORKER_MARK_DAYS` (default 7)

## Tests
```bash
cd backend
go test ./... -v
```

## CI/CD
GitHub Actions: checkout → setup Go → wait Postgres → tests → docker build → (optional push on main). See `.github/workflows/ci.yml`.

## Project Layout
```
backend/          # Go code (api, cmd, config, models), Dockerfile
k8s/              # Deployments, services, configmap, secret, PVC
docker-compose.yml
README.md
```

## Notes
- Backend replicas in K8s: 2
- NodePort exposed in K8s; use port-forward locally
- DB volume in compose; PVC in K8s
