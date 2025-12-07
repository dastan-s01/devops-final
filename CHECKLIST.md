# Чеклист проверки проекта перед отправкой

## 🔍 Диагностика проблемы с Kubernetes

### Шаг 1: Проверьте статус подов
```bash
kubectl get pods
# Все поды должны быть в статусе Running
```

### Шаг 2: Проверьте логи подов
```bash
# Логи backend
kubectl logs -l app=backend --tail=50

# Логи worker
kubectl logs -l app=worker --tail=50

# Логи postgres
kubectl logs -l app=postgres --tail=50
```

### Шаг 3: Проверьте IP адрес ноды minikube
```bash
# Если используете minikube
minikube ip

# Или получите IP ноды
kubectl get nodes -o wide
```

### Шаг 4: Проверьте доступ к сервису
```bash
# Получите IP minikube
MINIKUBE_IP=$(minikube ip)

# Используйте правильный IP для доступа
curl http://$MINIKUBE_IP:30007/health

# Или используйте port-forward (альтернатива)
kubectl port-forward service/backend-svc 8080:8080
# Затем в другом терминале:
curl http://localhost:8080/health
```

### Шаг 5: Проверьте, что образ доступен
```bash
# Проверьте, что образ существует в кластере
kubectl describe pod -l app=backend | grep Image

# Если образ не найден, нужно его загрузить:
# Для minikube:
eval $(minikube docker-env)
docker build -t dastan-s01/devops-lab01:1.0 ./backend
```

---

## ✅ Проверка соответствия требованиям

### 1. Architecture Requirements (15 баллов)

#### ✅ Контейнеры (2-5 контейнеров)
- [x] Backend API service - есть
- [x] Database service (PostgreSQL) - есть
- [x] Worker service - есть
- **Итого: 3 контейнера** ✅

**Проверка:**
```bash
docker-compose ps
# Должны быть: db, backend, worker
```

---

### 2. Application Requirements

#### ✅ REST Endpoints (3+ endpoints)
- [x] `GET /health` - Healthcheck
- [x] `GET /todos` - Получить список задач
- [x] `POST /todos` - Создать задачу
- [x] `PATCH /todos/{id}/done` - Отметить задачу выполненной
- **Итого: 4 endpoints** ✅

**Проверка:**
```bash
# Healthcheck
curl http://localhost:8080/health

# Создать задачу
curl -X POST http://localhost:8080/todos \
  -H "Content-Type: application/json" \
  -d '{"title": "Test task"}'

# Получить список
curl http://localhost:8080/todos

# Отметить выполненной
curl -X PATCH http://localhost:8080/todos/1/done
```

#### ✅ Database Usage
- [x] PostgreSQL используется
- [x] Таблица todos создается автоматически
- [x] CRUD операции реализованы

**Проверка:**
```bash
# В docker-compose
docker-compose exec db psql -U postgres -d todos -c "SELECT * FROM todos;"
```

#### ✅ Environment Variables
- [x] `DATABASE_URL` - строка подключения
- [x] `PORT` - порт сервера
- [x] `RUN_WORKER` - флаг для worker
- [x] `WORKER_INTERVAL_SEC` - интервал worker
- [x] `WORKER_MARK_DAYS` - дни для авто-завершения

#### ✅ Healthcheck
- [x] Endpoint `/health` реализован
- [x] Возвращает 200 OK

#### ✅ Unit Tests (3-5 тестов)
- [x] `TestHealth` - тест healthcheck
- [x] `TestTodosEmptyList` - тест обработки невалидного JSON
- [x] `TestTodoCreateBadBody` - тест создания с пустым телом
- [x] `TestTodosMethodNotAllowed` - тест неразрешенных методов
- [x] `TestTodoActionNotFound` - тест несуществующих путей
- **Итого: 5 тестов** ✅

**Проверка:**
```bash
cd backend
go test ./... -v
```

---

### 3. Git & GitHub Requirements (10 баллов)

#### ⚠️ Требуется проверить вручную:
- [ ] Main branch существует
- [ ] 2+ feature branches созданы
- [ ] 2+ Pull Requests созданы
- [ ] Commits имеют осмысленные сообщения
- [x] README.md с инструкциями - есть ✅

**Проверка:**
```bash
git branch -a
git log --oneline
# Проверьте наличие feature branches и PRs в GitHub
```

---

### 4. CI Pipeline Requirements (20 баллов)

#### ✅ GitHub Actions Workflow
- [x] Файл `.github/workflows/ci.yml` существует
- [x] Triggers: push и PR к main
- [x] Checkout код
- [x] Install dependencies (`go mod download`)
- [x] Run tests
- [x] Build Docker image
- [x] Push to Docker Hub (optional, настроено)

**Проверка:**
```bash
# Проверьте, что workflow файл существует
cat .github/workflows/ci.yml

# Проверьте в GitHub: Actions tab
```

---

### 5. Docker & Compose Requirements (15 баллов)

#### ✅ Dockerfile
- [x] Dockerfile для backend существует
- [x] Multi-stage build
- [x] Правильный путь к go.mod

**Проверка:**
```bash
docker build -t test-backend ./backend
```

#### ✅ docker-compose.yml
- [x] Файл существует
- [x] Все сервисы определены
- [x] DB volume настроен (`pgdata`)
- [x] Container networking настроен
- [x] Healthcheck для БД добавлен
- [x] depends_on с condition: service_healthy

**Проверка:**
```bash
docker-compose up --build -d
docker-compose ps
docker-compose logs
```

---

### 6. Kubernetes Deployment Requirements (20 баллов)

#### ✅ Манифесты
- [x] `deployment.yaml` - Backend (2 replicas) и Worker
- [x] `service.yaml` - Backend (NodePort) и Postgres
- [x] `postgres-deployment.yaml` - Postgres deployment
- [x] `postgres-pvc.yaml` - PersistentVolumeClaim
- [x] `configmap.yaml` - ConfigMap
- [x] `secret.yaml` - Secret

#### ✅ Backend Deployment
- [x] 2 replicas настроено
- [x] Использует ConfigMap для PORT
- [x] Использует Secret для DATABASE_URL

#### ✅ Service
- [x] NodePort тип
- [x] Порт 30007 настроен

#### ✅ ConfigMap и Secret
- [x] ConfigMap используется в deployment
- [x] Secret используется в deployment
- [x] Postgres использует Secret для credentials

#### ✅ PersistentVolume
- [x] PVC создан для postgres
- [x] Postgres использует PVC вместо emptyDir

**Проверка:**
```bash
# Применить все манифесты
kubectl apply -f k8s/configmap.yaml
kubectl apply -f k8s/secret.yaml
kubectl apply -f k8s/postgres-pvc.yaml
kubectl apply -f k8s/postgres-deployment.yaml
kubectl apply -f k8s/deployment.yaml
kubectl apply -f k8s/service.yaml

# Проверить статус
kubectl get pods
kubectl get services
kubectl get pvc

# Проверить использование ConfigMap и Secret
kubectl describe pod -l app=backend | grep -A 10 "Environment"
```

---

## 🚀 Быстрая проверка работоспособности

### Docker Compose
```bash
# Запуск
docker-compose up --build -d

# Проверка
curl http://localhost:8080/health
curl -X POST http://localhost:8080/todos -H "Content-Type: application/json" -d '{"title":"Test"}'
curl http://localhost:8080/todos

# Остановка
docker-compose down
```

### Kubernetes
```bash
# Получить IP minikube
MINIKUBE_IP=$(minikube ip)
echo "Minikube IP: $MINIKUBE_IP"

# Проверка healthcheck
curl http://$MINIKUBE_IP:30007/health

# Или через port-forward
kubectl port-forward service/backend-svc 8080:8080 &
curl http://localhost:8080/health
```

---

## 📝 Финальный чеклист перед отправкой

- [ ] Все тесты проходят: `go test ./... -v`
- [ ] Docker Compose работает: `docker-compose up --build`
- [ ] Kubernetes deployment работает: все поды Running
- [ ] API доступен и отвечает на запросы
- [ ] README.md содержит все инструкции
- [ ] Git workflow: есть feature branches и PRs
- [ ] CI pipeline работает (проверить в GitHub Actions)
- [ ] Все файлы закоммичены и запушены

---

## 🔧 Решение проблемы с доступом к Kubernetes

Если не можете подключиться к сервису:

1. **Проверьте, что поды запущены:**
   ```bash
   kubectl get pods
   ```

2. **Проверьте логи:**
   ```bash
   kubectl logs -l app=backend
   ```

3. **Используйте правильный IP:**
   ```bash
   # Для minikube
   minikube ip
   curl http://$(minikube ip):30007/health
   
   # Или используйте port-forward
   kubectl port-forward service/backend-svc 8080:8080
   ```

4. **Проверьте, что образ доступен:**
   ```bash
   # Для minikube нужно загрузить образ в minikube
   eval $(minikube docker-env)
   docker build -t dastan-s01/devops-lab01:1.0 ./backend
   ```

5. **Пересоздайте поды:**
   ```bash
   kubectl delete deployment backend-deployment
   kubectl apply -f k8s/deployment.yaml
   ```

