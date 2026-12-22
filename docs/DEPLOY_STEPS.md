# Как залить FustyMarketAnalyzer в облако: пошагово

Схема: **публичный репозиторий с кодом** (GitHub Actions запускает сбор по расписанию) + **приватный репозиторий с данными** + **Cloudflare Worker** для Telegram-бота и синхронизации с ПК. Всё бесплатно.

Готовые файлы уже лежат в проекте:

- `~/Projects/FustyMarketAnalyzer/build/public-repo/` и `build/FustyMarketAnalyzer-public.zip` — код для публичного репозитория (без `CHAT.md`, `PLAN.md`, ключей и баз);
- `~/Projects/FustyMarketAnalyzer/build/cloud-seed/` и `build/FustyMarketAnalyzer-data-seed.zip` — начальные данные для приватного репозитория (`market.db`, `latest.json`, `app-sync.json.gz`, `watchlist.json`, `alert_state.json`);
- `~/Projects/FustyMarketAnalyzer/worker/` — код Cloudflare Worker;
- `~/Projects/FustyMarketAnalyzer/docs/CLOUD.md` — полное описание схемы и ограничений.

## Все ссылки

- Создать репозиторий на GitHub: https://github.com/new
- Fine-grained токены GitHub: https://github.com/settings/personal-access-tokens/new
- Классические токены (если нужно): https://github.com/settings/tokens
- Документация GitHub Actions: https://docs.github.com/en/actions
- Создать Telegram-бота: https://t.me/BotFather
- Узнать свой chat id: https://t.me/userinfobot
- Telegram Bot API (setWebhook): https://core.telegram.org/bots/api#setwebhook
- Cloudflare (регистрация/панель): https://dash.cloudflare.com/
- Документация Cloudflare Workers: https://developers.cloudflare.com/workers/
- Wrangler CLI: https://developers.cloudflare.com/workers/wrangler/
- Официальный бот STALZONE API (заявка/ключи/`/myapps`): https://t.me/stalzone_api_bot
- Документация STALZONE API: https://eapi.stalzone.com/
- Регистрация приложения EXBO: https://eapi.stalzone.com/registration.html

## Шаг 1. Приватный репозиторий с данными

1. Открой https://github.com/new.
2. Repository name: `FustyMarketAnalyzer-data`.
3. Выбери **Private**, нажми **Create repository**.
4. На странице пустого репозитория нажми **uploading an existing file** и перетащи в корень все 5 файлов из папки `~/Projects/FustyMarketAnalyzer/build/cloud-seed/` (или распакуй `build/FustyMarketAnalyzer-data-seed.zip`):
   - `market.db`
   - `latest.json`
   - `app-sync.json.gz`
   - `watchlist.json`
   - `alert_state.json`
5. Commit changes в ветку `main`.

Проверь: файлы должны лежать в корне репозитория, а не во вложенной папке.

## Шаг 2. Публичный репозиторий с кодом

Важно: не делай публичным старый приватный репозиторий с `docs/CHAT.md` — там личная переписка. Используй подготовленную чистую копию.

1. Открой https://github.com/new.
2. Repository name: `FustyMarketAnalyzer-public` (или другое имя; тогда запомни его).
3. Выбери **Public**, нажми **Create repository**.
4. Загрузи содержимое папки `~/Projects/FustyMarketAnalyzer/build/public-repo/` (92 файла, включая скрытую папку `.github`).

Если через сайт неудобно, из терминала:

```bash
cd ~/Projects/FustyMarketAnalyzer/build/public-repo
git init -b main
git add .
git -c user.name="Fusty" -c user.email="fustis@users.noreply.github.com" commit -m "Initial public version"
git remote add origin https://github.com/fustis/FustyMarketAnalyzer-public.git
git push -u origin main
```

При запросе пароля GitHub можно вставить fine-grained PAT (создаётся на шаге 3) или использовать вход через браузер/GitHub Desktop.

## Шаг 3. Токены и секреты GitHub

1. Создай fine-grained PAT: https://github.com/settings/personal-access-tokens/new
   - Token name: `fusty-market-data`;
   - Expiration: на твой выбор (например, 90 дней или 1 год);
   - Repository access → **Only select repositories** → `fustis/FustyMarketAnalyzer-data`;
   - Permissions → Repository permissions → **Contents: Read and write** (Metadata: Read-only появится сам);
   - Generate token и скопируй его.
2. Открой настройки секретов публичного репозитория:
   `https://github.com/fustis/FustyMarketAnalyzer-public/settings/secrets/actions`
   (если имя репозитория другое — подставь его).
3. Добавь **New repository secret**:

| Имя | Значение |
| --- | --- |
| `DATA_REPO_TOKEN` | Тот fine-grained PAT с доступом к `FustyMarketAnalyzer-data` |
| `STALZONE_CLIENT_ID` | Client ID твоего одобренного приложения EXBO |
| `STALZONE_CLIENT_SECRET` | Client Secret приложения EXBO |
| `TELEGRAM_BOT_TOKEN` | Токен твоего бота от `@BotFather` |
| `TELEGRAM_CHAT_ID` | Твой числовой chat id |

Если приватный репозиторий назван не `FustyMarketAnalyzer-data`, добавь Variable `DATA_REPO` со значением `fustis/имя-репозитория`:
`https://github.com/fustis/FustyMarketAnalyzer-public/settings/variables/actions`.

4. Включи права workflow: `https://github.com/fustis/FustyMarketAnalyzer-public/settings/actions` → **Workflow permissions** → **Read and write permissions** → Save. Это нужно для месячного `heartbeat.yml`, чтобы GitHub не отключал расписание публичного репозитория через 60 дней.

Ключи EXBO можно посмотреть/перевыпустить через `@stalzone_api_bot` → `/myapps`. Не присылай их в чат.

## Шаг 4. Свой Telegram-бот

1. Открой https://t.me/BotFather → `/newbot` → придумай имя и username, заканчивающийся на `bot`.
2. Скопируй токен вида `123456789:AA...` — это `TELEGRAM_BOT_TOKEN`.
3. Узнай свой chat id: напиши что-нибудь боту https://t.me/userinfobot — он покажет числовой ID. Это `TELEGRAM_CHAT_ID`.
4. Добавь оба значения в Secrets публичного репозитория (шаг 3).

## Шаг 5. Cloudflare Worker (бот и синхронизация)

1. Зарегистрируйся/войди в Cloudflare: https://dash.cloudflare.com/ (карта для Workers Free не нужна).
2. В терминале:

```bash
cd ~/Projects/FustyMarketAnalyzer/worker
npx wrangler login
npx wrangler secret put TELEGRAM_BOT_TOKEN
npx wrangler secret put TELEGRAM_WEBHOOK_SECRET
npx wrangler secret put TELEGRAM_ALLOWED_CHAT_ID
npx wrangler secret put GITHUB_DATA_TOKEN
npx wrangler secret put APP_SYNC_TOKEN
npx wrangler deploy
```

- `TELEGRAM_WEBHOOK_SECRET` и `APP_SYNC_TOKEN` — длинные случайные строки; сгенерируй, например: `openssl rand -hex 24`. Сохрани их.
- `TELEGRAM_ALLOWED_CHAT_ID` — твой chat id из шага 4.
- `GITHUB_DATA_TOKEN` — fine-grained PAT только на приватный репозиторий с данными, право **Contents: Read and write** (нужно для `/watch` и `/unwatch`; можно сделать отдельный токен от `DATA_REPO_TOKEN`). Если команды `/watch` не нужны, хватит Read-only.
- Если приватный репозиторий называется иначе, поправь `GITHUB_DATA_REPO` в `worker/wrangler.toml` перед `deploy`.
- После `deploy` Wrangler покажет адрес вида `https://fusty-market-bot.xxxx.workers.dev`. Проверь: `curl https://fusty-market-bot.xxxx.workers.dev/health` → `{"ok":true,...}`.

3. Установи webhook (подставь свои значения):

```bash
curl -sS "https://api.telegram.org/bot<TOKEN>/setWebhook" \
  -H 'Content-Type: application/json' \
  -d '{"url":"https://fusty-market-bot.xxxx.workers.dev/telegram","secret_token":"<WEBHOOK_SECRET>","allowed_updates":["message","callback_query"]}'
```

Проверка: `curl "https://api.telegram.org/bot<TOKEN>/getWebhookInfo"`.

## Шаг 6. Первый запуск сбора

1. Открой Actions публичного репозитория:
   `https://github.com/fustis/FustyMarketAnalyzer-public/actions`
2. Выбери workflow **auction-collect** → **Run workflow** → оставь `duration=4m` → **Run workflow**.
3. Подожди 5–6 минут. В логах должно быть `collect done: ... throttled=0 ...`, а в приватном репозитории обновятся `market.db`, `latest.json`, `app-sync.json.gz`.
4. Дальше сбор запускается сам каждые 10 минут (cron `*/10 * * * *`), 4 минуты, 3 потока, не более 90 запросов за запуск, только `watchlist.json` — щадящий режим.
5. Если в логах `403 Cloudflare 1010` — не обходи защиту; напиши в issue-трекер/Discord EXBO. Тогда облачный сбор с GitHub не заработает, и нужен другой хостинг (старый телефон/ноутбук с тем же режимом).

## Шаг 7. Синхронизация приложения на ноутбуке

Когда Worker уже отвечает и есть `APP_SYNC_TOKEN`, создай файл:

```bash
cat > ~/.local/share/FustyMarketAnalyzer/cloud.json <<'EOF'
{"url":"https://fusty-market-bot.xxxx.workers.dev/api/sync","token":"<APP_SYNC_TOKEN>","collect":"cloud","poll_minutes":5}
EOF
chmod 600 ~/.local/share/FustyMarketAnalyzer/cloud.json
```

Закрой и снова открой приложение **Fusty's Market Analyzer**. В `~/.local/share/FustyMarketAnalyzer/session.log` должны появиться `cloud sync ok` и периодически `cloud refresh`. В режиме `collect: "cloud"` приложение не обращается к EXBO само, а раз в 5 минут забирает свежие данные из Worker — это исключает одновременный сбор с двух мест. Для возврата локального сбора укажи `"collect":"local"`, но тогда не запускай облачный workflow на тех же ключах одновременно.

## Проверка бота

Напиши боту:

- `/status` — свежесть данных и число позиций;
- `/price АК-105` — цена, медиана, ликвидность, сигнал;
- `/top` — движения и расчётные перепродажи;
- `/watch <название>` / `/unwatch <название>` — избранное;
- `/help` — справка.

Если бот молчит — проверь `getWebhookInfo`, `TELEGRAM_ALLOWED_CHAT_ID` и секреты Worker (`npx wrangler secret list`).
