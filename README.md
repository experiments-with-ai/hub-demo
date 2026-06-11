# hub-demo

Демонстрационный репозиторий для доклада **«Harness Engineering: Turning Unpredictable AI Agents into Reliable Development Tools»**.

Показывает путь, который мы прошли при построении харнеса в реальном проекте: от первого `AGENTS.md` до кастомного линтера и coverage gate.

---

## Контекст

Основан на подходе из статьи OpenAI [«Harness engineering: leveraging Codex in an agent-first world»](https://openai.com/research/harness-engineering).

Харнес — это дисциплина агента: воркфлоу, feedback loop, линтеры, тесты и чёткие инструкции. С харнесом сложность проекта растёт линейно, без него — экспонентально.

---

## Что здесь есть

### Инструкции агента
- [`AGENTS.md`](AGENTS.md) — точка входа для агента: стек, воркфлоу, команды
- [`ARCHITECTURE.md`](ARCHITECTURE.md) — верхнеуровневая архитектура
- [`docs/references/`](docs/references/) — архитектурные решения, ADR-ы, референсы
- [`docs/references/`](docs/references/) — внешние референсы и ADR-ы
- [`docs/review/`](docs/review/) — промпт для агент-ревьюера

### Execution Plans — история харнес-пути
[`docs/exec-plans/completed/`](docs/exec-plans/completed/) содержит 20 планов — каждый шаг, которым строился харнес:

| # | Шаг |
|---|-----|
| 001 | Architecture doc |
| 002–004 | Reference docs, Design doc, Frontend architecture |
| 005 | Steiger — архитектурный линтер |
| 006–007 | Chrome DevTools MCP |
| 008 | CI lint gate |
| 009 | Monorepo skeleton |
| 010 | Harness-lint: README/index/AGENTS invariants |
| 011–012 | Bootstrap web + backend |
| 013–014 | Dark theme, typechecks, linters |
| 015–016 | Self-hosted backend, doc review |
| 017 | Simple todo UI (tracer bullet) |
| 018–019 | Harness-linter exec-plan invariants + coverage gate |
| 020 | Backend 100% unit coverage gate |

### Harness-linter
[`packages/harness-linter/`](packages/harness-linter/) — кастомный Go-линтер для валидации репозитория:
- проверяет структуру exec-plans
- валидирует наличие AGENTS.md/README в нужных местах
- запускается как часть `make lint`

### Tooling
- [`Makefile`](Makefile) — `fmt`, `lint`, `test`, `build`, `ci`
- [`harnesslint.json`](harnesslint.json) — конфиг линтера
- [`.claude/settings.json`](.claude/settings.json) — permissions для Claude агента

---

## Быстрый старт

```bash
# Установить зависимости
pnpm install

# Собрать harness-linter
make build

# Проверить харнес
make lint

# Запустить тесты
make test
```

---

## Структура

```
.
├── AGENTS.md                    # Точка входа агента
├── ARCHITECTURE.md              # Архитектура
├── packages/
│   └── harness-linter/          # Кастомный Go-линтер
├── apps/
│   └── hub-web/                 # Frontend (scaffold)
├── docs/
│   ├── exec-plans/completed/    # История шагов 001–020
│   ├── references/              # Референсы и ADR-ы
│   └── review/                  # Агент-ревьюер
└── Makefile
```
