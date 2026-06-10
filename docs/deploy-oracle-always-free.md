# Deploy on Oracle Cloud Always Free

This deployment uses one Oracle Cloud Always Free VM, a single Go binary, systemd, and SQLite on local disk.

## 1. Create the VM

1. Open Oracle Cloud Console.
2. Go to **Compute > Instances > Create instance**.
3. Use your tenancy **home region** and an **Always Free eligible** image.
4. Recommended shape:
   - **VM.Standard.A1.Flex** with 1 OCPU and 1 GB RAM if available.
   - Use **Ubuntu** for simpler package commands.
5. Put the instance in a public subnet with a public IPv4 address.
6. Save the generated private SSH key.
7. Keep inbound networking minimal:
   - Allow SSH `22/tcp` only from your IP if possible.
   - Do not open `8080` unless you explicitly want the optional health endpoint public.

Oracle reference:
- Always Free compute and block volume limits: https://docs.oracle.com/en-us/iaas/Content/FreeTier/freetier_topic-Always_Free_Resources.htm
- First Linux instance tutorial: https://docs.oracle.com/en-us/iaas/Content/Compute/tutorials/first-linux-instance/overview.htm
- Security lists: https://docs.oracle.com/en-us/iaas/Content/Network/Concepts/securitylists.htm

## 2. SSH into the VM

From Windows PowerShell:

```powershell
ssh -i C:\path\to\oracle-private-key.key ubuntu@YOUR_PUBLIC_IP
```

If you used Oracle Linux instead of Ubuntu, the username is usually `opc`.

## 3. Prepare directories and user

On the VM:

```bash
sudo useradd --system --home /var/lib/assets-tracker --shell /usr/sbin/nologin assets
sudo mkdir -p /opt/assets-tracker /etc/assets-tracker /var/lib/assets-tracker
sudo chown -R assets:assets /var/lib/assets-tracker
sudo chmod 750 /var/lib/assets-tracker
```

## 4. Build the binary locally

For the recommended A1 ARM VM:

```powershell
$env:GOOS="linux"
$env:GOARCH="arm64"
go build -o assets-tracker ./cmd/assets-tracker
Remove-Item Env:\GOOS
Remove-Item Env:\GOARCH
```

If you created an AMD `VM.Standard.E2.1.Micro` VM, use:

```powershell
$env:GOOS="linux"
$env:GOARCH="amd64"
go build -o assets-tracker ./cmd/assets-tracker
Remove-Item Env:\GOOS
Remove-Item Env:\GOARCH
```

## 5. Upload binary and config

From Windows PowerShell:

```powershell
scp -i C:\path\to\oracle-private-key.key .\assets-tracker ubuntu@YOUR_PUBLIC_IP:/tmp/assets-tracker
scp -i C:\path\to\oracle-private-key.key .\deploy\assets-tracker.env.example ubuntu@YOUR_PUBLIC_IP:/tmp/assets-tracker.env
scp -i C:\path\to\oracle-private-key.key .\deploy\assets-tracker.service.example ubuntu@YOUR_PUBLIC_IP:/tmp/assets-tracker.service
```

On the VM:

```bash
sudo install -o root -g root -m 0755 /tmp/assets-tracker /opt/assets-tracker/assets-tracker
sudo install -o root -g root -m 0644 /tmp/assets-tracker.service /etc/systemd/system/assets-tracker.service
sudo install -o root -g root -m 0600 /tmp/assets-tracker.env /etc/assets-tracker/assets-tracker.env
sudo nano /etc/assets-tracker/assets-tracker.env
```

Set real values:

```env
TELEGRAM_BOT_TOKEN=...
TELEGRAM_OWNER_CHAT_ID=...
DB_PATH=/var/lib/assets-tracker/assets-tracker.db
CANONICAL_SOURCE=webgia_sjc
WEBGIA_SJC_URL=https://webgia.com/gia-vang/sjc/
POLL_TIMES_VN=09:05,12:35,16:05
```

## 6. Start the service

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now assets-tracker
sudo systemctl status assets-tracker
```

Watch logs:

```bash
journalctl -u assets-tracker -f
```

Restart after config changes:

```bash
sudo systemctl restart assets-tracker
```

## 7. Backup SQLite

Stop the service briefly, copy the database, then start it again:

```bash
sudo systemctl stop assets-tracker
sudo cp /var/lib/assets-tracker/assets-tracker.db "$HOME/assets-tracker.db.backup"
sudo systemctl start assets-tracker
```

## 8. Future GitHub Actions target

The CI/CD flow should build `linux/arm64`, copy the binary to `/tmp/assets-tracker`, install it into `/opt/assets-tracker/assets-tracker`, and restart `assets-tracker.service` over SSH.

Do not put Telegram tokens in GitHub Actions logs. Store these as VM-local secrets in `/etc/assets-tracker/assets-tracker.env`; Actions only needs SSH host, user, and private key.
