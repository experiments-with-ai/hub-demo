# Гипотеза: workflow как проверяемое состояние

> Самая сильная гипотеза — не «лучший prompt» и не «сразу строим supervisor/worker runtime».
> Workflow должен стать **проверяемым состоянием** repo / PR / artifacts. Маленький
> deterministic workflow-check на post-state и манифест — первый шаг; trace и
> auto-resume приходят слоем позже.

Согласие с этой позицией — примерно 85–90%. Она не меняет направление, но
приземляет его и снижает риск overengineering: первым PR должен идти не полноценный
supervisor/worker runtime, а маленький workflow-check, который проверяет post-state
и artifacts.

---

## Где мнение правдиво

1. **Понижает supervisor/worker auto-resume с «первого PR» до «следующего слоя».**
   Полноценный loop быстро превращается в отдельный продукт: session IDs, retry
   policy, resume, false positives, уведомления, orchestration. Это уводит фокус
   от .hub MVP.

2. **Ставит post-state выше trace.** Исходная идея — `supervisor` запускает
   `worker`, потом `check-rules.sh $SID $PR`, и при fail резюмирует worker'а со
   списком нарушений. Здравая идея, но чистый trace даёт ложный PASS:
   - команда могла запускаться до последнего edit,
   - не на финальной ветке,
   - UI мог быть проверен без mobile,
   - PR мог быть с красным CI,
   - plan мог остаться в `active/`.

   Финальная формулировка сильнее: *trace = evidence layer, source of truth =
   repo / branch / PR / CI / artifacts*.

3. **Добавляет check / evidence manifest.** Без манифеста даже post-state не знает,
   были ли `make test` / `make build` запущены после последнего изменения.
   `gitHead`, `treeHash`, статусы команд и desktop/mobile evidence — слой, который
   превращает «агент сказал» в проверяемый факт.

4. **Оставляет reviewer, но сужает его роль.**
   - **Checker** проверяет *процесс*: branch, checks, plan, PR, CI, artifacts.
   - **Reviewer** проверяет *смысл*: product logic, security, role boundaries,
     tests, architecture, scope creep.

   Это лучше, чем «убрать reviewer, потому что checker всё проверит»: checker не
   поймёт, хорошее ли решение, не сломана ли доменная логика, нет ли security smell.

5. **Совпадает с Harness Engineering.** Когда агенту не хватает способности,
   правильный вопрос — не «как заставить его стараться», а *какую capability сделать
   legible and enforceable*. Знания и планы живут в repo, versioned и co-located,
   а не в чате.

## Где я бы чуть поправил

- **`docs/hypotheses.md` важнее workflow-check по impact — нет.** Это отличный
  Step 0: дешёвый PR, структурирует знания, убирает потерю решений из Telegram.
  Но по влиянию на «false done» главный инкремент — workflow-check + manifest.
  Формулировка: `docs/hypotheses.md` — *первый по простоте*, workflow-check —
  *первый по инженерному leverage*.

- **Manifest и workflow-check — один первый инкремент, не Step 1 → Step 2.**
  Без manifest'а checker слаб; без checker'а manifest — просто лог. Минимальный
  PR: `.harness/runs/latest.json` schema + `make workflow-check`, даже если первая
  версия проверяет только 5–6 правил.

- **Supervisor/worker не понижать слишком далеко.** Это не immediate S-tier, но
  точно future S-tier. Как только ручной workflow-check несколько раз поймает
  реальные нарушения, auto-resume станет естественным следующим шагом.

---

## Финальный ответ

### Immediate S-tier

#### 1. Minimal workflow-check на post-state + artifacts

Главный следующий harness-инкремент. Проверяет:

- `branch_not_main_dev`
- `working_tree_clean`
- `active_plan_absent_when_done`
- `completed_plan_has_no_open_checkboxes`
- `required_checks_have_current_manifest`
- `frontend_diff_has_desktop_mobile_evidence`
- `reviewer_verdict_present`
- `pr_exists`
- `ci_green`

Это прямое отражение текущего workflow: plan/branch, `make fmt`/`lint`/`test`/`build`,
desktop/mobile UI validation, isolated reviewer, plan close, PR, green CI. В AGENTS
эти шаги уже обязательны — проблема в том, что они пока текстовые, а не
machine-checkable.

#### 2. Check / evidence manifest

Без manifest'а нельзя честно доказать freshness проверок. Минимум:

```json
{
  "gitHead": "...",
  "treeHash": "...",
  "commands": {
    "make fmt":   { "status": "pass", "finishedAt": "..." },
    "make lint":  { "status": "pass", "finishedAt": "..." },
    "make test":  { "status": "pass", "finishedAt": "..." },
    "make build": { "status": "pass", "finishedAt": "..." }
  },
  "frontendEvidence": {
    "desktop": { "viewport": "1366x900", "kind": "screenshot", "path": "..." },
    "mobile":  { "viewport": "393x852",  "kind": "screenshot", "path": "..." }
  }
}
```

Checker должен уметь сказать «`make test` PASS, но на старом `treeHash`» или
«mobile evidence missing», а не верить self-report агента.

#### 3. Frontend evidence convention

```
IF   diff touches apps/hub-web/**
THEN desktop + mobile evidence is required
```

Скриншоты / video коммитить не обязательно — можно хранить в CI artifacts,
temporary artifact store, `.harness/artifacts/` под gitignore или в PR body.
Важно, чтобы checker видел desktop/mobile evidence **после последнего frontend
edit**.

#### 4. Reviewer — оставить, разделить ответственность

Не убирать reviewer. Убрать из него mechanical workflow policing.

| Роль     | Зона ответственности                                                       |
| -------- | -------------------------------------------------------------------------- |
| Checker  | branch, checks, plan, PR, CI, artifacts                                    |
| Reviewer | correctness, product logic, security, role boundaries, tests, architecture, scope creep |

Это сохраняет пользу clean-context review, но не заставляет LLM делать работу,
которую лучше делает deterministic script.

#### 5. Curated `docs/hypotheses.md`

Быстрый Step 0 — не большой бот и не raw Telegram dump. В repo попадают
*curated* hypotheses, decisions, evidence, next experiments:

| ID    | Hypothesis                                            | Tier | Evidence                       | Next experiment                  | Status |
| ----- | ----------------------------------------------------- | ---- | ------------------------------ | -------------------------------- | ------ |
| H-001 | Post-state workflow-check reduces missed steps        | S    | agent runs + chat observations | test on 3 slices                 | active |
| H-002 | UI evidence reduces false "validated" reports         | S    | frontend runs                  | require desktop/mobile manifest  | active |

Соответствует принципу *repo is system of record*, но без превращения repo
в мусорный архив чатов.

#### 6. Vertical .hub slices — продолжать параллельно

Не превращать checker в новый бесконечный harness-проект. `.hub` должен оставаться
реальным продуктовым полигоном, а не только стендом для orchestration tooling.

### A-tier

#### 7. Formal MUST / WHEN / STOP workflow

Полезно, но не вместо checker'а:

```
WHEN diff touches apps/hub-web/**
MUST capture desktop evidence
MUST capture mobile evidence width < 500
STOP if app cannot be launched
```

#### 8. Trace adapter

Добавлять после ручного workflow-check:

```bash
harness workflow-check --session "$SID"
```

Trace усиливает checker, но не главный источник истины.

#### 9. Supervisor / worker auto-resume

Добавлять, когда workflow-check уже полезен вручную:

```
worker finishes
  → workflow-check runs
    → if FAIL → resume worker with remediation table
    → if PASS → proceed
```

Сильная гипотеза, но не первый PR.

#### 10. Doc drift graph

Начать с механики: broken links, stale paths, refs / backrefs, changed file →
related docs. Не начинать со «полностью semantic doc linter».

#### 11. Metrics / A-B

Логировать сразу:

- `workflow_miss_rate`
- `time_to_green_pr`
- `resume_cycles_count`
- `reviewer_changes_requested_count`
- `ci_red_to_green_cycles`
- `frontend_evidence_present_rate`
- `human_interventions_count`

Иначе спор останется на уровне ощущений.

### Later / B-tier

TDD как обязательный режим для всего, daily audit agent, browser validation
subagent, отдельная архитектура модели для reviewer, semantic doc linter,
customer / non-dev self-development, reusable harness playbook, community /
article / challenge — всё может быть полезно, но **после первого measured loop**.

---

## Самая короткая финальная формулировка

Мнение сдвигает фокус с «строим автономный supervisor/worker runtime» на
«добавляем маленький проверяемый контур, который сразу уменьшает false done».

**Финальный next bet:**

1. `docs/hypotheses.md` как curated log
2. `.harness/runs/latest.json` manifest
3. `make workflow-check` на post-state + manifest
4. frontend desktop / mobile evidence rule
5. reviewer оставить как semantic gate
6. trace adapter — later
7. supervisor / worker auto-resume — later

> Главная S-гипотеза: **workflow должен стать проверяемым состоянием
> repo / PR / artifacts. Trace и auto-resume — полезные надстройки, но не
> первый источник истины.**
