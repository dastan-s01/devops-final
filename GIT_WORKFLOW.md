# 📚 Инструкция по Git Workflow для проекта

## Шаг 1: Инициализация Git репозитория

```bash
cd /Users/dastan/devOps_final

# Инициализируйте git репозиторий
git init

# Проверьте статус
git status
```

## Шаг 2: Первый коммит в main

```bash
# Добавьте все файлы
git add .

# Сделайте первый коммит с осмысленным сообщением
git commit -m "Initial commit: Todo application with Docker, Kubernetes, and CI/CD"

# Переименуйте ветку в main (если нужно)
git branch -M main
```

## Шаг 3: Создание репозитория на GitHub

1. Откройте https://github.com
2. Нажмите **"New repository"** (или **"+"** → **"New repository"**)
3. Заполните:
   - **Repository name:** `devops-final` (или любое другое имя)
   - **Description:** "Todo application with Docker, Kubernetes, and CI/CD"
   - **Visibility:** Public или Private (на ваше усмотрение)
   - **НЕ** ставьте галочки на "Initialize with README", "Add .gitignore", "Choose a license" (у нас уже есть файлы)
4. Нажмите **"Create repository"**

## Шаг 4: Подключение к GitHub и первый push

```bash
# Добавьте remote (замените YOUR_USERNAME на ваш GitHub username)
git remote add origin https://github.com/YOUR_USERNAME/devops-final.git

# Или если используете SSH:
# git remote add origin git@github.com:YOUR_USERNAME/devops-final.git

# Проверьте remote
git remote -v

# Запушьте main ветку
git push -u origin main
```

## Шаг 5: Создание первого feature branch

### Feature 1: Добавление worker функциональности

```bash
# Создайте и переключитесь на новую ветку
git checkout -b feature/worker-implementation

# Сделайте небольшое изменение (например, обновите README)
# Или просто добавьте комментарий в код

# Добавьте изменения
git add .

# Сделайте коммит с осмысленным сообщением
git commit -m "Add worker service for automatic todo processing"

# Запушьте ветку на GitHub
git push -u origin feature/worker-implementation
```

## Шаг 6: Создание Pull Request для первого feature

1. Откройте ваш репозиторий на GitHub
2. Вы увидите уведомление о новой ветке, нажмите **"Compare & pull request"**
3. Или перейдите в **"Pull requests"** → **"New pull request"**
4. Выберите:
   - **base:** `main`
   - **compare:** `feature/worker-implementation`
5. Заполните:
   - **Title:** "Add worker service for automatic todo processing"
   - **Description:** "This PR adds a worker service that automatically marks old todos as done"
6. Нажмите **"Create pull request"**
7. **НЕ мержите сразу!** Оставьте PR открытым

## Шаг 7: Создание второго feature branch

### Feature 2: Улучшение Kubernetes конфигурации

```bash
# Вернитесь на main
git checkout main

# Создайте второй feature branch
git checkout -b feature/k8s-improvements

# Сделайте небольшое изменение (например, добавьте комментарий в k8s файлы)
# Или обновите README с информацией о Kubernetes

# Добавьте изменения
git add .

# Сделайте коммит
git commit -m "Improve Kubernetes configuration with ConfigMap and Secret usage"

# Запушьте ветку
git push -u origin feature/k8s-improvements
```

## Шаг 8: Создание второго Pull Request

1. На GitHub перейдите в **"Pull requests"** → **"New pull request"**
2. Выберите:
   - **base:** `main`
   - **compare:** `feature/k8s-improvements`
3. Заполните:
   - **Title:** "Improve Kubernetes configuration"
   - **Description:** "This PR improves Kubernetes deployment by properly using ConfigMap and Secret"
4. Нажмите **"Create pull request"**

## Шаг 9: Мерж Pull Requests (после проверки)

После того как PRs созданы и проверены:

1. Откройте каждый PR на GitHub
2. Проверьте изменения
3. Нажмите **"Merge pull request"** → **"Confirm merge"**
4. После мержа можно удалить feature ветки:
   ```bash
   git checkout main
   git pull origin main
   git branch -d feature/worker-implementation
   git branch -d feature/k8s-improvements
   ```

## Шаг 10: Настройка GitHub Actions Secrets (для Docker Hub)

Если хотите, чтобы CI автоматически пушил образы в Docker Hub:

1. На GitHub перейдите в **Settings** → **Secrets and variables** → **Actions**
2. Добавьте два secrets:
   - **Name:** `DOCKERHUB_USERNAME`, **Value:** ваш Docker Hub username
   - **Name:** `DOCKERHUB_TOKEN`, **Value:** ваш Docker Hub access token

## 📋 Чеклист Git Workflow

- [x] Git репозиторий инициализирован
- [x] Первый коммит в main сделан
- [x] Репозиторий создан на GitHub
- [x] Main ветка запушена
- [ ] Feature branch 1 создан и запушен
- [ ] Pull Request 1 создан
- [ ] Feature branch 2 создан и запушен
- [ ] Pull Request 2 создан
- [ ] PRs проверены и замержены

## 🎯 Быстрая команда для проверки статуса

```bash
# Проверить все ветки
git branch -a

# Проверить статус
git status

# Проверить коммиты
git log --oneline --graph --all

# Проверить remote
git remote -v
```

## 💡 Советы для осмысленных коммитов

Используйте понятные сообщения коммитов:
- ✅ "Add worker service for automatic todo processing"
- ✅ "Improve Kubernetes configuration with ConfigMap and Secret"
- ✅ "Fix database connection retry logic"
- ✅ "Add healthcheck endpoint"
- ❌ "fix"
- ❌ "update"
- ❌ "changes"

## 🔄 Если нужно вернуться к предыдущему состоянию

```bash
# Посмотреть историю коммитов
git log --oneline

# Вернуться к определенному коммиту (только для просмотра)
git checkout <commit-hash>

# Вернуться на main
git checkout main
```

---

## 🚀 Полная последовательность команд (копипаста)

```bash
# 1. Инициализация
cd /Users/dastan/devOps_final
git init
git add .
git commit -m "Initial commit: Todo application with Docker, Kubernetes, and CI/CD"
git branch -M main

# 2. Добавьте remote (замените YOUR_USERNAME)
git remote add origin https://github.com/YOUR_USERNAME/devops-final.git
git push -u origin main

# 3. Feature branch 1
git checkout -b feature/worker-implementation
# Сделайте небольшое изменение или просто:
echo "# Worker improvements" >> README.md
git add .
git commit -m "Add worker service for automatic todo processing"
git push -u origin feature/worker-implementation

# 4. Feature branch 2
git checkout main
git checkout -b feature/k8s-improvements
# Сделайте небольшое изменение или просто:
echo "# Kubernetes improvements" >> README.md
git add .
git commit -m "Improve Kubernetes configuration with ConfigMap and Secret usage"
git push -u origin feature/k8s-improvements

# 5. Проверьте ветки
git branch -a
```

После этого создайте PRs на GitHub через веб-интерфейс!

