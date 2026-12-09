#!/usr/bin/env bash
# Run on the OA host with the verified IM release folder as the sole argument.
set -euo pipefail
stage=$(realpath "${1:?staged IM release}")
[[ $(id -u) = 0 && "$stage" == /tmp/yongbo-im.* && -x "$stage/oa-im" && -x "$stage/oa-workflow" && -x "$stage/centrifugo" ]]
exec 8>/run/lock/yongbo-oa-im-deploy.lock; flock -x 8
site=/etc/nginx/sites-available/oa.yongbo.cloud
test -f "$site"
source /root/ecommerce_ai/shared/main.env 2>/dev/null || true
source /etc/yongbo-oa-live/service.env
[[ "$DB_NAME" == "$OA_FORMAL_DATABASE" && "$DB_NAME" =~ ^[A-Za-z0-9_]+$ ]]
export MYSQL_PWD="$DB_PASS"
mysql=(mysql --connect-timeout=5 -h "$DB_HOST" -P "${DB_PORT:-3306}" -u "$DB_USER" -NB "$DB_NAME")
peer=$("${mysql[@]}" -e "SELECT Host FROM mysql.user WHERE User='oa_formal_extension'")
[[ "$peer" =~ ^[A-Za-z0-9.:-]+$ ]]
[[ $("${mysql[@]}" -e "SELECT count(*) FROM schema_migrations WHERE file_name='152_oa_business_extensions.sql' AND status='applied'") = 1 ]]
"$stage/deploy/run-pending-migrations.sh" --base-dir /root/ecommerce_ai
for table in im_conversations im_invitations im_messages im_outbox im_online im_shop_stewards im_groups im_group_members im_conversation_state im_pinned_messages im_message_details im_message_changes im_chat_files im_message_payloads; do
  "${mysql[@]}" -e "GRANT SELECT, INSERT, UPDATE, DELETE ON \`$DB_NAME\`.\`$table\` TO 'oa_formal_extension'@'$peer'"
done
unset MYSQL_PWD

base=/srv/yongbo-oa-im
release=$base/releases/$(date -u +%Y%m%dT%H%M%S)-$(sha256sum "$stage/oa-im" | cut -c1-12)
install -d -m755 "$release" /etc/nginx/oa-im.d
install -d -m750 -g yongbo-oa-live /etc/yongbo-oa-im
install -m755 "$stage/oa-im" "$stage/oa-workflow" "$stage/centrifugo" "$release/"
install -d -m750 -g yongbo-oa-live "$release/config"
main_build=$(readlink -f /root/ecommerce_ai/current)
for config_name in frontend_access.json category_erp_mapping_seed.json category_seed.json cost_rule_seed.json erp_products_stub.json erp_short_name_rules.json; do
  install -m640 -g yongbo-oa-live "$main_build/config/$config_name" "$release/config/$config_name"
done
auth_path="${AUTH_SETTINGS_FILE:-config/auth_identity.json}"
[[ "$auth_path" = /* ]] || auth_path="$main_build/$auth_path"
install -m640 -g yongbo-oa-live "$auth_path" "$release/config/auth_identity.json"
YB_OA_WORKFLOW_DSN="${MYSQL_DSN:-$DB_USER:$DB_PASS@tcp($DB_HOST:${DB_PORT:-3306})/$DB_NAME?charset=utf8mb4&parseTime=true&loc=Local}" python3 - <<'PYENV'
from pathlib import Path
import json, os
target = Path("/etc/yongbo-oa-im/workflow.env")
temp = target.with_suffix(".env.next")
settings = {
    "MYSQL_DSN": os.environ["YB_OA_WORKFLOW_DSN"],
    "SERVER_PORT": "18198",
    "MYSQL_MAX_OPEN_CONNS": "10",
    "MYSQL_MAX_IDLE_CONNS": "3",
    "AUTH_SETTINGS_FILE": "config/auth_identity.json",
    "FRONTEND_ACCESS_SETTINGS_FILE": "config/frontend_access.json",
    "ASSET_MEDIA_NAS_DELIVERY_ENABLED": "false",
}
descriptor = os.open(temp, os.O_CREAT | os.O_WRONLY | os.O_TRUNC, 0o600)
with os.fdopen(descriptor, "w") as writer:
    for name, value in settings.items():
        writer.write(name + "=" + json.dumps(value) + "\n")
temp.replace(target)
PYENV
python3 - <<'PY'
from pathlib import Path
import json, os, secrets, grp
directory=Path('/etc/yongbo-oa-im')
env=directory/'secrets.env'
if not env.exists():
    with os.fdopen(os.open(env,os.O_CREAT|os.O_EXCL|os.O_WRONLY,0o600),'w') as f:
        f.write(f'YB_IM_API_KEY={secrets.token_hex(32)}\nYB_IM_JWT={secrets.token_hex(32)}\n')
values=dict(line.split('=',1) for line in env.read_text().splitlines())
config={
    'http_server':{'address':'127.0.0.1','port':18196},
    'engine':{'type':'redis','redis':{'address':'redis://127.0.0.1:6379','prefix':'yongbo_oa_im'}},
    'client':{'token':{'hmac_secret_key':values['YB_IM_JWT']},'allowed_origins':['https://oa.yongbo.cloud']},
    'http_api':{'key':values['YB_IM_API_KEY']},
}
p=directory/'centrifugo.json'
if not p.exists():
    with os.fdopen(os.open(p,os.O_CREAT|os.O_EXCL|os.O_WRONLY,0o640),'w') as f:
        json.dump(config,f)
    os.chown(p,0,grp.getgrnam('yongbo-oa-live').gr_gid)
PY
"$release/centrifugo" checkconfig -c /etc/yongbo-oa-im/centrifugo.json
umask 077
storage_env=$(mktemp /etc/yongbo-oa-im/storage.XXXXXX)
grep -E '^UPLOAD_SERVICE_(BASE_URL|INTERNAL_TOKEN|AUTH_TOKEN|STORAGE_PROVIDER)=' /root/ecommerce_ai/shared/main.env >"$storage_env"
mv -f "$storage_env" /etc/yongbo-oa-im/storage.env
install -m644 "$stage/im-api.service" /etc/systemd/system/yongbo-oa-im.service
install -m644 "$stage/im-realtime.service" /etc/systemd/system/yongbo-oa-im-realtime.service
install -m644 "$stage/im-workflow.service" /etc/systemd/system/yongbo-oa-im-workflow.service
shadow=$(mktemp -d /run/yongbo-im-rollback.XXXXXX)
cp "$site" "$shadow/site"
if [[ -f /etc/nginx/oa-im.d/im.inc ]]; then cp /etc/nginx/oa-im.d/im.inc "$shadow/inc"; fi
prior=$(readlink "$base/current" || true)
[[ -f "$shadow/inc" ]] || prior=
rollback() {
  local code=$?
  trap - ERR
  cp "$shadow/site" "$site"
  if [[ -f "$shadow/inc" ]]; then cp "$shadow/inc" /etc/nginx/oa-im.d/im.inc; else rm -f /etc/nginx/oa-im.d/im.inc; fi
  if [[ -n "$prior" ]]; then
    ln -sfn "$prior" "$base/current"
    systemctl restart yongbo-oa-im-realtime yongbo-oa-im || true
    if [[ -x "$base/current/oa-workflow" ]]; then systemctl restart yongbo-oa-im-workflow || true; else systemctl stop yongbo-oa-im-workflow || true; fi
  else
    systemctl stop yongbo-oa-im yongbo-oa-im-realtime yongbo-oa-im-workflow || true
  fi
  nginx -t && systemctl reload nginx || true
  exit "$code"
}
trap rollback ERR
ln -sfn "$release" "$base/current"
systemctl daemon-reload
systemctl restart yongbo-oa-im-realtime yongbo-oa-im yongbo-oa-im-workflow
curl --retry 15 --retry-connrefused --retry-delay 1 -fsS http://127.0.0.1:18198/ready -o /dev/null
curl --retry 15 --retry-connrefused --retry-delay 1 -fsS http://127.0.0.1:18195/ready -o /dev/null
install -m644 "$stage/im-nginx.inc" /etc/nginx/oa-im.d/im.inc
python3 - "$site" <<'PY'
from pathlib import Path
import re, sys
p=Path(sys.argv[1])
body=p.read_text()
directive='    include /etc/nginx/oa-im.d/*.inc;'
if directive not in body:
    match=re.search(r'^    location \^~ /oa-api/ \{',body,re.M)
    if not match or len(re.findall(r'^    location \^~ /oa-api/ \{',body,re.M))!=1:
        raise SystemExit('cannot find unique OA ingress')
    temp=p.with_suffix('.im-next')
    temp.write_text(body[:match.start()]+directive+'\n'+body[match.start():])
    temp.chmod(p.stat().st_mode & 0o777)
    temp.replace(p)
PY
nginx -t
systemctl reload nginx
code=
for _ in {1..16}; do
  code=$(curl -sS -m 4 --resolve oa.yongbo.cloud:443:127.0.0.1 -H 'Origin: https://oa.yongbo.cloud' -o /dev/null -w '%{http_code}' https://oa.yongbo.cloud/v1/im/conversations || true)
  [[ "$code" = 401 ]] && break
  sleep .5
done
printf 'OA IM anonymous HTTP status: %s\n' "$code"
[[ "$code" = 401 ]]
systemctl enable yongbo-oa-im yongbo-oa-im-realtime yongbo-oa-im-workflow
trap - ERR
printf 'OA IM active at %s\n' "$release"
