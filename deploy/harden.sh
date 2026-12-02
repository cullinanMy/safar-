#!/usr/bin/env bash
# Serverni himoyalash va holatini tekshirish. Bir marta (va istalgan vaqt qayta) serverda root bo'lib:
#   bash /opt/safar/deploy/harden.sh
# Nima qiladi:
#   1) ufw: faqat 22, 80, 443 (443/udp ham — HTTP/3); qolgan hamma port yopiq
#   2) fail2ban: SSH'ga parol terib ko'rishlarni bloklaydi
#   3) unattended-upgrades: xavfsizlik yangilanishlari o'zi o'rnatiladi
#   4) SSH: kalit bor bo'lsa parol bilan kirishni o'chiradi (kalit YO'Q bo'lsa — tegmaydi, ogohlantiradi)
#   5) backup cron: 03:00 da backup.sh — yo'q bo'lsa qo'shadi
#   6) Holat hisoboti: RAM, disk, konteynerlar, ochiq portlar, oxirgi backup, sayt javobi
# Xavfsiz: hech narsani o'chirmaydi, konteynerlarga tegmaydi, qayta ishga tushirish kerak emas.
set -euo pipefail
say() { printf '\033[1;33m▸ %s\033[0m\n' "$*"; }
ok() { printf '  \033[1;32m✓\033[0m %s\n' "$*"; }
warn() { printf '  \033[1;31m!\033[0m %s\n' "$*"; }
[ "$(id -u)" = 0 ] || { echo "root bo'lib ishga tushiring"; exit 1; }
export DEBIAN_FRONTEND=noninteractive

say "Paketlar"
apt-get update -qq
apt-get install -y -qq ufw fail2ban unattended-upgrades apt-listchanges >/dev/null
ok "ufw, fail2ban, unattended-upgrades o'rnatilgan"

say "Firewall (ufw)"
ufw default deny incoming >/dev/null
ufw default allow outgoing >/dev/null
ufw allow 22/tcp >/dev/null
ufw allow 80/tcp >/dev/null
ufw allow 443/tcp >/dev/null
ufw allow 443/udp >/dev/null
ufw --force enable >/dev/null
# Docker ufw'ni chetlab o'tadi (iptables DOCKER zanjiri). compose'da faqat web 80/443 ni ochadi — qolganlari expose,
# shuning uchun bu yerda qo'shimcha ish kerak emas; lekin tekshirib qo'yamiz (pastda "Ochiq portlar").
ok "faqat 22, 80, 443 ochiq"

say "fail2ban (SSH)"
cat > /etc/fail2ban/jail.d/safar.local <<'EOF'
[sshd]
enabled = true
maxretry = 5
findtime = 10m
bantime = 1h
EOF
systemctl enable --now fail2ban >/dev/null 2>&1 || true
systemctl restart fail2ban
ok "5 ta noto'g'ri urinish → 1 soat blok"

say "Avtomatik xavfsizlik yangilanishlari"
cat > /etc/apt/apt.conf.d/20auto-upgrades <<'EOF'
APT::Periodic::Update-Package-Lists "1";
APT::Periodic::Unattended-Upgrade "1";
APT::Periodic::AutocleanInterval "7";
EOF
ok "yoqildi (faqat security yangilanishlari)"

say "SSH"
if [ -s /root/.ssh/authorized_keys ] && grep -qE '^(ssh-|ecdsa-)' /root/.ssh/authorized_keys; then
  mkdir -p /etc/ssh/sshd_config.d
  cat > /etc/ssh/sshd_config.d/90-safar.conf <<'EOF'
PasswordAuthentication no
KbdInteractiveAuthentication no
PermitRootLogin prohibit-password
MaxAuthTries 4
EOF
  if sshd -t 2>/dev/null; then
    systemctl reload ssh 2>/dev/null || systemctl reload sshd 2>/dev/null || true
    ok "parol bilan kirish o'chirildi — faqat kalit (authorized_keys bor)"
  else
    rm -f /etc/ssh/sshd_config.d/90-safar.conf
    warn "sshd konfiguratsiyasi tekshiruvdan o'tmadi — parol kirishi o'zgartirilmadi"
  fi
else
  warn "root uchun SSH kalit yo'q — parol kirishi QOLDIRILDI. Mac'da: ssh-copy-id root@SERVER_IP, keyin shu skriptni qayta."
fi

say "Backup cron"
if crontab -l 2>/dev/null | grep -q 'deploy/backup.sh'; then
  ok "bor: $(crontab -l | grep backup.sh)"
else
  (crontab -l 2>/dev/null; echo "0 3 * * * /opt/safar/deploy/backup.sh >> /var/log/safar-backup.log 2>&1") | crontab -
  ok "qo'shildi: har kecha 03:00 → Telegram'ga"
fi
if [ -f /opt/safar/deploy/.env ]; then
  [ "$(stat -c %a /opt/safar/deploy/.env)" = 600 ] || { chmod 600 /opt/safar/deploy/.env; ok ".env ruxsati 600 qilindi"; }
fi

echo
say "===== HOLAT HISOBOTI ====="
echo "Vaqt: $(date -Is)   Uptime: $(uptime -p)"
echo "CPU: $(nproc) vCPU   RAM: $(free -h | awk '/Mem:/ {print $3 " / " $2 " band"}')   Disk: $(df -h / | awk 'NR==2 {print $3 " / " $2 " (" $5 ")"}')"
echo
echo "Konteynerlar:"
(cd /opt/safar/deploy && docker compose ps --format 'table {{.Name}}\t{{.Status}}') 2>/dev/null || warn "docker compose ps ishlamadi"
echo
echo "Docker resurslari:"
docker stats --no-stream --format '  {{.Name}}: CPU {{.CPUPerc}}, RAM {{.MemUsage}}' 2>/dev/null || true
echo
echo "Tashqariga ochiq portlar (0.0.0.0 / [::]):"
ss -tulnH 2>/dev/null | awk '{print $1, $5}' | grep -E '0\.0\.0\.0|\[::\]|\*:' | sort -u | sed 's/^/  /'
echo
echo "ufw: $(ufw status | head -1)   fail2ban: $(fail2ban-client status sshd 2>/dev/null | grep 'Currently banned' | awk '{print $NF}' | sed 's/^/bloklangan IP: /')"
echo
echo "Oxirgi backup (log):"
tail -3 /var/log/safar-backup.log 2>/dev/null | sed 's/^/  /' || echo "  (hali log yo'q)"
echo
DOMAIN=$(grep -E '^DOMAIN=' /opt/safar/deploy/.env 2>/dev/null | cut -d= -f2 | tr -d '\r')
if [ -n "$DOMAIN" ]; then
  code=$(curl -s -m 10 -o /dev/null -w '%{http_code}' "https://$DOMAIN/healthz" || echo 000)
  [ "$code" = 200 ] && ok "https://$DOMAIN/healthz → 200" || warn "https://$DOMAIN/healthz → $code"
fi
echo
echo "Oxirgi 5 daqiqadagi API xatolari (error/panic):"
(cd /opt/safar/deploy && docker compose logs --since 5m api bot 2>/dev/null | grep -iE '"level":"(error|fatal)"|panic' | tail -5 | cut -c1-200 | sed 's/^/  /') || true
echo
say "Tayyor. Shu natijani to'liq nusxalab yuboring."
