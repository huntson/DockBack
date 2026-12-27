package backup

import (
	"context"
	"strings"
	"time"

	"dockback/internal/dockercli"
	"github.com/docker/docker/client"
)

// Only ask a Redis process inside this container to checkpoint its own
// mounted RDB. A shared network namespace, AOF, an old RDB, or a missing
// tool is not sufficient evidence. The path is an argv value, never code.
const embeddedRedisScript = `
set -eu
command -v redis-cli >/dev/null
export REDISCLI_AUTH="${REDISCLI_AUTH:-${REDIS_PASSWORD:-}}"
[ -n "$REDISCLI_AUTH" ] || unset REDISCLI_AUTH
cli(){ redis-cli --raw -h 127.0.0.1 -p 6379 "$@"; }
field(){ printf '%s\n' "$info" | tr -d '\r' | awk -F: -v key="$1" '$1==key {print $2;exit}'; }
config(){ cli CONFIG GET "$1" | sed -n '2p'; }
info=$(cli INFO)
pid=$(field process_id)
case "$pid" in ''|*[!0-9]*) exit 1;; esac
[ "$(cat /proc/$pid/comm)" = redis-server ]
[ "$(config dir)" = "$1" ]
[ "$(config dbfilename)" = dump.rdb ]
[ "$(config appendonly)" = no ]
[ -f "$1/dump.rdb" ] && [ ! -L "$1/dump.rdb" ] || exit 1
for marker in appendonlydir appendonly.aof PG_VERSION ibdata1 mongod.lock; do
 [ ! -e "$1/$marker" ] || exit 1
done
[ "$(field rdb_bgsave_in_progress)" = 0 ]
run=$(field run_id)
[ -n "$run" ]
before=$(stat -c '%d:%i' "$1/dump.rdb")
[ "$(cli BGSAVE)" = "Background saving started" ]
i=0
while [ "$i" -lt 60 ];do
 sleep 1
 info=$(cli INFO)
 [ "$(field run_id)" = "$run" ]
 if [ "$(field rdb_bgsave_in_progress)" = 0 ];then
  [ "$(field rdb_last_bgsave_status)" = ok ]
  [ "$(stat -c '%d:%i' "$1/dump.rdb")" != "$before" ]
  [ "$(head -c 5 "$1/dump.rdb")" = REDIS ]
  printf 'checkpointed'
  exit 0
 fi
 i=$((i+1))
done
exit 1
`

func checkpointEmbeddedRedis(ctx context.Context, cli *client.Client, id, dest string) bool {
	if cli == nil || !strings.HasPrefix(dest, "/") || strings.ContainsAny(dest, "\r\n") {
		return false
	}
	ctx, cancel := context.WithTimeout(ctx, 75*time.Second)
	defer cancel()
	insp, err := cli.ContainerInspect(ctx, id)
	if err != nil || insp.HostConfig == nil || insp.HostConfig.NetworkMode.IsHost() || insp.HostConfig.NetworkMode.IsContainer() || insp.HostConfig.PidMode.IsHost() || insp.HostConfig.PidMode.IsContainer() {
		return false
	}
	out, err := dockercli.ExecCapture(ctx, cli, id, []string{"sh", "-c", embeddedRedisScript, "dockback", dest})
	return err == nil && string(out) == "checkpointed"
}
