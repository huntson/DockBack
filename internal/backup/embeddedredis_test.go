package backup

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// A fake process and client exercise the safety checks without a daemon.
func TestEmbeddedRedisCheckpoint(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0700); err != nil {
			t.Fatal(err)
		}
	}
	write("dump.rdb", "REDISold")
	write("comm", "redis-server")
	write("redis-cli", `#!/bin/sh
shift 5
case "$1" in
 INFO) printf 'process_id:1\r\nrun_id:abc\r\nrdb_bgsave_in_progress:0\r\nrdb_last_bgsave_status:ok\r\n';;
 CONFIG) echo "$3"; case "$3" in dir) echo "$ROOT";; dbfilename) echo dump.rdb;; appendonly) echo "$AOF";; esac;;
 BGSAVE) touch "$ROOT/asked"; echo "Background saving started"; if [ "$FRESH" = yes ];then echo REDISnew > "$ROOT/tmp";mv "$ROOT/tmp" "$ROOT/dump.rdb";fi;;
esac`)
	write("sleep", "#!/bin/sh\nexit 0")
	write("stat", "#!/bin/sh\nls -i \"$3\" | awk '{print $1}'")
	script := strings.Replace(embeddedRedisScript, "/proc/$pid/comm", "$ROOT/comm", 1)
	for _, tc := range []struct {
		dest, aof, fresh string
		request, ok      bool
	}{
		{dir + "/wrong", "no", "no", false, false}, {dir, "yes", "no", false, false}, {dir, "no", "no", true, false}, {dir, "no", "yes", true, true},
	} {
		os.Remove(filepath.Join(dir, "asked"))
		c := exec.Command("sh", "-c", script, "test", tc.dest)
		c.Env = []string{"PATH=" + dir + ":/usr/bin:/bin", "ROOT=" + dir, "AOF=" + tc.aof, "FRESH=" + tc.fresh}
		out, err := c.CombinedOutput()
		_, asked := os.Stat(filepath.Join(dir, "asked"))
		if (err == nil && string(out) == "checkpointed") != tc.ok || (asked == nil) != tc.request {
			t.Fatalf("%+v: %v %s", tc, err, out)
		}
	}
}
