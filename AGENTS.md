# Правила разработки todo-app

## Обязательный процесс

1. Начни с отдельной ветки от актуальной main. Прямые пуши в main и обход защиты запрещены.
2. Следуй Spec-Driven Development. Проверь действующие требования в openspec/specs и открытые изменения. До реализации создай openspec/changes/<id>/ с proposal.md, design.md, tasks.md и specs/<capability>/spec.md. Пропиши наблюдаемые результаты, ошибки и граничные случаи. Проверь через `openspec validate <id> --strict`.
3. Для изменений API сначала обнови api/openapi.yaml. Выполни `task generate` и включи результаты в PR. Не редактируй сгенерированные исходники вручную.
4. Реализуй каждую фичу и исправление **строго через TDD**. Один сценарий за цикл. Red — напиши тест и запусти его, проверь причину падения. Green — минимальная реализация и повторный запуск. Refactor — улучши код и снова прогони тесты. Для дефекта сначала воспроизведи его регрессионным тестом. Отмечай выполненное в tasks.md.
5. Стремись к максимальному покрытию. Обязательны позитивные, негативные и граничные сценарии. Тестируй HTTP через httptest, БД через Testcontainers с настоящим PostgreSQL, пользовательские маршруты через Playwright. Не снижай пороги, не пропускай тесты и не подменяй тестируемое поведение моками.
6. Перед PR запусти `task lint`, `task test`, `task e2e`. В PR свяжи требования с тестами, покажи результаты Red и Green, покрытие и ограничения. После приёмки архивируй изменение через OpenSpec и проверь итоговые спецификации.

## Технологии

- frontend — React 19, TypeScript 7 strict, Vite, pnpm, облегчённый FSD. TanStack Router для URL, Query для данных сервера, Zustand для общего состояния UI. Tailwind CSS, shadcn/ui, Lucide, React Hook Form и Zod. Orval, Biome, Stylelint, Knip, Vitest, Testing Library и Playwright.
- backend — Go 1.27, net/http + Chi, модульный монолит. Разделяй HTTP, бизнес-правила и SQL внутри предметных модулей. PostgreSQL 19, Bun, миграции Goose, slog, caarlos0/env. oapi-codegen, go test, Testify, Testcontainers, golangci-lint.
- Контракт REST через OpenAPI 3.0. Docker Compose, Taskfile, GitHub Actions. Подключай пакеты с первым использованием. Не добавляй секреты в репозиторий.

## Слияние

Любые изменения проходят через PR. Обязательны успешные checkers, build, tests и review, актуальная ветка, разрешённые обсуждения и действующий Approve от @ivanmarfin для последнего коммита. Не одобряй PR от имени владельца и не меняй защиту ради слияния. Если автор — сам ivanmarfin, потребуется новый PR от другого авторизованного участника.
