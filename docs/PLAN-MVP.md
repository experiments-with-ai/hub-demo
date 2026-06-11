# PLAN-MVP — Вертикальная нарезка v0.1.0

Документ разбивает [PRD `.hub — Member Check-In System v0.1.0`](references/product/prd.md) на независимо выполняемые **вертикальные слайсы** (tracer bullets). Каждый слайс — тонкий полный путь сквозь все слои (Convex schema → server functions → FSD-фронт → тесты) и демонстрируем сам по себе.

Документ — план верхнего уровня. По мере перехода в работу каждый слайс копируется в `docs/exec-plans/active/NNN-<slug>.md` по шаблону `docs/exec-plans/template.md`.

---

## 1. Контекст и точка отсчёта

### Текущее состояние репо

- Монорепо забутстраплен: `apps/hub-web` (React + Vite + TypeScript + FSD + shadcn/Tailwind), `packages/backend` (Convex, self-hosted), `packages/harness-linter` (Go).
- В `apps/hub-web/src` пока пустой каркас FSD (`app/`, `shared/`).
- В `packages/backend/convex/schema.ts` живёт только демо-таблица `todos`. Будет удалена в слайсе #3.
- 20 закрытых exec-планов в `docs/exec-plans/completed/` — инфраструктура, CI, lint, типчеки, coverage-гейты. Доменного кода (members/subs/check-ins) ещё нет.
- CI и quality gates уже работают: `make fmt`, `make lint`, `make test`, `make build`. Каждый слайс должен оставлять их зелёными.

### Целевая система

См. [PRD](references/product/prd.md). Кратко: трёхролевая (member / staff / owner) браузерная система для коворкинга `.hub` с тремя ключевыми потоками — самочекин членом, ручной чекин стаффом и управление подписками. Полная история (подписки, визиты, попытки) сохраняется на будущее.

### Осознанные отклонения от PRD

В рамках MVP принято несколько отклонений от текста PRD, оформленных как продуктовые решения владельца проекта. Каждое отклонение явно указано в соответствующем слайсе.

| # | Отклонение | Причина |
|---|-----------|---------|
| 1 | **Email/password** вместо Google sign-in (PRD §6 «Authentication») | Используем встроенный Password-провайдер Convex Auth, чтобы не тащить внешнюю интеграцию в MVP. |
| 2 | **QR-код и scanner-страница не делаются** (PRD §9.3, §9.8) | Снимаем со скоупа MVP; check-in priority из §8 сокращается до self → manual fallback. |
| 3 | **Corrections + audit log не делаются** (PRD §6 «Corrections and Audit», §9.9) | Исправление операционных ошибок и аудит-журнал откладываются на пост-MVP. |
| 4 | **Owner-управление стаффом и деактивация членов не делаются** (PRD §5 Owner, §9.9) | Owner отличается от staff только по сидингу из env; UI-роли пост-MVP. |
| 5 | **Фильтры в admin-дашборде не делаются** (PRD §9.6) | В MVP — голая таблица + поиск по name/email; фильтры по статусу/тиру/recency пост-MVP. |
| 6 | **Отдельный design-pass `.hub`-айдентики не делается** (PRD §11) | UI остаётся на базовом shadcn/Tailwind. Статус-копии из §10 закрепляются внутри соответствующих слайсов. |

---

## 2. Принципы нарезки

- **Вертикальный слайс** = schema + server functions + UI + tests. Демонстрируем end-to-end. Никаких «слой за слоем».
- **Узкая, но полная фича** предпочтительнее широкой и наполовину готовой. Лучше много тонких слайсов, чем мало толстых.
- **HITL/AFK.** AFK = можно реализовать и смержить без живого взаимодействия (всё проверяется кодом и автоматическими сенсорами). HITL = нужен человек (продуктовое решение, ручная QA, реальное железо). Предпочитаем AFK.
- **Зависимости.** Каждый слайс перечисляет, какие предшествующие слайсы должны быть смержены до старта.
- **PRD-маппинг.** Каждый слайс ссылается на параграфы PRD и user stories из §7.

---

## 3. Обзор слайсов

| # | Title | Type | Blocked by | Закрывает (PRD §7) |
|---|-------|------|------------|---------------------|
| 1 | Convex Auth (email/password) + member-аккаунты | AFK | — | Member US1 |
| 2 | Роли + серверные guards + сидинг owner | AFK | 1 | §5 целиком |
| 3 | Member dashboard skeleton + cleanup todo-демо | AFK | 1 | Member US2 (частично) |
| 4 | Subscriptions: схема + назначение стаффом | AFK | 2, 3 | Staff US5, Member US2 |
| 5 | Self check-in (основной поток) | AFK | 4 | Member US3, US5 |
| 6 | Admin dashboard — список членов + поиск | AFK | 4 | Staff US1, US2; Owner US1 |
| 7 | Manual check-in стаффом | AFK | 5, 6 | Staff US4 |
| 8 | Pending subscriptions + renew | AFK | 4, 6 | Staff US6 |
| 9 | Visit history (member + staff view) | AFK | 5 | Member US6, Owner US2 |
| 10 | Final QA pass | HITL | все | — |

Граф зависимостей (топологически):

```
1 ── 2 ── 4 ── 5 ── 7 ── 10
   └─ 3 ─┘    │    │
              ├─ 6 ┘
              ├─ 8
              └─ 9
```

После слайса #4 параллелизуются ветки: #5 (self check-in) и #6 (admin list) можно делать одновременно; #7 ждёт оба.

---

## 4. Кросс-сквозные технические соглашения

Эти соглашения упоминаются в нескольких слайсах. Чтобы не дублировать — выношу сюда.

### 4.1 Часовой пояс

- Все «календарно-дневные» правила (`§6 Location and Time`) — в `Asia/Tbilisi`.
- Серверные даты-как-день храним как `YYYY-MM-DD` строки в зоне Tbilisi.
- Timestamps (моменты времени) храним как Convex `v.number()` (UTC ms).
- Утилита `shared/lib/tbilisi-date.ts` (фронт) и `convex/_lib/tbilisi.ts` (бэк): `toTbilisiDate(ts: number): string`, `currentTbilisiDate(): string`. Реализация через `Intl.DateTimeFormat('en-CA', { timeZone: 'Asia/Tbilisi' })` — без зависимостей.
- Юнит-тесты обязательны: граничные секунды переходов суток, переход через полночь, DST (Tbilisi DST не использует, но тест-кейс зафиксировать).

### 4.2 Статусы подписки

Производные, а не хранимые. Конкретная запись `subscriptions` хранит `startDate`, `endDate`, `assignedAt`. Текущий статус вычисляется из `currentTbilisiDate()`:

- `currentDate < startDate` → `pending`
- `startDate <= currentDate <= endDate` → `active`
- `currentDate > endDate` → `expired`

Не делаем cron-переход pending→active: статус всегда выводится при чтении. Это снимает целый класс багов на границе суток.

### 4.3 Длительности тиров

Из PRD §6 «Subscription Duration Rules»:

| Tier | endDate |
|------|---------|
| `half-day` | `startDate` |
| `daily` | `startDate` |
| `weekly` | `startDate + 6 days` (всего 7 календарных дней включая start) |
| `monthly` | `startDate + 29 days` (всего 30 календарных дней включая start) |

Хелпер `endDateFor(tier, startDate)` живёт в `convex/_lib/subscriptions.ts` и **используется и при назначении, и в тестах**.

### 4.4 FSD-структура фронта

Принятые границы (см. `docs/FRONTEND.md`):

```
apps/hub-web/src/
  app/         # routing, providers, root layout
  pages/       # screens: sign-in, me, admin/members, admin/members/:id
  widgets/     # composite UI: members-table, member-card
  features/    # action units: sign-in, self-check-in, assign-subscription, manual-check-in, renew-subscription, member-search
  entities/    # domain models: user, subscription, check-in (+ api-хуки поверх Convex)
  shared/      # ui (shadcn), lib (tbilisi-date), api (convex client)
```

`steiger` (`make lint-frontend-arch`) валидирует границы. Никаких импортов «снизу вверх».

### 4.5 Статус-копии PRD §10

Все строки из PRD §10 живут в `shared/lib/status-messages.ts` как именованные константы. Используются в слайсах #5, #7, #8. Это даёт единую точку правки копии.

### 4.6 Тестовое покрытие

- `packages/backend` — 100% unit-coverage (гейт `make test-backend-coverage`).
- `packages/harness-linter` — 100% (гейт `make test-harness-coverage`).
- `apps/hub-web` — компонентные тесты на критичные виджеты и фичи (Vitest + Testing Library), без 100%-гейта.
- В каждом слайсе указан минимум тестов, без которых слайс не считается готовым.

---

## 5. Слайсы

Структура каждого слайса:

- **Type / Blocked by / User stories**
- **What to build** — короткое описание поведения end-to-end (не реализация)
- **Data model** — изменения схемы Convex
- **Server functions** — Convex queries/mutations
- **UI** — страницы / виджеты / фичи FSD
- **Acceptance criteria** — что должно быть верно к моменту merge
- **Tests (минимум)** — конкретные тестовые сценарии
- **Notes** — открытые вопросы, риски, ссылки

---

### Slice 1 — Convex Auth (email/password) + member-аккаунты

- **Type:** AFK
- **Blocked by:** —
- **User stories:** Member US1
- **PRD:** §6 Authentication (с отклонением), §6 Onboarding, §9.1 (первый абзац)
- **Отклонение:** PRD §6 требует Google-only; в MVP используем встроенный Password-провайдер Convex Auth.

**What to build.** Базовая авторизация по email/password через Convex Auth. На первом успешном входе автоматически создаётся запись в таблице `users` (роль = `member` по умолчанию; см. слайс #2 для overrides). После логина пользователь редиректится на `/me` и видит свои name + email.

**Data model.**

```ts
// schema.ts
users: defineTable({
  email: v.string(),
  name: v.string(),
  role: v.union(v.literal("member"), v.literal("staff"), v.literal("owner")),
  createdAt: v.number(),
}).index("by_email", ["email"])
```

Конвексовские auth-таблицы (`authAccounts`, `authSessions`, …) подключаются библиотекой Convex Auth.

**Server functions.**

- `auth.ts` — конфигурация Convex Auth с `Password` провайдером, callback `createOrLinkUser` создаёт строку в `users` при первой регистрации.
- `users.me` (query) — возвращает текущего пользователя или `null`.

**UI.**

- `pages/sign-in/` — две формы: «Sign up» / «Sign in» (email + password).
- `features/auth-sign-in/` — поведение, поверх Convex Auth React.
- `app/` — root layout, redirect неавторизованных на `/sign-in`, авторизованных на `/me`.

**Acceptance criteria.**

- [ ] Можно зарегистрироваться по новому email; в БД появляется `users` запись с `role = "member"`.
- [ ] Можно залогиниться существующим аккаунтом; редирект на `/me`.
- [ ] Неавторизованный заход на `/me` → редирект на `/sign-in`.
- [ ] `users.me` возвращает корректные `email` и `name` после логина.
- [ ] Logout очищает сессию, редирект на `/sign-in`.

**Tests (минимум).**

- Convex unit: `createOrLinkUser` идемпотентна (повторный логин не создаёт дубль).
- Convex unit: `users.me` без сессии → `null`.
- UI: рендер `/sign-in`, submit с пустыми полями показывает валидацию.

**Notes.** Email-валидация — на уровне формы; уникальность email — серверным индексом + защитой в `createOrLinkUser`.

---

### Slice 2 — Роли + серверные guards + сидинг owner

- **Type:** AFK
- **Blocked by:** #1
- **User stories:** §5 целиком (роли)
- **PRD:** §5, §6 Onboarding

**What to build.** На уровне сервера появляется единый guard `requireRole(ctx, allowed)`, который читает текущего юзера и валит mutation/query, если роль не входит в `allowed`. Сидинг: переменная окружения `OWNER_EMAILS` (CSV) — при первом логине совпавший email получает роль `owner` вместо `member`. На фронте появляется `RoleGuard` для маршрутов; на `/me` доступен любой авторизованный, на `/admin/*` — только `staff` или `owner`.

**Data model.** Без изменений — поле `role` уже добавлено в #1. Добавляется индекс по `role` для будущих списков стаффа.

**Server functions.**

- `_lib/auth.ts` → `getCurrentUser(ctx)`, `requireRole(ctx, allowed: Role[])`.
- Update `createOrLinkUser`: читать `process.env.OWNER_EMAILS`, выставлять `role = "owner"` для совпавших email.
- `users.upsertStaffByEmail` (mutation, **owner-only**) — выставляет `role = "staff"` существующему юзеру по email. (Используется как backdoor для ручного промоушна стаффа без UI — UI пост-MVP.)

**UI.**

- `app/` — `<RoleGuard role={["staff","owner"]}>` HOC/route element.
- `/admin` (placeholder index) — заглушка «Admin area», доступна только staff/owner. Реальное содержимое в #6.

**Acceptance criteria.**

- [ ] Юзер с email из `OWNER_EMAILS` после регистрации получает `role = "owner"`.
- [ ] Юзер с email вне `OWNER_EMAILS` получает `role = "member"`.
- [ ] Member, заходящий на `/admin`, получает редирект на `/me`.
- [ ] Staff/owner, заходящий на `/admin`, видит заглушку.
- [ ] `users.upsertStaffByEmail` от не-owner возвращает ошибку.

**Tests (минимум).**

- Convex unit: `requireRole` пропускает разрешённые, валит остальные.
- Convex unit: `createOrLinkUser` с `OWNER_EMAILS=eg@x.com` присваивает `owner` для совпадения, `member` иначе.
- UI: `<RoleGuard>` редиректит неподходящие роли.

**Notes.** `OWNER_EMAILS` нормализуется в lowercase + trim. Если переменная не задана — никто автоматически не становится owner; staff/owner промотируются вручную через `upsertStaffByEmail` из консоли Convex (пост-MVP — UI в отдельном слайсе после v0.1.0).

---

### Slice 3 — Member dashboard skeleton + cleanup todo-демо

- **Type:** AFK
- **Blocked by:** #1
- **User stories:** Member US2 (частично — без подписки)
- **PRD:** §9.1

**What to build.** Удаляется демо `todos` (таблица + UI). На `/me` появляется skeleton-страница member dashboard: карточка с name + email, плейсхолдер блока подписки («No subscription. Please approach a staff member.»), плейсхолдер блока visit history («No visits yet.»). Реальное содержимое блоков — в последующих слайсах.

**Data model.**

- Удалить `todos` из `schema.ts`.
- Удалить связанные функции в `convex/`.

**Server functions.**

- Удалить `convex/todos.ts` (или эквивалент).

**UI.**

- Удалить todo-related код из `apps/hub-web/src/`.
- `pages/me/` — структура: header (имя/email/logout), section «Subscription» (placeholder), section «Today’s check-in» (placeholder), section «Visit history» (placeholder).
- `widgets/member-card/` — карточка профиля.
- `entities/user/` — `useCurrentUser()` хук поверх `users.me`.

**Acceptance criteria.**

- [ ] `grep -r todo apps/ packages/` чисто (кроме `node_modules` и истории).
- [ ] `/me` рендерит карточку с name/email текущего пользователя.
- [ ] Все три плейсхолдер-секции присутствуют и читаемы.
- [ ] `make lint` (включая steiger) зелёный — никаких нарушений FSD.

**Tests (минимум).**

- UI: рендер `pages/me` с замоканным `useCurrentUser`.
- UI: logout-кнопка вызывает Convex Auth signOut.

**Notes.** Это «слайс расчистки + плейсхолдеры»: он не даёт нового продуктового поведения, но открывает путь к #4. Сюда же — UI-валидация в Chrome DevTools MCP на desktop + mobile (заявлено в `AGENTS.md` как обязательное при frontend-изменениях).

---

### Slice 4 — Subscriptions: схема + назначение стаффом

- **Type:** AFK
- **Blocked by:** #2, #3
- **User stories:** Staff US5, Member US2
- **PRD:** §6 Subscription Activation, §6 Subscription Duration Rules, §6 Subscription Behavior, §9.5, §9.1

**What to build.** Стафф из admin-области может назначить члену подписку: выбрать tier, дату старта (сегодня / в прошлом / в будущем), endDate считается автоматически. В member dashboard блок «Subscription» начинает показывать tier / status / endDate / days remaining, когда у члена есть подписка. Pending-подписки (start в будущем) видны в карточке отдельным блоком — но логика «1 active + 1 pending» докручивается в #8.

Поскольку #6 (полноценный admin list) ещё не сделан, на этом слайсе делается **минимальная staff-страница `/admin/assign`**: поле email → resolve member → форма tier + startDate → submit. После #6 этот flow переедет на профиль члена, а `/admin/assign` либо останется как shortcut, либо будет удалён.

**Data model.**

```ts
subscriptions: defineTable({
  memberId: v.id("users"),
  tier: v.union(
    v.literal("half-day"),
    v.literal("daily"),
    v.literal("weekly"),
    v.literal("monthly"),
  ),
  startDate: v.string(), // YYYY-MM-DD, Tbilisi local
  endDate: v.string(),   // YYYY-MM-DD, Tbilisi local
  assignedBy: v.id("users"),
  assignedAt: v.number(),
})
  .index("by_member", ["memberId"])
  .index("by_member_and_start", ["memberId", "startDate"])
```

**Server functions.**

- `subscriptions.assign` (mutation, staff-only): аргументы `{ memberId, tier, startDate }`. Расчёт endDate через `endDateFor`. На этом слайсе **не** проверяет «1 active + 1 pending» — это в #8.
- `subscriptions.currentForMember` (query): возвращает `{ active?: SubView, pending?: SubView }`, где `SubView = { tier, startDate, endDate, daysRemaining, derivedStatus }`. Статус выводится через правила §4.2.
- `subscriptions.assignForCurrentMember` НЕ существует — самоназначения подписок нет.

**UI.**

- `features/assign-subscription/` — форма (member email, tier select, startDate picker).
- `pages/admin/assign/` — staff-страница, использует фичу.
- `widgets/subscription-status-card/` — отображает `active` / `pending` блоки.
- `entities/subscription/` — хуки `useCurrentSubscription(memberId)`.
- В `pages/me/` секция «Subscription» теперь показывает реальный статус через `useCurrentSubscription(me.id)`.

**Acceptance criteria.**

- [ ] Стафф на `/admin/assign` находит члена по email, выбирает tier и startDate, видит расчёт endDate.
- [ ] После submit в БД появляется `subscriptions` запись.
- [ ] У члена на `/me` блок «Subscription» сразу показывает tier, derived status, endDate, days remaining.
- [ ] Подписка со startDate сегодня — `active`. С завтрашней startDate — `pending`. С endDate вчера — `expired`.
- [ ] `subscriptions.assign` от member-роли возвращает ошибку.

**Tests (минимум).**

- Unit: `endDateFor` для каждого из 4 тиров.
- Unit: derivedStatus для трёх точек времени (до start, внутри окна, после end).
- Unit: daysRemaining корректен на дне-окончания (=0 vs =1 в зависимости от выбранной семантики; зафиксировать).
- Convex unit: `assign` от не-staff — `requireRole` валит.
- UI: форма `assign-subscription` валидирует выбор tier и startDate, отображает расчётный endDate live.

**Notes.** На момент этого слайса возможен дубликат подписок (стафф может назначить две active). Это сознательно отложено в #8. UX-блокировка («Subscription уже есть») — там же.

---

### Slice 5 — Self check-in (основной поток)

- **Type:** AFK
- **Blocked by:** #4
- **User stories:** Member US3, US5
- **PRD:** §6 Check-In Rules, §8 (1-й приоритет), §9.2, §10 (статус-копии)

**What to build.** На `/me` появляется заметная кнопка `Check in`. По нажатию: сервер проверяет (а) есть ли active subscription, (б) был ли уже check-in сегодня (Tbilisi day). Если оба ок — пишется `check_ins` запись, кнопка превращается в индикатор «Checked in today ✓». Любая попытка (успешная, дубль, expired, без подписки, pending-only) пишется в `check_in_attempts` с outcome.

**Data model.**

```ts
checkIns: defineTable({
  memberId: v.id("users"),
  subscriptionId: v.id("subscriptions"),
  date: v.string(),      // YYYY-MM-DD Tbilisi
  timestamp: v.number(), // UTC ms
  source: v.union(v.literal("self"), v.literal("manual")),
  recordedBy: v.id("users"),
})
  .index("by_member_and_date", ["memberId", "date"])

checkInAttempts: defineTable({
  memberId: v.id("users"),
  timestamp: v.number(),
  date: v.string(),
  source: v.union(v.literal("self"), v.literal("manual")),
  outcome: v.union(
    v.literal("success"),
    v.literal("already_checked_in"),
    v.literal("no_subscription"),
    v.literal("expired"),
    v.literal("pending_only"),
    v.literal("manual_override"), // используется в #7
  ),
  attemptedBy: v.id("users"),
})
  .index("by_member_and_timestamp", ["memberId", "timestamp"])
```

**Server functions.**

- `checkIns.selfCheckIn` (mutation, любая авторизованная роль, но действует на self):
  - Резолвит current user.
  - Вычисляет `today = currentTbilisiDate()`.
  - Проверяет `checkIns.by_member_and_date(me.id, today)` — есть? пишет attempt `already_checked_in`, возвращает `{ ok: false, reason: "already_checked_in" }`.
  - Резолвит current subscription. Нет / expired / pending → attempt `no_subscription` / `expired` / `pending_only`, возвращает `{ ok: false, reason }`.
  - Active → пишет `checkIns` запись (source `self`, recordedBy = me) + attempt `success`. Возвращает `{ ok: true }`.
- `checkIns.todayStatusForMember` (query) — возвращает `{ checkedInToday: boolean, checkInId?: Id }`.

**UI.**

- `features/self-check-in/` — кнопка + state-машина состояний (idle / loading / success / error).
- `pages/me/` секция «Today’s check-in» — рендерит кнопку или статус-карточку.
- Статус-копии из `shared/lib/status-messages.ts` (PRD §10):
  - `success` → "Checked in successfully"
  - `already_checked_in` → "Already checked in today"
  - `pending_only` → "Your subscription has not started yet"
  - `expired` → "Your subscription is expired. Please approach a staff member to renew"
  - `no_subscription` → "You do not have an active subscription. Please approach a staff member"

**Acceptance criteria.**

- [ ] Член с active sub нажимает «Check in» → видит success → запись в `checkIns` и `checkInAttempts(outcome=success)`.
- [ ] Повторное нажатие в тот же Tbilisi-день → «Already checked in today», новой `checkIns` записи нет, в `checkInAttempts` — `already_checked_in`.
- [ ] Член без подписки → «You do not have an active subscription…», attempt `no_subscription`.
- [ ] Член с expired → соответствующее сообщение, attempt `expired`.
- [ ] Член с pending-only → соответствующее сообщение, attempt `pending_only`.
- [ ] Граница суток: check-in в 23:59 Tbilisi и попытка в 00:01 Tbilisi следующего дня — обе успешны (две разные записи).

**Tests (минимум).**

- Unit: `selfCheckIn` для каждого из 5 outcome-ов.
- Unit: граница суток (мок `now` к 23:59:59 и 00:00:01 Tbilisi).
- UI: state-машина self-check-in рендерит правильную копию для каждого reason.

**Notes.** `subscriptionId` в `checkIns` указывает на **active в момент check-in**. Это важно для счётчика «visits this period» в #9.

---

### Slice 6 — Admin dashboard — список членов + поиск

- **Type:** AFK
- **Blocked by:** #4
- **User stories:** Staff US1, US2; Owner US1
- **PRD:** §9.6 (без фильтров — см. отклонение #5), §9.4

**What to build.** `/admin/members` — таблица всех членов с базовыми колонками: name, email, subscription tier, derived status, endDate, checked-in today (✓/—), last visit date, visits this period. Сверху — поле поиска по name/email (substring, case-insensitive). По строке клик → `/admin/members/:id` (профиль члена; контент в #7/#8). Фильтр-чипы по статусу/тиру/recency **не делаются** (отклонение от PRD §9.6 для MVP).

**Data model.** Без изменений схемы — слайс только про чтение.

**Server functions.**

- `members.list` (query, staff-only): возвращает массив `MemberRow`-ов:
  ```ts
  {
    id, name, email,
    subscription: { tier, derivedStatus, endDate } | null,
    checkedInToday: boolean,
    lastVisitDate: string | null,
    visitsThisPeriod: number, // 0 если нет active sub
  }
  ```
  Поиск: опциональный аргумент `q`. В MVP — линейный фильтр в JS на серверной стороне (Convex), без полнотекстового индекса. Лимит 500 членов на ответ; пагинация — пост-MVP.
- `members.byId` (query, staff-only) — для страницы профиля.

**UI.**

- `pages/admin/members/` — таблица + search input.
- `widgets/members-table/` — таблица (shadcn Table).
- `features/member-search/` — debounced input, прокидывает `q` в query.
- `pages/admin/members/[id]/` — placeholder профиля. Реальные действия — в #7 (manual check-in) и #8 (renew).

**Acceptance criteria.**

- [ ] Member, заходящий на `/admin/members`, редиректится на `/me` (через RoleGuard).
- [ ] Staff/owner видит всех членов в таблице.
- [ ] Поиск по подстроке имени или email фильтрует список live.
- [ ] Колонка «Checked-in today» отражает реальный self/manual check-in.
- [ ] `visitsThisPeriod` = 0 для членов без active sub.
- [ ] Клик по строке открывает `/admin/members/:id`.

**Tests (минимум).**

- Convex unit: `members.list` без `q` → все, с `q` → корректная подстрока.
- Convex unit: `visitsThisPeriod` корректно считается внутри окна active sub.
- UI: таблица рендерит ожидаемые колонки и реагирует на ввод в поиск.

**Notes.** «Visits this period» определяется как количество `checkIns` записей с `subscriptionId == activeSub.id` (см. §4.2). Сортировка таблицы — пост-MVP, по умолчанию по name asc.

---

### Slice 7 — Manual check-in стаффом

- **Type:** AFK
- **Blocked by:** #5, #6
- **User stories:** Staff US4
- **PRD:** §9.4, §6 Check-In Rules (staff override), §10 (manual override copy)

**What to build.** На странице члена (`/admin/members/:id`) и в строке таблицы появляется кнопка `Check in` для стаффа. По нажатию: если active sub есть и сегодня не было check-in — обычный success. Если нет active sub / expired / pending — стафф получает confirm-диалог «Manual override?», после подтверждения пишется `checkIns` (source = `manual`, recordedBy = staff) + `check_in_attempts` с outcome `manual_override`. Дубликат за день стаффом — без эффекта, attempt `already_checked_in`.

**Data model.** Без изменений (схема уже готова в #5).

**Server functions.**

- `checkIns.manualCheckIn` (mutation, staff-only):
  - Аргументы `{ memberId, overrideMissingSubscription?: boolean }`.
  - Аналогично self-check-in, но:
    - `recordedBy` = current staff;
    - `source = "manual"`;
    - если нет active sub и `overrideMissingSubscription = true` → пишет `checkIns` без `subscriptionId` (поле становится `v.optional(v.id("subscriptions"))`) + attempt `manual_override`;
    - если `overrideMissingSubscription = false` и нет active sub → возвращает причину, дальше клиент решает спросить подтверждение.

> ⚠️ Изменение схемы: `checkIns.subscriptionId` становится **optional**. Это контролируемое изменение, описать в exec-plan при переносе слайса.

**UI.**

- `features/manual-check-in/` — действие + confirm-диалог.
- На `pages/admin/members/[id]/` + в `widgets/members-table/` появляется action кнопка/cell.
- Статус-копия (PRD §10): `Manual staff approval required` показывается в confirm-диалоге как заголовок.

**Acceptance criteria.**

- [ ] Стафф жмёт «Check in» на члене с active sub → success, запись с `source = "manual"`.
- [ ] Стафф жмёт на члене без подписки → confirm-диалог. После confirm — запись с `source = "manual"`, `subscriptionId = undefined`, attempt `manual_override`.
- [ ] Cancel в диалоге — никаких записей, никаких attempts.
- [ ] Дубль за тот же день — без эффекта, attempt `already_checked_in`.
- [ ] Member-роль не может вызвать `manualCheckIn`.

**Tests (минимум).**

- Convex unit: `manualCheckIn` с/без `overrideMissingSubscription` для всех состояний sub.
- Convex unit: дубликат в тот же день не создаёт второй `checkIns`.
- UI: confirm-диалог появляется ровно при условиях, требующих override.

**Notes.** Reverse check-in **не** делается (PRD §6 «Corrections» — отклонение #3). Если стафф ошибся — в MVP исправление недоступно, ошибка остаётся в истории.

---

### Slice 8 — Pending subscriptions + renew

- **Type:** AFK
- **Blocked by:** #4, #6
- **User stories:** Staff US6
- **PRD:** §6 Subscription Behavior (pending rules, «1 active + 1 pending»), §9.5

**What to build.** Включается инвариант: у члена не может быть больше одной active и одной pending подписки. При попытке назначить второю active — ошибка. При попытке назначить вторую pending — ошибка. Renew = удобный shortcut для назначения подписки сразу после endDate текущей; на профиле появляется кнопка `Renew` (только когда есть active без pending). После renew текущая active остаётся, новая запись получает status `pending`.

**Data model.** Без изменений схемы — только инварианты в server-логике + индекс уже есть.

**Server functions.**

- `subscriptions.assign` дополнить:
  - Прочитать текущие подписки по `by_member`.
  - Вычислить кол-во `active` и `pending` (через derivedStatus).
  - Если новый startDate ≤ today и уже есть active → ошибка `already_has_active`.
  - Если новый startDate > today и уже есть pending → ошибка `already_has_pending`.
- `subscriptions.renew` (mutation, staff-only):
  - Аргументы `{ memberId, tier }`.
  - Резолвит active sub, считает новый `startDate = activeSub.endDate + 1 day`, прокидывает в `assign`.
  - Если active нет — ошибка `no_active_to_renew`.

**UI.**

- `features/renew-subscription/` — кнопка на профиле + tier select.
- `widgets/subscription-status-card/` — теперь умеет рендерить два блока: «Active» и «Pending» (если есть pending).
- Сообщения об ошибках инвариантов — toast на форме `assign-subscription`.

**Acceptance criteria.**

- [ ] У члена есть active sub. Стафф нажимает `Renew` → выбирает tier → создаётся pending sub со startDate = endDate(active) + 1.
- [ ] Попытка через `assign-subscription` назначить вторую active — ошибка.
- [ ] Попытка назначить вторую pending — ошибка.
- [ ] Через 1 calendar day после endDate активной — она становится `expired`, pending становится `active` (через derivedStatus, без cron).
- [ ] На профиле в момент существования pending видны оба блока: «Active … expires DATE» и «Pending … starts DATE».

**Tests (минимум).**

- Convex unit: invariant violations (`already_has_active`, `already_has_pending`).
- Convex unit: `renew` корректно ставит startDate = endDate + 1 day.
- Convex unit: переход «active истекает / pending активируется» — проверяется на трёх временных точках.
- UI: на профиле два блока при наличии pending; кнопка `Renew` скрыта, если pending уже есть.

**Notes.** «Pending subscriptions remain unchanged even if the current subscription is modified» (PRD §6) — в MVP **модификации подписок нет вообще** (отклонение #3 убирает edit/cancel), поэтому правило выполняется тривиально.

---

### Slice 9 — Visit history (member + staff view)

- **Type:** AFK
- **Blocked by:** #5
- **User stories:** Member US6, Owner US2
- **PRD:** §9.1, §9.7, §6 Visit Counting

**What to build.** На `/me` секция «Visit history» показывает список визитов члена (date, source). На `/admin/members/:id` — та же история + блок «Visits this period» с числом визитов внутри окна текущей active sub (или «—» если active нет).

**Data model.** Без изменений.

**Server functions.**

- `checkIns.historyForMember` (query):
  - Member role → только свои визиты.
  - Staff/owner → визиты указанного `memberId`.
  - Возвращает массив `{ date, timestamp, source }` сорт. по `timestamp` desc, лимит 100 (пагинация пост-MVP).
- `checkIns.visitsThisPeriod` (query, staff-only): возвращает `number` (см. §4.2 / выведено в #6).

**UI.**

- `widgets/visit-history-list/` — простой список карточек/строк.
- В `pages/me/` секция «Visit history» подключает widget.
- В `pages/admin/members/[id]/` секция «Visits» подключает widget + summary блок «Visits this period: N».

**Acceptance criteria.**

- [ ] Член видит на `/me` свои визиты (только их).
- [ ] Стафф видит на профиле члена список + счётчик «Visits this period».
- [ ] Member, обращающийся к `historyForMember(otherMemberId)`, получает ошибку или редактированный ответ (по-явному ограничению на сервере).
- [ ] Когда у члена нет active sub — «Visits this period» = `—`.

**Tests (минимум).**

- Convex unit: `historyForMember` контроль доступа (member vs staff).
- Convex unit: `visitsThisPeriod` считает только check-ins с `subscriptionId == activeSub.id`.
- UI: рендер пустого состояния и непустого.

**Notes.** Когда `subscriptionId` у check-in отсутствует (manual override без подписки, см. #7) — такие визиты в счётчик периода не входят, но в общем списке видны.

---

### Slice 10 — Final QA pass

- **Type:** HITL
- **Blocked by:** все предыдущие
- **User stories:** —
- **PRD:** all

**What to build.** Не код, а ручной test plan для подтверждения end-to-end сценариев перед релизом v0.1.0. Документ в `docs/qa/v0.1.0-checklist.md`, который проходится владельцем продукта на реальном железе (ноутбук + телефон, в Tbilisi).

**Покрываемые сценарии (контрольный список).**

1. **Регистрация члена.** Sign up → проверить, что `/me` доступен и role = `member` в БД.
2. **Сидинг owner.** Sign up с email из `OWNER_EMAILS` → role = `owner`, `/admin/members` доступен.
3. **Промоушн staff.** Owner вызывает `users.upsertStaffByEmail` из консоли Convex → у указанного юзера role = `staff` → `/admin/members` доступен.
4. **Назначение подписки.** Staff из `/admin/assign` или `/admin/members/:id` назначает member-у monthly, start = сегодня → member видит active + tier + endDate + days remaining.
5. **Self check-in.** Member на `/me` жмёт `Check in` → success → строка в `checkIns`.
6. **Дубль self check-in.** Повтор того же действия → already_checked_in.
7. **Self check-in без подписки.** Новый member без подписки → no_subscription.
8. **Self check-in с pending only.** Member с подпиской завтра → pending_only.
9. **Self check-in с expired.** Member с подпиской вчера → expired.
10. **Manual check-in с active.** Staff жмёт `Check in` на члене с active → success, source=manual.
11. **Manual override.** Staff жмёт `Check in` на члене без sub → confirm → success с override.
12. **Manual cancel.** Staff жмёт `Check in` без sub → cancel → никаких записей.
13. **Renew.** Member с active monthly → staff renew weekly → pending sub видна, startDate = endDate+1.
14. **Invariant: вторая active.** Попытка назначить ещё одну active → ошибка.
15. **Invariant: вторая pending.** Попытка назначить вторую pending → ошибка.
16. **Граница суток Tbilisi.** Member делает check-in в 23:59 (по серверным часам, проверить на staging) → в 00:01 следующего дня может ещё раз. Зафиксировать в логе.
17. **Visit history member.** На `/me` видны последние визиты.
18. **Visit history staff.** На профиле члена видны визиты + visits this period.
19. **Roles isolation.** Member заходит на `/admin/*` → редирект. Member дёргает `members.list` напрямую (DevTools) → ошибка.
20. **Mobile.** Все экраны на мобильном (Chrome DevTools MCP iPhone 15 viewport) читаемы, кнопки `Check in` и список членов работоспособны.

**Acceptance criteria.**

- [ ] Все 20 пунктов checklist пройдены, отмечены, дата проставлена.
- [ ] Отмечены найденные баги, для каждого либо открыт exec-plan на исправление, либо явно зафиксировано «known issue, post-v0.1.0».

**Tests (минимум).** Сам слайс — это и есть ручные тесты. Автоматических `make test` тут не добавляется.

**Notes.** Если в процессе QA находим краш-баг — отрезаем релиз, открываем bugfix exec-plan, повторяем затронутые пункты после фикса.

---

## 6. Перевод плана в exec-plans

Когда слайс берётся в работу:

1. Копировать `docs/exec-plans/template.md` в `docs/exec-plans/active/NNN-<slug>.md`, где NNN — следующий свободный номер после уже закрытых (на момент написания плана — `021`).
2. Перенести из этого документа: цель, In Scope (acceptance criteria), Out of Scope (что НЕ делается в этом слайсе — особенно намеренно отложенное), Steps (шаги реализации, выводятся из «What to build» + «Tests»).
3. Зафиксировать в Decisions любые отклонения от PRD, перечисленные в §1.3 этого плана.
4. После merge — переместить exec-plan в `docs/exec-plans/completed/`.

Соответствие слайсов и номеров exec-plans:

| Slice | Exec-plan (план) |
|-------|------------------|
| 1 | `021-convex-auth-password.md` |
| 2 | `022-roles-and-guards.md` |
| 3 | `023-member-dashboard-skeleton.md` |
| 4 | `024-subscriptions-assign.md` |
| 5 | `025-self-check-in.md` |
| 6 | `026-admin-members-list.md` |
| 7 | `027-manual-check-in.md` |
| 8 | `028-pending-and-renew.md` |
| 9 | `029-visit-history.md` |
| 10 | `030-mvp-qa-checklist.md` |

---

## 7. Открытые вопросы для уточнения по ходу

Каждый — кандидат стать D-* в соответствующем exec-plan.

- **Q1 (slice 1).** Минимальная политика паролей: длина? Из коробки Convex Auth требует ≥8 символов — оставляем default или ужесточаем?
- **Q4 (slice 4).** «Days remaining» — `endDate - today + 1` (день окончания включается) или `endDate - today` (исключается)? Зафиксировать в `endDateFor` тестах.
- **Q5 (slice 5).** Поведение кнопки `Check in` при offline/потерянной сессии — disable + retry или показывать generic error?
- **Q6 (slice 6).** Лимит 500 членов на `members.list` — порог, при котором делаем пагинацию. Если за полгода `.hub` приближается — выносим в отдельный пост-MVP exec-plan.
- **Q7 (slice 7).** В диалоге manual override — нужно ли требовать «reason» (свободный текст)? PRD не требует; добавление позже — backward-compatible (новое необязательное поле в `checkInAttempts`).
- **Q10 (slice 10).** Где гоняется staging для QA — локально через self-hosted Convex или на отдельном инстансе на cetus?
