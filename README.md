# DevOps Final Project - Todo Application

Простое веб-приложение для управления задачами (Todo), развернутое как multi-container система с использованием DevOps практик.

## Архитектура

Проект включает следующие сервисы:
- **Backend API** - REST API сервис на Go
- **Database** - PostgreSQL база данных
- **Worker** - фоновый процесс для автоматической обработки задач

## Требования

- Docker и Docker Compose
- Kubernetes (Minikube или k3s)
- Go 1.25+ (для локальной разработки)

## REST API Endpoints

1. `GET /health` - Healthcheck endpoint
2. `GET /todos` - Получить список всех задач
3. `POST /todos` - Создать новую задачу
   ```json
   {
     "title": "Название задачи"
   }
   ```
4. `PATCH /todos/{id}/done` - Отметить задачу как выполненную

## Запуск с Docker Compose

1. Клонируйте репозиторий:
   ```bash
   git clone <repository-url>
   cd devOps_final
   ```

2. Запустите все сервисы:
   ```bash
   docker-compose up --build
   ```

3. Приложение будет доступно по адресу:
   - Backend API: http://localhost:8080
   - PostgreSQL: localhost:5432

4. Проверьте healthcheck:
   ```bash
   curl http://localhost:8080/health
   ```

5. Создайте задачу:
   ```bash
   curl -X POST http://localhost:8080/todos \
     -H "Content-Type: application/json" \
     -d '{"title": "Моя первая задача"}'
   ```

6. Получите список задач:
   ```bash
   curl http://localhost:8080/todos
   ```

## Запуск в Kubernetes

### Предварительные требования

1. Убедитесь, что у вас запущен Minikube или k3s:
   ```bash
   minikube start
   # или
   k3s --version
   ```

2. Убедитесь, что Docker image доступен в кластере. Если используете локальный образ:
   ```bash
   # Для Minikube
   eval $(minikube docker-env)
   docker build -t dastan-s01/devops-lab01:1.0 ./backend
   ```

### Развертывание

1. Примените все манифесты Kubernetes:
   ```bash
   kubectl apply -f k8s/configmap.yaml
   kubectl apply -f k8s/secret.yaml
   kubectl apply -f k8s/postgres-pvc.yaml
   kubectl apply -f k8s/postgres-deployment.yaml
   kubectl apply -f k8s/deployment.yaml
   kubectl apply -f k8s/service.yaml
   ```

2. Проверьте статус подов:
   ```bash
   kubectl get pods
   kubectl get services
   ```

3. Получите доступ к сервису:
   ```bash
   # Для Minikube
   minikube service backend-svc
   
   # Для Docker Desktop Kubernetes используйте port-forward:
   kubectl port-forward service/backend-svc 8080:8080
   # Затем в другом терминале:
   curl http://localhost:8080/health
   
   # Или получите NodePort (для Minikube):
   kubectl get service backend-svc
   MINIKUBE_IP=$(minikube ip)
   curl http://$MINIKUBE_IP:30007/health
   ```

4. Проверьте работу API:
   ```bash
   # Если используете port-forward:
   curl http://localhost:8080/health
   
   # Если используете NodePort (Minikube):
   curl http://$(minikube ip):30007/health
   ```

## Локальная разработка

1. Установите зависимости:
   ```bash
   cd backend
   go mod download
   ```

2. Запустите PostgreSQL локально (или используйте Docker):
   ```bash
   docker run -d --name postgres \
     -e POSTGRES_USER=postgres \
     -e POSTGRES_PASSWORD=postgres \
     -e POSTGRES_DB=todos \
     -p 5432:5432 postgres:15
   ```

3. Установите переменные окружения:
   ```bash
   export DATABASE_URL=postgres://postgres:postgres@localhost:5432/todos?sslmode=disable
   export PORT=8080
   ```

4. Запустите приложение:
   ```bash
   cd backend
   go run ./cmd
   ```

5. Запустите тесты:
   ```bash
   cd backend
   go test ./... -v
   ```

## CI/CD

Проект использует GitHub Actions для автоматизации CI/CD. Pipeline включает:
- Проверку кода (checkout)
- Установку зависимостей
- Запуск unit тестов
- Сборку Docker образа
- Публикацию образа в Docker Hub (при push в main)

Workflow файл: `.github/workflows/ci.yml`

## Структура проекта

```
devOps_final/
├── backend/
│   ├── api/           # API handlers и бизнес-логика
│   ├── cmd/           # Точка входа приложения
│   ├── config/        # Конфигурация
│   ├── models/        # Модели данных
│   ├── Dockerfile     # Docker образ для backend
│   └── go.mod         # Go зависимости
├── k8s/               # Kubernetes манифесты
│   ├── configmap.yaml
│   ├── secret.yaml
│   ├── deployment.yaml
│   ├── service.yaml
│   ├── postgres-deployment.yaml
│   └── postgres-pvc.yaml
├── docker-compose.yml # Docker Compose конфигурация
└── README.md          # Этот файл
```

## Переменные окружения

- `DATABASE_URL` - строка подключения к PostgreSQL
- `PORT` - порт для HTTP сервера (по умолчанию 8080)
- `RUN_WORKER` - установите в "true" для запуска worker процесса
- `WORKER_INTERVAL_SEC` - интервал работы worker в секундах (по умолчанию 30)
- `WORKER_MARK_DAYS` - количество дней для автоматического завершения задач (по умолчанию 7)

## Тестирование

Проект включает 5 unit тестов:
- `TestHealth` - проверка healthcheck endpoint
- `TestTodosEmptyList` - проверка обработки невалидного JSON
- `TestTodoCreateBadBody` - проверка создания задачи с пустым телом
- `TestTodosMethodNotAllowed` - проверка обработки неразрешенных методов
- `TestTodoActionNotFound` - проверка обработки несуществующих путей

Запуск тестов:
```bash
cd backend
go test ./... -v
```

## Лицензия

Этот проект создан в рамках учебного задания по DevOps.

# Kubernetes improvements
