# Deploy on Railway with persistent SQLite

This deployment uses one Railway service, the repository Dockerfile, and one Railway Volume mounted at `/data`.

## 1. Push the repository to GitHub

Make sure `.env` is not committed. It is already ignored by both Git and Docker.

```powershell
git status
git add .
git commit -m "Prepare Railway deployment"
git push origin main
```

## 2. Create the Railway service

1. Sign in at https://railway.com/.
2. Click **New Project**.
3. Choose **Deploy from GitHub repo**.
4. Connect GitHub if required and select the assets-tracker repository.
5. Railway will find `Dockerfile` and `railway.toml` in the repository root.

The first deployment may fail until the Telegram variables are added. That is expected.

## 3. Add service variables

Open the service, choose **Variables**, then use **Raw Editor**:

```env
TELEGRAM_BOT_TOKEN=replace-with-real-token
TELEGRAM_OWNER_CHAT_ID=replace-with-real-chat-id
DB_PATH=/data/assets-tracker.db
CANONICAL_SOURCE=webgia_sjc
WEBGIA_SJC_URL=https://webgia.com/gia-vang/sjc/
PNJ_GOLD_URL=https://edge-api.pnj.io/ecom-frontend/v1/get-gold-price?zone=00
SJC_GOLD_URL=https://sjc.com.vn/xml/tygiavang.xml
POLL_TIMES_VN=09:05,12:35,16:05
PORT=8080
RAILWAY_RUN_UID=0
```

`RAILWAY_RUN_UID=0` ensures the container entrypoint can initialize the root-owned Railway volume. The entrypoint then drops privileges and runs the Go process as `appuser`.

Do not copy the local `.env` file into the repository.

## 4. Attach the persistent volume

1. Return to the project canvas.
2. Right-click the canvas or use the command palette.
3. Select **Add Volume**.
4. Connect it to the assets-tracker service.
5. Set the mount path exactly to:

```text
/data
```

The database will then be stored at `/data/assets-tracker.db` and survive deploys and restarts.

Keep the service at one replica. Railway volumes do not support multiple replicas, and SQLite must only be opened by one bot process.

## 5. Deploy

After variables and the volume are attached:

1. Open the service.
2. Choose **Deployments**.
3. Click **Redeploy** on the latest deployment, or push another commit.
4. Open **Logs**.

Expected logs include:

```text
health endpoint listening on :8080
```

The bot should also send its Vietnamese startup message to Telegram.

## 6. Verify persistence

1. Send `/status` to the Telegram bot.
2. Wait for or trigger a successful quote collection.
3. Redeploy the Railway service.
4. Send `/status` again.

Existing quotes and settings should still be present. If they disappear, confirm both values match exactly:

```text
Volume mount: /data
DB_PATH: /data/assets-tracker.db
```

## 7. Optional public health URL

The bot uses Telegram long polling and does not require a public domain. Railway can still use `/healthz` internally during deployment.

If you want to inspect it yourself:

1. Open **Settings > Networking**.
2. Click **Generate Domain**.
3. Open `https://YOUR-DOMAIN/healthz`.

It should return:

```text
ok
```

## 8. Cost and volume limits

Railway's current Free plan provides $1 of monthly resource credit. New Trial accounts receive a one-time $5 credit for up to 30 days. An always-running bot can exceed the free monthly credit, so monitor **Workspace > Usage** during the first week.

Current volume limits include:

- Free and Trial: 0.5 GB per volume.
- Free: one volume per project.
- Hobby: 5 GB default volume size and up to ten volumes per project.

The SQLite database for this bot should remain far below 0.5 GB for a long time.

## 9. Back up the database

Railway supports volume file management and volume backups. Before major schema changes, create a volume backup or download `/data/assets-tracker.db` using the Railway CLI.

Official references:

- https://docs.railway.com/volumes
- https://docs.railway.com/volumes/reference
- https://docs.railway.com/deployments/healthchecks
- https://docs.railway.com/pricing/plans
